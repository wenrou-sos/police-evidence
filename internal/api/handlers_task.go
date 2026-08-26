package api

import (
	"net/http"
	"time"

	"evidence/internal/domain"
	"evidence/internal/service"
	"evidence/internal/store"
)

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := decodeJSON(w, r, &req); err != nil {
		respondError(w, &service.ValidationError{Field: "body", Message: "请求体不是合法 JSON"})
		return
	}
	deadline, err := time.Parse(time.RFC3339, req.Deadline)
	if err != nil {
		respondError(w, &service.ValidationError{Field: "deadline", Message: "截止时间必须是 RFC3339 格式"})
		return
	}
	task, err := s.collectionSvc.CreateTask(r.Context(), service.TaskInput{
		CaseID:     req.CaseID,
		Target:     req.Target,
		AssigneeID: req.AssigneeID,
		Deadline:   deadline,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTaskResponse(task))
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	filter := store.TaskFilter{CaseID: r.URL.Query().Get("case_id")}
	if raw := r.URL.Query().Get("status"); raw != "" {
		status, err := domain.ParseTaskStatus(raw)
		if err != nil {
			respondError(w, &service.ValidationError{Field: "status", Message: "非法任务状态"})
			return
		}
		filter.Status = status
	}
	tasks, err := s.collectionSvc.ListTasks(r.Context(), filter)
	if err != nil {
		respondError(w, err)
		return
	}
	out := make([]taskResponse, 0, len(tasks))
	for _, task := range tasks {
		out = append(out, toTaskResponse(task))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleStartTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.collectionSvc.StartTask(r.Context(), r.PathValue("id"))
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toTaskResponse(task))
}

func (s *Server) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	task, err := s.collectionSvc.CancelTask(r.Context(), r.PathValue("id"))
	if err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toTaskResponse(task))
}
