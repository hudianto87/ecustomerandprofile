package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type OrdersRequest struct {
	CIF   string
	Audit applicationmodel.AuditInfo
}
