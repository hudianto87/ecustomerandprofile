package riskprofileusecase

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	riskprofilerequest "E-CustomerAndProfile-Service/pkg/riskprofile/application/request"
	riskprofileresponse "E-CustomerAndProfile-Service/pkg/riskprofile/application/response"
	riskprofileexternalapi "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/external-api"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

func GetAccNumberDiaspora(accounts []riskprofilemodel.CustomerAccount) string {
	var SIDDiaspora string
	for _, account := range accounts {
		if account.AccountTypeID == riskprofilemodel.AccountTypeSIDDiaspora {
			SIDDiaspora = account.AccountNumber
		}
	}

	return SIDDiaspora
}

func GetSIDRequestedStatusSFT(accounts []riskprofilemodel.CustomerAccount, isMf, isGov, isCorp, isSIDDiaspora bool, actionType string) bool {
	for _, account := range accounts {
		if isMf && account.AccountTypeID == riskprofilemodel.AccountTypeSIDMF && actionType == riskprofilemodel.CActionType {
			return false
		} else if isGov && account.AccountTypeID == riskprofilemodel.AccountTypeSIDGOV && actionType == riskprofilemodel.CActionType {
			return false
		} else if isCorp && account.AccountTypeID == riskprofilemodel.AccountTypeSIDCORP && actionType == riskprofilemodel.CActionType {
			return false
		} else if isSIDDiaspora && account.AccountTypeID == riskprofilemodel.AccountTypeSIDDiaspora && actionType == riskprofilemodel.CActionType {
			return false
		} else if actionType == riskprofilemodel.RActionType {
			return false
		}
	}

	return true
}

// 1 = True (Blocked), 0 = False (Not Blocked)
func GetSIDBlocked(accounts []riskprofilemodel.CustomerAccount) (string, string, string) {
	isMFBlocked, isGovBlocked, isCorpBlocked := "0", "0", "0"

	for _, account := range accounts {
		if account.AccountTypeID == riskprofilemodel.AccountTypeSIDMF && account.AccountStatusID == riskprofilemodel.AccountStatusBlocked {
			isMFBlocked = "1"
		} else if account.AccountTypeID == riskprofilemodel.AccountTypeSIDGOV && account.AccountStatusID == riskprofilemodel.AccountStatusBlocked {
			isGovBlocked = "1"
		} else if account.AccountTypeID == riskprofilemodel.AccountTypeSIDCORP && account.AccountStatusID == riskprofilemodel.AccountStatusBlocked {
			isCorpBlocked = "1"
		}
	}

	return isMFBlocked, isGovBlocked, isCorpBlocked
}

func convertStatEndCertification(datetime string) string {
	parsedTime, err := time.Parse(time.RFC3339, datetime)
	if err != nil {
		fmt.Println("error parsing datetime : ", err)
	}

	formattedDatetime := parsedTime.Format("2006-01-02")

	return formattedDatetime
}

func GetMarketingCertificationData(accounts []riskprofilemodel.SalesMarketingCertification, certificationType string) (string, string, string) {
	var certificationNo, certificationStart, certificationEnd string

	for _, account := range accounts {
		if account.CertificateTypeId == certificationType {
			certificationNo = account.CertificateNo
			certificationStart = convertStatEndCertification(account.CertificateStartDate)
			certificationEnd = convertStatEndCertification(account.CertificateEndDate)
		}
	}

	return certificationNo, certificationStart, certificationEnd
}

func ProcessGetProfileDataSFT(customer riskprofilemodel.ResponseCustomerCif, audit applicationmodel.AuditInfo, payload riskprofilerequest.RiskProfileSFTRequest, marketingCertification []riskprofilemodel.SalesMarketingCertification, orders riskprofilemodel.OrdersResponse) (response riskprofileresponse.ResponseSFT, errMsg string, statusCode int) {
	riskProfileBaseResponse, err := ProcessGetProfileBaseData(audit, customer.ID, payload.CIF, *customer.CustomerAccount, customer.CustomerRiskProfile, orders)

	if err != nil {
		return response, err.Error(), http.StatusBadRequest
	}

	responseData := riskprofileresponse.ResponseSFT{}
	responseData.ResponseBase = riskProfileBaseResponse
	responseData.CIMBSIDDiaspora = GetAccNumberDiaspora(*customer.CustomerAccount)
	responseData.CIMBSIDRequestedStatus = GetSIDRequestedStatusSFT(*customer.CustomerAccount, payload.IsRequestMF, payload.IsRequestGov, payload.IsRequestCorp, payload.IsRequestDiaspora, payload.ActionType)

	isMFBlocked, isGovBlocked, isCorpBlocked := GetSIDBlocked(*customer.CustomerAccount)
	responseData.IsSIDMFBlocked = isMFBlocked
	responseData.IsSIDGovBlocked = isGovBlocked
	responseData.IsSIDCorpBlocked = isCorpBlocked

	waperdNo, waperdStartDate, waperdEndDate := GetMarketingCertificationData(marketingCertification, riskprofilemodel.MarketingCertificateTypeWaperd)
	responseData.WaperdNo = waperdNo
	responseData.WaperdStartDate = waperdStartDate
	responseData.WaperdExpiredDate = waperdEndDate

	wppeNo, wppeStartDate, wppeEndDate := GetMarketingCertificationData(marketingCertification, riskprofilemodel.MarketingCertificateTypeWppe)
	responseData.WPPENo = wppeNo
	responseData.WPPEStartDate = wppeStartDate
	responseData.WPPEExpiredDate = wppeEndDate
	return responseData, "", http.StatusOK
}

func ExecuteSFT(audit applicationmodel.AuditInfo, payload riskprofilerequest.RiskProfileSFTRequest) (response riskprofileresponse.ResponseSFT, isSuccess bool, err string, errCode int) {
	slog.Info("execute find riskprofile by cif", "cif", payload.CIF)

	defer func() {
		if r := recover(); r != nil {
			slog.Info("riskprofile.Execute()", audit.CorrelationID, "Panic Recover()", "Error", r)
			errorresult := fmt.Errorf("panic attack with reason: %v", r)
			err = errorresult.Error()
			errCode = http.StatusInternalServerError
			isSuccess = false
			return
		}
	}()

	marketingSales, isSuccess, errMsg, errCode := riskprofileexternalapi.SearchMarketingSales(riskprofilemodel.SearchSalesMarketingRequest{
		Filter: fmt.Sprintf("code:%s:equals", payload.SalesCode),
		Audit:  audit,
	})

	slog.Info("finished find riskprofile by cif")

	if errCode != http.StatusOK {
		if errCode == http.StatusNotFound {
			return response, false, fmt.Sprintf("0902|Agent CIMB %s not found", payload.SalesCode), errCode
		}
		return response, false, errMsg, errCode
	}

	if marketingSales.List[0].Status != "Active" {
		return response, false, fmt.Sprintf("0963|Sales CIMB %s have resigned.", payload.SalesCode), http.StatusNotFound
	} else if marketingSales.List[0].LevelId != "4" {
		return response, false, fmt.Sprintf("0964|Sales CIMB %s not registered at sales level.", payload.SalesCode), http.StatusNotFound
	}

	marketingSalesById, isSuccess, errMsg, errCode := riskprofileexternalapi.GetAMarketingByID(riskprofilemodel.SalesMarketingRequest{
		SalesID: marketingSales.List[0].Id,
		Audit:   audit,
	})

	if errCode != http.StatusOK {
		return response, false, errMsg, errCode
	}

	var (
		customer riskprofilemodel.ResponseCustomerCif
		orders   riskprofilemodel.OrdersResponse
		wg       sync.WaitGroup
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		customer, isSuccess, errMsg, errCode = riskprofileexternalapi.FindByCIF(
			riskprofilemodel.GetByCIFRequest{
				CIF:   payload.CIF,
				Audit: audit,
			})
		slog.Info("finished find riskprofile by cif")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		orders, _, _ = riskprofileexternalapi.GetAllOrdersWithFilter(
			riskprofilemodel.OrdersRequest{
				CIF:   payload.CIF,
				Audit: audit,
			})
	}()

	wg.Wait()

	if errCode != http.StatusOK {
		return response, false, errMsg, errCode
	}

	slog.Info("start process get profile data")
	var responseData riskprofileresponse.ResponseSFT
	responseProcessProfileDataSFT, errMsg, errCode := ProcessGetProfileDataSFT(customer, audit, payload, marketingSalesById.MarketingCertification, orders)

	if errCode != http.StatusOK {
		return response, false, errMsg, errCode
	}

	responseData = responseProcessProfileDataSFT

	if infrastructureconfiguration.EnableCoreBankIntegration {
		coreBankData, coreErrMsg, coreErrCode := riskprofileexternalapi.GetCustomerCoreBankByCIF(
			riskprofilemodel.CustomerCoreBankRequest{
				CIF:   payload.CIF,
				Audit: audit,
			})

		if coreErrCode != http.StatusOK {
			fmt.Printf("error core bank %v with error %s", coreErrCode, coreErrMsg)
			return response, false, coreErrMsg, coreErrCode
		}

		if customer.BankAccount == nil {
			startGetCore := time.Now()
			slog.Info("start process get core bank")
			errCode, errMsg := ProcessGetCoreBank(payload.CIF, audit, customer.ID, coreBankData)
			elapsed := time.Since(startGetCore)
			slog.Info(fmt.Sprintf("end process get core bank: %s", elapsed))
			if errMsg != "" {
				return responseData, false, errMsg, errCode
			}
		}
	}

	return responseData, true, "", errCode
}
