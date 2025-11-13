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

type GetConfigByIdUseCase struct {
	logger applicationservice.ILogger
}

func NewGetConfigByIdUseCase(
	logger applicationservice.ILogger,
) *GetConfigByIdUseCase {
	return &GetConfigByIdUseCase{logger: logger}
}

func (usecase *GetConfigByIdUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetConfigByIdInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetConfigByIdOutput],
	errorresult error,
) {
	uri := infrastructureconfiguration.ParameterRootURL + "/v2/configs/key/" + input.Id

	method := "GET"

	return external.MicroserviceRequest[externalrequest.GetConfigByIdInput, externalresponse.GetConfigByIdOutput](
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
