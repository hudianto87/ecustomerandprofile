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

type AccountSummaryInquiryUseCase struct {
	logger applicationservice.ILogger
}

func NewAccountSummaryInquiryUseCase(
	logger applicationservice.ILogger,
) *AccountSummaryInquiryUseCase {
	return &AccountSummaryInquiryUseCase{logger: logger}
}

func (usecase *AccountSummaryInquiryUseCase) Execute(
	ctx context.Context,
	input externalrequest.AccountSummaryInquiryInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.AccountSummaryInquiryOutput],
	errorresult error,
) {
	uri := infrastructureconfiguration.UrlCorebankServApi + "/Customer"

	method := "POST"

	body, _ := json.Marshal(input)

	return external.MicroserviceRequest[externalrequest.AccountSummaryInquiryInput, externalresponse.AccountSummaryInquiryOutput](
		ctx,
		input,
		uri,
		method,
		body,
		"",
		"",
		input.AuditInfo,
		usecase.logger,
	)
}
