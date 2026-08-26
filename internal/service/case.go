package service

import (
	"context"
	"time"

	"evidence/internal/domain"
	"evidence/internal/idgen"
	"evidence/internal/store"
)

// CaseInput 是创建案件的输入。
type CaseInput struct {
	CaseNumber     string
	Title          string
	CaseType       string
	LeadOfficerID  string
	Classification domain.Classification
}

// CaseService 负责案件管理。
type CaseService struct {
	cases    store.CaseStore
	officers store.OfficerStore
}

// NewCaseService 构造案件服务。
func NewCaseService(cases store.CaseStore, officers store.OfficerStore) *CaseService {
	return &CaseService{cases: cases, officers: officers}
}

// Create 创建案件，校验主办民警存在。
func (s *CaseService) Create(ctx context.Context, in CaseInput) (*domain.Case, error) {
	if in.CaseNumber == "" {
		return nil, &ValidationError{Field: "case_number", Message: "案件编号不能为空"}
	}
	if in.Title == "" {
		return nil, &ValidationError{Field: "title", Message: "案件标题不能为空"}
	}
	if in.CaseType == "" {
		return nil, &ValidationError{Field: "case_type", Message: "案件类型不能为空"}
	}
	if in.LeadOfficerID == "" {
		return nil, &ValidationError{Field: "lead_officer_id", Message: "主办民警不能为空"}
	}
	if !in.Classification.Valid() {
		return nil, &ValidationError{Field: "classification", Message: "非法密级"}
	}
	if _, err := s.officers.Get(ctx, in.LeadOfficerID); err != nil {
		return nil, err
	}
	now := time.Now()
	c := &domain.Case{
		ID:             idgen.Must(16),
		CaseNumber:     in.CaseNumber,
		Title:          in.Title,
		CaseType:       in.CaseType,
		LeadOfficerID:  in.LeadOfficerID,
		Classification: in.Classification,
		Status:         domain.CaseActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.cases.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// Get 返回案件。
func (s *CaseService) Get(ctx context.Context, id string) (*domain.Case, error) {
	return s.cases.Get(ctx, id)
}

// List 返回全部案件。
func (s *CaseService) List(ctx context.Context) ([]*domain.Case, error) {
	return s.cases.List(ctx)
}
