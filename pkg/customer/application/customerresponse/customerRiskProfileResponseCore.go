package customerresponse

import "time"

type CustomerRiskProfileResponseCore struct {
	CustomerID          string     `json:"customer_id"`
	CIF                 string     `json:"cif"`
	TenantCode          string     `json:"tenant_code"`
	DataStatus          string     `json:"data_status"`
	Name                string     `json:"name"`
	Category            string     `json:"category"`
	Score               int32      `json:"score"`
	Profile             string     `json:"profile"`
	RiskLevel           int        `json:"risk_level"`
	EffectiveDate       time.Time  `json:"effective_date"`
	ExpiredDate         time.Time  `json:"expired_date"`
	SignOffDate         *time.Time `json:"sign_off_date"`
	Status              string     `json:"status"`
	GroupNameQuestionID string     `json:"group_name_question_id"`
	GroupNameProfileID  string     `json:"group_name_profile_id"`
	AgreedRiskProfile   string     `json:"agreed_risk_profile"`
	InvestorType        string     `json:"investor_type"`
	Remarks             string     `json:"remarks"`
	ReturnNotes         string     `json:"return_notes"`
	ReturnBy            string     `json:"return_by"`
}
