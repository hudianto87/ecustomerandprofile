package v2inquirycustomerbankaccountapplicationusecase

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	riskprofileinfrastructureutilities "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/utilities"
	"encoding/json"
	"fmt"
	"net/http"
)

func InsertCustomerBankAccount(payload riskprofilemodel.InsertCustomerBankAccountRequest) (isSuccess bool, errMsg string, errCode int) {
	fmt.Printf("\n========== Start Insert Customer Bank Account from customer_id = %s with account number = %s ==========\n", payload.CustomerId, payload.PayloadBodyRequest.AccountNumber)
	url := fmt.Sprintf("%s/v2/customers/%s/bankaccount", infrastructureconfiguration.UrlCustomerServApi, payload.CustomerId)

	fmt.Println("body insert customer bank : ", payload.PayloadBodyRequest)
	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodPost, url, payload.Audit, payload.PayloadBodyRequest, false, "")

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.InsertCustomerBankAccountResponse]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var riskProfileData riskprofilemodel.InsertCustomerBankAccountResponse
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response marshal", err)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	err = json.Unmarshal(dataBytes, &riskProfileData)
	if err != nil {
		fmt.Println("err base response unmarshal", err)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	baseResponse.Data = &riskProfileData

	if !baseResponse.Success || baseResponse.Error != "" {
		fmt.Println("error insert customer bank account: ", baseResponse.Error)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusInternalServerError
	}

	fmt.Printf("\n========== Finish Insert Customer Bank Account from customer_id = %s with account number = %s ==========\n", payload.CustomerId, payload.PayloadBodyRequest.AccountNumber)
	return true, "", http.StatusOK
}
