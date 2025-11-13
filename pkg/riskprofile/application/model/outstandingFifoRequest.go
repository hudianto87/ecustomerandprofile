package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchOutstandingFifoRequest struct {
	CustomerID string
	Audit      applicationmodel.AuditInfo
}
