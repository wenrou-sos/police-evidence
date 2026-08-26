package domain

import "testing"

func TestClassificationOrdering(t *testing.T) {
	if !ClassSecret.Allows(ClassSecret) {
		t.Error("同密级应允许访问")
	}
	if !ClassSecret.Allows(ClassTopSecret) {
		t.Error("高密级人员应能访问低密级对象")
	}
	if ClassTopSecret.Allows(ClassSecret) {
		t.Error("低密级人员不应能访问高密级对象")
	}
}

func TestParseClassificationRoundTrip(t *testing.T) {
	for _, key := range []string{"public", "internal", "secret", "confidential", "top_secret"} {
		c, err := ParseClassification(key)
		if err != nil {
			t.Fatalf("ParseClassification(%q) 错误: %v", key, err)
		}
		if c.ClassificationKey() != key {
			t.Errorf("ClassificationKey 往返失败: %q -> %q", key, c.ClassificationKey())
		}
	}
	if _, err := ParseClassification("nope"); err == nil {
		t.Error("非法密级应报错")
	}
}
