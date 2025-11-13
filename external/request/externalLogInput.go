package externalrequest

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	"time"
)

type ExternalLogInput struct {
	applicationmodel.AuditInfo `json:"-"`
	TenantCode                 string    `json:"tenantCode"`
	TableName                  string    `json:"table_name"`
	RequestUUID                string    `json:"request_uuid"`
	TraceID                    string    `json:"trace_id"`
	AuditBeginTime             time.Time `json:"audit_begin_time"`
	AuditEndTime               time.Time `json:"audit_end_time"`
	AuditHost                  string    `json:"audit_host"`
	AuditUser                  string    `json:"audit_user"`
	ObjectName                 string    `json:"object_name"`
	ActionType                 string    `json:"action_type"`
	ApprovalStatus             int       `json:"approval_status"`
	OldValue                   any       `json:"old_value"`
	NewValue                   any       `json:"new_value"`
	Status                     int       `json:"status"`
	ErrorMessage               string    `json:"error_message"`
	ApprovalNotes              string    `json:"approval_notes"`
}
