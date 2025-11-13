package external

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type MSFormulaResponseBase[T any] struct {
	Status  string `json:"status"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *T
}

func MicroserviceRequest[I any, O any](
	ctx context.Context,
	input I,
	url string,
	method string,
	body []byte,
	traceId string,
	spanId string,
	auditInfo applicationmodel.AuditInfo,
	logger applicationservice.ILogger,
) (
	output applicationresponse.ApiResponseBase[O],
	errorresult error,
) {
	process := "MicroserviceRequest"

	// context timeout (default 30 detik)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	defer func() {
		if err := recover(); err != nil {
			logger.Error(process, auditInfo.CorrelationID, "Recover", "Panic", fmt.Sprintf("%v", err))
			errorresult = fmt.Errorf("panic attack with reason %v", err)
		}
	}()

	reqBody := bytes.NewBuffer(body)
	logger.Info(process, auditInfo.CorrelationID, "Start", "RequestInfo",
		fmt.Sprintf("URL=%s Method=%s BodySize=%d bytes", url, method, len(body)))

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		logger.Error(process, auditInfo.CorrelationID, "NewRequest", "Error", err)
		return output, err
	}

	req.Header.Add("Accept", "application/json")
	infrastructureutilities.BindMandatoryHeader(req, auditInfo)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		logger.Error(process, auditInfo.CorrelationID, "HttpClient", "Error", err)
		return output, err
	}
	defer res.Body.Close()

	responseBody, err := io.ReadAll(res.Body)
	if err != nil {
		logger.Error(process, auditInfo.CorrelationID, "ReadBody", "Error", err)
		return output, err
	}

	bodyStr := string(responseBody)
	logger.Info(process, auditInfo.CorrelationID, "ResponseRaw", "Status",
		fmt.Sprintf("%d %s", res.StatusCode, truncate(bodyStr, 300)))

	if err := json.Unmarshal(responseBody, &output); err != nil {
		logger.Error(process, auditInfo.CorrelationID, "Unmarshal", "NonJSONResponse", truncate(bodyStr, 200))
		errorresult = fmt.Errorf("unexpected non-JSON response: %s", bodyStr)
		return output, errorresult
	}

	if output.Error != "" {
		logger.Error(process, auditInfo.CorrelationID, "APIResponse", "Error", output.Error)
		errorresult = fmt.Errorf("API returned error: %s", output.Error)
		return output, errorresult
	}

	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		logger.Error(process, auditInfo.CorrelationID, "HttpStatus", "Error",
			fmt.Sprintf("code=%d, message=%s", res.StatusCode, res.Status))
		errorresult = fmt.Errorf("unexpected HTTP status %d: %s", res.StatusCode, res.Status)
		return output, errorresult
	}

	output.Success = true
	logger.Info(process, auditInfo.CorrelationID, "Completed", "Result", "Success")
	return output, nil
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max] + "...(truncated)"
	}
	return s
}
