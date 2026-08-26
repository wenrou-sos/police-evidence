// Package hashutil 提供内容摘要计算。
package hashutil

import (
	"crypto/sha256"
	"encoding/hex"
)

// SHA256Hex 计算字节切片的 SHA-256 并返回十六进制字符串。
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
