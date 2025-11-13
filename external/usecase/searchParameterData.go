package externalusecase

import (
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	"E-CustomerAndProfile-Service/external"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalresponse "E-CustomerAndProfile-Service/external/response"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"context"
	"fmt"
	"net/url"
)

type SearchParameterDataUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchParameterDataUseCase(
	logger applicationservice.ILogger,
) *SearchParameterDataUseCase {
	return &SearchParameterDataUseCase{
		logger: logger,
	}
}

func (usecase *SearchParameterDataUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchParameterDataInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchParameterDataOutput],
	errorresult error,
) {
	baseURL := infrastructureconfiguration.ParameterRootURL + "/v2/references"

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("filter", fmt.Sprintf("group_name:%s:equals", input.Id))
	u.RawQuery = q.Encode()
	uri := u.String()

	method := "GET"

	return external.MicroserviceRequest[externalrequest.SearchParameterDataInput, externalresponse.SearchParameterDataOutput](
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
