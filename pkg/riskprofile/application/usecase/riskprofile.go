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
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

func GetAccNumberByAccType(accounts []riskprofilemodel.CustomerAccount) (string, string, string, string) {
	var SIDMF, SIDFUA, SIDCORP, SIDGOV string
	for _, account := range accounts {
		switch account.AccountTypeID {
		case riskprofilemodel.AccountTypeSIDMF:
			SIDMF = account.AccountNumber
			break
		case riskprofilemodel.AccountTypeSIDFUA:
			SIDFUA = account.AccountNumber
			break
		case riskprofilemodel.AccountTypeSIDCORP:
			SIDCORP = account.AccountNumber
			break
		case riskprofilemodel.AccountTypeSIDGOV:
			SIDGOV = account.AccountNumber
			break
		}
	}

	return SIDMF, SIDFUA, SIDCORP, SIDGOV
}

func IsSubRegistryAccExist(accounts []riskprofilemodel.CustomerAccount) bool {
	for _, account := range accounts {
		if account.AccountTypeID == riskprofilemodel.AccountTypeSubRegistry {
			return true
		}
	}

	return false
}

func GetMonthDifference(from, to time.Time) int {
	yearDiff := to.Year() - from.Year()
	monthDiff := int(to.Month()) - int(from.Month())

	totalMonthDiff := yearDiff*12 + monthDiff
	return int(math.Abs(float64(totalMonthDiff)))
}

func CIMBSubRegistryExp(audit applicationmodel.AuditInfo, cif, customerID string, isSubRegistryExist bool, orders riskprofilemodel.OrdersResponse) (statusCode int, errMsg, response string) {
	var (
		outstandingFifo riskprofilemodel.FifoReturn
		msg1            string
		code1           int
	)

	start := time.Now()
	outstandingFifo, msg1, code1 = riskprofileexternalapi.SearchOutstandingFifo(
		riskprofilemodel.SearchOutstandingFifoRequest{
			CustomerID: customerID,
			Audit:      audit,
		})
	slog.Info("SearchOutstandingFifo done", "elapsed", time.Since(start))

	if code1 != http.StatusOK {
		return code1, msg1, response
	}

	if len(orders.List) > 9 {
		parseOrderDate, _ := time.Parse(time.RFC3339, orders.List[0].OrderDate)
		//if err != nil {
		//	return code2, msg2, response
		//}

		diffMonths := GetMonthDifference(time.Now(), parseOrderDate)
		if len(outstandingFifo.List) == 0 && diffMonths > 6 && isSubRegistryExist {
			return http.StatusOK, "", "0"
		}
	}

	return http.StatusOK, "", "1"

}

func CIMBRiskCategoryCode(riskProfileID, riskProfileName string, audit applicationmodel.AuditInfo) (statusCode int, errMsg, response string) {
	start := time.Now()
	riskProfileDatas, errMsg, statusCode := riskprofileexternalapi.GetRiskProfileByID(riskprofilemodel.CustomerRiskProfileRequest{
		RiskProfileID: riskProfileID,
		Audit:         audit,
	})
	slog.Info("GetRiskProfileByID done", "elapsed", time.Since(start))

	if statusCode != http.StatusOK {
		return statusCode, errMsg, response
	}

	var responseData string
	for _, riskProfile := range riskProfileDatas.RiskProfiles {
		if riskProfile.Name == riskProfileName {
			responseData = strconv.Itoa(riskProfile.Level)
		}
	}

	return http.StatusOK, "", responseData
}

func ProcessGetProfileBaseData(
	audit applicationmodel.AuditInfo,
	customerID, cif string,
	accounts []riskprofilemodel.CustomerAccount,
	riskProfile *riskprofilemodel.CustomerRiskProfile,
	orders riskprofilemodel.OrdersResponse,
) (response riskprofileresponse.ResponseBase, err error) {
	responseBase := riskprofileresponse.ResponseBase{}
	SIDMF, SIDFUA, SIDCORP, SIDGOV := GetAccNumberByAccType(accounts)

	responseBase.ClientDt = time.Now().Format("2006-01-02 15:04:05")
	responseBase.CustPermId = cif

	if riskProfile != nil {
		parseRiskProfileExpDate, err := time.Parse(time.RFC3339, riskProfile.ExpiredDate)

		if err != nil {
			return response, err
		}

		statusCode, errMsg, riskCategoryCode := CIMBRiskCategoryCode(riskProfile.GroupNameProfileID, riskProfile.Profile, audit)

		if statusCode != http.StatusOK {
			return response, fmt.Errorf("%s", errMsg)
		}

		responseBase.CIMBRiskCategoryCode = riskCategoryCode
		responseBase.Name = riskProfile.Profile
		responseBase.CIMBRiskProfileExpDt = parseRiskProfileExpDate.Format("2006-01-02")
	}
	responseBase.CIMBSID = SIDMF
	responseBase.CIMBIFUA = SIDFUA
	responseBase.CIMBSIDCorp = SIDCORP
	responseBase.CIMBSIDGov = SIDGOV

	isSubRegistryExist := IsSubRegistryAccExist(accounts)
	code, msg, CIMBSubRegistryExpData := CIMBSubRegistryExp(audit, customerID, cif, isSubRegistryExist, orders)

	if code != http.StatusOK {
		return response, fmt.Errorf("%s", msg)
	}
	responseBase.CIMBSubRegistryExp = CIMBSubRegistryExpData

	return responseBase, nil
}

func GetSIDRequestedStatus(SIDRequested string, accounts []riskprofilemodel.CustomerAccount) bool {
	for _, account := range accounts {
		if SIDRequested == riskprofilemodel.SIDRequestedMF && account.AccountTypeID == riskprofilemodel.AccountTypeSIDMF && account.IsRequest {
			return false
		} else if SIDRequested == riskprofilemodel.SIDRequestedGOV && account.AccountTypeID == riskprofilemodel.AccountTypeSIDGOV && account.IsRequest {
			return false
		} else if SIDRequested == riskprofilemodel.SIDRequestedCORP && account.AccountTypeID == riskprofilemodel.AccountTypeSIDCORP && account.IsRequest {
			return false
		}
	}

	return true
}

func GetSIDRequestStatusBySID(requestFor string, sidRequested string, accounts []riskprofilemodel.CustomerAccount, SIDCustomerFailedResponse riskprofilemodel.CustomerSIDFailedResponse) string {
	for _, account := range accounts {
		if status := evaluateSIDStatus(account, requestFor, sidRequested, SIDCustomerFailedResponse); status != "" {
			return status
		}
	}
	return ""
}

func evaluateSIDStatus(account riskprofilemodel.CustomerAccount, requestFor string, sidRequested string, SIDCustomerFailedResponse riskprofilemodel.CustomerSIDFailedResponse) string {
	switch requestFor {
	case "MF":
		return determineStatus(account, sidRequested, SIDCustomerFailedResponse, "1", "")
	case "CORP":
		return determineStatus(account, sidRequested, SIDCustomerFailedResponse, "5", "SC")
	case "GOV":
		return determineStatus(account, sidRequested, SIDCustomerFailedResponse, "3", "SG")
	}
	return ""
}

func determineStatus(account riskprofilemodel.CustomerAccount, sidRequested string, SIDCustomerFailedResponse riskprofilemodel.CustomerSIDFailedResponse, accountTypeID, validSIDRequested string) string {
	if !isValidAccountType(account.AccountTypeID, accountTypeID) || !account.IsRequest {
		return ""
	}

	if isInvalidData(account, sidRequested, validSIDRequested) {
		return "INVALIDDATA"
	}
	if isInProcess(account, sidRequested, validSIDRequested) {
		return "INPROCESS"
	}
	if isIncomplete(account, sidRequested, validSIDRequested, SIDCustomerFailedResponse) {
		return "INCOMPLETE"
	}
	if isSuccess(account, sidRequested, validSIDRequested) {
		return "SUCCESS"
	}

	return ""
}

func isValidAccountType(accountTypeID, expectedType string) bool {
	return accountTypeID == expectedType
}

func isInvalidData(account riskprofilemodel.CustomerAccount, sidRequested, validSIDRequested string) bool {
	return (sidRequested == validSIDRequested || sidRequested == "R") &&
		account.AccountNumber == "" &&
		account.RegisterDate != nil &&
		account.Remarks != ""
}

func isInProcess(account riskprofilemodel.CustomerAccount, sidRequested, validSIDRequested string) bool {
	return (sidRequested == validSIDRequested || sidRequested == "R") &&
		account.AccountNumber == "" &&
		account.RegisterDate != nil &&
		account.Remarks == ""
}

func isIncomplete(account riskprofilemodel.CustomerAccount, sidRequested, validSIDRequested string, SIDCustomerFailedResponse riskprofilemodel.CustomerSIDFailedResponse) bool {
	return (sidRequested == validSIDRequested || sidRequested == "R") &&
		account.AccountNumber == "" &&
		account.RegisterDate != nil &&
		len(SIDCustomerFailedResponse.List) > 0 &&
		account.Remarks != ""
}

func isSuccess(account riskprofilemodel.CustomerAccount, sidRequested, validSIDRequested string) bool {
	return (sidRequested == validSIDRequested || sidRequested == "R") &&
		account.AccountNumber != "" &&
		account.RegisterDate != nil
}

func filterFailedSIDString(cif, sidRequested string) string {
	return fmt.Sprintf("filter=cif:%s:equals|request_type:%s:equals", cif, sidRequested)
}

func getFailDescription(sidFailedList []riskprofilemodel.CustomerSIDFailedData) string {
	return sidFailedList[0].FailDescription
}

func getAccountTypeID(responseFor string) string {
	switch responseFor {
	case "MF":
		return "1"
	case "CORP":
		return "5"
	case "GOV":
		return "3"
	default:
		return ""
	}
}

func GetSIDResponse(responseFor string, accounts []riskprofilemodel.CustomerAccount, sidFailedList []riskprofilemodel.CustomerSIDFailedData) string {
	for _, account := range accounts {
		if account.AccountTypeID == getAccountTypeID(responseFor) && account.AccountNumber == "" {
			if account.Remarks != "" {
				return account.Remarks
			}
			if len(sidFailedList) > 0 {
				return getFailDescription(sidFailedList)
			}
		}
	}
	return ""
}

func hasInvestment(accounts []riskprofilemodel.CustomerAccount, type1, type2 string) bool {
	hasType1 := false
	hasType2 := false

	for _, account := range accounts {
		if account.AccountTypeID == type1 && account.AccountNumber != "" {
			hasType1 = true
		}
		if account.AccountTypeID == type2 && account.AccountNumber != "" {
			hasType2 = true
		}
		if hasType1 && hasType2 {
			return true
		}
	}

	return false
}

func GetIsInvestment(investmentFor string, accounts []riskprofilemodel.CustomerAccount) bool {
	switch investmentFor {
	case "MF":
		return hasInvestment(accounts, riskprofilemodel.AccountTypeSIDMF, riskprofilemodel.AccountTypeSIDFUA)
	case "CORP":
		return hasInvestment(accounts, riskprofilemodel.AccountTypeSIDCORP, riskprofilemodel.AccountTypeSubRegistry)
	default:
		return false
	}
}

//func ProcessGetProfileData(customer riskprofilemodel.ResponseCustomerCif, audit applicationmodel.AuditInfo, cif, sidRequested string, orders riskprofilemodel.OrdersResponse) (response riskprofileresponse.ResponseNonSFT, errMsg string, statusCode int) {
//	var (
//		riskProfileBaseResponse   riskprofileresponse.ResponseBase
//		customerSIDFailedResponse riskprofilemodel.CustomerSIDFailedResponse
//		isSuccess                 bool
//		msg                       string
//		code                      int
//		err                       error
//		wg                        sync.WaitGroup
//	)
//
//	wg.Add(2)
//
//	go func() {
//		defer wg.Done()
//		riskProfileBaseResponse, err = ProcessGetProfileBaseData(audit, customer.ID, cif, *customer.CustomerAccount, customer.CustomerRiskProfile, orders)
//	}()
//
//	go func() {
//		defer wg.Done()
//		start := time.Now()
//		filter := fmt.Sprintf("filter=cif:%s:equals", cif)
//		customerSIDFailedResponse, isSuccess, msg, code = riskprofileexternalapi.SearchCustomerSIDFailedWithFilter(
//			riskprofilemodel.CustomerSIDFailedRequest{
//				Filter: filter,
//				Audit:  audit,
//			})
//		slog.Info("SearchCustomerSIDFailedWithFilter done", "elapsed", time.Since(start))
//	}()
//
//	wg.Wait()
//
//	if err != nil {
//		return response, err.Error(), http.StatusBadRequest
//	}
//
//	if riskprofileinfrastructureutilities.IsError(isSuccess, msg) {
//		return response, msg, code
//	}
//
//	responseData := riskprofileresponse.ResponseNonSFT{}
//	responseData.ResponseBase = riskProfileBaseResponse
//	responseData.SIDRequestedStatus = GetSIDRequestedStatus(sidRequested, *customer.CustomerAccount)
//
//	for _, account := range *customer.CustomerAccount {
//		// flagging
//		mfdone, cbdone, gbdone := false, false, false
//		slog.Info("customer account info",
//			"account_type", account.AccountTypeID,
//			"account_remarks", account.Remarks,
//			"account_number", account.AccountNumber,
//			"account_is_request", account.IsRequest,
//			"account_register_date", account.RegisterDate,
//		)
//
//		at := account.AccountTypeID
//		if at != "1" && at != "3" && at != "5" {
//			continue
//		}
//		if !account.IsRequest {
//			switch account.AccountTypeID {
//			case "1":
//				responseData.SIDRequestStatusMF = ""
//				if account.Remarks != "" {
//					responseData.SIDResponseMF = account.Remarks
//				}
//			case "3":
//				responseData.SIDRequestStatusGOV = ""
//				if account.Remarks != "" {
//					responseData.SIDResponseGOV = account.Remarks
//				}
//			case "5":
//				responseData.SIDRequestStatusCORP = ""
//				if account.Remarks != "" {
//					responseData.SIDResponseCORP = account.Remarks
//				}
//			}
//		} else {
//			for _, v := range customerSIDFailedResponse.List {
//				slog.Info("customer sif failed response",
//					"request_type", v.RequestType,
//					"sms_type", v.SMSType,
//				)
//				if mfdone && cbdone && gbdone {
//					break
//				}
//				switch v.RequestType {
//				case "MF":
//					if mfdone {
//						continue
//					}
//					if (sidRequested == "" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks != "" &&
//						v.SMSType == 1 {
//						responseData.SIDRequestStatusMF = "INCOMPLETE"
//					} else if (sidRequested == "" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks != "" &&
//						v.SMSType == 2 {
//						responseData.SIDRequestStatusMF = "INVALID"
//					} else if (sidRequested == "" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks == "" {
//						responseData.SIDRequestStatusMF = "INPROCESS"
//					} else if (sidRequested == "" || sidRequested == "R") &&
//						account.AccountNumber != "" &&
//						account.RegisterDate != nil {
//						responseData.SIDRequestStatusMF = "SUCCESS"
//					} else {
//						responseData.SIDRequestStatusMF = ""
//					}
//					if response.SIDResponseMF == "" && v.FailDescription != "" {
//						responseData.SIDResponseMF = v.FailDescription
//					}
//					mfdone = true
//				case "CORPBOND":
//					if cbdone {
//						continue
//					}
//					if (sidRequested == "SC" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks != "" &&
//						v.SMSType == 1 {
//						responseData.SIDRequestStatusCORP = "INCOMPLETE"
//					} else if (sidRequested == "SC" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks != "" &&
//						v.SMSType == 3 {
//						responseData.SIDRequestStatusCORP = "INVALID"
//					} else if (sidRequested == "SC" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks == "" {
//						responseData.SIDRequestStatusCORP = "INPROCESS"
//					} else if (sidRequested == "SC" || sidRequested == "R") &&
//						account.AccountNumber != "" &&
//						account.RegisterDate != nil {
//						responseData.SIDRequestStatusCORP = "SUCCESS"
//					} else {
//						responseData.SIDRequestStatusCORP = ""
//					}
//					if response.SIDResponseCORP == "" && v.FailDescription != "" {
//						responseData.SIDResponseCORP = v.FailDescription
//					}
//					cbdone = true
//				case "GOVBOND":
//					if gbdone {
//						continue
//					}
//					if (sidRequested == "SG" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks != "" &&
//						v.SMSType == 1 {
//						responseData.SIDRequestStatusGOV = "INCOMPLETE"
//					} else if (sidRequested == "SG" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks != "" &&
//						v.SMSType == 3 {
//						responseData.SIDRequestStatusGOV = "INVALID"
//					} else if (sidRequested == "SG" || sidRequested == "R") &&
//						account.AccountNumber == "" &&
//						account.RegisterDate != nil &&
//						account.Remarks == "" {
//						responseData.SIDRequestStatusGOV = "INPROCESS"
//					} else if (sidRequested == "SG" || sidRequested == "R") &&
//						account.AccountNumber != "" &&
//						account.RegisterDate != nil {
//						responseData.SIDRequestStatusGOV = "SUCCESS"
//					} else {
//						responseData.SIDRequestStatusGOV = ""
//					}
//					if response.SIDResponseGOV == "" && v.FailDescription != "" {
//						responseData.SIDResponseGOV = v.FailDescription
//					}
//					gbdone = true
//				}
//			}
//		}
//	}
//
//	responseData.IsInvestmentAckMF = GetIsInvestment("MF", *customer.CustomerAccount)
//	responseData.IsInvestmentAckCorp = GetIsInvestment("CORP", *customer.CustomerAccount)
//	return responseData, "", http.StatusOK
//}

func ProcessGetProfileData(customer riskprofilemodel.ResponseCustomerCif, audit applicationmodel.AuditInfo, cif, sidRequested string, orders riskprofilemodel.OrdersResponse) (response riskprofileresponse.ResponseNonSFT, errMsg string, statusCode int) {
	responseBase := riskprofileresponse.ResponseBase{}

	responseBase.ClientDt = time.Now().Format("2006-01-02 15:04:05")
	responseBase.CustPermId = cif
	if customer.CustomerRiskProfile != nil && customer.CustomerRiskEchannel != nil {
		parseRiskProfileExpDate, err := time.Parse(time.RFC3339, customer.CustomerRiskProfile.ExpiredDate)

		if err != nil {
			return response, err.Error(), http.StatusBadRequest
		}

		responseBase.CIMBSID = customer.CustomerRiskEchannel.SID
		responseBase.CIMBIFUA = customer.CustomerRiskEchannel.IFUA
		responseBase.CIMBSIDCorp = customer.CustomerRiskEchannel.SIDCorp
		responseBase.CIMBSIDGov = customer.CustomerRiskEchannel.SIDGov
		responseBase.CIMBRiskCategoryCode = customer.CustomerRiskEchannel.RiskCategoryID
		responseBase.Name = customer.CustomerRiskEchannel.Profile
		responseBase.CIMBRiskProfileExpDt = parseRiskProfileExpDate.Format("2006-01-02")
	}

	isSubRegistryExist := IsSubRegistryAccExist(*customer.CustomerAccount)
	code, msg, CIMBSubRegistryExpData := CIMBSubRegistryExp(audit, customer.ID, cif, isSubRegistryExist, orders)

	if code != http.StatusOK {
		return response, msg, code
	}
	responseBase.CIMBSubRegistryExp = CIMBSubRegistryExpData

	responseData := riskprofileresponse.ResponseNonSFT{}
	responseData.ResponseBase = responseBase
	responseData.SIDRequestedStatus = GetSIDRequestedStatus(sidRequested, *customer.CustomerAccount)
	responseData.SIDRequestStatusMF = customer.CustomerRiskEchannel.SIDReqStatusMF
	responseData.SIDResponseMF = customer.CustomerRiskEchannel.SIDResponseMF
	responseData.SIDRequestStatusCORP = customer.CustomerRiskEchannel.SIDReqStatusCorp
	responseData.SIDResponseCORP = customer.CustomerRiskEchannel.SIDResponseCorp
	responseData.SIDRequestStatusGOV = customer.CustomerRiskEchannel.SIDReqStatusGov
	responseData.SIDResponseGOV = customer.CustomerRiskEchannel.SIDResponseGov
	responseData.IsInvestmentAckMF = customer.CustomerRiskEchannel.IsInvestmentAckMf
	responseData.IsInvestmentAckCorp = customer.CustomerRiskEchannel.IsInvestmentAckCorp
	return responseData, "", http.StatusOK
}

func ProcessGetCoreBank(
	cif string,
	audit applicationmodel.AuditInfo,
	customerId string,
	coreBankData riskprofilemodel.CustomerCoreBankResponse,
) (errCode int, errMessage string) {

	if len(coreBankData.BankAccounts) == 0 {
		fmt.Println("No Bank Accounts Found on Core Bank")
		return http.StatusOK, ""
	}

	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		firstErr  error
		firstCode int
	)

	sem := make(chan struct{}, 5)

	for _, bankAccount := range coreBankData.BankAccounts {
		sem <- struct{}{}
		wg.Add(1)

		go func(bankAccount riskprofilemodel.CustomerCoreBankAccount) {
			defer wg.Done()
			defer func() { <-sem }()

			accRegister, isSuccessReg, errMsgReg, errCodeReg :=
				riskprofileexternalapi.AccountRegisterBankAccount(riskprofilemodel.AccountRegisterRequest{
					PayloadBody: riskprofilemodel.AccountRegisterBodyRequest{
						TenantCode:  infrastructureconfiguration.TenantCode,
						Cif:         cif,
						AccountNo:   bankAccount.AccountNumber,
						ActionType:  "R",
						AccountType: bankAccount.AccountType,
					},
					Audit: audit,
				})

			if !isSuccessReg {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("error account register %v with error %s", errCodeReg, errMsgReg)
					firstCode = errCodeReg
				}
				mu.Unlock()
				return
			}

			if accRegister.IsOk {
				payload := riskprofilemodel.InsertCustomerBankAccountRequest{
					PayloadBodyRequest: riskprofilemodel.InsertCustomerBankAccountBodyRequest{
						BankId:           bankAccount.BankId,
						BankBranchId:     bankAccount.BankBranchId,
						AccountNumber:    bankAccount.AccountNumber,
						AccountName:      bankAccount.AccountName,
						AccountType:      bankAccount.AccountType,
						Currency:         bankAccount.Currency,
						JointAccountType: "",
						Status:           bankAccount.Status,
						IsPriority:       "No",
						IsCustody:        "No",
						IsTaxAmnesty:     "No",
						IsMca:            "No",
					},
					Audit:      audit,
					CustomerId: customerId,
				}

				isSuccessInsert, errMsgInsert, errCodeInsert :=
					riskprofileexternalapi.InsertCustomerBankAccount(payload)

				if !isSuccessInsert {
					mu.Lock()
					if firstErr == nil {
						firstErr = fmt.Errorf("error insert account register %v with error %s", errCodeInsert, errMsgInsert)
						firstCode = errCodeInsert
					}
					mu.Unlock()
					return
				}
			}
		}(bankAccount)
	}

	wg.Wait()

	if firstErr != nil {
		return firstCode, firstErr.Error()
	}

	return http.StatusOK, ""
}

func Execute(audit applicationmodel.AuditInfo, payload riskprofilerequest.RiskProfileRequest) (response riskprofileresponse.ResponseNonSFT, isSuccess bool, err string, errCode int) {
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

	var (
		customer     riskprofilemodel.ResponseCustomerCif
		coreBankData riskprofilemodel.CustomerCoreBankResponse

		orders      riskprofilemodel.OrdersResponse
		errMsg      string
		coreErrMsg  string
		coreErrCode int
		wg          sync.WaitGroup
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		start := time.Now()
		customer, isSuccess, errMsg, errCode = riskprofileexternalapi.FindByCIF(
			riskprofilemodel.GetByCIFRequest{
				CIF:   payload.CIF,
				Audit: audit,
			})
		slog.Info("FindByCIF done", "elapsed", time.Since(start))
	}()

	if infrastructureconfiguration.EnableCoreBankIntegration {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			coreBankData, coreErrMsg, coreErrCode = riskprofileexternalapi.GetCustomerCoreBankByCIF(
				riskprofilemodel.CustomerCoreBankRequest{
					CIF:   payload.CIF,
					Audit: audit,
				})
			slog.Info("GetCustomerCoreBankByCIF done", "elapsed", time.Since(start))
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		start := time.Now()
		orders, _, _ = riskprofileexternalapi.GetAllOrdersWithFilter(
			riskprofilemodel.OrdersRequest{
				CIF:   payload.CIF,
				Audit: audit,
			})
		slog.Info("GetAllOrdersWithFilter done", "elapsed", time.Since(start))
	}()

	wg.Wait()

	if errCode != http.StatusOK {
		slog.Info("find riskprofile by cif not ok")
		return response, false, errMsg, errCode
	}

	if infrastructureconfiguration.EnableCoreBankIntegration {
		if coreErrCode != http.StatusOK {
			fmt.Printf("error core bank %v with error %s", coreErrCode, coreErrMsg)
			return response, false, coreErrMsg, coreErrCode
		}
	}

	var responseData riskprofileresponse.ResponseNonSFT
	startGetProfile := time.Now()
	slog.Info("start process get profile data")
	responseProcessProfileData, errMsg, errCode := ProcessGetProfileData(customer, audit, payload.CIF, payload.SIDRequested, orders)
	elapsed := time.Since(startGetProfile)
	slog.Info(fmt.Sprintf("end process get profile data: %s", elapsed))

	if errCode != http.StatusOK {
		return response, false, errMsg, errCode
	}

	responseData = responseProcessProfileData

	slog.Info("corebank integration", "value", infrastructureconfiguration.EnableCoreBankIntegration)
	if infrastructureconfiguration.EnableCoreBankIntegration {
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
