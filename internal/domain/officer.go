package domain

import (
	"fmt"
	"time"
)

// Officer 表示系统中的民警/经办人。
type Officer struct {
	ID          string
	BadgeNumber string
	Name        string
	Department  string
	Clearance   Classification
	CreatedAt   time.Time
}

// Validate 校验人员实体。
func (o *Officer) Validate() error {
	if o.ID == "" {
		return fmt.Errorf("domain: 人员 ID 不能为空")
	}
	if o.BadgeNumber == "" {
		return fmt.Errorf("domain: 警号不能为空")
	}
	if o.Name == "" {
		return fmt.Errorf("domain: 姓名不能为空")
	}
	if !o.Clearance.Valid() {
		return fmt.Errorf("domain: 非法密级 %q", o.Clearance.String())
	}
	return nil
}
