package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchMarketingStructureDataInput struct {
	applicationmodel.AuditInfo
	Id                      string
	Level4MarketingDetailId string
	DataStatus              string
}
