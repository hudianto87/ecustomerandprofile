package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type GetTransactionPriceBondEtalaseInput struct {
	applicationmodel.AuditInfo
	ProductId string
	Channel   string
	Segment   string
	Date      string
}
