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
	"fmt"
	"net/url"
	"time"
)

type SearchQuotaPriceUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchQuotaPriceUseCase(
	logger applicationservice.ILogger,
) *SearchQuotaPriceUseCase {
	return &SearchQuotaPriceUseCase{
		logger: logger,
	}
}

func (usecase *SearchQuotaPriceUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchQuotaPriceInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchQuotaPriceOutput],
	errorresult error,
) {
	now := time.Now().Format("2006-01-02")
	baseURL := infrastructureconfiguration.ClosingPriceServiceRootURL + "/v2/quotaprice/secondary"

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("filter", fmt.Sprintf("channel:ECHANNEL:equals|date:%s:equals|product_id:%s:equals", now, input.ProductId))
	u.RawQuery = q.Encode()
	uri := u.String()

	payload, err := json.Marshal(input)
	if err != nil {
		usecase.logger.Error("SearchQuotaPriceUseCase.Execute()", "", "json.Marshal()", "Error", err)
		errorresult = err

		return
	}

	method := "GET"

	return external.MicroserviceRequest[externalrequest.SearchQuotaPriceInput, externalresponse.SearchQuotaPriceOutput](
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
