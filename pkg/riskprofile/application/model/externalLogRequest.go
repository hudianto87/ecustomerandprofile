package riskprofilemodel

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
)

type ExternalLogRequest struct {
	Audit       applicationmodel.AuditInfo
	PayloadBody ExternalLogRequestBody
}

type ExternalLogRequestBody struct {
	Audit          applicationmodel.AuditInfo
	TenantCode     string      `json:"tenant_code"`
	TableName      *string     `json:"table_name"`
	RequestUUID    string      `json:"request_uuid"`
	TraceID        *string     `json:"trace_id,omitempty"`
	AuditBeginTime string      `json:"audit_begin_time"`
	AuditEndTime   string      `json:"audit_end_time"`
	AuditHost      string      `json:"audit_host"`
	AuditUser      string      `json:"audit_user"`
	ObjectName     string      `json:"object_name"`
	ActionType     string      `json:"action_type"`
	ApprovalStatus int         `json:"approval_status"`
	OldValue       interface{} `json:"old_value"`
	NewValue       interface{} `json:"new_value"`
	Status         int         `json:"status"`
	ErrorMessage   string      `json:"error_message"`
	ApprovalNotes  string      `json:"approval_notes"`
}
