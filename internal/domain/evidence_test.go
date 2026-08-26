package domain

import "testing"

func TestEvidenceStatusTransitions(t *testing.T) {
	cases := []struct {
		from  EvidenceStatus
		to    EvidenceStatus
		valid bool
	}{
		{StatusPending, StatusSubmitted, true},
		{StatusSubmitted, StatusReviewing, true},
		{StatusReviewing, StatusActive, true},
		{StatusReviewing, StatusRejected, true},
		{StatusRejected, StatusReviewing, true},
		{StatusActive, StatusSealed, true},
		{StatusSealed, StatusActive, true},
		{StatusActive, StatusInTransfer, true},
		{StatusInTransfer, StatusActive, true},
		{StatusActive, StatusDisposed, true},
		{StatusSealed, StatusDisposed, true},
		{StatusActive, StatusTampered, true},
		{StatusPending, StatusActive, false},
		{StatusDisposed, StatusActive, false},
		{StatusTampered, StatusActive, false},
		{StatusActive, StatusPending, false},
	}

	for _, tc := range cases {
		got := tc.from.CanTransition(tc.to)
		if got != tc.valid {
			t.Errorf("CanTransition(%s -> %s) = %v, want %v", tc.from, tc.to, got, tc.valid)
		}
	}
}

func TestEvidenceStatusIsTerminal(t *testing.T) {
	if !StatusDisposed.IsTerminal() {
		t.Error("disposed 应为终态")
	}
	if !StatusTampered.IsTerminal() {
		t.Error("tampered 应为终态")
	}
	if StatusActive.IsTerminal() {
		t.Error("active 不应为终态")
	}
}

func TestEvidenceValidateRequiresHashAfterPending(t *testing.T) {
	evidence := &Evidence{
		ID:             "e1",
		EvidenceNumber: "EV-1",
		CaseID:         "c1",
		Type:           TypeElectronic,
		Classification: ClassSecret,
		Status:         StatusSubmitted,
	}
	if err := evidence.Validate(); err == nil {
		t.Error("submitted 状态缺少内容哈希应校验失败")
	}
}
