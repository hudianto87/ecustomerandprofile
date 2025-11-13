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

type GetMarketingByIdUseCase struct {
	logger applicationservice.ILogger
}

func NewGetMarketingByIdUseCase(
	logger applicationservice.ILogger,
) *GetMarketingByIdUseCase {
	return &GetMarketingByIdUseCase{logger: logger}
}

func (usecase *GetMarketingByIdUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetMarketingByIdInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetMarketingByIdOutput],
	errorresult error,
) {
	uri := infrastructureconfiguration.MarketingServiceRootURL + "/v2/marketings/" + input.Id

	method := "GET"

	return external.MicroserviceRequest[externalrequest.GetMarketingByIdInput, externalresponse.GetMarketingByIdOutput](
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
