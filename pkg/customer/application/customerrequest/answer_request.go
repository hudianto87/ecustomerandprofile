package customerrequest

type InsertAnswerRequest struct {
	GroupProfileID string                             `json:"group_profile_id"`
	GroupCode      string                             `json:"group_code"`
	GroupName      string                             `json:"group_name"`
	IsActive       bool                               `json:"is_active"`
	Remarks        string                             `json:"remarks"`
	InvestorType   string                             `json:"investor_type"`
	Questionary    []InsertAnswerQuestionnaireRequest `json:"questionnaire"`
}

type InsertAnswerQuestionnaireRequest struct {
	QuestionText  string                                   `json:"question_text"`
	QuestionTitle string                                   `json:"question_title"`
	SeqNo         int                                      `json:"seq_no"`
	Status        string                                   `json:"status"`
	Remarks       string                                   `json:"remarks"`
	CustomerType  string                                   `json:"customer_type"`
	Details       []InsertAnswerQuestionnaireDetailRequest `json:"details"`
}

type InsertAnswerQuestionnaireDetailRequest struct {
	No         int    `json:"no"`
	AnswerText string `json:"answer_text"`
	Status     string `json:"status"`
	Value      int    `json:"value"`
	Remarks    string `json:"remarks"`
}
