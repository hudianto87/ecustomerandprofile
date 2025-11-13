package v2questionanswerapplicationresponse

type QuestionAnswerDetailResponse struct {
	ID         string `json:"id,omitempty"`
	No         int    `json:"no,omitempty"`
	AnswerText string `json:"answer_text"`
	Value      int    `json:"value"`
	Remarks    string `json:"remarks"`
	Status     string `json:"status"`
}
