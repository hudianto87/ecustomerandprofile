package sbninquiryinvestormodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetParameterByIdInput struct {
	AuditInfo applicationmodel.AuditInfo
	Id        string
}
