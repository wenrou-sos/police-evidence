// Package service 编排领域用例。
package service

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidInput          = errors.New("service: 输入不合法")
	ErrInvalidState          = errors.New("service: 非法状态")
	ErrInsufficientClearance = errors.New("service: 密级不足")
)

// ValidationError 携带字段级校验错误。
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("service: %s: %s", e.Field, e.Message)
}

func (e *ValidationError) Unwrap() error { return ErrInvalidInput }

// StateError 描述非法状态转移或状态前置条件不满足。
type StateError struct {
	Message string
}

func (e *StateError) Error() string { return "service: " + e.Message }

func (e *StateError) Unwrap() error { return ErrInvalidState }

// ClearanceError 描述密级不足的访问拒绝。
type ClearanceError struct {
	Message string
}

func (e *ClearanceError) Error() string { return "service: " + e.Message }

func (e *ClearanceError) Unwrap() error { return ErrInsufficientClearance }
