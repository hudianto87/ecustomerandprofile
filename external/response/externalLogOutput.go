package externalresponse

import "time"

type ExternalLogOutput struct {
	RequestUUID    string    `json:"request_uuid"`
	TenantCode     string    `json:"tenant_code"`
	TableName      string    `json:"table_name"`
	TraceID        string    `json:"trace_id"`
	AuditBeginTime time.Time `json:"audit_begin_time"`
	AuditEndTime   time.Time `json:"audit_end_time"`
	AuditHost      string    `json:"audit_host"`
	AuditUser      string    `json:"audit_user"`
	ObjectName     string    `json:"object_name"`
	ActionType     string    `json:"action_type"`
	ApprovalStatus int       `json:"approval_status"`
	Status         int       `json:"status"`
	ApprovalNotes  string    `json:"approval_notes"`
	ErrorMessage   string    `json:"error_message"`
}
