package service

import (
	"context"
	"time"

	"evidence/internal/domain"
	"evidence/internal/idgen"
	"evidence/internal/store"
)

// OfficerInput 是创建人员的输入。
type OfficerInput struct {
	BadgeNumber string
	Name        string
	Department  string
	Clearance   domain.Classification
}

// OfficerService 负责人员管理。
type OfficerService struct {
	officers store.OfficerStore
}

// NewOfficerService 构造人员服务。
func NewOfficerService(officers store.OfficerStore) *OfficerService {
	return &OfficerService{officers: officers}
}

// Create 创建人员。
func (s *OfficerService) Create(ctx context.Context, in OfficerInput) (*domain.Officer, error) {
	if in.BadgeNumber == "" {
		return nil, &ValidationError{Field: "badge_number", Message: "警号不能为空"}
	}
	if in.Name == "" {
		return nil, &ValidationError{Field: "name", Message: "姓名不能为空"}
	}
	if !in.Clearance.Valid() {
		return nil, &ValidationError{Field: "clearance", Message: "非法密级"}
	}
	officer := &domain.Officer{
		ID:          idgen.Must(16),
		BadgeNumber: in.BadgeNumber,
		Name:        in.Name,
		Department:  in.Department,
		Clearance:   in.Clearance,
		CreatedAt:   time.Now(),
	}
	if err := officer.Validate(); err != nil {
		return nil, err
	}
	if err := s.officers.Create(ctx, officer); err != nil {
		return nil, err
	}
	return officer, nil
}

// Get 返回人员。
func (s *OfficerService) Get(ctx context.Context, id string) (*domain.Officer, error) {
	return s.officers.Get(ctx, id)
}

// List 返回全部人员。
func (s *OfficerService) List(ctx context.Context) ([]*domain.Officer, error) {
	return s.officers.List(ctx)
}
