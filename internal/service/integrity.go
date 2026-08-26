package service

import (
	"context"
	"fmt"

	"evidence/internal/blobstore"
	"evidence/internal/clock"
	"evidence/internal/domain"
	"evidence/internal/hashutil"
	"evidence/internal/idgen"
	"evidence/internal/store"
)

// IntegrityService 负责证据内容的完整性校验。
type IntegrityService struct {
	evidence store.EvidenceStore
	custody  store.CustodyStore
	blobs    blobstore.Store
	clock    clock.Clock
}

// NewIntegrityService 构造完整性服务。
func NewIntegrityService(
	evidence store.EvidenceStore,
	custody store.CustodyStore,
	blobs blobstore.Store,
	clk clock.Clock,
) *IntegrityService {
	return &IntegrityService{evidence: evidence, custody: custody, blobs: blobs, clock: clk}
}

// Scan 执行一次完整性扫描，返回本次发现的不一致数量。该操作幂等。
func (s *IntegrityService) Scan(ctx context.Context) (int, error) {
	all, err := s.evidence.List(ctx, store.EvidenceFilter{})
	if err != nil {
		return 0, err
	}
	now := s.clock.Now()
	mismatches := 0
	for _, evidence := range all {
		if !hasContent(evidence) {
			continue
		}
		data, err := s.blobs.Get(ctx, evidence.StorageKey)
		if err != nil {
			return mismatches, err
		}
		actual := hashutil.SHA256Hex(data)
		if actual == evidence.ContentHash {
			if err := s.custody.Append(ctx, &domain.CustodyRecord{
				ID:         idgen.Must(16),
				EvidenceID: evidence.ID,
				Action:     domain.ActionIntegrityCheck,
				Handler:    "system",
				Hash:       actual,
				Note:       "完整性校验通过",
				Timestamp:  now,
			}); err != nil {
				return mismatches, err
			}
			continue
		}

		next, err := evidence.Status.Transition(domain.StatusTampered)
		if err != nil {
			return mismatches, err
		}
		evidence.Status = next
		evidence.UpdatedAt = now
		if err := s.evidence.Update(ctx, evidence); err != nil {
			return mismatches, err
		}
		if err := s.custody.Append(ctx, &domain.CustodyRecord{
			ID:         idgen.Must(16),
			EvidenceID: evidence.ID,
			Action:     domain.ActionIntegrityCheck,
			Handler:    "system",
			Hash:       actual,
			Note:       fmt.Sprintf("完整性校验不一致，期望 %s 实际 %s", evidence.ContentHash, actual),
			Timestamp:  now,
		}); err != nil {
			return mismatches, err
		}
		mismatches++
	}
	return mismatches, nil
}

func hasContent(e *domain.Evidence) bool {
	return e.ContentHash != "" && e.Status != domain.StatusPending
}
