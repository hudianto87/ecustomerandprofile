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

func GetAllOrdersWithFilter(payload riskprofilemodel.OrdersRequest) (response riskprofilemodel.OrdersResponse, errMsg string, statusCode int) {
	fmt.Println("========== Start Get All Orders with Filter ==========")

	url := fmt.Sprintf(`%s/orders?filter=cif_no:%s:equals|order_type_id:3:equals|asset_sub_class_id:CB:equals|sort:order_date:desc`, infrastructureconfiguration.OrderServiceRootURL, payload.CIF)

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodGet, url,
		payload.Audit, nil, true, "")

	if riskprofileinfrastructureutilities.IsError(isSuccess, errMsg) {
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.OrdersResponse]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	var ordersData riskprofilemodel.OrdersResponse
	dataBytes, err := json.Marshal(baseResponse)

	if err != nil {
		fmt.Println("err base response marshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	err = json.Unmarshal(dataBytes, &ordersData)
	if err != nil {
		fmt.Println("err base response unmarshal: ", err)
		return response, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, errMsg), statusCode
	}

	baseResponse.Data = &ordersData
	fmt.Println("========== Finish Get All Orders with Filter ==========")

	return ordersData, "", http.StatusOK
}
