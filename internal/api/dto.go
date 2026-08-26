package api

import (
	"time"

	"evidence/internal/domain"
)

type createOfficerRequest struct {
	BadgeNumber string `json:"badge_number"`
	Name        string `json:"name"`
	Department  string `json:"department"`
	Clearance   string `json:"clearance"`
}

type officerResponse struct {
	ID          string `json:"id"`
	BadgeNumber string `json:"badge_number"`
	Name        string `json:"name"`
	Department  string `json:"department"`
	Clearance   string `json:"clearance"`
	CreatedAt   string `json:"created_at"`
}

type createCaseRequest struct {
	CaseNumber     string `json:"case_number"`
	Title          string `json:"title"`
	CaseType       string `json:"case_type"`
	LeadOfficerID  string `json:"lead_officer_id"`
	Classification string `json:"classification"`
}

type caseResponse struct {
	ID             string `json:"id"`
	CaseNumber     string `json:"case_number"`
	Title          string `json:"title"`
	CaseType       string `json:"case_type"`
	LeadOfficerID  string `json:"lead_officer_id"`
	Classification string `json:"classification"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type createTaskRequest struct {
	CaseID     string `json:"case_id"`
	Target     string `json:"target"`
	AssigneeID string `json:"assignee_id"`
	Deadline   string `json:"deadline"`
}

type taskResponse struct {
	ID         string `json:"id"`
	TaskNumber string `json:"task_number"`
	CaseID     string `json:"case_id"`
	Target     string `json:"target"`
	AssigneeID string `json:"assignee_id"`
	Deadline   string `json:"deadline"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type registerEvidenceRequest struct {
	CaseID         string `json:"case_id"`
	TaskID         string `json:"task_id,omitempty"`
	Type           string `json:"type"`
	Description    string `json:"description"`
	Source         string `json:"source"`
	Classification string `json:"classification"`
	CollectedBy    string `json:"collected_by"`
}

type collectContentRequest struct {
	HandlerID string `json:"handler_id"`
	Content   string `json:"content"`
}

type submitRequest struct {
	HandlerID string `json:"handler_id"`
}

type reviewRequest struct {
	ReviewerID string `json:"reviewer_id"`
	Approve    bool   `json:"approve"`
	Note       string `json:"note"`
}

type evidenceResponse struct {
	ID             string `json:"id"`
	EvidenceNumber string `json:"evidence_number"`
	CaseID         string `json:"case_id"`
	TaskID         string `json:"task_id,omitempty"`
	Type           string `json:"type"`
	Description    string `json:"description"`
	Source         string `json:"source"`
	Classification string `json:"classification"`
	ContentHash    string `json:"content_hash"`
	Status         string `json:"status"`
	HolderID       string `json:"holder_id"`
	TransferToID   string `json:"transfer_to_id,omitempty"`
	CollectedBy    string `json:"collected_by"`
	CollectedAt    string `json:"collected_at"`
	SealedAt       string `json:"sealed_at,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type accessRequest struct {
	OfficerID string `json:"officer_id"`
}

type sealRequest struct {
	HandlerID string `json:"handler_id"`
}

type unsealRequest struct {
	HandlerID string `json:"handler_id"`
	Reason    string `json:"reason"`
}

type transferRequest struct {
	ToOfficerID string `json:"to_officer_id"`
}

type disposeRequest struct {
	HandlerID  string `json:"handler_id"`
	Reason     string `json:"reason"`
	ApproverID string `json:"approver_id,omitempty"`
}

type createRetentionRequest struct {
	EvidenceType             string `json:"evidence_type"`
	MinDays                  int    `json:"min_days"`
	MaxDays                  int    `json:"max_days"`
	RequiresDisposalApproval bool   `json:"requires_disposal_approval"`
	State                    string `json:"state"`
}

type retentionResponse struct {
	ID                       string `json:"id"`
	EvidenceType             string `json:"evidence_type"`
	MinDays                  int    `json:"min_days"`
	MaxDays                  int    `json:"max_days"`
	RequiresDisposalApproval bool   `json:"requires_disposal_approval"`
	State                    string `json:"state"`
}

type custodyResponse struct {
	ID         string `json:"id"`
	EvidenceID string `json:"evidence_id"`
	Action     string `json:"action"`
	FromHolder string `json:"from_holder,omitempty"`
	ToHolder   string `json:"to_holder,omitempty"`
	Handler    string `json:"handler"`
	Hash       string `json:"hash,omitempty"`
	Note       string `json:"note"`
	Timestamp  string `json:"timestamp"`
}

func toOfficerResponse(o *domain.Officer) officerResponse {
	return officerResponse{
		ID:          o.ID,
		BadgeNumber: o.BadgeNumber,
		Name:        o.Name,
		Department:  o.Department,
		Clearance:   o.Clearance.ClassificationKey(),
		CreatedAt:   formatTime(o.CreatedAt),
	}
}

func toCaseResponse(c *domain.Case) caseResponse {
	return caseResponse{
		ID:             c.ID,
		CaseNumber:     c.CaseNumber,
		Title:          c.Title,
		CaseType:       c.CaseType,
		LeadOfficerID:  c.LeadOfficerID,
		Classification: c.Classification.ClassificationKey(),
		Status:         string(c.Status),
		CreatedAt:      formatTime(c.CreatedAt),
		UpdatedAt:      formatTime(c.UpdatedAt),
	}
}

func toTaskResponse(t *domain.CollectionTask) taskResponse {
	return taskResponse{
		ID:         t.ID,
		TaskNumber: t.TaskNumber,
		CaseID:     t.CaseID,
		Target:     t.Target,
		AssigneeID: t.AssigneeID,
		Deadline:   formatTime(t.Deadline),
		Status:     string(t.Status),
		CreatedAt:  formatTime(t.CreatedAt),
		UpdatedAt:  formatTime(t.UpdatedAt),
	}
}

func toEvidenceResponse(e *domain.Evidence) evidenceResponse {
	resp := evidenceResponse{
		ID:             e.ID,
		EvidenceNumber: e.EvidenceNumber,
		CaseID:         e.CaseID,
		TaskID:         e.TaskID,
		Type:           string(e.Type),
		Description:    e.Description,
		Source:         e.Source,
		Classification: e.Classification.ClassificationKey(),
		ContentHash:    e.ContentHash,
		Status:         string(e.Status),
		HolderID:       e.HolderID,
		TransferToID:   e.TransferToID,
		CollectedBy:    e.CollectedBy,
		CollectedAt:    formatTime(e.CollectedAt),
		CreatedAt:      formatTime(e.CreatedAt),
		UpdatedAt:      formatTime(e.UpdatedAt),
	}
	if !e.SealedAt.IsZero() {
		resp.SealedAt = formatTime(e.SealedAt)
	}
	return resp
}

func toRetentionResponse(p *domain.RetentionPolicy) retentionResponse {
	return retentionResponse{
		ID:                       p.ID,
		EvidenceType:             string(p.EvidenceType),
		MinDays:                  p.MinDays,
		MaxDays:                  p.MaxDays,
		RequiresDisposalApproval: p.RequiresDisposalApproval,
		State:                    string(p.State),
	}
}

func toCustodyResponse(c *domain.CustodyRecord) custodyResponse {
	return custodyResponse{
		ID:         c.ID,
		EvidenceID: c.EvidenceID,
		Action:     string(c.Action),
		FromHolder: c.FromHolder,
		ToHolder:   c.ToHolder,
		Handler:    c.Handler,
		Hash:       c.Hash,
		Note:       c.Note,
		Timestamp:  formatTime(c.Timestamp),
	}
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
