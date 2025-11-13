package externalusecase

import (
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	"E-CustomerAndProfile-Service/external"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalresponse "E-CustomerAndProfile-Service/external/response"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"context"
)

type GetCustomerByCIFUseCase struct {
	logger applicationservice.ILogger
}

func NewGetCustomerByCIFUseCase(
	logger applicationservice.ILogger,
) *GetCustomerByCIFUseCase {
	return &GetCustomerByCIFUseCase{logger: logger}
}

func (usecase *GetCustomerByCIFUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetCustomerByCifInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetCustomerByCifOutput],
	errorresult error,
) {

	uri := infrastructureconfiguration.UrlCustomerServApi + "/v2/customers/cif/" + input.Cif

	method := "GET"

	return external.MicroserviceRequest[externalrequest.GetCustomerByCifInput, externalresponse.GetCustomerByCifOutput](
		ctx,
		input,
		uri,
		method,
		nil,
		"",
		"",
		input.AuditInfo,
		usecase.logger,
	)
}
