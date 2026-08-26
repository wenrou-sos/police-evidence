package domain

import "fmt"

// Classification 表示密级，数值越大密级越高。
type Classification int

const (
	ClassPublic       Classification = iota // 公开
	ClassInternal                           // 内部
	ClassSecret                             // 秘密
	ClassConfidential                       // 机密
	ClassTopSecret                          // 绝密
)

// Valid 判断密级是否合法。
func (c Classification) Valid() bool {
	return c >= ClassPublic && c <= ClassTopSecret
}

// Allows 判断持指定密级（clearance）者能否访问该密级对象。
func (c Classification) Allows(clearance Classification) bool {
	return clearance >= c
}

// String 返回密级的中文名称。
func (c Classification) String() string {
	switch c {
	case ClassPublic:
		return "公开"
	case ClassInternal:
		return "内部"
	case ClassSecret:
		return "秘密"
	case ClassConfidential:
		return "机密"
	case ClassTopSecret:
		return "绝密"
	default:
		return "未知"
	}
}

// ParseClassification 将字符串解析为密级。
func ParseClassification(raw string) (Classification, error) {
	switch raw {
	case "public":
		return ClassPublic, nil
	case "internal":
		return ClassInternal, nil
	case "secret":
		return ClassSecret, nil
	case "confidential":
		return ClassConfidential, nil
	case "top_secret":
		return ClassTopSecret, nil
	default:
		return 0, fmt.Errorf("domain: 未知密级 %q", raw)
	}
}

// ClassificationKey 返回密级的英文键，用于 API 序列化。
func (c Classification) ClassificationKey() string {
	switch c {
	case ClassPublic:
		return "public"
	case ClassInternal:
		return "internal"
	case ClassSecret:
		return "secret"
	case ClassConfidential:
		return "confidential"
	case ClassTopSecret:
		return "top_secret"
	default:
		return "unknown"
	}
}
