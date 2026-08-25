package domain

import (
	"fmt"
	"time"
)

// TaskStatus 表示采集任务状态。
type TaskStatus string

const (
	TaskPending        TaskStatus = "pending"
	TaskInProgress     TaskStatus = "in_progress"
	TaskAwaitingReview TaskStatus = "awaiting_review"
	TaskCompleted      TaskStatus = "completed"
	TaskCancelled      TaskStatus = "cancelled"
)

var taskTransitions = map[TaskStatus]map[TaskStatus]struct{}{
	TaskPending: {
		TaskInProgress: {},
		TaskCancelled:  {},
	},
	TaskInProgress: {
		TaskAwaitingReview: {},
		TaskCancelled:      {},
	},
	TaskAwaitingReview: {
		TaskCompleted:  {},
		TaskInProgress: {},
	},
	TaskCompleted: {},
	TaskCancelled: {},
}

// Valid 判断任务状态是否已知。
func (s TaskStatus) Valid() bool {
	switch s {
	case TaskPending, TaskInProgress, TaskAwaitingReview, TaskCompleted, TaskCancelled:
		return true
	default:
		return false
	}
}

// CanTransition 判断任务状态转移是否合法。
func (s TaskStatus) CanTransition(target TaskStatus) bool {
	next, ok := taskTransitions[s]
	if !ok {
		return false
	}
	_, ok = next[target]
	return ok
}

// Transition 执行任务状态转移。
func (s TaskStatus) Transition(target TaskStatus) (TaskStatus, error) {
	if s == target {
		return s, nil
	}
	if !s.CanTransition(target) {
		return s, fmt.Errorf("domain: 非法的任务状态转移 %s -> %s", s, target)
	}
	return target, nil
}

// ParseTaskStatus 将字符串解析为任务状态。
func ParseTaskStatus(raw string) (TaskStatus, error) {
	s := TaskStatus(raw)
	if !s.Valid() {
		return "", fmt.Errorf("domain: 未知任务状态 %q", raw)
	}
	return s, nil
}

// CollectionTask 表示一个证据采集任务。
type CollectionTask struct {
	ID         string
	TaskNumber string
	CaseID     string
	Target     string
	AssigneeID string
	Deadline   time.Time
	Status     TaskStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Validate 校验采集任务实体。
func (t *CollectionTask) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("domain: 任务 ID 不能为空")
	}
	if t.TaskNumber == "" {
		return fmt.Errorf("domain: 任务编号不能为空")
	}
	if t.CaseID == "" {
		return fmt.Errorf("domain: 案件 ID 不能为空")
	}
	if t.Target == "" {
		return fmt.Errorf("domain: 采集对象不能为空")
	}
	if t.AssigneeID == "" {
		return fmt.Errorf("domain: 负责人不能为空")
	}
	if !t.Status.Valid() {
		return fmt.Errorf("domain: 非法任务状态 %q", t.Status)
	}
	return nil
}
