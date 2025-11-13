package v2questionanswerapplicationresponse

type QuestionAnswerResponse struct {
	Index          int           `json:"index"`
	ID             string        `json:"id"`
	TenantCode     string        `json:"tenant_code"`
	DataStatus     string        `json:"data_status"`
	Category       string        `json:"category"`
	Channel        string        `json:"channel"`
	GroupName      string        `json:"group_name"`
	GroupCode      string        `json:"group_code"`
	GroupProfileId string        `json:"group_profile_id"`
	IsActive       bool          `json:"is_active"`
	InvestorType   string        `json:"investor_type"`
	Remarks        string        `json:"remarks"`
	Questionnaire  []Questionary `json:"questionnaire"`
}
