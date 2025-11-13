package sbninquiryinvestorusecase

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	sbninquiryinvestormodel "E-CustomerAndProfile-Service/pkg/sbninquiryinvestor/aplication/model"
	sbninquiryinvestoreutility "E-CustomerAndProfile-Service/pkg/sbninquiryinvestor/infrastructure/utility"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
)

type SBNInquiryInvestorUseCase struct {
	logger applicationservice.ILogger
}

func NewSBNInquiryInvestorUseCase(logger applicationservice.ILogger) *SBNInquiryInvestorUseCase {
	return &SBNInquiryInvestorUseCase{logger: logger}
}

func (usecase *SBNInquiryInvestorUseCase) Execute(ctx context.Context, input sbninquiryinvestormodel.SBNInquiryInvestorInput) (output sbninquiryinvestormodel.SBNInquiryInvestorOutput, err error) {
	customer, err := usecase.getCustomerByCif(sbninquiryinvestormodel.GetCustumerByCifInput{
		AuditInfo: input.AuditInfo,
		Cif:       input.CIF,
	})
	if err != nil {
		usecase.logger.Error("SBNInquiryInvestorUseCase.Execute()", input.AuditInfo.CorrelationID, "handler.getCustumerByCif.Execute()", "Error", err)
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, err
	}

	bffCustomerParameter, err := usecase.getParameterBff(sbninquiryinvestormodel.GetParameterBFFInput{
		AuditInfo: input.AuditInfo,
		PageName:  "customer",
	})
	if err != nil {
		usecase.logger.Error("SBNInquiryInvestorUseCase.Execute()", input.AuditInfo.CorrelationID, "handler.getParameterBff.Execute()", "Error", err)
	}

	var (
		SBNSettings       []sbninquiryinvestormodel.Detail
		Gender            []sbninquiryinvestormodel.Detail
		SibsJob           []sbninquiryinvestormodel.Detail
		MappingKotaDepkeu []sbninquiryinvestormodel.Detail
		Province          []sbninquiryinvestormodel.Detail
		City              []sbninquiryinvestormodel.Detail
	)

	for _, bff := range bffCustomerParameter {
		switch bff.ReferenceGroupName {
		case "SBN SETTING":
			SBNSettings = bff.Details
		case "Gender":
			Gender = bff.Details
		case "Sibs Job":
			SibsJob = bff.Details
		case "Mapping Kota Depkeu":
			MappingKotaDepkeu = bff.Details
		case "Province":
			Province = bff.Details
		case "City":
			City = bff.Details
		}
	}

	var bankName, kodeBank, participantCode, participantName, subregCode, subRegistry string
	for _, details := range SBNSettings {
		if details.Display == "Bank" {
			bankName = details.Value
		}
		if details.Display == "KodeBank" {
			kodeBank = details.Value
		}
		if details.Display == "KodePartisipan" {
			participantCode = details.Value
		}
		if details.Display == "Partisipan" {
			participantName = details.Value
		}
		if details.Display == "KodeSubRegistry" {
			subregCode = details.Value
		}
		if details.Display == "SubRegistry" {
			subRegistry = details.Value
		}
	}

	validatedAccount, err := usecase.validateCustomerAccount(input.AuditInfo, customer, participantCode, participantName, subregCode, subRegistry)
	if err != nil {
		return validatedAccount, err
	}

	output = validatedAccount

	if len(customer.Identitys) > 0 {
		for _, identity := range customer.Identitys {
			if identity.IdentityTypeID == "KTP" && identity.Status == "Active" {
				output.IDNumber = identity.IdentityNo
			}
		}
	}

	if output.IDNumber == "" {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | ID Number not found")
	}

	if len(SBNSettings) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | SBN reference setting not found.")
	}

	if len(Gender) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | Gender reference not found.")
	}

	if len(SibsJob) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | Sibs Job reference not found.")
	}

	if len(MappingKotaDepkeu) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | Mapping Kota Depkeu reference not found.")
	}

	if len(Province) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | Province reference not found.")
	}

	if len(City) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | City reference not found.")
	}

	if customer.CustomerTypeID != "I" {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Customer not found.")
	}
	if customer.NationalityID != "ID" {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Customer is not Indonesian.")
	}

	address := sbninquiryinvestormodel.Correspondences{}
	for _, v := range customer.Correspondences {
		if v.AddressTypeID == "2" && v.Primary {
			output.Address = v.Address
			output.Email = v.Email
			output.Phone = &v.Phone

			address = v
		}
	}
	if output.Address == "" {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Address not found.")
	}
	if output.Email == "" {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Email not found.")
	}

	//address.ProvinceID = "31.74.01" // for testing purpose
	if address.ProvinceID == "" {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Province ID not found.")
	}

	parts := strings.Split(address.ProvinceID, ".")

	// Province: first part (e.g. "31")
	provinceID := parts[0]
	for _, v := range Province {
		if v.Value == provinceID {
			output.Province = &v.Display
			output.ProvinceCode = v.AltValue1
			break
		}
	}

	// City: first two parts (e.g. "31.74")
	if len(parts) >= 2 {
		cityID := parts[0] + "." + parts[1]
		for _, v := range City {
			if v.Value == cityID {
				output.City = &v.Display
				break
			}
		}

		foundMapping := false
		for _, v := range MappingKotaDepkeu {
			if v.Value == cityID {
				output.CityCode = v.AltValue1
				foundMapping = true
				break
			}
		}

		if !foundMapping {
			return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|City code mapping not found.")
		}
	}

	for _, gender := range Gender {
		if customer.Gender == gender.Value {
			output.GenderCode = gender.AltValue2
			output.Gender = &gender.Display
		}
	}

	if output.Gender == nil {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Gender not found.")
	}

	for _, sibs := range SibsJob {
		if customer.Occupation.SibsJobId == sibs.Value {
			output.OccupationCode = sibs.AltValue1
			output.Occupation = &sibs.Display
		}
	}

	if address.MobilePhone1 != "" {
		output.Mobile = address.MobilePhone1
	} else {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Mobile Phone not found.")
	}

	if customer.DateOfBirth != "" {
		output.BirthDate = customer.DateOfBirth
	} else {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Birth Date not found.")
	}

	if customer.PlaceOfBirth != "" {
		output.BirthPlace = customer.PlaceOfBirth
	} else {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Birth Place not found.")
	}

	validatedBankAccount, err := usecase.validateCustomerBankAccount(customer, kodeBank, bankName)
	if err != nil {
		return validatedBankAccount, err
	}

	output.InvestorBankAccounts = validatedBankAccount.InvestorBankAccounts

	return output, nil
}

func (usecase *SBNInquiryInvestorUseCase) validateCustomerAccount(auditInfo applicationmodel.AuditInfo, customer sbninquiryinvestormodel.GetCustumerByCifOutput, participantCode string, participantName string, subregCode string, subRegistry string) (output sbninquiryinvestormodel.SBNInquiryInvestorOutput, err error) {
	getKeyConfigOutput, err := usecase.getDetailConfig(sbninquiryinvestormodel.GetConfigDetailInput{
		AuditInfo: auditInfo,
		Key:       "UI.Transaction.Validate.SIDBond",
	})
	if err != nil {
		usecase.logger.Error("SBNInquiryInvestorUseCase.validateCustomerAccount()", auditInfo.CorrelationID, "handler.getDetailConfig.Execute()", "Error", err)
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, err
	}

	var investorSubRegistry []sbninquiryinvestormodel.InvestorSubRegistry
	for _, v := range customer.CustomerAccounts {
		if v.AccountTypeID == "3" {
			output.SID = v.AccountNumber
			output.Name = customer.FullName
			if getKeyConfigOutput.Value == "1" {
				if v.AccountStatusID == "BLOCKED" {
					return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0958 | SID BOND is Blocked")
				}
			}
		}
		var investorSubRegistryData sbninquiryinvestormodel.InvestorSubRegistry
		if v.AccountTypeID == "4" {
			investorSubRegistryData.ParticipantCode = participantCode
			investorSubRegistryData.ParticipantName = participantName
			investorSubRegistryData.SubRegCode = subregCode
			investorSubRegistryData.SubReg = subRegistry
			investorSubRegistryData.SubRegAccountName = customer.FullName
			investorSubRegistryData.SubRegAccountNo = v.AccountNumber
			investorSubRegistry = append(investorSubRegistry, investorSubRegistryData)
		}
	}

	if output.SID == "" {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952|Customer doesn't have SID yet.")
	}

	if len(investorSubRegistry) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | AID No Missing")
	}

	output.InvestorSubRegistries = investorSubRegistry

	return output, nil
}

func (usecase *SBNInquiryInvestorUseCase) validateCustomerBankAccount(customer sbninquiryinvestormodel.GetCustumerByCifOutput, kodeBank string, bankName string) (output sbninquiryinvestormodel.SBNInquiryInvestorOutput, err error) {
	if len(customer.BankAccounts) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | Bank Account Not Found.")
	}

	// Filter only IDR accounts
	var idrBanks []sbninquiryinvestormodel.BankAccount
	for _, bank := range customer.BankAccounts {
		if strings.EqualFold(bank.Currency, "IDR") {
			idrBanks = append(idrBanks, bank)
		}
	}

	// Sort customer bank accounts by IsPriority ("Yes" first)
	sort.SliceStable(idrBanks, func(i, j int) bool {
		isPriorityI := strings.EqualFold(idrBanks[i].IsPriority, "Yes")
		isPriorityJ := strings.EqualFold(idrBanks[j].IsPriority, "Yes")
		return isPriorityI && !isPriorityJ
	})

	// Now map to investorBankAccount model (output)
	var investorBankAccount []sbninquiryinvestormodel.InvestorBankAccount
	for _, bank := range idrBanks {
		investorBankAccount = append(investorBankAccount, sbninquiryinvestormodel.InvestorBankAccount{
			BankCode:    kodeBank,
			Bank:        bankName,
			AccountNo:   bank.AccountNumber,
			AccountName: bank.AccountName,
		})
	}

	if len(investorBankAccount) == 0 {
		return sbninquiryinvestormodel.SBNInquiryInvestorOutput{}, fmt.Errorf("0952 | Bank Account Not Found.")
	}
	output.InvestorBankAccounts = investorBankAccount

	return output, nil
}

func (usecase *SBNInquiryInvestorUseCase) getDetailConfig(input sbninquiryinvestormodel.GetConfigDetailInput) (output sbninquiryinvestormodel.GetConfigDetailOutput, err error) {
	uri := infrastructureconfiguration.ParameterRootURL + "/v2/configs/key/" + input.Key

	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, uri, nil)
	if err != nil {
		usecase.logger.Error("GetConfigDetailUsecase.Execute()", input.AuditInfo.CorrelationID, "http.NewRequest()", "Error", err)
		return sbninquiryinvestormodel.GetConfigDetailOutput{}, err
	}

	req.Header.Add("Accept", "application/json")
	sbninquiryinvestoreutility.BindMandatoryHeader(req, input.AuditInfo)
	res, err := client.Do(req)
	if err != nil {
		usecase.logger.Error("GetConfigDetailUsecase.Execute()", input.AuditInfo.CorrelationID, "client.Do()", "Error", err)
		return sbninquiryinvestormodel.GetConfigDetailOutput{}, err
	}

	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		usecase.logger.Error("GetConfigDetailUsecase.Execute()", input.AuditInfo.CorrelationID, "res.StatusCode", "Error", err)
		err = fmt.Errorf("key %s not found", input.Key)
		return sbninquiryinvestormodel.GetConfigDetailOutput{}, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		usecase.logger.Error("GetConfigDetailUsecase.Execute()", input.AuditInfo.CorrelationID, "io.ReadAll()", "Error", err)
		return sbninquiryinvestormodel.GetConfigDetailOutput{}, err
	}

	var response applicationresponse.ApiResponseBase[sbninquiryinvestormodel.GetConfigDetailOutput]
	if err := json.Unmarshal(body, &response); err != nil {
		usecase.logger.Error("GetConfigDetailUsecase.Execute()", input.AuditInfo.CorrelationID, "json.Unmarshal()", "Error", err)
		return sbninquiryinvestormodel.GetConfigDetailOutput{}, err
	}

	if res.StatusCode != http.StatusOK {
		usecase.logger.Error("GetConfigDetailUsecase.Execute()", input.AuditInfo.CorrelationID, "res.StatusCode", "Error", err)
		return sbninquiryinvestormodel.GetConfigDetailOutput{}, err
	}

	return *response.Data, nil
}

func (usecase *SBNInquiryInvestorUseCase) getCustomerByCif(input sbninquiryinvestormodel.GetCustumerByCifInput) (output sbninquiryinvestormodel.GetCustumerByCifOutput, err error) {
	uri := infrastructureconfiguration.UrlCustomerServApi + "/v2/customers/cif/" + input.Cif

	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, uri, nil)
	if err != nil {
		usecase.logger.Error("GetCustumerByCifUsecase.Execute()", input.AuditInfo.CorrelationID, "http.NewRequest()", "Error", err)
		return sbninquiryinvestormodel.GetCustumerByCifOutput{}, err
	}
	req.Header.Add("Accept", "application/json")
	sbninquiryinvestoreutility.BindMandatoryHeader(req, input.AuditInfo)

	res, err := client.Do(req)
	if err != nil {
		usecase.logger.Error("GetCustumerByCifUsecase.Execute()", input.AuditInfo.CorrelationID, "client.Do()", "Error", err)
		return sbninquiryinvestormodel.GetCustumerByCifOutput{}, err
	}

	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		usecase.logger.Error("GetCustumerByCifUsecase.Execute()", input.AuditInfo.CorrelationID, "res.StatusCode", "Error", err)
		err = fmt.Errorf("key %s not found", input.Cif)
		return sbninquiryinvestormodel.GetCustumerByCifOutput{}, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		usecase.logger.Error("GetCustumerByCifUsecase.Execute()", input.AuditInfo.CorrelationID, "io.ReadAll()", "Error", err)
		return sbninquiryinvestormodel.GetCustumerByCifOutput{}, err
	}

	var response applicationresponse.ApiResponseBase[sbninquiryinvestormodel.GetCustumerByCifOutput]
	if err := json.Unmarshal(body, &response); err != nil {
		usecase.logger.Error("GetCustumerByCifUsecase.Execute()", input.AuditInfo.CorrelationID, "json.Unmarshal()", "Error", err)
		return sbninquiryinvestormodel.GetCustumerByCifOutput{}, err
	}

	if res.StatusCode != http.StatusOK {
		usecase.logger.Error("GetCustumerByCifUsecase.Execute()", input.AuditInfo.CorrelationID, "res.StatusCode", "Error", err)
		return sbninquiryinvestormodel.GetCustumerByCifOutput{}, err
	}

	return *response.Data, nil
}

func (usecase *SBNInquiryInvestorUseCase) getParameterBff(input sbninquiryinvestormodel.GetParameterBFFInput) (output []sbninquiryinvestormodel.GetParameterBFFOutput, err error) {
	uri := infrastructureconfiguration.ParameterRootURL + "/v2/references/bff/" + input.PageName
	method := "GET"
	client := &http.Client{}
	req, err := http.NewRequest(method, uri, nil)
	if err != nil {
		usecase.logger.Error("GetParameterByIdUsecase.Execute()", input.AuditInfo.CorrelationID, "http.NewRequest()", "Error", err)
		return []sbninquiryinvestormodel.GetParameterBFFOutput{}, err
	}
	req.Header.Add("Accept", "application/json")
	sbninquiryinvestoreutility.BindMandatoryHeader(req, input.AuditInfo)

	res, err := client.Do(req)
	if err != nil {
		usecase.logger.Error("GetParameterByIdUsecase.Execute()", input.AuditInfo.CorrelationID, "client.Do()", "Error", err)
		return []sbninquiryinvestormodel.GetParameterBFFOutput{}, err
	}

	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		usecase.logger.Error("GetParameterByIdUsecase.Execute()", input.AuditInfo.CorrelationID, "res.StatusCode", "Error", err)
		return []sbninquiryinvestormodel.GetParameterBFFOutput{}, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		usecase.logger.Error("GetParameterByIdUsecase.Execute()", input.AuditInfo.CorrelationID, "io.ReadAll()", "Error", err)
		return []sbninquiryinvestormodel.GetParameterBFFOutput{}, err
	}

	var response applicationresponse.ApiResponseBase[[]sbninquiryinvestormodel.GetParameterBFFOutput]
	if err := json.Unmarshal(body, &response); err != nil {
		usecase.logger.Error("GetParameterByIdUsecase.Execute()", input.AuditInfo.CorrelationID, "json.Unmarshal()", "Error", err)
		return []sbninquiryinvestormodel.GetParameterBFFOutput{}, err
	}

	if res.StatusCode != http.StatusOK {
		usecase.logger.Error("GetParameterByIdUsecase.Execute()", input.AuditInfo.CorrelationID, "res.StatusCode", "Error", err)
		return []sbninquiryinvestormodel.GetParameterBFFOutput{}, err
	}

	return *response.Data, nil
}
