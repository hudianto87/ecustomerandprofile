package riskprofileexternalapi

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	riskprofileinfrastructureutilities "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/utilities"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func SearchCustomerSIDFailedWithFilter(payload riskprofilemodel.CustomerSIDFailedRequest) (response riskprofilemodel.CustomerSIDFailedResponse, isSuccess bool, errMsg string, statusCode int) {
	fmt.Println("========== Start Search Customer SID Failed With Filter ==========")
	start := time.Now()
	var fullUrl string
	defer func() {
		elapsed := time.Since(start)
		fmt.Printf("finish search customer sid failed with filter (elapsed: %v)\n", elapsed)
	}()

	if payload.Filter != "" {
		fullUrl = fmt.Sprintf("%s/v2/customersidfailed?%s", infrastructureconfiguration.UrlCustomerServApi, payload.Filter)
	} else {
		fullUrl = fmt.Sprintf("%s/v2/customersidfailed", infrastructureconfiguration.UrlCustomerServApi)
	}

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodGet, fullUrl, payload.Audit, nil, false, "")

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		fmt.Println("unexpected error", errMsg)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.CustomerSIDFailedResponse]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var customerFailedData riskprofilemodel.CustomerSIDFailedResponse
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response marshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	err = json.Unmarshal(dataBytes, &customerFailedData)
	if err != nil {
		fmt.Println("err base response unmarshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	baseResponse.Data = &customerFailedData

	fmt.Println("========== Finish Search Customer SID Failed With Filter ==========")

	return customerFailedData, true, "", http.StatusOK
}
