package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetByCIFRequest struct {
	CIF   string
	Audit applicationmodel.AuditInfo
}
