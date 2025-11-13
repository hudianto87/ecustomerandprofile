package v2marketingapplicationresponse

import "time"

type MarketingResponseFind struct {
	CorrelationID string             `json:"correlationid"`
	Success       bool               `json:"success"`
	Error         string             `json:"error"`
	Tin           time.Time          `json:"tin"`
	Tout          time.Time          `json:"tout"`
	Data          *MarketingResponse `json:"data"`
}
