package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchMarketingDataStructureInput struct {
	applicationmodel.AuditInfo
	Id string
}
