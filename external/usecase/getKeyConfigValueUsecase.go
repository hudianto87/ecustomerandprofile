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

type GetKeyConfigValueUseCase struct {
	logger applicationservice.ILogger
}

func NewGetKeyConfigValueUseCase(
	logger applicationservice.ILogger,
) *GetKeyConfigValueUseCase {
	return &GetKeyConfigValueUseCase{logger: logger}
}

func (usecase *GetKeyConfigValueUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetKeyConfigValueInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetKeyConfigValueOutput],
	errorresult error,
) {

	// http://10.33.20.218:3003/parameterserv/api/v2/references/
	// TODO: change to env, but on the postman didn't work using url from env
	uri := infrastructureconfiguration.ParameterRootURL + "/v2/configs/key/" + input.Key

	method := "GET"

	return external.MicroserviceRequest[externalrequest.GetKeyConfigValueInput, externalresponse.GetKeyConfigValueOutput](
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
