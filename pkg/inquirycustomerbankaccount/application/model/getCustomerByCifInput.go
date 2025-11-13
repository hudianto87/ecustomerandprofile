package v2inquirycustomerbankaccountapplicationmodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetCustomerByCifUseCaseInput struct {
	AuditInfo applicationmodel.AuditInfo
	Cif       string
} // TODO: add audit info??
