package sbninquiryinvestormodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetConfigDetailInput struct {
	AuditInfo applicationmodel.AuditInfo
	Key       string
}
