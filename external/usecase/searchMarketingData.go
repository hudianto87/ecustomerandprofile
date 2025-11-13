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

type SearchMarketingDataUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchMarketingDataUseCase(
	logger applicationservice.ILogger,
) *SearchMarketingDataUseCase {
	return &SearchMarketingDataUseCase{
		logger: logger,
	}
}

func (usecase *SearchMarketingDataUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchMarketingDataInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchMarketingDataOutput],
	errorresult error,
) {
	baseURL := infrastructureconfiguration.MarketingServiceRootURL + "/v2/marketings"

	filter := ""
	if input.Id != "" {
		filter += "code:" + input.Code + ":equals|"
	}

	if input.Code != "" {
		filter += "code:" + input.Code + ":equals|"
	}

	if input.TenantCode != "" {
		filter += "tenant_code:" + input.TenantCode + ":equals|"
	}

	if input.DataStatus != "" {
		filter += "data_status:" + input.DataStatus + ":equals|"
	} else {
		filter += "data_status:Active:equals|"
	}

	if input.LevelId != "" {
		filter += "level_id:" + input.LevelId + ":equals|"
	} else {
		filter += "level_id:4:equals|"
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

	return external.MicroserviceRequest[externalrequest.SearchMarketingDataInput, externalresponse.SearchMarketingDataOutput](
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
