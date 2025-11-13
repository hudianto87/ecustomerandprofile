package v2questionanswercoreentities

type QuestionAnswer struct {
	ID            int64
	SeqNo         int16
	CustomerType  string
	QuestionTitle string
	QuestionText  string
	Remarks       string
	Details       []QuestionAnswerDetail
}
