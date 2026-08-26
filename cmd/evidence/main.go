// 命令 evidence 是警务证据采集系统的可执行入口。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"evidence/internal/api"
	"evidence/internal/blobstore"
	"evidence/internal/clock"
	"evidence/internal/config"
	"evidence/internal/scheduler"
	"evidence/internal/service"
	"evidence/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("启动失败", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := newLogger(cfg.LogLevel)

	officerStore, caseStore, taskStore, evidenceStore, custodyStore, retentionStore := store.NewMemory()
	blobs := blobstore.NewMemory()
	clk := clock.NewReal()

	officerSvc := service.NewOfficerService(officerStore)
	caseSvc := service.NewCaseService(caseStore, officerStore)
	collectionSvc := service.NewCollectionService(caseStore, taskStore, evidenceStore, custodyStore, officerStore, blobs, clk)
	custodySvc := service.NewCustodyService(evidenceStore, officerStore, custodyStore, clk)
	integritySvc := service.NewIntegrityService(evidenceStore, custodyStore, blobs, clk)
	retentionSvc := service.NewRetentionService(retentionStore, evidenceStore, custodyStore, officerStore, clk)

	server := api.NewServer(officerSvc, caseSvc, collectionSvc, custodySvc, integritySvc, retentionSvc, logger)
	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go scheduler.New(integritySvc, cfg.ScanInterval, logger).Run(ctx)

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("服务启动", "addr", cfg.Addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-signalCtx.Done():
		logger.Info("收到退出信号，开始优雅停机")
	}

	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return err
	}
	logger.Info("服务已退出")
	return nil
}

func newLogger(level slog.Level) *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return slog.New(handler)
}
