package service_test

import (
	"context"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/store"
)

func TestCompleteTransferFinalizesCustodyStateAndAudit(t *testing.T) {
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	from, _ := env.createOfficer(ctx, "740001", "原保管人", domain.ClassSecret)
	reviewer, _ := env.createOfficer(ctx, "740002", "审核人", domain.ClassTopSecret)
	to, _ := env.createOfficer(ctx, "740003", "接收人", domain.ClassSecret)
	caseRecord, _ := env.createCase(ctx, from.ID)
	evidence, err := env.registerActiveEvidence(ctx, caseRecord.ID, from.ID, reviewer.ID, domain.TypeElectronic, domain.ClassSecret, "移交内容")
	if err != nil {
		t.Fatal(err)
	}

	initiated, err := env.custody.InitiateTransfer(ctx, evidence.ID, to.ID)
	if err != nil {
		t.Fatal(err)
	}
	env.clk.Advance(15 * time.Minute)
	completed, err := env.custody.CompleteTransfer(ctx, evidence.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != domain.StatusActive || completed.HolderID != to.ID {
		t.Fatalf("确认接收后状态/保管人错误: %s/%s", completed.Status, completed.HolderID)
	}
	if completed.TransferToID != "" {
		t.Fatalf("确认接收后待接收人应清空，得到 %s", completed.TransferToID)
	}
	if !completed.UpdatedAt.After(initiated.UpdatedAt) {
		t.Fatalf("确认接收应推进更新时间: initiated=%s completed=%s", initiated.UpdatedAt, completed.UpdatedAt)
	}

	records, err := env.custody.ListCustody(ctx, store.CustodyFilter{EvidenceID: evidence.ID, Action: domain.ActionTransferIn})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("应有一条接收记录，得到 %d", len(records))
	}
	record := records[0]
	if record.FromHolder != from.ID || record.ToHolder != to.ID || record.Handler != to.ID {
		t.Fatalf("接收记录方向/经办人错误: from=%s to=%s handler=%s", record.FromHolder, record.ToHolder, record.Handler)
	}
	if !record.Timestamp.Equal(completed.UpdatedAt) {
		t.Fatalf("接收记录时间应等于证据更新时间: record=%s evidence=%s", record.Timestamp, completed.UpdatedAt)
	}
}
