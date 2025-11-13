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

type SearchCustomerRiskProfileUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchCustomerRiskProfileUseCase(
	logger applicationservice.ILogger,
) *SearchCustomerRiskProfileUseCase {
	return &SearchCustomerRiskProfileUseCase{
		logger: logger,
	}
}

func (usecase *SearchCustomerRiskProfileUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchCustomerRiskProfileInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchCustomerRiskProfileOutput],
	errorresult error,
) {
	baseURL := infrastructureconfiguration.UrlCustomerServApi + "/v2/customerriskprofiles"

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("filter", fmt.Sprintf("customer_id:%s:equals", input.CustomerID))
	u.RawQuery = q.Encode()
	uri := u.String()

	method := "GET"

	return external.MicroserviceRequest[externalrequest.SearchCustomerRiskProfileInput, externalresponse.SearchCustomerRiskProfileOutput](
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
