package api

import (
	"net/http"

	"evidence/internal/domain"
	"evidence/internal/service"
)

func (s *Server) handleCreateOfficer(w http.ResponseWriter, r *http.Request) {
	var req createOfficerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	clearance, err := domain.ParseClassification(req.Clearance)
	if err != nil {
		respondError(w, &service.ValidationError{Field: "clearance", Message: "非法密级"})
		return
	}
	officer, err := s.officerSvc.Create(r.Context(), service.OfficerInput{
		BadgeNumber: req.BadgeNumber,
		Name:        req.Name,
		Department:  req.Department,
		Clearance:   clearance,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toOfficerResponse(officer))
}

func (s *Server) handleListOfficers(w http.ResponseWriter, r *http.Request) {
	officers, err := s.officerSvc.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	out := make([]officerResponse, 0, len(officers))
	for _, officer := range officers {
		out = append(out, toOfficerResponse(officer))
	}
	writeJSON(w, http.StatusOK, out)
}
