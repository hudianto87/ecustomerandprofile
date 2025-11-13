package response

import "time"

type InsertRiskProfileResponse struct {
	ID                  string                   `json:"id"`
	CustomerID          string                   `json:"customer_id"`
	CIF                 string                   `json:"cif"`
	TenantCode          string                   `json:"tenant_code"`
	DataStatus          string                   `json:"data_status"`
	Name                string                   `json:"name"`
	Category            string                   `json:"category"`
	Score               int32                    `json:"score"`
	Profile             string                   `json:"profile"`
	EffectiveDate       time.Time                `json:"effective_date"`
	ExpiredDate         time.Time                `json:"expired_date"`
	SignOffDate         *time.Time               `json:"sign_off_date"`
	Status              string                   `json:"status"`
	GroupNameQuestionID string                   `json:"group_name_question_id"`
	GroupNameProfileID  string                   `json:"group_name_profile_id"`
	AgreedRiskProfile   string                   `json:"agreed_risk_profile"`
	InvestorType        string                   `json:"investor_type"`
	Remarks             string                   `json:"remarks"`
	ReturnNotes         string                   `json:"return_notes"`
	ReturnBy            string                   `json:"return_by"`
	Questionary         []QuestionAnswerResponse `json:"questionary"`
}

type QuestionAnswerResponse struct {
	ID            string                         `json:"id"`
	CustomerType  string                         `json:"customer_type"`
	QuestionTitle string                         `json:"question_title"`
	QuestionText  string                         `json:"question_text"`
	Remarks       string                         `json:"remarks"`
	Status        string                         `json:"status"`
	Details       []QuestionAnswerDetailResponse `json:"details"`
}
type QuestionAnswerDetailResponse struct {
	ID         string `json:"id"`
	AnswerText string `json:"answer_text"`
	Value      int16  `json:"value"`
	Remarks    string `json:"remarks"`
	Status     string `json:"status"`
	Selected   bool   `json:"selected"`
}
