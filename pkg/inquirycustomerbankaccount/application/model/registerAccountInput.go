package v2inquirycustomerbankaccountapplicationmodel

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type RegisterAccountInput struct {
	AuditInfo     applicationmodel.AuditInfo
	Cif           string `json:"cif" validate:"required,min=1"`
	AccountNumber string `json:"account_number" validate:"required,min=1"`
	AccountType   string `json:"account_type" validate:"required,min=1"`
	ActionType    string `json:"action_type" validate:"required,min=1"`
	TenantCode    string `json:"tenant_code" validate:"required,min=1"`
}
