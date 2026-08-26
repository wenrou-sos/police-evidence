// Package store 的内存实现，进程内并发安全，隔离在接口之后。
package store

import (
	"context"
	"sort"
	"sync"

	"evidence/internal/domain"
)

// backend 是各存储接口共享的底层数据与锁。
type backend struct {
	mu            sync.RWMutex
	officers      map[string]*domain.Officer
	badgeIndex    map[string]string
	cases         map[string]*domain.Case
	caseIndex     map[string]string
	tasks         map[string]*domain.CollectionTask
	taskIndex     map[string]string
	evidence      map[string]*domain.Evidence
	evidenceIndex map[string]string
	custody       []*domain.CustodyRecord
	retention     map[string]*domain.RetentionPolicy
}

// NewBackend 构造共享后端。
func NewBackend() *backend {
	return &backend{
		officers:      make(map[string]*domain.Officer),
		badgeIndex:    make(map[string]string),
		cases:         make(map[string]*domain.Case),
		caseIndex:     make(map[string]string),
		tasks:         make(map[string]*domain.CollectionTask),
		taskIndex:     make(map[string]string),
		evidence:      make(map[string]*domain.Evidence),
		evidenceIndex: make(map[string]string),
		custody:       make([]*domain.CustodyRecord, 0),
		retention:     make(map[string]*domain.RetentionPolicy),
	}
}

// NewMemory 构造全部内存存储实现。
func NewMemory() (*MemoryOfficerStore, *MemoryCaseStore, *MemoryTaskStore, *MemoryEvidenceStore, *MemoryCustodyStore, *MemoryRetentionStore) {
	b := NewBackend()
	return &MemoryOfficerStore{b: b}, &MemoryCaseStore{b: b}, &MemoryTaskStore{b: b},
		&MemoryEvidenceStore{b: b}, &MemoryCustodyStore{b: b}, &MemoryRetentionStore{b: b}
}

// MemoryOfficerStore 实现 OfficerStore。
type MemoryOfficerStore struct{ b *backend }

// MemoryCaseStore 实现 CaseStore。
type MemoryCaseStore struct{ b *backend }

// MemoryTaskStore 实现 TaskStore。
type MemoryTaskStore struct{ b *backend }

// MemoryEvidenceStore 实现 EvidenceStore。
type MemoryEvidenceStore struct{ b *backend }

// MemoryCustodyStore 实现 CustodyStore。
type MemoryCustodyStore struct{ b *backend }

// MemoryRetentionStore 实现 RetentionStore。
type MemoryRetentionStore struct{ b *backend }

func checkCtx(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

// Create 创建人员。
func (s *MemoryOfficerStore) Create(ctx context.Context, officer *domain.Officer) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.officers[officer.ID]; ok {
		return &ConflictError{Reason: "人员 ID 已存在"}
	}
	if id, ok := s.b.badgeIndex[officer.BadgeNumber]; ok && id != officer.ID {
		return &ConflictError{Reason: "警号已存在"}
	}
	s.b.officers[officer.ID] = cloneOfficer(officer)
	s.b.badgeIndex[officer.BadgeNumber] = officer.ID
	return nil
}

// Get 返回人员副本。
func (s *MemoryOfficerStore) Get(ctx context.Context, id string) (*domain.Officer, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	officer, ok := s.b.officers[id]
	if !ok {
		return nil, &NotFoundError{Kind: "人员", ID: id}
	}
	return cloneOfficer(officer), nil
}

// GetByBadgeNumber 按警号返回人员。
func (s *MemoryOfficerStore) GetByBadgeNumber(ctx context.Context, badge string) (*domain.Officer, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	id, ok := s.b.badgeIndex[badge]
	if !ok {
		return nil, &NotFoundError{Kind: "人员(警号)", ID: badge}
	}
	return cloneOfficer(s.b.officers[id]), nil
}

// List 返回全部人员副本。
func (s *MemoryOfficerStore) List(ctx context.Context) ([]*domain.Officer, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	out := make([]*domain.Officer, 0, len(s.b.officers))
	for _, officer := range s.b.officers {
		out = append(out, cloneOfficer(officer))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BadgeNumber < out[j].BadgeNumber })
	return out, nil
}

// Create 创建案件。
func (s *MemoryCaseStore) Create(ctx context.Context, c *domain.Case) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.cases[c.ID]; ok {
		return &ConflictError{Reason: "案件 ID 已存在"}
	}
	if id, ok := s.b.caseIndex[c.CaseNumber]; ok && id != c.ID {
		return &ConflictError{Reason: "案件编号已存在"}
	}
	s.b.cases[c.ID] = cloneCase(c)
	s.b.caseIndex[c.CaseNumber] = c.ID
	return nil
}

// Get 返回案件副本。
func (s *MemoryCaseStore) Get(ctx context.Context, id string) (*domain.Case, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	c, ok := s.b.cases[id]
	if !ok {
		return nil, &NotFoundError{Kind: "案件", ID: id}
	}
	return cloneCase(c), nil
}

// Update 更新案件。
func (s *MemoryCaseStore) Update(ctx context.Context, c *domain.Case) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.cases[c.ID]; !ok {
		return &NotFoundError{Kind: "案件", ID: c.ID}
	}
	s.b.cases[c.ID] = cloneCase(c)
	s.b.caseIndex[c.CaseNumber] = c.ID
	return nil
}

// List 返回全部案件副本。
func (s *MemoryCaseStore) List(ctx context.Context) ([]*domain.Case, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	out := make([]*domain.Case, 0, len(s.b.cases))
	for _, c := range s.b.cases {
		out = append(out, cloneCase(c))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// Create 创建采集任务。
func (s *MemoryTaskStore) Create(ctx context.Context, task *domain.CollectionTask) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.tasks[task.ID]; ok {
		return &ConflictError{Reason: "任务 ID 已存在"}
	}
	if id, ok := s.b.taskIndex[task.TaskNumber]; ok && id != task.ID {
		return &ConflictError{Reason: "任务编号已存在"}
	}
	s.b.tasks[task.ID] = cloneTask(task)
	s.b.taskIndex[task.TaskNumber] = task.ID
	return nil
}

// Get 返回采集任务副本。
func (s *MemoryTaskStore) Get(ctx context.Context, id string) (*domain.CollectionTask, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	task, ok := s.b.tasks[id]
	if !ok {
		return nil, &NotFoundError{Kind: "任务", ID: id}
	}
	return cloneTask(task), nil
}

// Update 更新采集任务。
func (s *MemoryTaskStore) Update(ctx context.Context, task *domain.CollectionTask) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.tasks[task.ID]; !ok {
		return &NotFoundError{Kind: "任务", ID: task.ID}
	}
	s.b.tasks[task.ID] = cloneTask(task)
	s.b.taskIndex[task.TaskNumber] = task.ID
	return nil
}

// List 按过滤条件返回采集任务副本。
func (s *MemoryTaskStore) List(ctx context.Context, filter TaskFilter) ([]*domain.CollectionTask, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	out := make([]*domain.CollectionTask, 0)
	for _, task := range s.b.tasks {
		if filter.CaseID != "" && task.CaseID != filter.CaseID {
			continue
		}
		if filter.Status != "" && task.Status != filter.Status {
			continue
		}
		out = append(out, cloneTask(task))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// Create 创建证据。
func (s *MemoryEvidenceStore) Create(ctx context.Context, evidence *domain.Evidence) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.evidence[evidence.ID]; ok {
		return &ConflictError{Reason: "证据 ID 已存在"}
	}
	if id, ok := s.b.evidenceIndex[evidence.EvidenceNumber]; ok && id != evidence.ID {
		return &ConflictError{Reason: "证据编号已存在"}
	}
	s.b.evidence[evidence.ID] = cloneEvidence(evidence)
	s.b.evidenceIndex[evidence.EvidenceNumber] = evidence.ID
	return nil
}

// Get 返回证据副本。
func (s *MemoryEvidenceStore) Get(ctx context.Context, id string) (*domain.Evidence, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	evidence, ok := s.b.evidence[id]
	if !ok {
		return nil, &NotFoundError{Kind: "证据", ID: id}
	}
	return cloneEvidence(evidence), nil
}

// Update 更新证据。
func (s *MemoryEvidenceStore) Update(ctx context.Context, evidence *domain.Evidence) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.evidence[evidence.ID]; !ok {
		return &NotFoundError{Kind: "证据", ID: evidence.ID}
	}
	s.b.evidence[evidence.ID] = cloneEvidence(evidence)
	s.b.evidenceIndex[evidence.EvidenceNumber] = evidence.ID
	return nil
}

// List 按过滤条件返回证据副本。
func (s *MemoryEvidenceStore) List(ctx context.Context, filter EvidenceFilter) ([]*domain.Evidence, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	out := make([]*domain.Evidence, 0)
	for _, evidence := range s.b.evidence {
		if filter.CaseID != "" && evidence.CaseID != filter.CaseID {
			continue
		}
		if filter.Status != "" && evidence.Status != filter.Status {
			continue
		}
		if filter.Type != "" && evidence.Type != filter.Type {
			continue
		}
		out = append(out, cloneEvidence(evidence))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// Append 追加保管链记录。
func (s *MemoryCustodyStore) Append(ctx context.Context, record *domain.CustodyRecord) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	s.b.custody = append(s.b.custody, cloneCustody(record))
	return nil
}

// List 返回保管链记录（按时间倒序）。
func (s *MemoryCustodyStore) List(ctx context.Context, filter CustodyFilter) ([]*domain.CustodyRecord, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	out := make([]*domain.CustodyRecord, 0)
	for _, record := range s.b.custody {
		if filter.EvidenceID != "" && record.EvidenceID != filter.EvidenceID {
			continue
		}
		if filter.Action != "" && record.Action != filter.Action {
			continue
		}
		out = append(out, cloneCustody(record))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Timestamp.After(out[j].Timestamp) })
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// Create 创建保留策略。
func (s *MemoryRetentionStore) Create(ctx context.Context, policy *domain.RetentionPolicy) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.retention[policy.ID]; ok {
		return &ConflictError{Reason: "策略 ID 已存在"}
	}
	s.b.retention[policy.ID] = cloneRetention(policy)
	return nil
}

// Get 返回保留策略副本。
func (s *MemoryRetentionStore) Get(ctx context.Context, id string) (*domain.RetentionPolicy, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	policy, ok := s.b.retention[id]
	if !ok {
		return nil, &NotFoundError{Kind: "保留策略", ID: id}
	}
	return cloneRetention(policy), nil
}

// Update 更新保留策略。
func (s *MemoryRetentionStore) Update(ctx context.Context, policy *domain.RetentionPolicy) error {
	if err := checkCtx(ctx); err != nil {
		return err
	}
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if _, ok := s.b.retention[policy.ID]; !ok {
		return &NotFoundError{Kind: "保留策略", ID: policy.ID}
	}
	s.b.retention[policy.ID] = cloneRetention(policy)
	return nil
}

// List 返回全部保留策略副本。
func (s *MemoryRetentionStore) List(ctx context.Context) ([]*domain.RetentionPolicy, error) {
	if err := checkCtx(ctx); err != nil {
		return nil, err
	}
	s.b.mu.RLock()
	defer s.b.mu.RUnlock()
	out := make([]*domain.RetentionPolicy, 0, len(s.b.retention))
	for _, policy := range s.b.retention {
		out = append(out, cloneRetention(policy))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].EvidenceType < out[j].EvidenceType })
	return out, nil
}

func cloneOfficer(o *domain.Officer) *domain.Officer {
	cp := *o
	return &cp
}

func cloneCase(c *domain.Case) *domain.Case {
	cp := *c
	return &cp
}

func cloneTask(t *domain.CollectionTask) *domain.CollectionTask {
	cp := *t
	return &cp
}

func cloneEvidence(e *domain.Evidence) *domain.Evidence {
	cp := *e
	return &cp
}

func cloneCustody(c *domain.CustodyRecord) *domain.CustodyRecord {
	cp := *c
	return &cp
}

func cloneRetention(p *domain.RetentionPolicy) *domain.RetentionPolicy {
	cp := *p
	return &cp
}
