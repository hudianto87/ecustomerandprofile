package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type AccountSummaryInquiryInput struct {
	AuditInfo  applicationmodel.AuditInfo
	Cif        string `json:"cif" validate:"required,min=1"`
	TenantCode string `json:"tenant_code" validate:"required,min=1"`
}
