package api

import (
	"context"
	"net/http"
	"strconv"

	"evidence/internal/domain"
	"evidence/internal/service"
	"evidence/internal/store"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleIntegrityScan(w http.ResponseWriter, r *http.Request) {
	mismatches, err := s.integritySvc.Scan(context.Background())
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"mismatches": mismatches})
}

func (s *Server) handleListCustody(w http.ResponseWriter, r *http.Request) {
	filter := store.CustodyFilter{
		EvidenceID: r.URL.Query().Get("evidence_id"),
		Action:     domain.CustodyAction(r.URL.Query().Get("action")),
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 0 {
			respondError(w, &service.ValidationError{Field: "limit", Message: "limit 必须为非负整数"})
			return
		}
		filter.Limit = limit
	}
	records, err := s.custodySvc.ListCustody(r.Context(), filter)
	if err != nil {
		respondError(w, err)
		return
	}
	out := make([]custodyResponse, 0, len(records))
	for _, record := range records {
		out = append(out, toCustodyResponse(record))
	}
	writeJSON(w, http.StatusOK, out)
}
