package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type CalculateScoreInput struct {
	applicationmodel.AuditInfo `json:"-"`
	Score                      []int `json:"days_to_add"`
}
