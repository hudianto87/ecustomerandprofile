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

func SearchOutstandingFifo(payload riskprofilemodel.SearchOutstandingFifoRequest) (response riskprofilemodel.FifoReturn, errMsg string, statusCode int) {
	fmt.Println("========== Start Search Outstanding Fifo ==========")
	url := fmt.Sprintf("%s/%s", infrastructureconfiguration.PortofolioServiceRootURL, "v1/outstandingfifos")

	currentDate := time.Now().Format("2006-01-02")
	queryParams := fmt.Sprintf("?filter=outstanding_position:%s:equals|customer_id:%s:equals", currentDate, payload.CustomerID)

	fullUrl := url + queryParams

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodGet, fullUrl, payload.Audit, nil, false, "")

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.FifoReturn]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var outstandingFifoData riskprofilemodel.FifoReturn
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response marshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	err = json.Unmarshal(dataBytes, &outstandingFifoData)
	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	baseResponse.Data = &outstandingFifoData

	fmt.Println("========== Finish Search Outstanding Fifo ==========")

	return outstandingFifoData, "", http.StatusOK
}
