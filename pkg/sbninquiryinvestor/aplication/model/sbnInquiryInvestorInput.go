package sbninquiryinvestormodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SBNInquiryInvestorInput struct {
	AuditInfo applicationmodel.AuditInfo
	ChannelID string
	CIF       string
}
