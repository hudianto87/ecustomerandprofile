package externalresponse

import "time"

type SearchCustomerRiskProfileOutput struct {
	List       []SearchCustomerRiskProfile `json:"list"`
	TotalItems int                         `json:"total_items"`
	TotalPages int                         `json:"total_pages"`
	Page       int                         `json:"page"`
	PageSize   int                         `json:"page_size"`
	Start      time.Time                   `json:"start"`
	Finish     time.Time                   `json:"finish"`
	Duration   string                      `json:"duration"`
}

type SearchCustomerRiskProfile struct {
	Index               int    `json:"index"`
	ID                  string `json:"id"`
	CustomerID          string `json:"customer_id"`
	CIF                 string `json:"cif"`
	TenantCode          string `json:"tenant_code"`
	DataStatus          string `json:"data_status"`
	Name                string `json:"name"`
	Category            string `json:"category"`
	Score               int    `json:"score"`
	Profile             string `json:"profile"`
	EffectiveDate       string `json:"effective_date"`
	ExpiredDate         string `json:"expired_date"`
	Status              string `json:"status"`
	GroupNameQuestionID string `json:"group_name_question_id"`
	GroupNameProfileID  string `json:"group_name_profile_id"`
	AgreedRiskProfile   string `json:"agreed_risk_profile"`
	SysCreatedTime      string `json:"sys_created_time"`
	SysLastApproveTime  string `json:"sys_last_approve_time"`
}
