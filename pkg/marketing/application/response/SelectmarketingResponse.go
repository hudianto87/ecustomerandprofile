package v2marketingapplicationresponse

import (
	"time"
)

type SelectMarketingResponse struct {
	Data       []MarketingResponse `json:"list"`
	TotalItems int32               `json:"total_items"`
	TotalPages int32               `json:"total_pages"`
	Page       int32               `json:"page"`
	PageSize   int32               `json:"page_size"`
	QIn        time.Time           `json:"start"`
	QOut       time.Time           `json:"finish"`
	Duration   string              `json:"duration"`
}
