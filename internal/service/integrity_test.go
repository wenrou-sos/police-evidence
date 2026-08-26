package service_test

import (
	"context"
	"testing"
	"time"

	"evidence/internal/domain"
)

func TestIntegrityScanDetectsTamper(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	officer, _ := env.createOfficer(ctx, "600001", "民警", domain.ClassSecret)
	reviewer, _ := env.createOfficer(ctx, "600002", "审核", domain.ClassTopSecret)
	caseRecord, _ := env.createCase(ctx, officer.ID)
	evidence, err := env.registerActiveEvidence(ctx, caseRecord.ID, officer.ID, reviewer.ID, domain.TypeElectronic, domain.ClassSecret, "原始内容")
	if err != nil {
		t.Fatal(err)
	}

	mismatches, err := env.integrity.Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if mismatches != 0 {
		t.Fatalf("未篡改时应为 0 处不一致，得到 %d", mismatches)
	}

	// 模拟内容被篡改：直接改写对象存储中的内容。
	if err := env.blobs.Put(ctx, evidence.StorageKey, []byte("被篡改的内容")); err != nil {
		t.Fatal(err)
	}
	mismatches, err = env.integrity.Scan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if mismatches != 1 {
		t.Fatalf("篡改后应发现 1 处不一致，得到 %d", mismatches)
	}

	updated, err := env.evidence.Get(ctx, evidence.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != domain.StatusTampered {
		t.Fatalf("篡改后证据应进入 tampered，得到 %s", updated.Status)
	}
}
