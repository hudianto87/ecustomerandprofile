package riskprofilemodel

import "time"

type ExternalLogResponse struct {
	StatusCode int                     `json:"status_code"`
	Message    string                  `json:"message"`
	Data       ExternalLogResponseData `json:"data"`
}

type ExternalLogResponseData struct {
	RequestUuid    string      `json:"request_uuid"`
	TenantCode     string      `json:"tenant_code"`
	TableName      string      `json:"table_name"`
	TraceId        string      `json:"trace_id"`
	AuditBeginTime time.Time   `json:"audit_begin_time"`
	AuditEndTime   time.Time   `json:"audit_end_time"`
	AuditHost      string      `json:"audit_host"`
	AuditUser      string      `json:"audit_user"`
	ObjectName     string      `json:"object_name"`
	ActionType     string      `json:"action_type"`
	ApprovalStatus int         `json:"approval_status"`
	OldValue       interface{} `json:"old_value"`
	NewValue       interface{} `json:"new_value"`
	Status         int         `json:"status"`
	ApprovalNotes  string      `json:"approval_notes"`
	ErrorMessage   string      `json:"error_message"`
}
