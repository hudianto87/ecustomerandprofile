package v2questionanswercoreentities

type QuestionGroupRead struct {
	ID            string
	TenantCode    string
	GroupName     string
	GroupCode     string
	InvestorType  string
	Remarks       string
	IsActive      bool
	DataStatus    string
	// Questionnaire []QuestionAnswerRead
}
