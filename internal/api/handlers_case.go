package api

import (
	"net/http"

	"evidence/internal/domain"
	"evidence/internal/service"
)

func (s *Server) handleCreateCase(w http.ResponseWriter, r *http.Request) {
	var req createCaseRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	classification, err := domain.ParseClassification(req.Classification)
	if err != nil {
		respondError(w, &service.ValidationError{Field: "classification", Message: "非法密级"})
		return
	}
	c, err := s.caseSvc.Create(r.Context(), service.CaseInput{
		CaseNumber:     req.CaseNumber,
		Title:          req.Title,
		CaseType:       req.CaseType,
		LeadOfficerID:  req.LeadOfficerID,
		Classification: classification,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toCaseResponse(c))
}

func (s *Server) handleListCases(w http.ResponseWriter, r *http.Request) {
	cases, err := s.caseSvc.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	out := make([]caseResponse, 0, len(cases))
	for _, c := range cases {
		out = append(out, toCaseResponse(c))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetCase(w http.ResponseWriter, r *http.Request) {
	c, err := s.caseSvc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCaseResponse(c))
}
