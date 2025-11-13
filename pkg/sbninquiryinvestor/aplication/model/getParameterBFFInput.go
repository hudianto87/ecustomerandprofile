package sbninquiryinvestormodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetParameterBFFInput struct {
	AuditInfo applicationmodel.AuditInfo
	PageName  string
}
