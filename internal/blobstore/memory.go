package blobstore

import (
	"context"
	"sync"
)

// Memory 是基于内存的对象存储实现。
type Memory struct {
	mu   sync.RWMutex
	data map[string][]byte
}

// NewMemory 构造空的内存对象存储。
func NewMemory() *Memory {
	return &Memory{data: make(map[string][]byte)}
}

// Put 写入对象内容。
func (m *Memory) Put(ctx context.Context, key string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]byte, len(data))
	copy(cp, data)
	m.data[key] = cp
	return nil
}

// Get 读取对象内容。
func (m *Memory) Get(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	data, ok := m.data[key]
	if !ok {
		return nil, &NotFoundError{Key: key}
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	return cp, nil
}
