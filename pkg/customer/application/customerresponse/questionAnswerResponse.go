package customerresponse

type QuestionAnswerResponse struct {
	ID            string                         `json:"id"`
	CustomerType  string                         `json:"customer_type"`
	QuestionTitle string                         `json:"question_title"`
	QuestionText  string                         `json:"question_text"`
	Remarks       string                         `json:"remarks"`
	Status        string                         `json:"status"`
	Details       []QuestionAnswerDetailResponse `json:"details"`
}
