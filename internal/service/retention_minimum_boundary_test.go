package service_test

import (
	"context"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/service"
)

func TestRetentionMinimumDayBoundary(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()
	officer, err := env.createOfficer(ctx, "710001", "保管民警", domain.ClassSecret)
	if err != nil {
		t.Fatal(err)
	}
	reviewer, err := env.createOfficer(ctx, "710002", "审核民警", domain.ClassTopSecret)
	if err != nil {
		t.Fatal(err)
	}
	caseRecord, err := env.createCase(ctx, officer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.registerActiveEvidence(ctx, caseRecord.ID, officer.ID, reviewer.ID, domain.TypeElectronic, domain.ClassSecret, "边界测试内容"); err != nil {
		t.Fatal(err)
	}
	if _, err := env.retention.CreatePolicy(ctx, service.RetentionInput{EvidenceType: domain.TypeElectronic, MinDays: 30, MaxDays: 90, State: domain.PolicyEnabled}); err != nil {
		t.Fatal(err)
	}

	env.clk.Advance(30 * 24 * time.Hour)
	report, err := env.retention.Evaluate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Items) != 1 {
		t.Fatalf("应返回一条保留评估结果，得到 %d 条", len(report.Items))
	}
	if !report.Items[0].RetentionMet {
		t.Fatalf("证据恰好达到最短保留天数时应满足保留期，得到 retention_met=false")
	}
	if report.Items[0].DueDisposal {
		t.Fatal("证据尚未达到最长保留天数，不应标记为待处置")
	}
}
