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

type SearchHolidayDataUseCase struct {
	logger applicationservice.ILogger
}

func NewSearchHolidayDataUseCase(
	logger applicationservice.ILogger,
) *SearchHolidayDataUseCase {
	return &SearchHolidayDataUseCase{logger: logger}
}

func (usecase *SearchHolidayDataUseCase) Execute(
	ctx context.Context,
	input externalrequest.SearchHolidayDataInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.SearchHolidayDataOutput],
	errorresult error,
) {
	method := "GET"
	baseURL := infrastructureconfiguration.DataMasterRootURL + "/v2/holidays"

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("filter", fmt.Sprintf("data_status:Active:equals|holiday_date:%s:equals|currency_id:%s:equals|type:%s:equals", input.HolidayDate, input.CurrencyId, input.Type))
	u.RawQuery = q.Encode()
	uri := u.String()

	return external.MicroserviceRequest[externalrequest.SearchHolidayDataInput, externalresponse.SearchHolidayDataOutput](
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
