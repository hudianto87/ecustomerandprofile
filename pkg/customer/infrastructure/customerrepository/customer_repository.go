package customerrepository

import (
	applicationexception "E-CustomerAndProfile-Service/application/exception"
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	customerrequest "E-CustomerAndProfile-Service/pkg/customer/application/customerrequest"
	customerresponse "E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	"E-CustomerAndProfile-Service/pkg/customer/infrastructure/utils"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"io"
	"net/http"
)

type CustomerRepository interface {
	SearchCustomerByCIF(ctx *fiber.Ctx, channelID string, CIF string) (result customerresponse.CustomerResponse, error error)
	InsertCustomer(ctx *fiber.Ctx, salesID string, channelID string, dataCustomer customerrequest.CreateCustomerInfo) (result customerresponse.CustomerResponse, error error)
	UpdateCustomer(ctx *fiber.Ctx, customerID string, channelID string, dataCustomer customerrequest.UpdateCustomerInfo) (result customerresponse.CustomerResponse, error error)
	InsertCustomerRiskAutoApprove(ctx *fiber.Ctx, channelID string, request request.InsertRiskProfileServiceRequest) (result customerresponse.CustomerRiskProfileResponse, error error)
}

type CustomerRepositoryImpl struct {
	logger applicationservice.ILogger
}

func NewCustomerRepositoryImpl(logger applicationservice.ILogger) CustomerRepository {
	return &CustomerRepositoryImpl{
		logger: logger,
	}
}

func (s *CustomerRepositoryImpl) SearchCustomerByCIF(ctx *fiber.Ctx, channelID string, CIF string) (result customerresponse.CustomerResponse, error error) {

	defer func() {
		if err := recover(); err != nil {
			s.logger.Info("CustomerRepositoryImpl.SearchCustomerByCIF()", "correlationID", "Panic Recover()", "Error", err)

			error = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	url := infrastructureconfiguration.UrlCustomerServApi + "/v2/customers/cif/" + CIF

	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		s.logger.Error("CustomerRepositoryImpl.SearchCustomerByCIF()", "correlationID", "http.NewRequest()", "Error", err)
		errorResult := fmt.Errorf("error when creating request: %v", err)
		return result, errorResult
	}

	utils.AddHeader(request.Header, channelID, ctx.IP())

	s.logger.Info("CustomerRepositoryImpl.SearchCustomerByCIF()", "correlationID", "Request", "Request", request)

	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		errorResult := fmt.Errorf("error when calling customer api: %v", err)
		return result, errorResult
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, fmt.Errorf("error when reading response body: %v", err)
	}

	s.logger.Info("CustomerRepositoryImpl.SearchCustomerByCIF()", "correlationID", "Response Status", "Status", resp.Status)

	s.logger.Info("CustomerRepositoryImpl.SearchCustomerByCIF()", "correlationID", "Response Header", "Header", resp.Header)

	s.logger.Info("CustomerRepositoryImpl.SearchCustomerByCIF()", "correlationID", "Response Body", "Body", string(bodyBytes))

	var apiResponse applicationresponse.ApiResponseBase[customerresponse.CustomerResponse]
	err = json.Unmarshal(bodyBytes, &apiResponse)
	if err != nil {
		return result, fmt.Errorf("error when unmarshalling response body: %v", err)
	}

	if apiResponse.Data != nil {
		result = *apiResponse.Data
	} else {
		return result, applicationexception.GetErrorMessage(applicationexception.CODE_0906, nil)
	}

	return result, nil
}

func (s *CustomerRepositoryImpl) InsertCustomer(ctx *fiber.Ctx, salesID string, channelID string, dataCustomer customerrequest.CreateCustomerInfo) (result customerresponse.CustomerResponse, error error) {
	s.logger.Info("CustomerRepositoryImpl.InsertCustomer()", "correlationID", "Request", "Body", dataCustomer)

	defer func() {
		if err := recover(); err != nil {
			s.logger.Info("CustomerRepositoryImpl.InsertCustomer()", "correlationID", "Panic Recover()", "Error", err)

			error = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	url := infrastructureconfiguration.UrlCustomerServApi + "/v2/customers"
	jsonData, err := json.Marshal(dataCustomer)
	if err != nil {
		return result, fmt.Errorf("error when marshalling request body: %v", err)
	}

	request, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return result, fmt.Errorf("error when creating request: %v", err)
	}

	utils.AddHeader(request.Header, channelID, ctx.IP())

	s.logger.Info("CustomerRepositoryImpl.InsertCustomer()", "correlationID", "Request", "Request", request)

	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		errorResult := fmt.Errorf("error when calling customer api: %v", err)
		return result, errorResult
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, fmt.Errorf("error when reading response body: %v", err)
	}

	s.logger.Info("CustomerRepositoryImpl.InsertCustomer()", "correlationID", "Response Status", "Status", resp.Status)

	s.logger.Info("CustomerRepositoryImpl.InsertCustomer()", "correlationID", "Response Header", "Header", resp.Header)

	s.logger.Info("CustomerRepositoryImpl.InsertCustomer()", "correlationID", "Response Body", "Body", string(bodyBytes))

	var apiResponse applicationresponse.ApiResponseBase[customerresponse.CustomerResponse]
	err = json.Unmarshal(bodyBytes, &apiResponse)
	if err != nil {
		return result, fmt.Errorf("error when unmarshalling response body: %v", err)
	}

	if apiResponse.Data != nil {
		result = *apiResponse.Data
	} else {
		return result, fmt.Errorf("Failed Insert Customer: %s", apiResponse.Error)
	}

	return result, nil
}

func (s *CustomerRepositoryImpl) UpdateCustomer(ctx *fiber.Ctx, customerID string, channelID string, dataCustomer customerrequest.UpdateCustomerInfo) (result customerresponse.CustomerResponse, error error) {
	defer func() {
		if err := recover(); err != nil {
			s.logger.Info("CustomerRepositoryImpl.UpdateCustomer()", "correlationID", "Panic Recover()", "Error", err)

			error = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	url := infrastructureconfiguration.UrlCustomerServApi + "/v2/customers/" + customerID
	jsonData, err := json.Marshal(dataCustomer)

	s.logger.Info("CustomerRepositoryImpl.UpdateCustomer()", "correlationID", "Request", "URL", url)

	s.logger.Info("CustomerRepositoryImpl.UpdateCustomer()", "correlationID", "Request", "Body", dataCustomer)

	if err != nil {
		return result, fmt.Errorf("error when marshalling request body: %v", err)
	}

	request, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return result, fmt.Errorf("error when creating request: %v", err)
	}

	utils.AddHeader(request.Header, channelID, ctx.IP())

	s.logger.Info("CustomerRepositoryImpl.UpdateCustomer()", "correlationID", "Request", "Request", request)

	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		errorResult := fmt.Errorf("error when calling customer api: %v", err)
		return result, errorResult
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, fmt.Errorf("error when reading response body: %v", err)
	}

	s.logger.Info("CustomerRepositoryImpl.UpdateCustomer()", "correlationID", "Response Status", "Status", resp.Status)

	s.logger.Info("CustomerRepositoryImpl.UpdateCustomer()", "correlationID", "Response Header", "Header", resp.Header)

	s.logger.Info("CustomerRepositoryImpl.UpdateCustomer()", "correlationID", "Response Body", "Body", string(bodyBytes))

	var apiResponse applicationresponse.ApiResponseBase[customerresponse.CustomerResponse]
	err = json.Unmarshal(bodyBytes, &apiResponse)
	if err != nil {
		return result, fmt.Errorf("error when unmarshalling update customer response body: %v", err)
	}

	if apiResponse.Data != nil {
		result = *apiResponse.Data
	} else {
		return result, fmt.Errorf("Failed Update Customer %s", apiResponse.Error)
	}

	return result, nil

}

func (s *CustomerRepositoryImpl) InsertCustomerRiskAutoApprove(ctx *fiber.Ctx, channelID string, input request.InsertRiskProfileServiceRequest) (result customerresponse.CustomerRiskProfileResponse, error error) {
	s.logger.Info("CustomerRepositoryImpl.InsertCustomerRiskAutoApprove()", "correlationID", "Request", "Body", input)

	defer func() {
		if err := recover(); err != nil {
			s.logger.Info("CustomerRepositoryImpl.InsertCustomerRiskAutoApprove()", "correlationID", "Panic Recover()", "Error", err)

			error = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	url := infrastructureconfiguration.UrlCustomerServApi + "/v2/customerriskprofiles/auto-approve"
	jsonData, err := json.Marshal(input)
	if err != nil {
		return result, fmt.Errorf("error when marshalling request body: %v", err)
	}

	request, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return result, fmt.Errorf("error when creating request: %v", err)
	}

	utils.AddHeader(request.Header, channelID, ctx.IP())

	s.logger.Info("CustomerRepositoryImpl.InsertCustomerRiskAutoApprove()", "correlationID", "Request", "Request", request)

	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		errorResult := fmt.Errorf("error when calling customer api: %v", err)
		return result, errorResult
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, fmt.Errorf("error when reading response body: %v", err)
	}

	s.logger.Info("CustomerRepositoryImpl.InsertCustomerRiskAutoApprove()", "correlationID", "Response Status", "Status", resp.Status)

	s.logger.Info("CustomerRepositoryImpl.InsertCustomerRiskAutoApprove()", "correlationID", "Response Header", "Header", resp.Header)

	s.logger.Info("CustomerRepositoryImpl.InsertCustomerRiskAutoApprove()", "correlationID", "Response Body", "Body", string(bodyBytes))

	var apiResponse applicationresponse.ApiResponseBase[customerresponse.CustomerRiskProfileResponse]
	err = json.Unmarshal(bodyBytes, &apiResponse)
	if err != nil {
		return result, fmt.Errorf("error when unmarshalling response body: %v", err)
	}

	if apiResponse.Data != nil {
		result = *apiResponse.Data
	} else {
		return result, fmt.Errorf("Failed Insert Customer Risk Profile: %s", apiResponse.Error)
	}

	return result, nil
}
