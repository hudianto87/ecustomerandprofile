package customerrequest

import "time"

type EsBlogLogRequest struct {
	ChannelID      string    `json:"audit_host"`
	Direction      string    `json:"approval_notes"`
	ServiceName    string    `json:"object_name"`
	ActionType     string    `json:"action_type"`
	RequestUuid    string    `json:"request_uuid"`
	RequestData    string    `json:"new_value"`
	SysCreatedBy   string    `json:"audit_user"`
	SysCreatedTime time.Time `json:"audit_begin_time"`
	SysUpdatedTime time.Time `json:"audit_end_time"`
}
