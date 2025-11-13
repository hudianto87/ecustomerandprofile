package externalusecase

import (
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	"E-CustomerAndProfile-Service/external"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalresponse "E-CustomerAndProfile-Service/external/response"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"context"
	"encoding/json"
)

type ExternalLogUseCase struct {
	logger applicationservice.ILogger
}

func NewExternalLogUseCase(
	logger applicationservice.ILogger,
) *ExternalLogUseCase {
	return &ExternalLogUseCase{logger: logger}
}

func (usecase *ExternalLogUseCase) Execute(
	ctx context.Context,
	input externalrequest.ExternalLogInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.ExternalLogOutput],
	errorresult error,
) {

	uri := infrastructureconfiguration.AuditTrailEndpoint + "v1/audit"

	method := "POST"

	payload, err := json.Marshal(input)
	if err != nil {
		usecase.logger.Error("ExternalLogOutputUseCase.Execute()", "", "json.Marshal()", "Error", err)
		errorresult = err

		return
	}

	return external.MicroserviceRequest[externalrequest.ExternalLogInput, externalresponse.ExternalLogOutput](
		ctx,
		input,
		uri,
		method,
		payload,
		"",
		"",
		input.AuditInfo,
		usecase.logger,
	)
}
