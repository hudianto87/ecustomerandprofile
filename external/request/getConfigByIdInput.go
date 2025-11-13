package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetConfigByIdInput struct {
	applicationmodel.AuditInfo
	Id string `json:"id"`
}
