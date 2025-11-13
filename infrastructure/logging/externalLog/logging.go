package infrastructureexternallog

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureexternallogrequest "E-CustomerAndProfile-Service/infrastructure/logging/externalLog/request"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	"encoding/json"
	"fmt"
	"net/http"
)

func InsertLogExternal(payload infrastructureexternallogrequest.ExternalLogInputRequest) {
	fmt.Printf("\n========== Start Insert External Log for service %s ==========\n", payload.PayloadBody.ServiceName)
	url := fmt.Sprintf("%s/external-log", infrastructureconfiguration.ExternalLogUrl)

	byteResponseAPI, _, _, _ := infrastructureutilities.CallAPI(http.MethodPost, url, payload.Audit, payload.PayloadBody, false, "")

	var baseResponse infrastructureutilities.BaseResponseApi[any]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("error base response unmarshal external log : ", err)
	}

	if !baseResponse.Success {
		fmt.Printf("\nhttp status is %t instead of 200 with message %s \n", baseResponse.Success, baseResponse.Error)
	}

	fmt.Printf("========== Finish Insert External Log for service %s ==========\n", payload.PayloadBody.ServiceName)
}
