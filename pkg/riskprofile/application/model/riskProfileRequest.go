package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type CustomerRiskProfileRequest struct {
	RiskProfileID string
	Audit         applicationmodel.AuditInfo
}
