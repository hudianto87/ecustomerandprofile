package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchSalesMarketingRequest struct {
	Audit  applicationmodel.AuditInfo
	Filter string
}
