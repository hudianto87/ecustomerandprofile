package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetMarketingByIdInput struct {
	applicationmodel.AuditInfo
	Id string
}
