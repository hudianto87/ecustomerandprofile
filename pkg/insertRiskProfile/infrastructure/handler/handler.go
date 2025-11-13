package handler

import (
	applicationexception "E-CustomerAndProfile-Service/application/exception"
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	externalconstant "E-CustomerAndProfile-Service/external/constant"
	externalrequest "E-CustomerAndProfile-Service/external/request"
	externalresponse "E-CustomerAndProfile-Service/external/response"
	externalusecase "E-CustomerAndProfile-Service/external/usecase"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureexternallogrequest "E-CustomerAndProfile-Service/infrastructure/logging/externalLog/request"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	customerresponse "E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	customerrepository "E-CustomerAndProfile-Service/pkg/customer/infrastructure/customerrepository"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/response"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/repository"
	v2marketingcoreentities "E-CustomerAndProfile-Service/pkg/marketing/core/entities"
	v2marketinginfrastructurerepository "E-CustomerAndProfile-Service/pkg/marketing/infrastructure/repository"
	v2questionanswerapplicationresponse "E-CustomerAndProfile-Service/pkg/questionanswer/application/response"
	v2questionanswerinfrastructurerepository "E-CustomerAndProfile-Service/pkg/questionanswer/infrastructure/repository"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type HttpHandler struct {
	inserRiskProfileIface    repository.InsertRiskProfileRepository
	esBlogIface              repository.EsBlogRepository
	marketingIface           repository.MarketingRepository
	coreBankIface            repository.CoreBankRepository
	externalLog              *externalusecase.ErrorHandlerUseCase
	getKeyConfigValueUseCase *externalusecase.GetKeyConfigValueUseCase
	marketingRepository      v2marketinginfrastructurerepository.MarketingRemoteRepository
	customerRepository       customerrepository.CustomerRepository
	logger                   applicationservice.ILogger
	questionAnswerRepository v2questionanswerinfrastructurerepository.QuestionAnswerRepository
}

func NewHttpHandler(riface repository.InsertRiskProfileRepository,
	eiface repository.EsBlogRepository,
	miface repository.MarketingRepository,
	coreiface repository.CoreBankRepository,
	externalLog *externalusecase.ErrorHandlerUseCase,
	getKeyConfigValueUseCase *externalusecase.GetKeyConfigValueUseCase,
	marketingRepository v2marketinginfrastructurerepository.MarketingRemoteRepository,
	customerRepository customerrepository.CustomerRepository,
	logger applicationservice.ILogger,
	questionAnswerRepository v2questionanswerinfrastructurerepository.QuestionAnswerRepository) *HttpHandler {
	return &HttpHandler{
		inserRiskProfileIface:    riface,
		esBlogIface:              eiface,
		marketingIface:           miface,
		coreBankIface:            coreiface,
		externalLog:              externalLog,
		getKeyConfigValueUseCase: getKeyConfigValueUseCase,
		marketingRepository:      marketingRepository,
		customerRepository:       customerRepository,
		logger:                   logger,
		questionAnswerRepository: questionAnswerRepository,
	}
}

func (handler *HttpHandler) generateAuditInfo(c *fiber.Ctx, traceID, spanID string) applicationmodel.AuditInfo {
	tenantCode := infrastructureconfiguration.TenantCode
	userName := "System"
	realIp := c.IP()
	correlationId := uuid.NewString()

	auditInfo := applicationmodel.AuditInfo{}

	auditInfo.TraceID = traceID
	auditInfo.SpanID = spanID
	auditInfo.CorrelationID = correlationId
	auditInfo.UserName = userName
	auditInfo.TenantCode = tenantCode
	auditInfo.RealIp = realIp

	return auditInfo
}

func (h *HttpHandler) Insert(c *fiber.Ctx) error {
	defaultResponse := response.NewResponseWriter()
	timeIn := time.Now()
	channel := "API"
	baseAudit := h.generateAuditInfo(c, "", "")

	defer func() {
		if r := recover(); r != nil {
			h.logger.Info("insertriskprofile.Execute()", baseAudit.CorrelationID, "Panic Recover()", "Error", r)

			h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           c,
				Ip:            c.IP(),
				ErrMsg:        fmt.Sprintf("%v", r),
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: baseAudit.CorrelationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InsertRiskProfile,
				Req:           nil,
				StatusCode:    http.StatusInternalServerError,
				ReferenceNo:   nil,
			})

		}
	}()

	var req request.InsertRiskProfileRequest
	//must be provide body
	if c.Body() == nil {
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        "Empty body",
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: baseAudit.CorrelationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InsertRiskProfile,
			Req:           req,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	if err := c.BodyParser(&req); err != nil {
		if req.ChannelID != "" {
			channel = req.ChannelID
		}

		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: baseAudit.CorrelationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InsertRiskProfile,
			Req:           req,
			StatusCode:    http.StatusUnprocessableEntity,
			ReferenceNo:   nil,
		})

		return errData
	}

	if req.ChannelID != "" {
		channel = req.ChannelID
	}

	//validate request
	if err := req.Validate(); err != nil {
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: baseAudit.CorrelationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InsertRiskProfile,
			Req:           req,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	var (
		getKeyConfigValueResponse applicationresponse.ApiResponseBase[externalresponse.GetKeyConfigValueOutput]
		customerData              customerresponse.CustomerResponse
		marketingData             v2marketingcoreentities.Marketing
		respInsertRisk            customerresponse.CustomerRiskProfileResponse
		inqAnswerByIdData         v2questionanswerapplicationresponse.QuestionAnswerResponse
		salesID                   string
		err                       error

		wg      sync.WaitGroup
		errChan = make(chan error, 2)
	)

	// dont return error if customer not found, because will call core bank inquiry
	wg.Add(1)
	go func() {
		defer wg.Done()
		data, _ := h.customerRepository.SearchCustomerByCIF(c, req.ChannelID, req.RiskProfile.Cif)
		customerData = data
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		data, err := h.marketingRepository.FetchByCode(c.UserContext(), infrastructureconfiguration.TenantCode, infrastructureconfiguration.CodeSales)
		if err != nil {
			errChan <- err
			return
		}
		marketingData = data
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		getKeyConfigValueReq := externalrequest.GetKeyConfigValueInput{
			AuditInfo: infrastructureutilities.GenerateAuditInfo(c, "", ""),
			Key:       infrastructureconfiguration.ConfigRiskProfileUI,
		}

		data, err := h.getKeyConfigValueUseCase.Execute(c.UserContext(), getKeyConfigValueReq)
		if err != nil {
			serviceError := fmt.Errorf("Error get %s", infrastructureconfiguration.ConfigRiskProfileUI).Error()
			errorDesc := applicationexception.GetErrorMessage(applicationexception.CODE_0985, map[string]string{"message": infrastructureconfiguration.ConfigRiskProfileUI + serviceError})
			errChan <- errorDesc
			return
		}

		getKeyConfigValueResponse = data
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		//inquiry data answer
		inqAnswers, err := h.questionAnswerRepository.FetchAll(c.UserContext(), infrastructureconfiguration.TenantCode, req.ChannelID)
		if len(inqAnswers) == 0 || err != nil {
			h.logger.Error("InsertRiskProfile", "sad", "questionAnswerRepository.FetchAll", "Error", err)
			errorDesc := applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			errChan <- errorDesc
		}
		answerId := inqAnswers[0].ID
		inqAnswerByIds, err := h.questionAnswerRepository.FetchByID(c.UserContext(), infrastructureconfiguration.TenantCode, answerId)
		if err != nil {
			h.logger.Error("InsertRiskProfile", "sad", "questionAnswerRepository.FetchByID", "Error", err)
			errorDesc := applicationexception.GetErrorMessage(applicationexception.CODE_0914, nil)
			errChan <- errorDesc
		}

		inqAnswerByIdData = inqAnswerByIds
	}()

	wg.Wait()
	close(errChan)

	for err := range errChan {
		if err != nil {
			return h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           c,
				Ip:            c.IP(),
				ErrMsg:        err.Error(),
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: baseAudit.CorrelationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InsertRiskProfile,
				Req:           req,
				StatusCode:    http.StatusNotFound,
				ReferenceNo:   nil,
			})
		}
	}

	if marketingData.ID != 0 {
		salesID = infrastructureutilities.EncodeID(marketingData.ID)

		if marketingData.IsResign {
			return h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           c,
				Ip:            c.IP(),
				ErrMsg:        applicationexception.GetErrorMessage(applicationexception.CODE_0963, map[string]string{"channelID": req.ChannelID}).Error(),
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: baseAudit.CorrelationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InsertRiskProfile,
				Req:           req,
				StatusCode:    http.StatusNotFound,
				ReferenceNo:   nil,
			})
		}
	} else {
		return h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        applicationexception.GetErrorMessage(applicationexception.CODE_0902, nil).Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: baseAudit.CorrelationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InsertRiskProfile,
			Req:           req,
			StatusCode:    http.StatusNotFound,
			ReferenceNo:   nil,
		})
	}

	// customer on pending are considered as not exist
	var alreadyOnWms bool
	if infrastructureutilities.DecodeID(customerData.ID) == 0 {
		alreadyOnWms = false
	} else {
		alreadyOnWms = true
	}

	if req.ActionType == "U" && !alreadyOnWms {
		return h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        applicationexception.GetErrorMessage(applicationexception.CODE_0906, nil).Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: baseAudit.CorrelationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InsertRiskProfile,
			Req:           req,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})
	} else if customerData.DataStatus != "" && !strings.Contains(strings.ToLower(customerData.DataStatus), "active") {
		return h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        applicationexception.GetErrorMessage(applicationexception.CODE_0903, nil).Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: baseAudit.CorrelationID,
			TimeIn:        timeIn,
			ServiceName:   externalconstant.InsertRiskProfile,
			Req:           req,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})
	}

	//if action type is C then call insert risk service
	if req.ActionType == "C" {
		respInsertRisk, err = h.inserRiskProfileIface.InsertRiskProfile(c, baseAudit, req, salesID, customerData, alreadyOnWms, getKeyConfigValueResponse.Data.Value, inqAnswerByIdData)
		if err != nil {
			errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           c,
				Ip:            c.IP(),
				ErrMsg:        err.Error(),
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: baseAudit.CorrelationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InsertRiskProfile,
				Req:           req,
				StatusCode:    http.StatusBadRequest,
				ReferenceNo:   nil,
			})

			return errData
		}
	} else {
		//update risk profile
		respInsertRisk, err = h.inserRiskProfileIface.UpdateRiskProfile(c, baseAudit, req, salesID, customerData, getKeyConfigValueResponse.Data.Value, inqAnswerByIdData)
		if err != nil {
			errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
				Ctx:           c,
				Ip:            c.IP(),
				ErrMsg:        err.Error(),
				Channel:       channel,
				UserName:      infrastructureconfiguration.TenantCode,
				CorrelationID: baseAudit.CorrelationID,
				TimeIn:        timeIn,
				ServiceName:   externalconstant.InsertRiskProfile,
				Req:           req,
				StatusCode:    http.StatusBadRequest,
				ReferenceNo:   nil,
			})

			return errData
		}
	}

	responseData := map[string]interface{}{
		"CIF":                     req.RiskProfile.Cif,
		"CustomerID":              infrastructureutilities.DecodeID(respInsertRisk.CustomerID),
		"RiskProfileCategoryCode": strconv.Itoa(respInsertRisk.RiskLevel),
		"RiskProfileName":         respInsertRisk.Profile,
	}

	defaultResponse.WriteDataNew(responseData, "0000|customer update successfully")
	createLog := infrastructureexternallogrequest.ExternalLogRequestBody{
		TenantCode:          infrastructureconfiguration.TenantCode,
		Direction:           externalconstant.ApprovalNoteIn,
		Channel:             channel,
		ServiceName:         externalconstant.InsertRiskProfile,
		ReferenceNo:         nil,
		RequestData:         req,
		ResponseCode:        http.StatusOK,
		ResponseData:        defaultResponse,
		ResponseDescription: "Success",
		TimeIN:              timeIn,
		TimeOUT:             time.Now(),
	}
	h.externalLog.InsertExternalLog(c.IP(), infrastructureconfiguration.TenantCode, createLog)
	return c.Status(fiber.StatusOK).JSON(defaultResponse)

}
