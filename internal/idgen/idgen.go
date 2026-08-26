// Package idgen 提供基于加密安全随机数的唯一标识生成。
package idgen

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// New 生成一个指定字节长度的十六进制唯一标识。
func New(byteLen int) (string, error) {
	if byteLen <= 0 {
		return "", fmt.Errorf("idgen: 长度必须为正数，得到 %d", byteLen)
	}
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("idgen: 生成随机标识失败: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// Must 生成唯一标识，失败时 panic，仅用于初始化阶段的固定标识。
func Must(byteLen int) string {
	id, err := New(byteLen)
	if err != nil {
		panic(err)
	}
	return id
}
