package externalusecase

import (
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	"E-CustomerAndProfile-Service/external"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalresponse "E-CustomerAndProfile-Service/external/response"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"context"
	"net/url"
)

type GetAllOrderUseCase struct {
	logger applicationservice.ILogger
}

func NewGetAllOrderUseCase(
	logger applicationservice.ILogger,
) *GetAllOrderUseCase {
	return &GetAllOrderUseCase{
		logger: logger,
	}
}

func (usecase *GetAllOrderUseCase) Execute(
	ctx context.Context,
	input externalrequest.GetAllOrderInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.GetAllOrderOutput],
	errorresult error,
) {
	baseURL := infrastructureconfiguration.OrderServiceRootURL + "/v3/orders"

	filter := ""

	if input.OrderNumber != "" {
		filter += "order_number:" + input.OrderNumber + ":equals|"
	}

	if input.OrderStatusID != "" {
		filter += "order_status_id:" + input.OrderStatusID + ":equals|"
	} else {
		filter += "order_status_id:VERIFIED:equals|"
	}

	if input.Cif != "" {
		filter += "cif_no:" + input.Cif + ":equals|"
	}

	if input.CustomerId != "" {
		filter += "customer_id:" + input.CustomerId + ":equals|"
	}

	if input.AssetsClassId != "" {
		filter += "asset_class_id:" + input.AssetsClassId + ":equals|"
	}

	if input.AssetClassName != "" {
		filter += "asset_class_name:" + input.AssetClassName + ":equals|"
	}

	if input.PortofolioAccountId != "" {
		filter += "portfolio_account_id:" + input.PortofolioAccountId + ":equals|"
	}

	if input.OrderTypeId != "" {
		filter += "order_type_id:" + input.OrderTypeId + ":equals|"
	}

	if input.OrderDate != "" {
		compare := ""
		if input.OrderDateCompare == "" {
			compare = ":equals|"
		} else {
			compare = ":" + input.OrderDateCompare + "|"
		}

		filter += "order_date:" + input.OrderDate + compare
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

	return external.MicroserviceRequest[externalrequest.GetAllOrderInput, externalresponse.GetAllOrderOutput](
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
