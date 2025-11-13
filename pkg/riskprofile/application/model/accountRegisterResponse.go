package riskprofilemodel

import "time"

type AccountRegisterResponse struct {
	IsOk         bool      `json:"isOk"`
	Message      string    `json:"message"`
	ResponseCode string    `json:"responseCode"`
	ResponseTime time.Time `json:"responseTime"`
	ResponseData string    `json:"responseData"`
}
