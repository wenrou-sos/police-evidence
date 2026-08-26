// Package scheduler 提供后台完整性扫描调度。
package scheduler

import (
	"context"
	"log/slog"
	"time"

	"evidence/internal/service"
)

// Scheduler 周期性触发完整性扫描。
type Scheduler struct {
	integrity *service.IntegrityService
	interval  time.Duration
	logger    *slog.Logger
}

// New 构造调度器。
func New(integrity *service.IntegrityService, interval time.Duration, logger *slog.Logger) *Scheduler {
	return &Scheduler{integrity: integrity, interval: interval, logger: logger}
}

// Run 阻塞运行调度循环，直到 ctx 被取消。
func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			mismatches, err := s.integrity.Scan(ctx)
			if err != nil {
				s.logger.Error("integrity_scan_failed", "error", err)
				continue
			}
			if mismatches > 0 {
				s.logger.Warn("integrity_mismatch_detected", "mismatches", mismatches)
			}
		}
	}
}
