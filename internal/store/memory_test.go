package store_test

import (
	"context"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/store"
)

func TestOfficerBadgeNumberUnique(t *testing.T) {
	officers, _, _, _, _, _ := store.NewMemory()
	ctx := context.Background()
	mk := func(id, badge string) *domain.Officer {
		return &domain.Officer{ID: id, BadgeNumber: badge, Name: "测试", Clearance: domain.ClassInternal, CreatedAt: time.Now()}
	}
	if err := officers.Create(ctx, mk("1", "B001")); err != nil {
		t.Fatal(err)
	}
	if err := officers.Create(ctx, mk("2", "B001")); !store.IsConflict(err) {
		t.Fatalf("重复警号应冲突，得到 %v", err)
	}
}

func TestEvidenceNumberUnique(t *testing.T) {
	_, _, _, evidenceStore, _, _ := store.NewMemory()
	ctx := context.Background()
	mk := func(id, number string) *domain.Evidence {
		return &domain.Evidence{
			ID: id, EvidenceNumber: number, CaseID: "c1", Type: domain.TypeElectronic,
			Classification: domain.ClassPublic, Status: domain.StatusPending,
		}
	}
	if err := evidenceStore.Create(ctx, mk("1", "EV-1")); err != nil {
		t.Fatal(err)
	}
	if err := evidenceStore.Create(ctx, mk("2", "EV-1")); !store.IsConflict(err) {
		t.Fatalf("重复证据编号应冲突，得到 %v", err)
	}
}

func TestEvidenceListFilter(t *testing.T) {
	_, _, _, evidenceStore, _, _ := store.NewMemory()
	ctx := context.Background()
	active := &domain.Evidence{
		ID: "a", EvidenceNumber: "EV-A", CaseID: "c1", Type: domain.TypeDocument,
		Classification: domain.ClassPublic, Status: domain.StatusActive, ContentHash: "h",
	}
	pending := &domain.Evidence{
		ID: "b", EvidenceNumber: "EV-B", CaseID: "c2", Type: domain.TypeElectronic,
		Classification: domain.ClassPublic, Status: domain.StatusPending,
	}
	if err := evidenceStore.Create(ctx, active); err != nil {
		t.Fatal(err)
	}
	if err := evidenceStore.Create(ctx, pending); err != nil {
		t.Fatal(err)
	}

	got, err := evidenceStore.List(ctx, store.EvidenceFilter{Status: domain.StatusActive})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("按状态过滤结果错误: %+v", got)
	}
}
