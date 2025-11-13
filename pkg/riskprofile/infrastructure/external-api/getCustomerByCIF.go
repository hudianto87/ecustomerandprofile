package riskprofileexternalapi

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

func FindByCIF(payload riskprofilemodel.GetByCIFRequest) (response riskprofilemodel.ResponseCustomerCif, isSuccess bool, errMsg string, statusCode int) {
	fmt.Println("========== Start GetCustomer By CIF ==========")
	url := fmt.Sprintf("%s/%s/%s", infrastructureconfiguration.UrlCustomerServApi, "v2/customers/cif", payload.CIF)
	slog.Info("prepare to hit api",
		"url", url,
		"method", http.MethodGet)

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodGet, url, payload.Audit, nil, false, "")

	//if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
	//	return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	//}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.ResponseCustomerCif]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var customerData riskprofilemodel.ResponseCustomerCif
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response marshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	err = json.Unmarshal(dataBytes, &customerData)
	if err != nil {
		fmt.Println("err base response unmarshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	baseResponse.Data = &customerData

	if !baseResponse.Success || baseResponse.Error != "" {
		slog.Info("not success")
		if baseResponse.Error == "No data found" {
			return response, false, fmt.Sprintf("0906|customer %s", baseResponse.Error), http.StatusNotFound
		}
		return response, false, fmt.Sprintf("%scustomer %s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusInternalServerError
	}

	slog.Info("success")
	fmt.Println("========== Finish GetCustomer By CIF ==========")

	return customerData, true, "", http.StatusOK
}
