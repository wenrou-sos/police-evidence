package domain

import (
	"fmt"
	"time"
)

// CaseStatus 表示案件状态。
type CaseStatus string

const (
	CaseActive CaseStatus = "active"
	CaseClosed CaseStatus = "closed"
)

// Valid 判断案件状态是否合法。
func (s CaseStatus) Valid() bool {
	return s == CaseActive || s == CaseClosed
}

// Case 表示一个案件。
type Case struct {
	ID             string
	CaseNumber     string
	Title          string
	CaseType       string
	LeadOfficerID  string
	Classification Classification
	Status         CaseStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Validate 校验案件实体。
func (c *Case) Validate() error {
	if c.ID == "" {
		return fmt.Errorf("domain: 案件 ID 不能为空")
	}
	if c.CaseNumber == "" {
		return fmt.Errorf("domain: 案件编号不能为空")
	}
	if c.Title == "" {
		return fmt.Errorf("domain: 案件标题不能为空")
	}
	if c.CaseType == "" {
		return fmt.Errorf("domain: 案件类型不能为空")
	}
	if !c.Classification.Valid() {
		return fmt.Errorf("domain: 非法密级 %q", c.Classification.String())
	}
	if !c.Status.Valid() {
		return fmt.Errorf("domain: 非法案件状态 %q", c.Status)
	}
	return nil
}
