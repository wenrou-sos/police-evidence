package domain

import (
	"fmt"
	"time"
)

// EvidenceType 表示证据类型。
type EvidenceType string

const (
	TypeElectronic EvidenceType = "electronic"
	TypePhysical   EvidenceType = "physical"
	TypeDocument   EvidenceType = "document"
	TypeAudioVideo EvidenceType = "audio_video"
)

// ValidEvidenceTypes 是所有受支持的证据类型。
var ValidEvidenceTypes = map[EvidenceType]struct{}{
	TypeElectronic: {},
	TypePhysical:   {},
	TypeDocument:   {},
	TypeAudioVideo: {},
}

// Valid 判断证据类型是否受支持。
func (t EvidenceType) Valid() bool {
	_, ok := ValidEvidenceTypes[t]
	return ok
}

// EvidenceStatus 表示证据状态。
type EvidenceStatus string

const (
	StatusPending    EvidenceStatus = "pending"
	StatusSubmitted  EvidenceStatus = "submitted"
	StatusReviewing  EvidenceStatus = "reviewing"
	StatusActive     EvidenceStatus = "active"
	StatusSealed     EvidenceStatus = "sealed"
	StatusInTransfer EvidenceStatus = "in_transfer"
	StatusRejected   EvidenceStatus = "rejected"
	StatusDisposed   EvidenceStatus = "disposed"
	StatusTampered   EvidenceStatus = "tampered"
)

var evidenceTransitions = map[EvidenceStatus]map[EvidenceStatus]struct{}{
	StatusPending: {
		StatusSubmitted: {},
	},
	StatusSubmitted: {
		StatusReviewing: {},
		StatusRejected:  {},
		StatusTampered:  {},
	},
	StatusReviewing: {
		StatusActive:   {},
		StatusRejected: {},
		StatusTampered: {},
	},
	StatusRejected: {
		StatusReviewing: {},
		StatusTampered:  {},
	},
	StatusActive: {
		StatusSealed:     {},
		StatusInTransfer: {},
		StatusDisposed:   {},
		StatusTampered:   {},
	},
	StatusSealed: {
		StatusActive:   {},
		StatusDisposed: {},
		StatusTampered: {},
	},
	StatusInTransfer: {
		StatusActive:   {},
		StatusTampered: {},
	},
	StatusDisposed: {},
	StatusTampered: {},
}

// Valid 判断状态是否已知。
func (s EvidenceStatus) Valid() bool {
	switch s {
	case StatusPending, StatusSubmitted, StatusReviewing, StatusActive,
		StatusSealed, StatusInTransfer, StatusRejected, StatusDisposed, StatusTampered:
		return true
	default:
		return false
	}
}

// IsTerminal 判断状态是否为终态。
func (s EvidenceStatus) IsTerminal() bool {
	return s == StatusDisposed || s == StatusTampered
}

// CanTransition 判断状态转移是否合法。
func (s EvidenceStatus) CanTransition(target EvidenceStatus) bool {
	next, ok := evidenceTransitions[s]
	if !ok {
		return false
	}
	_, ok = next[target]
	return ok
}

// Transition 执行状态转移，非法时返回错误。
func (s EvidenceStatus) Transition(target EvidenceStatus) (EvidenceStatus, error) {
	if s == target {
		return s, nil
	}
	if !s.CanTransition(target) {
		return s, fmt.Errorf("domain: 非法的证据状态转移 %s -> %s", s, target)
	}
	return target, nil
}

// ParseEvidenceStatus 将字符串解析为证据状态。
func ParseEvidenceStatus(raw string) (EvidenceStatus, error) {
	s := EvidenceStatus(raw)
	if !s.Valid() {
		return "", fmt.Errorf("domain: 未知证据状态 %q", raw)
	}
	return s, nil
}

// Evidence 表示一条证据。
type Evidence struct {
	ID             string
	EvidenceNumber string
	CaseID         string
	TaskID         string
	Type           EvidenceType
	Description    string
	Source         string
	Classification Classification
	ContentHash    string
	StorageKey     string
	Status         EvidenceStatus
	HolderID       string
	TransferToID   string
	CollectedBy    string
	CollectedAt    time.Time
	SealedAt       time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Validate 校验证据实体不变量。
func (e *Evidence) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("domain: 证据 ID 不能为空")
	}
	if e.EvidenceNumber == "" {
		return fmt.Errorf("domain: 证据编号不能为空")
	}
	if e.CaseID == "" {
		return fmt.Errorf("domain: 案件 ID 不能为空")
	}
	if !e.Type.Valid() {
		return fmt.Errorf("domain: 非法证据类型 %q", e.Type)
	}
	if !e.Classification.Valid() {
		return fmt.Errorf("domain: 非法密级 %q", e.Classification.String())
	}
	if !e.Status.Valid() {
		return fmt.Errorf("domain: 非法状态 %q", e.Status)
	}
	if e.Status != StatusPending && e.ContentHash == "" {
		return fmt.Errorf("domain: 非待采集状态必须包含内容哈希")
	}
	if e.Status == StatusInTransfer && e.TransferToID == "" {
		return fmt.Errorf("domain: 移交中状态必须包含移交目标")
	}
	return nil
}

// CompleteTransfer 完成两阶段移交并返回保管链记录所需的来源和目标。
func (e *Evidence) CompleteTransfer(now time.Time) (fromHolder, toHolder string, err error) {
	next, err := e.Status.Transition(StatusActive)
	if err != nil {
		return "", "", err
	}
	fromHolder = e.TransferToID
	toHolder = e.HolderID
	e.Status = next
	e.HolderID = fromHolder
	e.TransferToID = toHolder
	e.UpdatedAt = e.UpdatedAt
	return fromHolder, toHolder, nil
}
