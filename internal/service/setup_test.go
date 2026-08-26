package service_test

import (
	"context"
	"time"

	"evidence/internal/blobstore"
	"evidence/internal/clock"
	"evidence/internal/domain"
	"evidence/internal/service"
	"evidence/internal/store"
)

type testEnv struct {
	officers   *service.OfficerService
	cases      *service.CaseService
	collection *service.CollectionService
	custody    *service.CustodyService
	integrity  *service.IntegrityService
	retention  *service.RetentionService
	clk        *clock.Fake
	blobs      blobstore.Store
	evidence   store.EvidenceStore
}

func newTestEnv(start time.Time) *testEnv {
	officerStore, caseStore, taskStore, evidenceStore, custodyStore, retentionStore := store.NewMemory()
	blobs := blobstore.NewMemory()
	clk := clock.NewFake(start)
	return &testEnv{
		officers:   service.NewOfficerService(officerStore),
		cases:      service.NewCaseService(caseStore, officerStore),
		collection: service.NewCollectionService(caseStore, taskStore, evidenceStore, custodyStore, officerStore, blobs, clk),
		custody:    service.NewCustodyService(evidenceStore, officerStore, custodyStore, clk),
		integrity:  service.NewIntegrityService(evidenceStore, custodyStore, blobs, clk),
		retention:  service.NewRetentionService(retentionStore, evidenceStore, custodyStore, officerStore, clk),
		clk:        clk,
		blobs:      blobs,
		evidence:   evidenceStore,
	}
}

func (e *testEnv) createOfficer(ctx context.Context, badge, name string, clearance domain.Classification) (*domain.Officer, error) {
	return e.officers.Create(ctx, service.OfficerInput{
		BadgeNumber: badge,
		Name:        name,
		Clearance:   clearance,
	})
}

func (e *testEnv) createCase(ctx context.Context, officerID string) (*domain.Case, error) {
	return e.cases.Create(ctx, service.CaseInput{
		CaseNumber:     "C-" + badgeSuffix(officerID),
		Title:          "测试案件",
		CaseType:       "刑事",
		LeadOfficerID:  officerID,
		Classification: domain.ClassSecret,
	})
}

func badgeSuffix(id string) string {
	if len(id) > 6 {
		return id[len(id)-6:]
	}
	return id
}

func (e *testEnv) registerActiveEvidence(
	ctx context.Context,
	caseID, officerID, reviewerID string,
	typ domain.EvidenceType,
	classification domain.Classification,
	content string,
) (*domain.Evidence, error) {
	evidence, err := e.collection.RegisterEvidence(ctx, service.RegisterEvidenceInput{
		CaseID:         caseID,
		Type:           typ,
		Description:    "测试证据",
		Classification: classification,
		CollectedBy:    officerID,
	})
	if err != nil {
		return nil, err
	}
	if _, err := e.collection.CollectContent(ctx, evidence.ID, officerID, content); err != nil {
		return nil, err
	}
	if _, err := e.collection.SubmitEvidence(ctx, evidence.ID, officerID); err != nil {
		return nil, err
	}
	return e.collection.ReviewEvidence(ctx, evidence.ID, reviewerID, true, "通过")
}
