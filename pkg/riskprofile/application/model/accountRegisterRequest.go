package riskprofilemodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type AccountRegisterRequest struct {
	PayloadBody AccountRegisterBodyRequest
	Audit       applicationmodel.AuditInfo
}

type AccountRegisterBodyRequest struct {
	Cif         string `json:"cif"`
	AccountNo   string `json:"account_number"`
	AccountType string `json:"account_type"`
	ActionType  string `json:"action_type"`
	TenantCode  string `json:"tenant_code"`
}
