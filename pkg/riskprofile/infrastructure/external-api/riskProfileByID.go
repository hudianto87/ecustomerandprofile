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

func GetRiskProfileByID(payload riskprofilemodel.CustomerRiskProfileRequest) (response riskprofilemodel.RiskProfileResponseData, errMsg string, statusCode int) {
	fmt.Println("========== Start Get Customer Risk Profile By ID ==========")
	url := fmt.Sprintf("%s/v2/riskprofiles/%s", infrastructureconfiguration.DataMasterRootURL, payload.RiskProfileID)

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodGet, url, payload.Audit, nil, false, "")

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.RiskProfileResponseData]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var riskProfileData riskprofilemodel.RiskProfileResponseData
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response marshal", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	err = json.Unmarshal(dataBytes, &riskProfileData)
	if err != nil {
		fmt.Println("err base response unmarshal", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	baseResponse.Data = &riskProfileData

	fmt.Println("========== Finish Get Customer Risk Profile By ID ==========")

	return riskProfileData, "", http.StatusOK
}
