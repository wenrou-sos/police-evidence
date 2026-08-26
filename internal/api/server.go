package api

import (
	"log/slog"
	"net/http"

	"evidence/internal/service"
)

// Server 组合 HTTP 路由与各应用服务。
type Server struct {
	officerSvc    *service.OfficerService
	caseSvc       *service.CaseService
	collectionSvc *service.CollectionService
	custodySvc    *service.CustodyService
	integritySvc  *service.IntegrityService
	retentionSvc  *service.RetentionService
	logger        *slog.Logger
	handler       http.Handler
}

// NewServer 构建并注册全部路由。
func NewServer(
	officerSvc *service.OfficerService,
	caseSvc *service.CaseService,
	collectionSvc *service.CollectionService,
	custodySvc *service.CustodyService,
	integritySvc *service.IntegrityService,
	retentionSvc *service.RetentionService,
	logger *slog.Logger,
) *Server {
	s := &Server{
		officerSvc:    officerSvc,
		caseSvc:       caseSvc,
		collectionSvc: collectionSvc,
		custodySvc:    custodySvc,
		integritySvc:  integritySvc,
		retentionSvc:  retentionSvc,
		logger:        logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)

	mux.HandleFunc("POST /api/v1/officers", s.handleCreateOfficer)
	mux.HandleFunc("GET /api/v1/officers", s.handleListOfficers)

	mux.HandleFunc("POST /api/v1/cases", s.handleCreateCase)
	mux.HandleFunc("GET /api/v1/cases", s.handleListCases)
	mux.HandleFunc("GET /api/v1/cases/{id}", s.handleGetCase)

	mux.HandleFunc("POST /api/v1/tasks", s.handleCreateTask)
	mux.HandleFunc("GET /api/v1/tasks", s.handleListTasks)
	mux.HandleFunc("POST /api/v1/tasks/{id}/start", s.handleStartTask)
	mux.HandleFunc("POST /api/v1/tasks/{id}/cancel", s.handleCancelTask)

	mux.HandleFunc("POST /api/v1/evidence", s.handleRegisterEvidence)
	mux.HandleFunc("GET /api/v1/evidence", s.handleListEvidence)
	mux.HandleFunc("GET /api/v1/evidence/{id}", s.handleGetEvidence)
	mux.HandleFunc("POST /api/v1/evidence/{id}/collect", s.handleCollectContent)
	mux.HandleFunc("POST /api/v1/evidence/{id}/submit", s.handleSubmitEvidence)
	mux.HandleFunc("POST /api/v1/evidence/{id}/review", s.handleReviewEvidence)
	mux.HandleFunc("POST /api/v1/evidence/{id}/access", s.handleAccessEvidence)
	mux.HandleFunc("POST /api/v1/evidence/{id}/seal", s.handleSealEvidence)
	mux.HandleFunc("POST /api/v1/evidence/{id}/unseal", s.handleUnsealEvidence)
	mux.HandleFunc("POST /api/v1/evidence/{id}/transfer", s.handleInitiateTransfer)
	mux.HandleFunc("POST /api/v1/evidence/{id}/transfer/complete", s.handleCompleteTransfer)
	mux.HandleFunc("POST /api/v1/evidence/{id}/dispose", s.handleDisposeEvidence)

	mux.HandleFunc("POST /api/v1/retention", s.handleCreateRetention)
	mux.HandleFunc("GET /api/v1/retention", s.handleListRetention)
	mux.HandleFunc("GET /api/v1/retention/evaluate", s.handleEvaluateRetention)

	mux.HandleFunc("POST /api/v1/integrity/scan", s.handleIntegrityScan)
	mux.HandleFunc("GET /api/v1/custody", s.handleListCustody)

	s.handler = withRecovery(withLogging(mux, logger), logger)
	return s
}

// Handler 返回经过中间件包装的处理器。
func (s *Server) Handler() http.Handler {
	return s.handler
}
