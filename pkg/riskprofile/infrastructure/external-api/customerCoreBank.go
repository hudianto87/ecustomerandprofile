package riskprofileexternalapi

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	riskprofileinfrastructureutilities "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/utilities"
	"encoding/json"
	"fmt"
	"net/http"
)

func GetCustomerCoreBankByCIF(payload riskprofilemodel.CustomerCoreBankRequest) (response riskprofilemodel.CustomerCoreBankResponse, errMsg string, statusCode int) {
	fmt.Println("========== Start Customer Core Bank By CIF ==========")
	url := fmt.Sprintf("%s/Customer", infrastructureconfiguration.UrlCorebankServApi)

	requestBody := riskprofilemodel.CustomerCoreBankBodyRequest{
		CIF:        payload.CIF,
		TenantCode: infrastructureconfiguration.TenantCode,
	}

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodPost, url, payload.Audit, requestBody, false, "")

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.CustomerCoreBankResponse]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var customerCoreBankData riskprofilemodel.CustomerCoreBankResponse
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response marshal", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	err = json.Unmarshal(dataBytes, &customerCoreBankData)
	if err != nil {
		fmt.Println("err base response unmarshal", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	baseResponse.Data = &customerCoreBankData

	if baseResponse.Error != "" {
		if baseResponse.Error == "Not Found" {
			return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusNotFound
		}

		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusInternalServerError
	}
	fmt.Println("========== Finish Customer Core Bank By CIF ==========")

	return customerCoreBankData, "", http.StatusOK
}
