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

type SearchProductCouponDataUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchProductCouponDataUseCase(
	logger applicationservice.ILogger,
) *SearchProductCouponDataUseCase {
	return &SearchProductCouponDataUseCase{
		logger: logger,
	}
}

func (usecase *SearchProductCouponDataUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchProductCouponDataInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchProductCouponDataOutput],
	errorresult error,
) {
	uri := infrastructureconfiguration.ProductServiceV2RootURL + "/v2/productcoupons/bonds"

	payload, err := json.Marshal(input)
	if err != nil {
		usecase.logger.Error("SearchProductCouponDataUseCase.Execute()", "", "json.Marshal()", "Error", err)
		errorresult = err

		return
	}

	method := "POST"

	return external.MicroserviceRequest[externalrequest.SearchProductCouponDataInput, externalresponse.SearchProductCouponDataOutput](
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
