// Package blobstore 抽象证据内容的存储。
package blobstore

import "context"

// Store 是证据内容对象存储接口。
type Store interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
}

// ErrNotFound 表示对象不存在。
type NotFoundError struct {
	Key string
}

func (e *NotFoundError) Error() string {
	return "blobstore: 对象不存在: " + e.Key
}
