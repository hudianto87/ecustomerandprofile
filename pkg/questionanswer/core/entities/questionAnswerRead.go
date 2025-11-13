package v2questionanswercoreentities

type QuestionAnswerRead struct {
	ID            string
	SeqNo         int16
	TenantCode    string
	DataStatus    string
	SysRowStatus  int8
	GroupName     string
	GroupCode     string
	IsActive      bool
	InvestorType  string
	Remarks       string
	Questionnaire []QuestionAnswer
}
