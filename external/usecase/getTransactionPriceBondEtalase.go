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

type GetTransactionPriceBondEtalaseUseCase struct {
	logger applicationservice.ILogger
}

func NewGetTransactionPriceBondEtalaseUseCase(
	logger applicationservice.ILogger,
) *GetTransactionPriceBondEtalaseUseCase {
	return &GetTransactionPriceBondEtalaseUseCase{logger: logger}
}

func (usecase *GetTransactionPriceBondEtalaseUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetTransactionPriceBondEtalaseInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetTransactionPriceBondEtalaseOutput],
	errorresult error,
) {

	method := "GET"

	baseURL := infrastructureconfiguration.ClosingPriceServiceRootURL + "v2/quotaprice/secondary/etalase"

	filter := "data_status:Active:equals|"

	if input.Channel != "" {
		filter += "channel:" + input.Channel + ":equals|"
	}

	now := time.Now()
	tNow := "date:" + now.Format("2006-01-02") + ":equals|"
	if input.Date != "" {
		filter += "date:" + input.Date + ":equals|"
	} else {
		filter += tNow
	}

	if input.Segment != "" {
		filter += "segment:" + input.Segment + ":equals|"
	}

	if input.ProductId != "" {
		filter += "product_id:" + input.ProductId + ":equals|"
	}

	if filter[len(filter)-1] == '|' {
		filter = filter[:len(filter)-1]
	}

	fmt.Println(filter)

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Add("filter", filter)
	u.RawQuery = q.Encode()
	uri := u.String()

	return external.MicroserviceRequest[externalrequest.GetTransactionPriceBondEtalaseInput, externalresponse.GetTransactionPriceBondEtalaseOutput](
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
