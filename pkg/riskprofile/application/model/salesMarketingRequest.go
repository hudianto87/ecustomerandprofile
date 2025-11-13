package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SalesMarketingRequest struct {
	SalesID string
	Audit   applicationmodel.AuditInfo
}
