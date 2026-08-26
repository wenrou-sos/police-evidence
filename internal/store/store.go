package store

import (
	"context"

	"evidence/internal/domain"
)

// OfficerStore 定义人员持久化接口。
type OfficerStore interface {
	Create(ctx context.Context, officer *domain.Officer) error
	Get(ctx context.Context, id string) (*domain.Officer, error)
	GetByBadgeNumber(ctx context.Context, badge string) (*domain.Officer, error)
	List(ctx context.Context) ([]*domain.Officer, error)
}

// CaseStore 定义案件持久化接口。
type CaseStore interface {
	Create(ctx context.Context, c *domain.Case) error
	Get(ctx context.Context, id string) (*domain.Case, error)
	Update(ctx context.Context, c *domain.Case) error
	List(ctx context.Context) ([]*domain.Case, error)
}

// TaskFilter 定义采集任务列表过滤条件。
type TaskFilter struct {
	CaseID string
	Status domain.TaskStatus
}

// TaskStore 定义采集任务持久化接口。
type TaskStore interface {
	Create(ctx context.Context, task *domain.CollectionTask) error
	Get(ctx context.Context, id string) (*domain.CollectionTask, error)
	Update(ctx context.Context, task *domain.CollectionTask) error
	List(ctx context.Context, filter TaskFilter) ([]*domain.CollectionTask, error)
}

// EvidenceFilter 定义证据列表过滤条件。
type EvidenceFilter struct {
	CaseID string
	Status domain.EvidenceStatus
	Type   domain.EvidenceType
}

// EvidenceStore 定义证据持久化接口。
type EvidenceStore interface {
	Create(ctx context.Context, evidence *domain.Evidence) error
	Get(ctx context.Context, id string) (*domain.Evidence, error)
	Update(ctx context.Context, evidence *domain.Evidence) error
	List(ctx context.Context, filter EvidenceFilter) ([]*domain.Evidence, error)
}

// CustodyFilter 定义保管链查询过滤条件。
type CustodyFilter struct {
	EvidenceID string
	Action     domain.CustodyAction
	Limit      int
}

// CustodyStore 定义保管链持久化接口。
type CustodyStore interface {
	Append(ctx context.Context, record *domain.CustodyRecord) error
	List(ctx context.Context, filter CustodyFilter) ([]*domain.CustodyRecord, error)
}

// RetentionStore 定义保留策略持久化接口。
type RetentionStore interface {
	Create(ctx context.Context, policy *domain.RetentionPolicy) error
	Get(ctx context.Context, id string) (*domain.RetentionPolicy, error)
	Update(ctx context.Context, policy *domain.RetentionPolicy) error
	List(ctx context.Context) ([]*domain.RetentionPolicy, error)
}
