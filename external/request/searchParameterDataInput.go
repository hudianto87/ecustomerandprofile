package externalrequest

import applicationmodel "E-CustomerAndProfile-Service/application/model"

type SearchParameterDataInput struct {
	applicationmodel.AuditInfo
	Id string
}
