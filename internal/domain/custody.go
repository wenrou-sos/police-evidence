package domain

import "time"

// CustodyAction 表示保管链动作。
type CustodyAction string

const (
	ActionCollect        CustodyAction = "collect"
	ActionAccess         CustodyAction = "access"
	ActionSubmit         CustodyAction = "submit"
	ActionReviewApprove  CustodyAction = "review_approve"
	ActionReviewReject   CustodyAction = "review_reject"
	ActionSeal           CustodyAction = "seal"
	ActionUnseal         CustodyAction = "unseal"
	ActionTransferOut    CustodyAction = "transfer_out"
	ActionTransferIn     CustodyAction = "transfer_in"
	ActionIntegrityCheck CustodyAction = "integrity_check"
	ActionDispose        CustodyAction = "dispose"
)

// CustodyRecord 是证据保管链上的一条记录。
type CustodyRecord struct {
	ID         string
	EvidenceID string
	Action     CustodyAction
	FromHolder string
	ToHolder   string
	Handler    string
	Hash       string
	Note       string
	Timestamp  time.Time
}
