package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchMarketingDataInput struct {
	applicationmodel.AuditInfo
	Id         string
	TenantCode string
	DataStatus string
	Code       string
	LevelId    string
}
