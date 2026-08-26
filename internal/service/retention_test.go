package service_test

import (
	"context"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/service"
)

func TestRetentionEvaluateAndDisposeApproval(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	officer, _ := env.createOfficer(ctx, "700001", "民警", domain.ClassSecret)
	reviewer, _ := env.createOfficer(ctx, "700002", "审核", domain.ClassTopSecret)
	caseRecord, _ := env.createCase(ctx, officer.ID)
	evidence, err := env.registerActiveEvidence(ctx, caseRecord.ID, officer.ID, reviewer.ID, domain.TypeElectronic, domain.ClassSecret, "内容")
	if err != nil {
		t.Fatal(err)
	}

	_, err = env.retention.CreatePolicy(ctx, service.RetentionInput{
		EvidenceType:             domain.TypeElectronic,
		MinDays:                  30,
		MaxDays:                  90,
		RequiresDisposalApproval: true,
		State:                    domain.PolicyEnabled,
	})
	if err != nil {
		t.Fatal(err)
	}

	env.clk.Advance(40 * 24 * time.Hour)
	report, err := env.retention.Evaluate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Items) != 1 || !report.Items[0].RetentionMet || report.Items[0].DueDisposal {
		t.Fatalf("40 天后应满足保留期但未到处置期，得到 %+v", report.Items)
	}

	if _, err := env.retention.DisposeEvidence(ctx, evidence.ID, officer.ID, "期满处置", ""); err == nil {
		t.Fatal("需要审批的处置缺少审批人应报错")
	}
	disposed, err := env.retention.DisposeEvidence(ctx, evidence.ID, officer.ID, "期满处置", reviewer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if disposed.Status != domain.StatusDisposed {
		t.Fatalf("处置后应为 disposed，得到 %s", disposed.Status)
	}
}
