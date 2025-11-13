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

func AccountRegisterBankAccount(payload riskprofilemodel.AccountRegisterRequest) (response riskprofilemodel.AccountRegisterResponse, isSuccess bool, errMsg string, statusCode int) {
	fmt.Println("========== Start Account Register Core Bank ==========")
	url := fmt.Sprintf("%s/Account", infrastructureconfiguration.AccountRegisterServiceRootURL)

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodPost, url, payload.Audit, payload.PayloadBody, true, "")

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		fmt.Println("is error if ", errMsg)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var responseAccRegister riskprofilemodel.AccountRegisterResponse
	err := json.Unmarshal(byteResponseAPI, &responseAccRegister)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	fmt.Println("========== Finish Account Register Core Bank ==========")
	return responseAccRegister, true, "", http.StatusOK
}
