package sbninquiryinvestormodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetCustumerByCifInput struct {
	AuditInfo applicationmodel.AuditInfo
	Cif       string
}
