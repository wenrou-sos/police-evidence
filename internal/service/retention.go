package service

import (
	"context"
	"fmt"

	"evidence/internal/clock"
	"evidence/internal/domain"
	"evidence/internal/idgen"
	"evidence/internal/store"
)

// RetentionInput 是创建保留策略的输入。
type RetentionInput struct {
	EvidenceType             domain.EvidenceType
	MinDays                  int
	MaxDays                  int
	RequiresDisposalApproval bool
	State                    domain.PolicyState
}

// RetentionService 负责保留策略、保留评估与证据处置。
type RetentionService struct {
	retention store.RetentionStore
	evidence  store.EvidenceStore
	custody   store.CustodyStore
	officers  store.OfficerStore
	clock     clock.Clock
}

// NewRetentionService 构造保留服务。
func NewRetentionService(
	retention store.RetentionStore,
	evidence store.EvidenceStore,
	custody store.CustodyStore,
	officers store.OfficerStore,
	clk clock.Clock,
) *RetentionService {
	return &RetentionService{
		retention: retention,
		evidence:  evidence,
		custody:   custody,
		officers:  officers,
		clock:     clk,
	}
}

// CreatePolicy 创建保留策略。
func (s *RetentionService) CreatePolicy(ctx context.Context, in RetentionInput) (*domain.RetentionPolicy, error) {
	policy := &domain.RetentionPolicy{
		ID:                       idgen.Must(16),
		EvidenceType:             in.EvidenceType,
		MinDays:                  in.MinDays,
		MaxDays:                  in.MaxDays,
		RequiresDisposalApproval: in.RequiresDisposalApproval,
		State:                    in.State,
	}
	if err := policy.Validate(); err != nil {
		return nil, &ValidationError{Field: "retention", Message: err.Error()}
	}
	if err := s.retention.Create(ctx, policy); err != nil {
		return nil, err
	}
	return policy, nil
}

// ListPolicies 返回全部保留策略。
func (s *RetentionService) ListPolicies(ctx context.Context) ([]*domain.RetentionPolicy, error) {
	return s.retention.List(ctx)
}

// RetentionResult 是单条证据的保留评估结果。
type RetentionResult struct {
	EvidenceID     string              `json:"evidence_id"`
	EvidenceNumber string              `json:"evidence_number"`
	Type           domain.EvidenceType `json:"type"`
	AgeDays        int                 `json:"age_days"`
	RetentionMet   bool                `json:"retention_met"`
	DueDisposal    bool                `json:"due_disposal"`
}

// RetentionReport 是整体保留评估报告。
type RetentionReport struct {
	Items []RetentionResult `json:"items"`
}

// Evaluate 评估非终态证据的保留状态。
func (s *RetentionService) Evaluate(ctx context.Context) (*RetentionReport, error) {
	policies, err := s.retention.List(ctx)
	if err != nil {
		return nil, err
	}
	byType := make(map[domain.EvidenceType]*domain.RetentionPolicy)
	for _, p := range policies {
		if p.State == domain.PolicyEnabled {
			if _, ok := byType[p.EvidenceType]; !ok {
				byType[p.EvidenceType] = p
			}
		}
	}

	evidenceList, err := s.evidence.List(ctx, store.EvidenceFilter{})
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	report := &RetentionReport{Items: make([]RetentionResult, 0)}
	for _, evidence := range evidenceList {
		if evidence.Status.IsTerminal() || evidence.CollectedAt.IsZero() {
			continue
		}
		policy, ok := byType[evidence.Type]
		if !ok {
			continue
		}
		ageDays := int(now.Sub(evidence.CollectedAt).Hours() / 24)
		report.Items = append(report.Items, RetentionResult{
			EvidenceID:     evidence.ID,
			EvidenceNumber: evidence.EvidenceNumber,
			Type:           evidence.Type,
			AgeDays:        ageDays,
			RetentionMet:   policy.RetentionSatisfied(ageDays),
			DueDisposal:    ageDays >= policy.MaxDays,
		})
	}
	return report, nil
}

// DisposeEvidence 处置证据，active/sealed -> disposed。
func (s *RetentionService) DisposeEvidence(ctx context.Context, evidenceID, handlerID, reason, approverID string) (*domain.Evidence, error) {
	if reason == "" {
		return nil, &ValidationError{Field: "reason", Message: "处置原因不能为空"}
	}
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusActive && evidence.Status != domain.StatusSealed {
		return nil, &StateError{Message: fmt.Sprintf("当前状态 %s 不可处置", evidence.Status)}
	}
	if _, err := s.officers.Get(ctx, handlerID); err != nil {
		return nil, err
	}

	if policy := s.matchingEnabledPolicy(ctx, evidence.Type); policy != nil && policy.RequiresDisposalApproval {
		if approverID == "" {
			return nil, &ValidationError{Field: "approver_id", Message: "该类型证据处置需要审批"}
		}
		if _, err := s.officers.Get(ctx, approverID); err != nil {
			return nil, err
		}
	}

	next, err := evidence.Status.Transition(domain.StatusDisposed)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	evidence.Status = next
	evidence.UpdatedAt = s.clock.Now()
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	note := "处置证据: " + reason
	if approverID != "" {
		note += "，审批人: " + approverID
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionDispose,
		Handler:    handlerID,
		Hash:       evidence.ContentHash,
		Note:       note,
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

func (s *RetentionService) matchingEnabledPolicy(ctx context.Context, evidenceType domain.EvidenceType) *domain.RetentionPolicy {
	policies, err := s.retention.List(ctx)
	if err != nil {
		return nil
	}
	for _, p := range policies {
		if p.State == domain.PolicyEnabled && p.EvidenceType == evidenceType {
			return p
		}
	}
	return nil
}
