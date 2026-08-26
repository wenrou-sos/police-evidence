package api

import (
	"context"
	"net/http"

	"evidence/internal/domain"
	"evidence/internal/service"
	"evidence/internal/store"
)

func (s *Server) handleRegisterEvidence(w http.ResponseWriter, r *http.Request) {
	var req registerEvidenceRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidenceType := domain.EvidenceType(req.Type)
	if !evidenceType.Valid() {
		respondError(w, &service.ValidationError{Field: "type", Message: "非法证据类型"})
		return
	}
	classification, err := domain.ParseClassification(req.Classification)
	if err != nil {
		respondError(w, &service.ValidationError{Field: "classification", Message: "非法密级"})
		return
	}
	evidence, err := s.collectionSvc.RegisterEvidence(r.Context(), service.RegisterEvidenceInput{
		CaseID:         req.CaseID,
		TaskID:         req.TaskID,
		Type:           evidenceType,
		Description:    req.Description,
		Source:         req.Source,
		Classification: classification,
		CollectedBy:    req.CollectedBy,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toEvidenceResponse(evidence))
}

func (s *Server) handleListEvidence(w http.ResponseWriter, r *http.Request) {
	filter := store.EvidenceFilter{CaseID: r.URL.Query().Get("case_id")}
	if raw := r.URL.Query().Get("status"); raw != "" {
		status, err := domain.ParseEvidenceStatus(raw)
		if err != nil {
			respondError(w, &service.ValidationError{Field: "status", Message: "非法证据状态"})
			return
		}
		filter.Status = status
	}
	if raw := r.URL.Query().Get("type"); raw != "" {
		evidenceType := domain.EvidenceType(raw)
		if !evidenceType.Valid() {
			respondError(w, &service.ValidationError{Field: "type", Message: "非法证据类型"})
			return
		}
		filter.Type = evidenceType
	}
	evidenceList, err := s.collectionSvc.ListEvidence(r.Context(), filter)
	if err != nil {
		respondError(w, err)
		return
	}
	out := make([]evidenceResponse, 0, len(evidenceList))
	for _, evidence := range evidenceList {
		out = append(out, toEvidenceResponse(evidence))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetEvidence(w http.ResponseWriter, r *http.Request) {
	evidence, err := s.collectionSvc.GetEvidence(r.Context(), r.PathValue("id"))
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleCollectContent(w http.ResponseWriter, r *http.Request) {
	var req collectContentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.collectionSvc.CollectContent(context.Background(), r.PathValue("id"), req.HandlerID, req.Content)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleSubmitEvidence(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.collectionSvc.SubmitEvidence(r.Context(), r.PathValue("id"), req.HandlerID)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}

func (s *Server) handleReviewEvidence(w http.ResponseWriter, r *http.Request) {
	var req reviewRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	evidence, err := s.collectionSvc.ReviewEvidence(r.Context(), r.PathValue("id"), req.ReviewerID, req.Approve, req.Note)
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEvidenceResponse(evidence))
}
