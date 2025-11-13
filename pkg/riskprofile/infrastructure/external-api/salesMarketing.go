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

func GetAMarketingByID(payload riskprofilemodel.SalesMarketingRequest) (response riskprofilemodel.SalesMarketingResponse, isSuccess bool, errMsg string, statusCode int) {
	fmt.Println("========== Start Get Sales Marketing By Sales ID ==========")

	url := fmt.Sprintf("%s/v2/marketings/%s", infrastructureconfiguration.MarketingServiceRootURL, payload.SalesID)

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodGet, url, payload.Audit, nil, false, "")

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.SalesMarketingResponse]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response sales by id unmarshal: ", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var marketingSalesData riskprofilemodel.SalesMarketingResponse
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response sales by id marshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	err = json.Unmarshal(dataBytes, &marketingSalesData)
	if err != nil {
		fmt.Println("err base response sales by id unmarshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	if riskprofileinfrastructureutilities.IsError(baseResponse.Success, baseResponse.Error) {
		if baseResponse.Error == "record not found" {
			return response, false, fmt.Sprintf("%ssales marketing %s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusNotFound
		}

		return response, false, fmt.Sprintf("%ssales marketing %s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusInternalServerError
	}

	baseResponse.Data = &marketingSalesData
	fmt.Println("========== Finish Get Sales Marketing By Sales ID ==========")
	return marketingSalesData, true, "", http.StatusOK
}

func SearchMarketingSales(payload riskprofilemodel.SearchSalesMarketingRequest) (response riskprofilemodel.SearchSalesMarketingResponse, isSuccess bool, errMsg string, statusCode int) {
	fmt.Println("========== Start Get Sales Marketing By Sales Code ==========")
	url := fmt.Sprintf("%s/v2/marketings", infrastructureconfiguration.MarketingServiceRootURL)
	if payload.Filter != "" {
		url = fmt.Sprintf("%s/v2/marketings?filter=%s", infrastructureconfiguration.MarketingServiceRootURL, payload.Filter)
	}

	byteResponseAPI, isSuccess, errMsg, statusCode := infrastructureutilities.CallAPI(http.MethodGet, url, payload.Audit, nil, false, "")

	var baseResponse infrastructureutilities.BaseResponseApi[riskprofilemodel.SearchSalesMarketingResponse]
	err := json.Unmarshal(byteResponseAPI, &baseResponse)

	if err != nil {
		fmt.Println("err base response search sales marketing unmarshal: ", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	var marketingSalesData riskprofilemodel.SearchSalesMarketingResponse
	dataBytes, err := json.Marshal(baseResponse.Data)

	if err != nil {
		fmt.Println("err base response data search sales marketing marshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	err = json.Unmarshal(dataBytes, &marketingSalesData)
	if err != nil {
		fmt.Println("err base response search sales marketing unmarshal", err)
		return response, false, fmt.Sprintf("%s%s", riskprofilemodel.UNEXPECTED_ERROR, err), http.StatusInternalServerError
	}

	if baseResponse.Error != "" {
		return response, false, fmt.Sprintf("%ssales marketing code %s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusInternalServerError
	}

	baseResponse.Data = &marketingSalesData

	if len(marketingSalesData.List) == 0 {
		return response, false, fmt.Sprintf("%ssales marketing code %s", riskprofilemodel.UNEXPECTED_ERROR, baseResponse.Error), http.StatusNotFound
	}
	fmt.Println("========== Finish Get Sales Marketing By Sales Code ==========")
	return marketingSalesData, true, "", http.StatusOK
}
