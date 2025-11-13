package v2inquirycustomerbankaccountapplicationresponse

import (
	"time"
)

type ApiResponseInsert[T any] struct {
	CorrelationID string    `json:"correlationid"`
	Success       bool      `json:"success"`
	Error         string    `json:"error"`
	Tin           time.Time `json:"tin"`
	Tout          time.Time `json:"tout"`
	Data          *T        `json:"data"`
}
