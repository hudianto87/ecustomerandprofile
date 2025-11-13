package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetProductByCodeInput struct {
	applicationmodel.AuditInfo
	Code string
}
