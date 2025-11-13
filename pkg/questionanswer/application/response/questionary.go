package v2questionanswerapplicationresponse

type Questionary struct {
	ID            string                         `json:"id,omitempty"`
	SeqNo         int16                          `json:"seq_no"`
	CustomerType  string                         `json:"customer_type"`
	QuestionTitle string                         `json:"question_title"`
	QuestionText  string                         `json:"question_text"`
	Remarks       string                         `json:"remarks"`
	Details       []QuestionAnswerDetailResponse `json:"details"`
}
