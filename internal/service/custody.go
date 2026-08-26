package service

import (
	"context"
	"fmt"
	"time"

	"evidence/internal/clock"
	"evidence/internal/domain"
	"evidence/internal/idgen"
	"evidence/internal/store"
)

// CustodyService 负责访问控制、封存/启封与移交等保管链操作。
type CustodyService struct {
	evidence store.EvidenceStore
	officers store.OfficerStore
	custody  store.CustodyStore
	clock    clock.Clock
}

// NewCustodyService 构造保管链服务。
func NewCustodyService(
	evidence store.EvidenceStore,
	officers store.OfficerStore,
	custody store.CustodyStore,
	clk clock.Clock,
) *CustodyService {
	return &CustodyService{evidence: evidence, officers: officers, custody: custody, clock: clk}
}

// AccessEvidence 校验密级并记录一次访问。
func (s *CustodyService) AccessEvidence(ctx context.Context, evidenceID, officerID string) (*domain.Evidence, error) {
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	officer, err := s.officers.Get(ctx, officerID)
	if err != nil {
		return nil, err
	}
	if !evidence.Classification.Allows(officer.Clearance) {
		return nil, &ClearanceError{Message: fmt.Sprintf("人员密级不足，证据密级为 %s", evidence.Classification.String())}
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionAccess,
		Handler:    officerID,
		Hash:       evidence.ContentHash,
		Note:       "访问证据",
		Timestamp:  s.clock.Now(),
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

// SealEvidence 封存证据，active -> sealed。
func (s *CustodyService) SealEvidence(ctx context.Context, evidenceID, handlerID string) (*domain.Evidence, error) {
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if _, err := s.officers.Get(ctx, handlerID); err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusActive {
		return nil, &StateError{Message: fmt.Sprintf("只有 active 状态才能封存，当前为 %s", evidence.Status)}
	}
	next, err := evidence.Status.Transition(domain.StatusSealed)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	evidence.Status = next
	evidence.SealedAt = s.clock.Now()
	evidence.UpdatedAt = evidence.SealedAt
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionSeal,
		Handler:    handlerID,
		Hash:       evidence.ContentHash,
		Note:       "封存证据",
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

// UnsealEvidence 启封证据，sealed -> active。
func (s *CustodyService) UnsealEvidence(ctx context.Context, evidenceID, handlerID, reason string) (*domain.Evidence, error) {
	if reason == "" {
		return nil, &ValidationError{Field: "reason", Message: "启封原因不能为空"}
	}
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if _, err := s.officers.Get(ctx, handlerID); err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusSealed {
		return nil, &StateError{Message: fmt.Sprintf("只有 sealed 状态才能启封，当前为 %s", evidence.Status)}
	}
	next, err := evidence.Status.Transition(domain.StatusActive)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	evidence.Status = next
	evidence.SealedAt = time.Time{}
	evidence.UpdatedAt = s.clock.Now()
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionUnseal,
		Handler:    handlerID,
		Hash:       evidence.ContentHash,
		Note:       "启封证据: " + reason,
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

// InitiateTransfer 发起移交，active -> in_transfer。
func (s *CustodyService) InitiateTransfer(ctx context.Context, evidenceID, toOfficerID string) (*domain.Evidence, error) {
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusActive {
		return nil, &StateError{Message: fmt.Sprintf("只有 active 状态才能移交，当前为 %s", evidence.Status)}
	}
	to, err := s.officers.Get(ctx, toOfficerID)
	if err != nil {
		return nil, err
	}
	if to.ID == evidence.HolderID {
		return nil, &ValidationError{Field: "to_officer_id", Message: "移交目标不能是当前保管人"}
	}
	next, err := evidence.Status.Transition(domain.StatusInTransfer)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	fromHolder := evidence.HolderID
	evidence.Status = next
	evidence.TransferToID = toOfficerID
	evidence.UpdatedAt = s.clock.Now()
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionTransferOut,
		FromHolder: fromHolder,
		ToHolder:   toOfficerID,
		Handler:    fromHolder,
		Hash:       evidence.ContentHash,
		Note:       "发起移交",
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

// CompleteTransfer 确认接收，in_transfer -> active。
func (s *CustodyService) CompleteTransfer(ctx context.Context, evidenceID string) (*domain.Evidence, error) {
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusInTransfer {
		return nil, &StateError{Message: fmt.Sprintf("只有 in_transfer 状态才能确认接收，当前为 %s", evidence.Status)}
	}
	next, err := evidence.Status.Transition(domain.StatusActive)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	fromHolder := evidence.HolderID
	toHolder := evidence.TransferToID
	evidence.Status = next
	evidence.HolderID = toHolder
	evidence.TransferToID = ""
	evidence.UpdatedAt = s.clock.Now()
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionTransferIn,
		FromHolder: fromHolder,
		ToHolder:   toHolder,
		Handler:    toHolder,
		Hash:       evidence.ContentHash,
		Note:       "确认接收",
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

// ListCustody 返回保管链记录。
func (s *CustodyService) ListCustody(ctx context.Context, filter store.CustodyFilter) ([]*domain.CustodyRecord, error) {
	return s.custody.List(ctx, filter)
}
