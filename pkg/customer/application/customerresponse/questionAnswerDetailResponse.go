package customerresponse

type QuestionAnswerDetailResponse struct {
	ID         string `json:"id"`
	AnswerText string `json:"answer_text"`
	Value      int16  `json:"value"`
	Remarks    string `json:"remarks"`
	Status     string `json:"status"`
	Selected   bool   `json:"selected"`
}
