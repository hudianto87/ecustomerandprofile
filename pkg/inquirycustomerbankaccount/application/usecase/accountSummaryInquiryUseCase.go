package v2inquirycustomerbankaccountapplicationusecase

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	v2inquirycustomerbankaccountapplicationmodel "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/model"
	v2inquirycustomerbankaccountapplicationresponse "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/response"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type AccountSummaryInquiryUseCase struct {
	logger applicationservice.ILogger
}

func NewAccountSummaryInquiryUseCase(
	logger applicationservice.ILogger,
) *AccountSummaryInquiryUseCase {
	return &AccountSummaryInquiryUseCase{logger: logger}
}

func (usecase *AccountSummaryInquiryUseCase) Execute(ctx context.Context, input v2inquirycustomerbankaccountapplicationmodel.AccountSummaryInquiryInput) (
	output v2inquirycustomerbankaccountapplicationresponse.ApiResponseInsert[v2inquirycustomerbankaccountapplicationmodel.AccountSummaryInquiryOutput],
	errorresult error,
) {
	url := infrastructureconfiguration.UrlCorebankServApi + "/Customer"
	method := "POST"

	client := &http.Client{}
	body, _ := json.Marshal(input)

	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		usecase.logger.Error("AccountSummaryInquiryUseCase.Execute()", "", "http.NewRequest()", "Error", err)
		errorresult = err
		return
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")
	req.Header.Add("X-SSO-TenantCode", input.AuditInfo.TenantCode)
	req.Header.Add("X-SSO-UserName", input.AuditInfo.UserName)
	req.Header.Add("X-Real-IP", input.AuditInfo.RealIp)

	res, err := client.Do(req)
	if err != nil {
		usecase.logger.Error("AccountSummaryInquiryUseCase.Execute()", "", "client.Do()", "Error", err)
		errorresult = err
		return
	}

	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		err = fmt.Errorf("Failed to call API, status code: %d", res.StatusCode)
		usecase.logger.Error("AccountSummaryInquiryUseCase.Execute()", "", "res.StatusCode", "Error", err)
		errorresult = errors.New("0906|Customer not found.") // TODO: change the error message later

		return output, errorresult
	}

	if res.StatusCode != http.StatusOK {
		err = fmt.Errorf("Failed to call API, status code: %d", res.StatusCode)
		usecase.logger.Error("AccountSummaryInquiryUseCase.Execute()", "", "res.StatusCode", "Error", err)
		errorresult = errors.New("0906|Customer not found.") // TODO: change the error message later

		return output, errorresult
	}

	body, _ = io.ReadAll(res.Body)

	err = json.Unmarshal(body, &output)
	if err != nil {
		usecase.logger.Error("AccountSummaryInquiryUseCase.Execute()", "", "json.Unmarshal()", "Error", err)
		errorresult = err

		return
	}

	if output.Success == false {
		usecase.logger.Error("AccountSummaryInquiryUseCase.Execute()", "", "output.Success", "Error", err)
		errorresult = errors.New(output.Error)

		return output, errorresult
	}

	return output, nil
}
