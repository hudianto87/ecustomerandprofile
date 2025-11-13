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

type InsertOrderUseCase struct {
	logger applicationservice.ILogger
}

func NewInsertOrderUseCase(
	logger applicationservice.ILogger,
) *InsertOrderUseCase {
	return &InsertOrderUseCase{logger: logger}
}

func (usecase *InsertOrderUseCase) Execute(
	ctx context.Context,
	input externalrequest.InsertOrderInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.InsertOrderOutput],
	errorresult error,
) {
	uri := infrastructureconfiguration.OrderServiceRootURL + "/v3/orders"

	method := "POST"

	payload, err := json.Marshal(input)
	if err != nil {
		usecase.logger.Error("InsertOrderUseCase.Execute()", "", "json.Marshal()", "Error", err)
		errorresult = err

		return
	}

	return external.MicroserviceRequest[externalrequest.InsertOrderInput, externalresponse.InsertOrderOutput](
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
