package sbninquiryinvestormodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetDataParameterInput struct {
	AuditInfo applicationmodel.AuditInfo
	Setting   string
}
