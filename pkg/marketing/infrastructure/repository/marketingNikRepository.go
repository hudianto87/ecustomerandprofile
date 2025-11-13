package v2marketinginfrastructurerepository

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	v2marketingapplicationresponse "E-CustomerAndProfile-Service/pkg/marketing/application/response"
	v2marketingcoreentities "E-CustomerAndProfile-Service/pkg/marketing/core/entities"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"go.opentelemetry.io/otel"
)

type MarketingNikRemoteRepository struct {
	logger applicationservice.ILogger
}

func NewMarketingNikRemoteRepository(logger applicationservice.ILogger) *MarketingNikRemoteRepository {
	return &MarketingNikRemoteRepository{logger}
}

func (rep *MarketingNikRemoteRepository) FetchAllByNIK(ctx context.Context, tenantCode string, nik string) (result []v2marketingcoreentities.MarketingStructureBySalesID, errres error) {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructurerepository-MarketingRemoteRepository")
	ctx, span := tr.Start(ctx, "FetchByID")
	defer span.End()

	correlationID := ""
	if v := ctx.Value("CorrelationID"); v != nil {
		correlationID = v.(string)
	}
	realIP := ""
	if v := ctx.Value("RealIp"); v != nil {
		realIP = v.(string)
	}
	userName := ""
	if v := ctx.Value("UserName"); v != nil {
		userName = v.(string)
	}
	defer func() {
		if err := recover(); err != nil {
			rep.logger.Info("MarketingRemoteRepository.FetchByID()", correlationID, "Panic Recover()", "Error", err)

			errres = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	rep.logger.Info("MarketingRemoteRepository.FetchByID()", correlationID, "FetchByID Param", "Param", nik)

	requestBody := map[string]interface{}{
		"nik":         nik,
		"is_all_data": true,
	}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		errres = fmt.Errorf("error encoding JSON: %w", err)
		return
	}

	url := infrastructureconfiguration.MarketingServiceRootURL + "nik"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		rep.logger.Error("MarketingRemoteRepository.FetchAllByNIK()", correlationID, "http.NewRequest()", "Error", err)
		errres = err
		return
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-SSO-TenantCode", tenantCode)
	req.Header.Add("X-SSO-UserName", userName)
	req.Header.Add("X-Real-IP", realIP)
	req.Header.Add("X-CORRELATION-ID", correlationID)

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepository.FetchByID()", correlationID, "http.DefaultClient.Do()", "Error", err)

		errres = err

		return
	}
	responseData, err := ioutil.ReadAll(response.Body)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepository.FetchByID()", correlationID, "ioutil.ReadAll()", "Error", err)

		errres = err

		return
	}

	apiResponse := v2marketingapplicationresponse.ApiResponse[v2marketingapplicationresponse.DataResponse[v2marketingcoreentities.MarketingStructureBySalesID]]{}

	err = json.Unmarshal(responseData, &apiResponse)
	if err != nil {
		rep.logger.Error("MarketingRemoteRepository.FetchByID()", correlationID, "json.Unmarshal()", "Error", err)

		errres = err

		return
	}

	result = apiResponse.Data.Data

	return
}

func (rep *MarketingNikRemoteRepository) FetchByID(ctx context.Context, tenantCode string, id string) (result v2marketingcoreentities.MarketingStructureBySalesID, errres error) {
	errres = fmt.Errorf("function not implemented")
	return
}
func (rep *MarketingNikRemoteRepository) FetchByCode(ctx context.Context, tenantCode string, code string) (result v2marketingcoreentities.MarketingStructureBySalesID, errres error) {
	errres = fmt.Errorf("function not implemented")
	return
}
func (rep *MarketingNikRemoteRepository) FetchAll(ctx context.Context, tenantCode string) (result []v2marketingcoreentities.MarketingStructureBySalesID, errres error) {
	errres = fmt.Errorf("function not implemented")
	return
}
