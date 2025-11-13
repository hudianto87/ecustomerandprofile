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

func InsertCustomerBankAccount(payload riskprofilemodel.InsertCustomerBankAccountRequest) (isSuccess bool, errMsg string, errCode int) {
	start := time.Now()
	url := fmt.Sprintf("%s/v2/customers/%s/bankaccount", infrastructureconfiguration.UrlCustomerServApi, payload.CustomerId)

	fmt.Printf("[INFO]  [%s] Starting InsertCustomerBankAccount | customer_id=%s | account_number=%s\n",
		start.Format(time.RFC3339), payload.CustomerId, payload.PayloadBodyRequest.AccountNumber)
	fmt.Printf("[DEBUG] [%s] Request URL: %s\n", start.Format(time.RFC3339), url)
	fmt.Printf("[DEBUG] [%s] Request Body: %+v\n", start.Format(time.RFC3339), payload.PayloadBodyRequest)

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(
		http.MethodPost,
		url,
		payload.Audit,
		payload.PayloadBodyRequest,
		false,
		"",
	)

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		fmt.Printf("[ERROR] [%s] InsertCustomerBankAccount failed | customer_id=%s | message=%s | status=%d\n",
			time.Now().Format(time.RFC3339), payload.CustomerId, errMsg, statusCode)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.InsertCustomerBankAccountResponse]
	if err := json.Unmarshal(byteResponseAPI, &baseResponse); err != nil {
		fmt.Printf("[ERROR] [%s] Failed to unmarshal base response | customer_id=%s | error=%v\n",
			time.Now().Format(time.RFC3339), payload.CustomerId, err)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	dataBytes, err := json.Marshal(baseResponse.Data)
	if err != nil {
		fmt.Printf("[ERROR] [%s] Failed to marshal nested data | customer_id=%s | error=%v\n",
			time.Now().Format(time.RFC3339), payload.CustomerId, err)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var riskProfileData riskprofilemodel.InsertCustomerBankAccountResponse
	if err := json.Unmarshal(dataBytes, &riskProfileData); err != nil {
		fmt.Printf("[ERROR] [%s] Failed to unmarshal nested data | customer_id=%s | error=%v\n",
			time.Now().Format(time.RFC3339), payload.CustomerId, err)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}
	baseResponse.Data = &riskProfileData

	if !baseResponse.Success || baseResponse.Error != "" {
		fmt.Printf("[WARN]  [%s] Core API returned error | customer_id=%s | message=%s\n",
			time.Now().Format(time.RFC3339), payload.CustomerId, baseResponse.Error)
		return false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusInternalServerError
	}

	duration := time.Since(start)
	fmt.Printf("[INFO]  [%s] Completed InsertCustomerBankAccount | customer_id=%s | account_number=%s | duration=%s\n",
		time.Now().Format(time.RFC3339), payload.CustomerId, payload.PayloadBodyRequest.AccountNumber, duration)

	return true, "", http.StatusOK
}
