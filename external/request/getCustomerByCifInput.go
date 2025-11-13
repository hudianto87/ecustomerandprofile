package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetCustomerByCifInput struct {
	AuditInfo applicationmodel.AuditInfo
	Cif       string
}
