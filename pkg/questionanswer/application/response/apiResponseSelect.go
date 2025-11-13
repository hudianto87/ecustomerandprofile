package v2questionanswerapplicationresponse

import (
	"time"
)

type ApiResponseSelect struct {
	CorrelationID string                        `json:"correlationid"`
	Error         string                        `json:"error"`
	Tin           time.Time                     `json:"tin"`
	Tout          time.Time                     `json:"tout"`
	Data          *SelectQuestionAnswerResponse `json:"data"`
}
