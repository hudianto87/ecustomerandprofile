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
	"time"
)

type SearchOutStandingFifoWithHoldUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchOutStandingFifoWithHoldUseCase(
	logger applicationservice.ILogger,
) *SearchOutStandingFifoWithHoldUseCase {
	return &SearchOutStandingFifoWithHoldUseCase{
		logger: logger,
	}
}

func (usecase *SearchOutStandingFifoWithHoldUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchOutStandingFifoWithHoldInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchOutStandingFifoWithHoldOutput],
	errorresult error,
) {
	baseURL := infrastructureconfiguration.CustomerPortfolioServiceRootURL + "/v1/outstandingfifos/with-hold"

	filter := ""

	if input.OutstandingPosition != time.Now() {
		filter += "outstanding_position:" + input.OutstandingPosition.Format(time.DateOnly) + ":equals|"
	} else {
		filter += "outstanding_position:" + time.Now().Format(time.DateOnly) + ":equals|"
	}

	if input.CustomerId != "" {
		filter += "customer_id:" + input.CustomerId + ":equals|"
	}

	if input.ProductId != "" {
		filter += "product_id:" + input.ProductId + ":equals|"
	}

	if input.BuyTransactionId != "" {
		filter += "buy_transaction_id:" + input.BuyTransactionId + ":equals|"
	}

	if filter[len(filter)-1] == '|' {
		filter = filter[:len(filter)-1]
	}

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("filter", filter)
	u.RawQuery = q.Encode()
	uri := u.String()

	method := "GET"

	fmt.Println(filter)

	return external.MicroserviceRequest[externalrequest.SearchOutStandingFifoWithHoldInput, externalresponse.SearchOutStandingFifoWithHoldOutput](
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
