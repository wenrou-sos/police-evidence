package service_test

import (
	"context"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/service"
	"evidence/internal/store"
)

func TestCollectContentPreservesRegistrationMetadata(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	collector, err := env.createOfficer(ctx, "A-100", "登记民警", domain.ClassSecret)
	if err != nil { t.Fatal(err) }
	operator, err := env.createOfficer(ctx, "B-200", "采集民警", domain.ClassSecret)
	if err != nil { t.Fatal(err) }
	caseItem, err := env.createCase(ctx, collector.ID)
	if err != nil { t.Fatal(err) }
	evidence, err := env.collection.RegisterEvidence(ctx, service.RegisterEvidenceInput{
		CaseID: caseItem.ID, Type: domain.TypeElectronic, Description: "现场记录原件",
		Source: "执法记录仪", Classification: domain.ClassSecret, CollectedBy: collector.ID,
	})
	if err != nil { t.Fatal(err) }
	registeredAt := evidence.CollectedAt
	if _, err := env.collection.CollectContent(ctx, evidence.ID, operator.ID, "二进制证据内容"); err != nil { t.Fatal(err) }
	got, err := env.collection.GetEvidence(ctx, evidence.ID)
	if err != nil { t.Fatal(err) }
	if got.HolderID != collector.ID { t.Fatalf("holder changed during collection: got %q want %q", got.HolderID, collector.ID) }
	if got.CollectedBy != collector.ID { t.Fatalf("collector changed during collection: got %q want %q", got.CollectedBy, collector.ID) }
	if !got.CollectedAt.Equal(registeredAt) { t.Fatalf("collection timestamp changed: got %s want %s", got.CollectedAt, registeredAt) }
	if got.Description != "现场记录原件" { t.Fatalf("description changed during collection: got %q", got.Description) }
	records, err := env.custody.ListCustody(ctx, store.CustodyFilter{EvidenceID: evidence.ID, Action: domain.ActionCollect})
	if err != nil { t.Fatal(err) }
	if len(records) != 2 || records[0].ToHolder != collector.ID { t.Fatalf("collection custody target incorrect: %+v", records) }
}
