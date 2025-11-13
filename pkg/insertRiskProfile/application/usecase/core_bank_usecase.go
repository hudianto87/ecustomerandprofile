package applicationusecase

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	customerresponse "E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/repository"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/utils"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type coreBankUsecase struct{}

func NewCoreBankUsecase() repository.CoreBankRepository {
	return &coreBankUsecase{}
}

func (s *coreBankUsecase) InquiryCoreBank(ctx *fiber.Ctx, channelID string, CIF string) (result customerresponse.CustomerResponse, error error) {

	defer func() {
		if err := recover(); err != nil {
			slog.Info("CIFBankRepository.Find()", "correlationID", "Panic Recover()", "Error", err)
			error = fmt.Errorf("panic attact with reason %v ", err)
		}
	}()

	slog.Info("CIFBankRepository.Find()", "correlationID", "Find Param", "Param", CIF)

	url := infrastructureconfiguration.UrlCorebankServApi + "/Customer"
	slog.Info("CIFBankRepository.Find()", "correlationID", "Find Param", "Url", url)

	body := request.CoreBankRequest{
		CIF:        CIF,
		TenantCode: infrastructureconfiguration.TenantCode,
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return result, fmt.Errorf("error when marshalling request body: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	utils.AddHeader(req.Header, channelID, "127.0.0.1")

	if err != nil {
		slog.Error("CIFBankRepository.Find()", "correlationID", "http.NewRequest()", "Error", err)
		return result, err
	}

	response, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Error("CIFBankRepository.Find()", "correlationID", "http.DefaultClient.Do()", "Error", err)
		return result, err
	}

	defer response.Body.Close()

	responseData, err := ioutil.ReadAll(response.Body)
	if err != nil {
		slog.Error("CIFBankRepository.Find()", "correlationID", "ioutil.ReadAll()", "Error", err)
		return result, err
	}

	slog.Info("CIFBankRepository.Find()", "correlationID", "responseData", "Result", string(responseData))

	findCIFInfoResult := customerresponse.FindCIFInfoResult{}
	err = json.Unmarshal(responseData, &findCIFInfoResult)
	if err != nil {
		slog.Error("CIFBankRepository.Find()", "correlationID", "json.Unmarshal()", "Error", err)
		return result, fmt.Errorf("error when unmarshalling responseData: %v", err)
	}

	slog.Info("CIFBankRepository.Find()", "correlationID", "findCIFInfoResult", "Result", findCIFInfoResult)

	if !findCIFInfoResult.Success {
		slog.Error("CIFBankRepository.Find()", "correlationID", "findCIFInfoResult", "Error", findCIFInfoResult.Error)
		return result, errors.New(findCIFInfoResult.Error)
	}

	slog.Info("CIFBankRepository.Find()", "correlationID", "Find()", "Result", result)

	return utils.ConvertToCustomerResponse(findCIFInfoResult.Data), nil
}
