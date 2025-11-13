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

type GetProductByIdUseCase struct {
	logger applicationservice.ILogger
}

func NewGetProductByIdUseCase(
	logger applicationservice.ILogger,
) *GetProductByIdUseCase {
	return &GetProductByIdUseCase{logger: logger}
}

func (usecase *GetProductByIdUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetProductByIdInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetProductByIdOutput],
	errorresult error,
) {
	uri := infrastructureconfiguration.ProductServiceV2RootURL + "/v2/products/" + input.ID

	method := "GET"

	return external.MicroserviceRequest[externalrequest.GetProductByIdInput, externalresponse.GetProductByIdOutput](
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
