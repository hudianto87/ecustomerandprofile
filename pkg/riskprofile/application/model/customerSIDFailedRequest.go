package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type CustomerSIDFailedRequest struct {
	Filter string
	Audit  applicationmodel.AuditInfo
}
