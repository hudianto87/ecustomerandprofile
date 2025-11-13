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
	"net/url"
)

type CalculateScoreUseCase struct {
	logger applicationservice.ILogger
}

func NewCalculateScoreUseCase(
	logger applicationservice.ILogger,
) *CalculateScoreUseCase {
	return &CalculateScoreUseCase{logger: logger}
}

type CalculateRequest struct {
	Score []int `json:"score"`
}

func (usecase *CalculateScoreUseCase) Execute(
	ctx context.Context,
	input externalrequest.CalculateScoreInput,
) (
	output applicationresponse.ApiResponseBase[externalresponse.CalculateScoreOutput],
	errorresult error,
) {
	method := "POST"

	baseURL := infrastructureconfiguration.DataMasterRootURL + "/v2/riskprofiles/score"
	u, _ := url.Parse(baseURL)
	uri := u.String()

	req := CalculateRequest{Score: input.Score}

	// marshal body
	body, _ := json.Marshal(req)

	return external.MicroserviceRequest[externalrequest.CalculateScoreInput, externalresponse.CalculateScoreOutput](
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
