package v2inquirycustomerbankaccountapplicationusecase

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	v2inquirycustomerbankaccountapplicationmodel "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/model"
	v2inquirycustomerbankaccountutility "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/infrastructure/utility"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	riskprofileexternalapi "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/external-api"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type RegisterAccountUseCase struct {
	logger applicationservice.ILogger
}

func NewRegisterAccountUseCase(
	logger applicationservice.ILogger) *RegisterAccountUseCase {
	return &RegisterAccountUseCase{
		logger: logger}
}

func (usecase *RegisterAccountUseCase) Execute(
	ctx context.Context,
	customerId string,
	input v2inquirycustomerbankaccountapplicationmodel.RegisterAccountInput,
	listBankAccount []v2inquirycustomerbankaccountutility.BankAccount,
) (output v2inquirycustomerbankaccountapplicationmodel.RegisterAccountOutput, errResult error) {

	url := infrastructureconfiguration.UrlCorebankServApi + "/Account"
	method := "POST"

	usecase.logger.Info("RegisterAccountUseCase.Execute()",
		input.AuditInfo.CorrelationID,
		"Start register account process",
		"TotalBankAccount",
		len(listBankAccount),
	)

	for i, bankAccount := range listBankAccount {
		usecase.logger.Info("RegisterAccountUseCase.Execute()",
			input.AuditInfo.CorrelationID,
			"Processing BankAccount",
			"BankAccountInfo",
			fmt.Sprintf("[%d/%d] %s - %s", i+1, len(listBankAccount), bankAccount.AccountNumber, bankAccount.AccountType),
		)

		accountInput := v2inquirycustomerbankaccountapplicationmodel.RegisterAccountInput{
			AuditInfo:     input.AuditInfo,
			TenantCode:    input.TenantCode,
			Cif:           input.Cif,
			AccountNumber: bankAccount.AccountNumber,
			AccountType:   bankAccount.AccountType,
			ActionType:    "R",
		}

		output, errResult = usecase.registerBankAccountToCore(url, method, accountInput)

		if errResult != nil {
			usecase.logger.Error("RegisterAccountUseCase.Execute()",
				input.AuditInfo.CorrelationID,
				"registerBankAccountToCore()",
				"Failed after",
				errResult,
			)
			return output, errors.New(fmt.Sprintf("0999| %s", errResult))
		}

		usecase.logger.Info("RegisterAccountUseCase.Execute()",
			input.AuditInfo.CorrelationID,
			"Successfully registered account",
			"AccountNumber",
			bankAccount.AccountNumber,
		)

		payloadForCustomerBankAccountRequest := riskprofilemodel.InsertCustomerBankAccountRequest{
			PayloadBodyRequest: riskprofilemodel.InsertCustomerBankAccountBodyRequest{
				BankId:           bankAccount.BankId,
				BankBranchId:     bankAccount.BankBranchID,
				AccountNumber:    bankAccount.AccountNumber,
				AccountName:      bankAccount.AccountName,
				AccountType:      bankAccount.AccountType,
				Currency:         bankAccount.Currency,
				JointAccountType: bankAccount.JointAccountType,
				Status:           bankAccount.Status,
				IsPriority:       "No",
				IsCustody:        "No",
				IsTaxAmnesty:     "No",
				IsMca:            "No",
			},
			Audit:      input.AuditInfo,
			CustomerId: customerId,
		}
		isSuccessInsertBank, errMsgInsertBank, _ := riskprofileexternalapi.InsertCustomerBankAccount(payloadForCustomerBankAccountRequest)

		if !isSuccessInsertBank {
			return output, errors.New(fmt.Sprintf("%s", errMsgInsertBank))
		}
	}

	usecase.logger.Info("RegisterAccountUseCase.Execute()",
		input.AuditInfo.CorrelationID,
		"Completed register account process",
		"Duration",
		input,
	)

	return output, nil
}

func (usecase *RegisterAccountUseCase) registerBankAccountToCore(
	url string,
	method string,
	input v2inquirycustomerbankaccountapplicationmodel.RegisterAccountInput,
) (output v2inquirycustomerbankaccountapplicationmodel.RegisterAccountOutput, errResult error) {

	bodyBytes, err := json.MarshalIndent(input, "", "  ")
	if err != nil {
		usecase.logger.Error("registerBankAccountToCore()", input.AuditInfo.CorrelationID, "json.Marshal()", "Error", err)
		return output, err
	}

	usecase.logger.Info("registerBankAccountToCore()",
		input.AuditInfo.CorrelationID,
		"Preparing request",
		"Body", string(bodyBytes),
	)

	client := &http.Client{Timeout: 15 * time.Second}

	req, err := http.NewRequest(method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		usecase.logger.Error("registerBankAccountToCore()", input.AuditInfo.CorrelationID, "http.NewRequest()", "Error", err)
		return output, err
	}

	req.Header.Add("X-SSO-UserName", input.AuditInfo.UserName)
	req.Header.Add("X-SSO-Roles", "")
	req.Header.Add("X-SSO-TenantCode", input.AuditInfo.TenantCode)
	req.Header.Add("X-SSO-TokenID", "")
	req.Header.Add("X-SSO-Branch", "")
	req.Header.Add("X-SSO-Email", "")
	req.Header.Add("Content-Type", "application/json")

	usecase.logger.Info("registerBankAccountToCore()",
		input.AuditInfo.CorrelationID,
		"Sending request to CoreBank",
		"URL", url,
	)

	res, err := client.Do(req)
	if err != nil {
		usecase.logger.Error("registerBankAccountToCore()", input.AuditInfo.CorrelationID, "client.Do()", "Error", err)
		return output, err
	}
	defer res.Body.Close()

	responseBody, _ := io.ReadAll(res.Body)

	usecase.logger.Info("registerBankAccountToCore()",
		input.AuditInfo.CorrelationID,
		"Received response",
		"Body", string(responseBody),
	)

	if res.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("0906|Customer not found")
		usecase.logger.Error("registerBankAccountToCore()", input.AuditInfo.CorrelationID, "response.StatusCode", "Error", errMsg)
		return output, errors.New(errMsg)
	}

	err = json.Unmarshal(responseBody, &output)
	if err != nil {
		usecase.logger.Error("registerBankAccountToCore()", input.AuditInfo.CorrelationID, "json.Unmarshal()", "Error", err)
		return output, err
	}

	usecase.logger.Info("registerBankAccountToCore()",
		input.AuditInfo.CorrelationID,
		"Successfully parsed response",
		"Output", output,
	)

	return output, nil
}
