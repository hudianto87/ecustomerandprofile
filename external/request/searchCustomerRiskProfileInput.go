package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchCustomerRiskProfileInput struct {
	applicationmodel.AuditInfo
	CustomerID string
}
