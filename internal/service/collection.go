package service

import (
	"context"
	"fmt"
	"time"

	"evidence/internal/blobstore"
	"evidence/internal/clock"
	"evidence/internal/domain"
	"evidence/internal/hashutil"
	"evidence/internal/idgen"
	"evidence/internal/store"
)

// TaskInput 是创建采集任务的输入。
type TaskInput struct {
	CaseID     string
	Target     string
	AssigneeID string
	Deadline   time.Time
}

// RegisterEvidenceInput 是登记证据的输入（不含内容）。
type RegisterEvidenceInput struct {
	CaseID         string
	TaskID         string
	Type           domain.EvidenceType
	Description    string
	Source         string
	Classification domain.Classification
	CollectedBy    string
}

// CollectionService 负责采集任务与证据的登记、采集、提交与审核。
type CollectionService struct {
	cases    store.CaseStore
	tasks    store.TaskStore
	evidence store.EvidenceStore
	custody  store.CustodyStore
	officers store.OfficerStore
	blobs    blobstore.Store
	clock    clock.Clock
}

// NewCollectionService 构造采集服务。
func NewCollectionService(
	cases store.CaseStore,
	tasks store.TaskStore,
	evidence store.EvidenceStore,
	custody store.CustodyStore,
	officers store.OfficerStore,
	blobs blobstore.Store,
	clk clock.Clock,
) *CollectionService {
	return &CollectionService{
		cases:    cases,
		tasks:    tasks,
		evidence: evidence,
		custody:  custody,
		officers: officers,
		blobs:    blobs,
		clock:    clk,
	}
}

// CreateTask 创建采集任务。
func (s *CollectionService) CreateTask(ctx context.Context, in TaskInput) (*domain.CollectionTask, error) {
	if in.CaseID == "" {
		return nil, &ValidationError{Field: "case_id", Message: "案件不能为空"}
	}
	if in.Target == "" {
		return nil, &ValidationError{Field: "target", Message: "采集对象不能为空"}
	}
	if in.AssigneeID == "" {
		return nil, &ValidationError{Field: "assignee_id", Message: "负责人不能为空"}
	}
	if !in.Deadline.After(s.clock.Now()) {
		return nil, &ValidationError{Field: "deadline", Message: "截止时间必须晚于当前时间"}
	}
	if _, err := s.cases.Get(ctx, in.CaseID); err != nil {
		return nil, err
	}
	if _, err := s.officers.Get(ctx, in.AssigneeID); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	task := &domain.CollectionTask{
		ID:         idgen.Must(16),
		TaskNumber: "CT-" + idgen.Must(8),
		CaseID:     in.CaseID,
		Target:     in.Target,
		AssigneeID: in.AssigneeID,
		Deadline:   in.Deadline,
		Status:     domain.TaskPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := task.Validate(); err != nil {
		return nil, err
	}
	if err := s.tasks.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// StartTask 将任务推进到执行中。
func (s *CollectionService) StartTask(ctx context.Context, id string) (*domain.CollectionTask, error) {
	task, err := s.tasks.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.Status != domain.TaskPending {
		return nil, &StateError{Message: fmt.Sprintf("只有 pending 状态的任务才能开始，当前为 %s", task.Status)}
	}
	next, err := task.Status.Transition(domain.TaskInProgress)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	task.Status = next
	task.UpdatedAt = s.clock.Now()
	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// CancelTask 撤销任务。
func (s *CollectionService) CancelTask(ctx context.Context, id string) (*domain.CollectionTask, error) {
	task, err := s.tasks.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.Status != domain.TaskPending && task.Status != domain.TaskInProgress {
		return nil, &StateError{Message: fmt.Sprintf("当前状态 %s 不可撤销", task.Status)}
	}
	next, err := task.Status.Transition(domain.TaskCancelled)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	task.Status = next
	task.UpdatedAt = s.clock.Now()
	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// GetTask 返回采集任务。
func (s *CollectionService) GetTask(ctx context.Context, id string) (*domain.CollectionTask, error) {
	return s.tasks.Get(ctx, id)
}

// ListTasks 返回采集任务列表。
func (s *CollectionService) ListTasks(ctx context.Context, filter store.TaskFilter) ([]*domain.CollectionTask, error) {
	return s.tasks.List(ctx, filter)
}

// RegisterEvidence 登记证据（不含内容），状态为 pending。
func (s *CollectionService) RegisterEvidence(ctx context.Context, in RegisterEvidenceInput) (*domain.Evidence, error) {
	if in.CaseID == "" {
		return nil, &ValidationError{Field: "case_id", Message: "案件不能为空"}
	}
	if !in.Type.Valid() {
		return nil, &ValidationError{Field: "type", Message: "非法证据类型"}
	}
	if in.Description == "" {
		return nil, &ValidationError{Field: "description", Message: "描述不能为空"}
	}
	if !in.Classification.Valid() {
		return nil, &ValidationError{Field: "classification", Message: "非法密级"}
	}
	if in.CollectedBy == "" {
		return nil, &ValidationError{Field: "collected_by", Message: "采集人不能为空"}
	}
	if _, err := s.cases.Get(ctx, in.CaseID); err != nil {
		return nil, err
	}
	if _, err := s.officers.Get(ctx, in.CollectedBy); err != nil {
		return nil, err
	}
	if in.TaskID != "" {
		task, err := s.tasks.Get(ctx, in.TaskID)
		if err != nil {
			return nil, err
		}
		if task.CaseID != in.CaseID {
			return nil, &ValidationError{Field: "task_id", Message: "任务与案件不匹配"}
		}
		if task.Status != domain.TaskInProgress {
			return nil, &StateError{Message: "任务未处于执行中，不能登记证据"}
		}
	}

	now := s.clock.Now()
	evidence := &domain.Evidence{
		ID:             idgen.Must(16),
		EvidenceNumber: "EV-" + idgen.Must(8),
		CaseID:         in.CaseID,
		TaskID:         in.TaskID,
		Type:           in.Type,
		Description:    in.Description,
		Source:         in.Source,
		Classification: in.Classification,
		Status:         domain.StatusPending,
		HolderID:       in.CollectedBy,
		CollectedBy:    in.CollectedBy,
		CollectedAt:    now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := evidence.Validate(); err != nil {
		return nil, err
	}
	if err := s.evidence.Create(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionCollect,
		ToHolder:   evidence.HolderID,
		Handler:    in.CollectedBy,
		Note:       "登记证据，等待采集内容",
		Timestamp:  now,
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

// CollectContent 采集证据内容并计算哈希，pending -> submitted。
func (s *CollectionService) CollectContent(ctx context.Context, evidenceID, handlerID, content string) (*domain.Evidence, error) {
	if content == "" {
		return nil, &ValidationError{Field: "content", Message: "内容不能为空"}
	}
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusPending {
		return nil, &StateError{Message: fmt.Sprintf("只有 pending 状态才能采集内容，当前为 %s", evidence.Status)}
	}
	if _, err := s.officers.Get(ctx, handlerID); err != nil {
		return nil, err
	}
	evidence.RecordCollection(handlerID, content, s.clock.Now())

	storageKey := "evidence/" + evidence.ID
	if err := s.blobs.Put(ctx, storageKey, []byte(content)); err != nil {
		return nil, err
	}
	evidence.ContentHash = hashutil.SHA256Hex([]byte(content))
	evidence.StorageKey = storageKey
	next, err := evidence.Status.Transition(domain.StatusSubmitted)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	evidence.Status = next
	evidence.UpdatedAt = s.clock.Now()
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionCollect,
		ToHolder:   handlerID,
		Handler:    handlerID,
		Hash:       evidence.ContentHash,
		Note:       "采集内容并计算哈希",
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	return evidence, nil
}

// SubmitEvidence 提交审核，submitted -> reviewing。
func (s *CollectionService) SubmitEvidence(ctx context.Context, evidenceID, handlerID string) (*domain.Evidence, error) {
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusSubmitted && evidence.Status != domain.StatusRejected {
		return nil, &StateError{Message: fmt.Sprintf("只有 submitted 或 rejected 状态才能提交审核，当前为 %s", evidence.Status)}
	}
	if _, err := s.officers.Get(ctx, handlerID); err != nil {
		return nil, err
	}
	next, err := evidence.Status.Transition(domain.StatusReviewing)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	evidence.Status = next
	evidence.UpdatedAt = s.clock.Now()
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     domain.ActionSubmit,
		Handler:    handlerID,
		Hash:       evidence.ContentHash,
		Note:       "提交审核",
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	if err := s.advanceTaskOnSubmit(ctx, evidence); err != nil {
		return nil, err
	}
	return evidence, nil
}

// ReviewEvidence 审核证据，reviewing -> active/rejected。
func (s *CollectionService) ReviewEvidence(ctx context.Context, evidenceID, reviewerID string, approve bool, note string) (*domain.Evidence, error) {
	evidence, err := s.evidence.Get(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	if evidence.Status != domain.StatusReviewing {
		return nil, &StateError{Message: fmt.Sprintf("只有 reviewing 状态才能审核，当前为 %s", evidence.Status)}
	}
	if _, err := s.officers.Get(ctx, reviewerID); err != nil {
		return nil, err
	}

	target := domain.StatusRejected
	action := domain.ActionReviewReject
	if approve {
		target = domain.StatusActive
		action = domain.ActionReviewApprove
	}
	next, err := evidence.Status.Transition(target)
	if err != nil {
		return nil, &StateError{Message: err.Error()}
	}
	evidence.Status = next
	evidence.UpdatedAt = s.clock.Now()
	if err := s.evidence.Update(ctx, evidence); err != nil {
		return nil, err
	}
	if err := s.custody.Append(ctx, &domain.CustodyRecord{
		ID:         idgen.Must(16),
		EvidenceID: evidence.ID,
		Action:     action,
		Handler:    reviewerID,
		Hash:       evidence.ContentHash,
		Note:       note,
		Timestamp:  evidence.UpdatedAt,
	}); err != nil {
		return nil, err
	}
	if err := s.advanceTaskOnReview(ctx, evidence, approve); err != nil {
		return nil, err
	}
	return evidence, nil
}

// GetEvidence 返回证据。
func (s *CollectionService) GetEvidence(ctx context.Context, id string) (*domain.Evidence, error) {
	return s.evidence.Get(ctx, id)
}

// ListEvidence 返回证据列表。
func (s *CollectionService) ListEvidence(ctx context.Context, filter store.EvidenceFilter) ([]*domain.Evidence, error) {
	return s.evidence.List(ctx, filter)
}

func (s *CollectionService) advanceTaskOnSubmit(ctx context.Context, evidence *domain.Evidence) error {
	if evidence.TaskID == "" {
		return nil
	}
	task, err := s.tasks.Get(ctx, evidence.TaskID)
	if err != nil {
		return err
	}
	if task.Status != domain.TaskInProgress {
		return nil
	}
	next, err := task.Status.Transition(domain.TaskAwaitingReview)
	if err != nil {
		return err
	}
	task.Status = next
	task.UpdatedAt = s.clock.Now()
	return s.tasks.Update(ctx, task)
}

func (s *CollectionService) advanceTaskOnReview(ctx context.Context, evidence *domain.Evidence, approve bool) error {
	if evidence.TaskID == "" {
		return nil
	}
	task, err := s.tasks.Get(ctx, evidence.TaskID)
	if err != nil {
		return err
	}
	if task.Status != domain.TaskAwaitingReview {
		return nil
	}
	target := domain.TaskInProgress
	if approve {
		target = domain.TaskCompleted
	}
	next, err := task.Status.Transition(target)
	if err != nil {
		return err
	}
	task.Status = next
	task.UpdatedAt = s.clock.Now()
	return s.tasks.Update(ctx, task)
}
