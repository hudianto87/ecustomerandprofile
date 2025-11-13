package v2questionanswercoreentities

type QuestionGroup struct {
	ID            int64
	TenantCode    string
	GroupName     string
	GroupCode     string
	InvestorType  string
	Remarks       string
	IsActive      bool
	DataStatus    string
	Questionnaire []QuestionAnswer
}
