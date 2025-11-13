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

type SearchMarketingStructureDataUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchMarketingStructureDataUseCase(
	logger applicationservice.ILogger,
) *SearchMarketingStructureDataUseCase {
	return &SearchMarketingStructureDataUseCase{
		logger: logger,
	}
}

func (usecase *SearchMarketingStructureDataUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchMarketingStructureDataInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchMarketingStructureDataOutput],
	errorresult error,
) {
	baseURL := infrastructureconfiguration.MarketingServiceRootURL + "/v2/marketingstructures"

	filter := ""

	if input.DataStatus != "" {
		filter += "data_status:" + input.DataStatus + ":equals|"
	} else {
		filter += "data_status:Active:equals|"
	}

	if input.Id != "" {
		filter += "id:" + input.Id + ":equals|"
	}

	if input.Level4MarketingDetailId != "" {
		filter += "level4_marketing_detail_id:" + input.Level4MarketingDetailId + ":equals|"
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

	return external.MicroserviceRequest[externalrequest.SearchMarketingStructureDataInput, externalresponse.SearchMarketingStructureDataOutput](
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
