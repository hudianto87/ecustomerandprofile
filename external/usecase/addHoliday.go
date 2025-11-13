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
	"strconv"
)

type AddHolidayUseCase struct {
	logger applicationservice.ILogger
}

func NewAddHolidayUseCase(
	logger applicationservice.ILogger,
) *AddHolidayUseCase {
	return &AddHolidayUseCase{logger: logger}
}

func (usecase *AddHolidayUseCase) Execute(
	ctx context.Context,
	input externalrequest.AddHolidayInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.AddHolidayOutput],
	errorresult error,
) {
	method := "GET"

	baseURL := infrastructureconfiguration.DataMasterRootURL + "/v2/holidays/addholiday"

	u, _ := url.Parse(baseURL)
	q := u.Query()
	q.Set("current_date", input.CurrentDate)
	q.Set("days_to_add", strconv.Itoa(input.DaysToAdd))
	u.RawQuery = q.Encode()
	uri := u.String()

	return external.MicroserviceRequest[externalrequest.AddHolidayInput, externalresponse.AddHolidayOutput](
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
