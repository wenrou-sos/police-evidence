package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/service"
	"evidence/internal/store"
)

func TestAccessEnforcesClearance(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	officer, _ := env.createOfficer(ctx, "400001", "民警", domain.ClassSecret)
	reviewer, _ := env.createOfficer(ctx, "400002", "审核", domain.ClassTopSecret)
	lowOfficer, _ := env.createOfficer(ctx, "400003", "低密级人员", domain.ClassPublic)
	caseRecord, _ := env.createCase(ctx, officer.ID)
	evidence, err := env.registerActiveEvidence(ctx, caseRecord.ID, officer.ID, reviewer.ID, domain.TypeElectronic, domain.ClassSecret, "内容")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := env.custody.AccessEvidence(ctx, evidence.ID, lowOfficer.ID); !errors.Is(err, service.ErrInsufficientClearance) {
		t.Fatalf("低密级访问应被拒绝，得到 %v", err)
	}
	if _, err := env.custody.AccessEvidence(ctx, evidence.ID, reviewer.ID); err != nil {
		t.Fatalf("高密级访问应成功，得到 %v", err)
	}

	records, err := env.custody.ListCustody(ctx, store.CustodyFilter{EvidenceID: evidence.ID, Action: domain.ActionAccess})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("应只有一次成功访问记录，得到 %d", len(records))
	}
}

func TestSealUnsealTransferDispose(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	officer, _ := env.createOfficer(ctx, "500001", "保管人", domain.ClassSecret)
	reviewer, _ := env.createOfficer(ctx, "500002", "审核", domain.ClassTopSecret)
	other, _ := env.createOfficer(ctx, "500003", "接替人", domain.ClassSecret)
	caseRecord, _ := env.createCase(ctx, officer.ID)
	evidence, err := env.registerActiveEvidence(ctx, caseRecord.ID, officer.ID, reviewer.ID, domain.TypeElectronic, domain.ClassSecret, "内容")
	if err != nil {
		t.Fatal(err)
	}

	evidence, err = env.custody.SealEvidence(ctx, evidence.ID, officer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusSealed {
		t.Fatalf("封存后状态应为 sealed，得到 %s", evidence.Status)
	}

	evidence, err = env.custody.UnsealEvidence(ctx, evidence.ID, officer.ID, "需补充鉴定")
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusActive {
		t.Fatalf("启封后状态应为 active，得到 %s", evidence.Status)
	}

	evidence, err = env.custody.InitiateTransfer(ctx, evidence.ID, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusInTransfer {
		t.Fatalf("移交后状态应为 in_transfer，得到 %s", evidence.Status)
	}

	evidence, err = env.custody.CompleteTransfer(ctx, evidence.ID)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusActive || evidence.HolderID != other.ID {
		t.Fatalf("接收后状态应为 active 且保管人更新，得到 %s/%s", evidence.Status, evidence.HolderID)
	}

	evidence, err = env.retention.DisposeEvidence(ctx, evidence.ID, other.ID, "保留期满", "")
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusDisposed {
		t.Fatalf("处置后状态应为 disposed，得到 %s", evidence.Status)
	}
}
