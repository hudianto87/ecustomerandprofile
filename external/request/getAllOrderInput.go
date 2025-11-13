package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetAllOrderInput struct {
	applicationmodel.AuditInfo
	OrderNumber         string
	OrderStatusID       string
	Cif                 string
	CustomerId          string
	AssetsClassId       string
	AssetClassName      string
	PortofolioAccountId string
	OrderTypeId         string
	OrderDate           string
	OrderDateCompare    string
}
