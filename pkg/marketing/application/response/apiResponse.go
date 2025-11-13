package v2marketingapplicationresponse

import "time"

type ApiResponse[T any] struct {
	CorrelationID string    `json:"correlationid"`
	Error         string    `json:"error"`
	Tin           time.Time `json:"tin"`
	Tout          time.Time `json:"tout"`
	Data          *T        `json:"data"`
}

type DataResponse[T any] struct {
	Data       []T       `json:"list"`
	TotalItems int32     `json:"total_items"`
	Page       int32     `json:"page"`
	PageSize   int32     `json:"page_size"`
	QIn        time.Time `json:"start"`
	QOut       time.Time `json:"finish"`
	Duration   float64   `json:"duration"`
}
