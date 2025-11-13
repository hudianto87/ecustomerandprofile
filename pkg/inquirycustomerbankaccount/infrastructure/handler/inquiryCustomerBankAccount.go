package v2inquirycustomerbankaccounthandler

import (
	applicationexception "E-CustomerAndProfile-Service/application/exception"
	externalconstant "E-CustomerAndProfile-Service/external/constant"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalusecase "E-CustomerAndProfile-Service/external/usecase"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureexternallogrequest "E-CustomerAndProfile-Service/infrastructure/logging/externalLog/request"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	v2inquirycustomerbankaccountapplicationmodel "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/model"
	v2inquirycustomerbankaccountapplicationrequest "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/request"
	v2inquirycustomerbankaccountapplicationresponse "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/response"
	v2inquirycustomerbankaccountapplicationusecase "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/application/usecase"
	v2inquirycustomerbankaccountutility "E-CustomerAndProfile-Service/pkg/inquirycustomerbankaccount/infrastructure/utility"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type inquiryCustomerBankAccountHandler struct {
	validation *validator.Validate

	searchParameterUseCase       *externalusecase.SearchParameterDataUseCase
	getParameterByIDUseCase      *externalusecase.GetParameterByIdUseCase
	getCustomerByCifUseCase      *externalusecase.GetCustomerByCIFUseCase
	accountSummaryInquiryUseCase *externalusecase.AccountSummaryInquiryUseCase
	registerAccountUseCase       *v2inquirycustomerbankaccountapplicationusecase.RegisterAccountUseCase
	externalLog                  *externalusecase.ErrorHandlerUseCase
}

func NewInquiryCustomerBankAccountHandler(
	validation *validator.Validate,
	searchParameterUseCase *externalusecase.SearchParameterDataUseCase,
	getParameterByIDUseCase *externalusecase.GetParameterByIdUseCase,
	getCustomerByCifUseCase *externalusecase.GetCustomerByCIFUseCase,
	accountSummaryInquiryUseCase *externalusecase.AccountSummaryInquiryUseCase,
	registerAccountUseCase *v2inquirycustomerbankaccountapplicationusecase.RegisterAccountUseCase,
	externalLog *externalusecase.ErrorHandlerUseCase,
) *inquiryCustomerBankAccountHandler {
	return &inquiryCustomerBankAccountHandler{
		validation:                   validation,
		searchParameterUseCase:       searchParameterUseCase,
		getParameterByIDUseCase:      getParameterByIDUseCase,
		getCustomerByCifUseCase:      getCustomerByCifUseCase,
		accountSummaryInquiryUseCase: accountSummaryInquiryUseCase,
		registerAccountUseCase:       registerAccountUseCase,
		externalLog:                  externalLog,
	}
}

func (handler *inquiryCustomerBankAccountHandler) Get(fiberCtx *fiber.Ctx) error {
	timeIn := time.Now()
	correlationID := uuid.NewString()
	channel := "API"
	accInqs := make([]v2inquirycustomerbankaccountutility.BankAccount, 0)
	bankAccountList := make([]v2inquirycustomerbankaccountutility.BankAccount, 0)
	newAccountList := make([]v2inquirycustomerbankaccountutility.BankAccount, 0)

	slog.Info("Start InquiryCustomerBankAccount",
		"correlation_id", correlationID,
		"ip", fiberCtx.IP(),
		"tenant_code", infrastructureconfiguration.TenantCode,
	)

	requestData := v2inquirycustomerbankaccountapplicationrequest.InquiryCustomerBank{}
	if err := fiberCtx.QueryParser(&requestData); err != nil {
		if requestData.ChannelId != "" {
			channel = requestData.ChannelId
		}

		slog.Error("Failed to parse query parameters",
			"error", err,
			"channel", channel,
			"correlation_id", correlationID,
		)

		errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           fiberCtx,
			Ip:            fiberCtx.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InquiryCustomerBankAccount,
			Req:           requestData,
			StatusCode:    http.StatusUnprocessableEntity,
			ReferenceNo:   nil,
		})

		return errData
	}

	if requestData.ChannelId != "" {
		channel = requestData.ChannelId
	}

	if err := handler.validation.Struct(requestData); err != nil {
		errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           fiberCtx,
			Ip:            fiberCtx.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InquiryCustomerBankAccount,
			Req:           requestData,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	input := externalrequest.GetCustomerByCifInput{}
	input.AuditInfo = infrastructureutilities.GenerateAuditInfo(fiberCtx, "", "")
	input.Cif = requestData.Cif

	wmsData, err := handler.getCustomerByCifUseCase.Execute(fiberCtx.UserContext(), input)
	if err != nil {
		slog.Error("Failed to get customer by CIF",
			"error", err,
			"cif", requestData.Cif,
			"correlation_id", correlationID,
		)

		errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           fiberCtx,
			Ip:            fiberCtx.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InquiryCustomerBankAccount,
			Req:           requestData,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	if wmsData.Data == nil {
		slog.Warn("Customer not found",
			"cif", requestData.Cif,
			"correlation_id", correlationID,
		)
		errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           fiberCtx,
			Ip:            fiberCtx.IP(),
			ErrMsg:        "0906|Customer not found.",
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InquiryCustomerBankAccount,
			Req:           requestData,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	oldBankAccount := wmsData.Data.BankAccounts

	searchParameterInput := externalrequest.SearchParameterDataInput{}
	searchParameterInput.AuditInfo = infrastructureutilities.GenerateAuditInfo(fiberCtx, "", "")
	searchParameterInput.Id = "Account Type"

	accountType, err := handler.searchParameterUseCase.Execute(fiberCtx.UserContext(), searchParameterInput)
	if err != nil || len(accountType.Data.List) == 0 {
		slog.Error("Failed to get customer by CIF",
			"error", err,
			"cif", requestData.Cif,
			"correlation_id", correlationID,
		)

		errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           fiberCtx,
			Ip:            fiberCtx.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InquiryCustomerBankAccount,
			Req:           requestData,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	findParameterById := externalrequest.GetParameterByIdInput{}
	findParameterById.AuditInfo = infrastructureutilities.GenerateAuditInfo(fiberCtx, "", "")
	findParameterById.Id = accountType.Data.List[0].ID

	accountTypes, err := handler.getParameterByIDUseCase.Execute(fiberCtx.UserContext(), findParameterById)
	if err != nil {
		slog.Error("Failed to get customer by CIF",
			"error", err,
			"cif", requestData.Cif,
			"correlation_id", correlationID,
		)

		errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           fiberCtx,
			Ip:            fiberCtx.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InquiryCustomerBankAccount,
			Req:           requestData,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	slog.Info("Found existing bank accounts",
		"count", len(oldBankAccount),
		"customer_id", wmsData.Data.ID,
	)

	if requestData.ChannelId != "CABANG" {
		slog.Info("Fetching CoreBank account summary",
			"cif", requestData.Cif,
			"channel", channel,
		)

		input := externalrequest.AccountSummaryInquiryInput{}
		input.AuditInfo = infrastructureutilities.GenerateAuditInfo(fiberCtx, "", "")
		input.Cif = requestData.Cif
		input.TenantCode = input.AuditInfo.TenantCode

		coreBankData, err := handler.accountSummaryInquiryUseCase.Execute(fiberCtx.UserContext(), input)
		if err != nil {
			slog.Error("CoreBank account summary inquiry failed",
				"error", err,
				"cif", requestData.Cif,
			)

			if err == applicationexception.ErrDataNotFound {
				errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
					Ctx:           fiberCtx,
					Ip:            fiberCtx.IP(),
					ErrMsg:        "Account summary inquiry not found",
					Channel:       channel,
					UserName:      infrastructureconfiguration.TenantCode,
					CorrelationID: correlationID,
					TimeIn:        timeIn,
					ServiceName:   externalconstant.InquiryCustomerBankAccount,
					Req:           requestData,
					StatusCode:    http.StatusNotFound,
					ReferenceNo:   nil,
				})

				return errData
			}

			errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           fiberCtx,
				Ip:            fiberCtx.IP(),
				ErrMsg:        err.Error(),
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: correlationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InquiryCustomerBankAccount,
				Req:           requestData,
				StatusCode:    http.StatusBadRequest,
				ReferenceNo:   nil,
			})

			return errData
		}

		if coreBankData.Data == nil {
			errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           fiberCtx,
				Ip:            fiberCtx.IP(),
				ErrMsg:        "Account summary inquiry not found",
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: correlationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InquiryCustomerBankAccount,
				Req:           requestData,
				StatusCode:    http.StatusNotFound,
				ReferenceNo:   nil,
			})

			return errData
		}

		if coreBankData.Data.BankAccounts != nil {
			for _, item := range coreBankData.Data.BankAccounts {
				accInqs = append(accInqs, v2inquirycustomerbankaccountutility.NewBankAccountFromInquiryCustomerBankAccountOutput(item))
			}
		}

		for _, bankAccount := range accInqs {
			isTaxAmnesty := strings.ToLower(bankAccount.IsTaxAmnesty)
			if isTaxAmnesty != "" && isTaxAmnesty != "no" && isTaxAmnesty != "n" {
				continue
			}

			if len(oldBankAccount) == 0 {
				bankAccountList = append(bankAccountList, bankAccount)
				newAccountList = append(newAccountList, bankAccount)
				continue
			}

			found := false
			for _, oldAcc := range oldBankAccount {
				if oldAcc.AccountNumber == bankAccount.AccountNumber {
					found = true
					break
				}
			}

			if found {
				bankAccountList = appendUniqueBankAccount(bankAccountList, bankAccount)
			} else {
				newAccountList = appendUniqueBankAccount(newAccountList, bankAccount)
			}
		}

		slog.Info("CoreBank processing complete",
			"core_total", len(accInqs),
			"matched", len(bankAccountList),
			"new", len(newAccountList),
		)

	} else {
		coreBankData, err := handler.accountSummaryInquiryUseCase.Execute(fiberCtx.UserContext(), externalrequest.AccountSummaryInquiryInput{
			Cif: requestData.Cif,
		})

		if err != nil {
			errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           fiberCtx,
				Ip:            fiberCtx.IP(),
				ErrMsg:        "Account summary inquiry not found",
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: correlationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InquiryCustomerBankAccount,
				Req:           requestData,
				StatusCode:    http.StatusNotFound,
				ReferenceNo:   nil,
			})

			return errData
		}

		if coreBankData.Data.BankAccounts != nil {
			for _, item := range bankAccountList {
				accInqs = append(accInqs, item)
			}
		}
	}

	syncBankAccount := infrastructureconfiguration.SyncBankAccount
	if requestData.ChannelId != "CABANG" && syncBankAccount == "1" {

		input := v2inquirycustomerbankaccountapplicationmodel.RegisterAccountInput{}
		input.AuditInfo = infrastructureutilities.GenerateAuditInfo(fiberCtx, "", "")
		input.Cif = requestData.Cif
		input.TenantCode = input.AuditInfo.TenantCode

		_, errMsgReg := handler.registerAccountUseCase.Execute(fiberCtx.UserContext(), wmsData.Data.ID, input, newAccountList)

		if errMsgReg != nil {
			errData := handler.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           fiberCtx,
				Ip:            fiberCtx.IP(),
				ErrMsg:        errMsgReg.Error(),
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: correlationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InquiryCustomerBankAccount,
				Req:           requestData,
				StatusCode:    http.StatusBadRequest,
				ReferenceNo:   nil,
			})

			return errData
		} else {
			for _, bankAccount := range newAccountList {
				bankAccountList = appendUniqueBankAccount(bankAccountList, bankAccount)
			}
		}
	}

	bankAccountListResult := make([]v2inquirycustomerbankaccountapplicationresponse.BankAccountList, 0)

	for _, b := range bankAccountList {

		var accountTypeID string
		for _, at := range accountTypes.Data.Details {
			if strings.EqualFold(at.MainValue, b.AccountType) {
				accountTypeID = at.AltValue2
				break
			}
		}

		bankAccountListResult = append(bankAccountListResult, v2inquirycustomerbankaccountapplicationresponse.BankAccountList{
			AccountNo:        b.AccountNumber,
			AccountName:      b.AccountName,
			AccountType:      accountTypeID,
			Currency:         b.Currency,
			AvailableBalance: b.AvailableBalance,
			LedgerBalance:    b.LedgerBalance,
			AccountDesc:      b.AccountDesc,
		})
	}

	resp := v2inquirycustomerbankaccountapplicationresponse.InquiryCustomerBankResponse{
		CIF:             wmsData.Data.CIF,
		BankAccountList: bankAccountListResult,
	}

	response := v2inquirycustomerbankaccountapplicationresponse.ApiResponseInsert[v2inquirycustomerbankaccountapplicationresponse.InquiryCustomerBankResponse]{
		CorrelationID: correlationID,
		Success:       true,
		Error:         "",
		Tin:           timeIn,
		Tout:          time.Now(),
		Data:          &resp,
	}

	createLog := infrastructureexternallogrequest.ExternalLogRequestBody{
		TenantCode:          infrastructureconfiguration.TenantCode,
		Direction:           externalconstant.ApprovalNoteIn,
		Channel:             channel,
		ServiceName:         externalconstant.InquiryCustomerBankAccount,
		ReferenceNo:         nil,
		RequestData:         requestData,
		ResponseCode:        http.StatusOK,
		ResponseData:        response,
		ResponseDescription: "Success",
		TimeIN:              timeIn,
		TimeOUT:             time.Now(),
	}
	handler.externalLog.InsertExternalLog(fiberCtx.IP(), infrastructureconfiguration.TenantCode, createLog)
	return fiberCtx.Status(http.StatusOK).JSON(response)
}

func appendUniqueBankAccount(list []v2inquirycustomerbankaccountutility.BankAccount, acc v2inquirycustomerbankaccountutility.BankAccount) []v2inquirycustomerbankaccountutility.BankAccount {
	for _, existing := range list {
		if existing.AccountNumber == acc.AccountNumber {
			return list
		}
	}
	return append(list, acc)
}
