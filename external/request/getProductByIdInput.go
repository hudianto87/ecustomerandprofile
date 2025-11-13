package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetProductByIdInput struct {
	applicationmodel.AuditInfo
	ID string
}
