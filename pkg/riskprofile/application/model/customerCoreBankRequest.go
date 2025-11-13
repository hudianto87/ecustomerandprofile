package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type CustomerCoreBankRequest struct {
	CIF   string
	Audit applicationmodel.AuditInfo
}

type CustomerCoreBankBodyRequest struct {
	CIF        string `json:"cif"`
	TenantCode string `json:"tenant_code"`
}
