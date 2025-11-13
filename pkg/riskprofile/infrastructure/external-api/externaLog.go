package riskprofileexternalapi

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	"encoding/json"
	"fmt"
	"net/http"
)

func InsertExternalLog(payload riskprofilemodel.ExternalLogRequest) {
	fmt.Printf("\n========== Start Insert External Log for service %s ==========\n", payload.PayloadBody.ObjectName)
	url := fmt.Sprintf("%s/audit", infrastructureconfiguration.ExternalLogUrl)

	byteResponseAPI, _, _, _ := infrastructureutilities.CallAPI(http.MethodPost, url, payload.Audit, payload.PayloadBody, false, "")

	var baseResponse riskprofilemodel.ExternalLogResponse
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("error base response unmarshal external log : ", err)
	}

	var externalLogData riskprofilemodel.ExternalLogResponseData
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("error base response marshal external log : ", err)
	}

	err = json.Unmarshal(dataBytes, &externalLogData)
	if err != nil {
		fmt.Println("error base response unmarshal external log : ", err)
	}

	baseResponse.Data = externalLogData

	if baseResponse.StatusCode != http.StatusOK {
		fmt.Printf("\nhttp status code is %d instead of 200 with message %s \n", baseResponse.StatusCode, baseResponse.Message)
	}
	fmt.Printf("\n========== Finish Insert External Log for service %s ==========\n", payload.PayloadBody.ObjectName)
}
