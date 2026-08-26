package store

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound = errors.New("store: 记录不存在")
	ErrConflict = errors.New("store: 记录冲突")
)

// NotFoundError 包装不存在的记录。
type NotFoundError struct {
	Kind string
	ID   string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("store: %s %q 不存在", e.Kind, e.ID)
}

func (e *NotFoundError) Unwrap() error { return ErrNotFound }

// ConflictError 包装唯一约束冲突。
type ConflictError struct {
	Reason string
}

func (e *ConflictError) Error() string { return "store: " + e.Reason }

func (e *ConflictError) Unwrap() error { return ErrConflict }

// IsNotFound 判断错误是否为记录不存在。
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsConflict 判断错误是否为记录冲突。
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }
