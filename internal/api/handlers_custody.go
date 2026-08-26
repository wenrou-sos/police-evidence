package api

import (
	"net/http"

	"evidence/internal/service"
)

func (s *Server) handleAccessEvidence(w http.ResponseWriter, r *http.Request) {
	var req accessRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.custodySvc.AccessEvidence(r.Context(), r.PathValue("id"), req.OfficerID)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleSealEvidence(w http.ResponseWriter, r *http.Request) {
	var req sealRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.custodySvc.SealEvidence(r.Context(), r.PathValue("id"), req.HandlerID)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleUnsealEvidence(w http.ResponseWriter, r *http.Request) {
	var req unsealRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.custodySvc.UnsealEvidence(r.Context(), r.PathValue("id"), req.HandlerID, req.Reason)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleInitiateTransfer(w http.ResponseWriter, r *http.Request) {
	var req transferRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.custodySvc.InitiateTransfer(r.Context(), r.PathValue("id"), req.ToOfficerID)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleCompleteTransfer(w http.ResponseWriter, r *http.Request) {
	evidence, err := s.custodySvc.CompleteTransfer(r.Context(), r.PathValue("id"))
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleDisposeEvidence(w http.ResponseWriter, r *http.Request) {
	var req disposeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.retentionSvc.DisposeEvidence(r.Context(), r.PathValue("id"), req.HandlerID, req.Reason, req.ApproverID)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}
