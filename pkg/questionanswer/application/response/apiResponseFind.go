package v2questionanswerapplicationresponse

import "time"

type ApiResponseFind struct {
	CorrelationID string                  `json:"correlationid"`
	Success       bool                    `json:"success"`
	Error         string                  `json:"error"`
	Tin           time.Time               `json:"tin"`
	Tout          time.Time               `json:"tout"`
	Data          *QuestionAnswerResponse `json:"data"`
}
