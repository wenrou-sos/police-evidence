package api

import (
	"net/http"

	"evidence/internal/domain"
	"evidence/internal/service"
)

func (s *Server) handleCreateRetention(w http.ResponseWriter, r *http.Request) {
	var req createRetentionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidenceType := domain.EvidenceType(req.EvidenceType)
	if !evidenceType.Valid() {
		respondError(w, &service.ValidationError{Field: "evidence_type", Message: "非法证据类型"})
		return
	}
	state := domain.PolicyState(req.State)
	if !state.Valid() {
		respondError(w, &service.ValidationError{Field: "state", Message: "非法策略状态"})
		return
	}
	policy, err := s.retentionSvc.CreatePolicy(r.Context(), service.RetentionInput{
		EvidenceType:             evidenceType,
		MinDays:                  req.MinDays,
		MaxDays:                  req.MaxDays,
		RequiresDisposalApproval: req.RequiresDisposalApproval,
		State:                    state,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRetentionResponse(policy))
}

func (s *Server) handleListRetention(w http.ResponseWriter, r *http.Request) {
	policies, err := s.retentionSvc.ListPolicies(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	out := make([]retentionResponse, 0, len(policies))
	for _, policy := range policies {
		out = append(out, toRetentionResponse(policy))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEvaluateRetention(w http.ResponseWriter, r *http.Request) {
	report, err := s.retentionSvc.Evaluate(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
