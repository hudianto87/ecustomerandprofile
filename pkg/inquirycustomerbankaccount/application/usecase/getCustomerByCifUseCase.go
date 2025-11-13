package v2inquirycustomerbankaccountapplicationusecase

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	v2inquirycustomerbankaccountapplicationmodel "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/model"
	v2inquirycustomerbankaccountapplicationresponse "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/response"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type GetCustomerByCifUseCase struct {
	logger applicationservice.ILogger
}

func NewGetCustomerByCifUseCase(
	logger applicationservice.ILogger,
) *GetCustomerByCifUseCase {
	return &GetCustomerByCifUseCase{logger: logger}
}

func (usecase *GetCustomerByCifUseCase) Execute(
	ctx context.Context,
	cif string,
	input v2inquirycustomerbankaccountapplicationmodel.GetCustomerByCifUseCaseInput,
) (
	output v2inquirycustomerbankaccountapplicationresponse.ApiResponseInsert[v2inquirycustomerbankaccountapplicationmodel.GetCustomerByCifUseCaseOutput],
	errorresult error,
) {
	url := infrastructureconfiguration.UrlCustomerServApi + "customers/cif/" + input.Cif
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		usecase.logger.Error("GetCustomerByCifUseCase.Execute()", "", "http.NewRequest()", "Error", err)
		errorresult = err
		return
	}
	req.Header.Add("Accept", "application/json")
	req.Header.Add("X-SSO-UserName", input.AuditInfo.UserName)
	req.Header.Add("X-SSO-TenantCode", input.AuditInfo.TenantCode)
	req.Header.Add("X-Real-IP", input.AuditInfo.RealIp)

	res, err := client.Do(req)
	if err != nil {
		usecase.logger.Error("GetCustomerByCifUseCase.Execute()", "", "client.Do()", "Error", err)
		errorresult = err

		return
	}

	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)

	err = json.Unmarshal(body, &output)
	if err != nil {
		usecase.logger.Error("GetCustomerByCifUseCase.Execute()", "", "json.Unmarshal()", "Error", err)
		errorresult = err
		return
	}

	if output.Success == false {
		usecase.logger.Error("AccountSummaryInquiryUseCase.Execute()", "", "res.StatusCode", "Error", err)
		errorresult = errors.New(output.Error)

		return output, errorresult
	}

	return output, nil
}
