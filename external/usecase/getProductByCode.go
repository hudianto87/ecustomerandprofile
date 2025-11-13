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

type GetProductByCodeUseCase struct {
	logger applicationservice.ILogger
}

func NewGetProductByCodeUseCase(
	logger applicationservice.ILogger,
) *GetProductByCodeUseCase {
	return &GetProductByCodeUseCase{logger: logger}
}

func (usecase *GetProductByCodeUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetProductByCodeInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetProductByCodeOutput],
	errorresult error,
) {
	baseURL := infrastructureconfiguration.ProductServiceV2RootURL + "/v2/products/"

	method := "GET"

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("filter", fmt.Sprintf("status:Active:equals|code:%s:equals", input.Code))
	u.RawQuery = q.Encode()
	uri := u.String()

	return external.MicroserviceRequest[externalrequest.GetProductByCodeInput, externalresponse.GetProductByCodeOutput](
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
