package domain

import "fmt"

// PolicyState 表示保留策略状态。
type PolicyState string

const (
	PolicyEnabled  PolicyState = "enabled"
	PolicyDisabled PolicyState = "disabled"
)

// Valid 判断策略状态是否合法。
func (s PolicyState) Valid() bool {
	return s == PolicyEnabled || s == PolicyDisabled
}

// RetentionPolicy 定义某类证据的保留与处置规则。
type RetentionPolicy struct {
	ID                       string
	EvidenceType             EvidenceType
	MinDays                  int
	MaxDays                  int
	RequiresDisposalApproval bool
	State                    PolicyState
}

// Validate 校验保留策略。
func (p *RetentionPolicy) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("domain: 策略 ID 不能为空")
	}
	if !p.EvidenceType.Valid() {
		return fmt.Errorf("domain: 非法证据类型 %q", p.EvidenceType)
	}
	if p.MinDays < 0 || p.MaxDays <= 0 {
		return fmt.Errorf("domain: 保留天数必须为正数")
	}
	if p.MinDays > p.MaxDays {
		return fmt.Errorf("domain: 最短保留天数不能大于最长保留天数")
	}
	if !p.State.Valid() {
		return fmt.Errorf("domain: 非法策略状态 %q", p.State)
	}
	return nil
}

// RetentionSatisfied reports whether the evidence age has reached the minimum retention period.
// 恰好达到最短保留天数即视为满足，使边界日当天即可放行；不足最短天数则未满足。
func (p *RetentionPolicy) RetentionSatisfied(ageDays int) bool {
	return ageDays >= p.MinDays
}
