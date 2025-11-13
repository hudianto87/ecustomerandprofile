package riskprofilehandler

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	externalconstant "E-CustomerAndProfile-Service/external/constant"
	externalusecase "E-CustomerAndProfile-Service/external/usecase"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureexternallogrequest "E-CustomerAndProfile-Service/infrastructure/logging/externalLog/request"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	riskprofilemodel "E-CustomerAndProfile-Service/pkg/riskprofile/application/model"
	riskprofilerequest "E-CustomerAndProfile-Service/pkg/riskprofile/application/request"
	riskprofileresponse "E-CustomerAndProfile-Service/pkg/riskprofile/application/response"
	riskprofileservice "E-CustomerAndProfile-Service/pkg/riskprofile/infrastructure/service"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type HttpRiskProfileHandler struct {
	riskProfileSvc riskprofileservice.RiskProfileService
	validate       *validator.Validate
	externalLog    *externalusecase.ErrorHandlerUseCase
}

func NewHttpHandler(riskProfileSvc riskprofileservice.RiskProfileService, externalLog *externalusecase.ErrorHandlerUseCase) *HttpRiskProfileHandler {
	validate := validator.New()

	return &HttpRiskProfileHandler{
		riskProfileSvc: riskProfileSvc,
		validate:       validate,
		externalLog:    externalLog,
	}
}

func (h *HttpRiskProfileHandler) GetRiskProfile(c *fiber.Ctx) error {
	TimeIN := time.Now()
	elapsed := time.Since(TimeIN)
	slog.Info("get risk profile endpoint start %s")

	correlationID := uuid.New().String()
	channel := "API"
	var req riskprofilerequest.RiskProfileRequest

	if err := c.QueryParser(&req); err != nil {
		if req.ChannelID != "" {
			channel = req.ChannelID
		}
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        TimeIN,
			ServiceName:   externalconstant.RiskProfile,
			Req:           req,
			StatusCode:    http.StatusUnprocessableEntity,
			ReferenceNo:   nil,
		})

		return errData
	}
	elapsed = time.Since(TimeIN)
	slog.Info(fmt.Sprintf("finished parse query: %s", elapsed))

	if req.ChannelID != "" {
		channel = req.ChannelID
	}

	if err := h.validate.Struct(req); err != nil {
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        infrastructureutilities.ParseRequiredFieldsResponse(err.Error()),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        TimeIN,
			ServiceName:   externalconstant.RiskProfile,
			Req:           req,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}
	elapsed = time.Since(TimeIN)
	slog.Info(fmt.Sprintf("finished validate input value: %s", elapsed))

	isMFInvalid := !req.IsInvestmentAckMF && req.SIDRequested == ""
	isCorpInvalid := !req.IsInvestmentAckCORP && req.SIDRequested == riskprofilemodel.SIDRequestedCORP
	var responseResult infrastructureutilities.BaseResponseApi[riskprofileresponse.ResponseNonSFT]
	if (isMFInvalid || isCorpInvalid) && (req.ChannelID == riskprofilemodel.ClickChannelID || req.ChannelID == riskprofilemodel.GomobChannelID) {
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        riskprofilemodel.ERR_MSG_INSVEST_VALIDATION,
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        TimeIN,
			ServiceName:   externalconstant.RiskProfile,
			Req:           req,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}
	elapsed = time.Since(TimeIN)
	slog.Info(fmt.Sprintf("finished checking is_invesment value: %s", elapsed))

	response, isSuccess, msg, code := h.riskProfileSvc.GetRiskProfile(applicationmodel.AuditInfo{UserName: req.ChannelID, RealIp: c.IP()}, req)
	elapsed = time.Since(TimeIN)
	slog.Info(fmt.Sprintf("finished get risk profile from customersvc: %s", elapsed))

	if !isSuccess {
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        msg,
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        TimeIN,
			ServiceName:   externalconstant.RiskProfile,
			Req:           req,
			StatusCode:    code,
			ReferenceNo:   nil,
		})

		return errData
	}

	c.Status(http.StatusOK)
	Tout := time.Now().Format(time.RFC3339Nano)
	responseResult.CorrelationID = correlationID
	responseResult.Tin = TimeIN.Format(time.RFC3339Nano)
	responseResult.Tout = Tout
	responseResult.Success = true
	responseResult.Error = ""
	responseResult.Data = &response
	finalResponse := c.JSON(responseResult)

	createLog := infrastructureexternallogrequest.ExternalLogRequestBody{
		TenantCode:          infrastructureconfiguration.TenantCode,
		Direction:           externalconstant.ApprovalNoteIn,
		Channel:             channel,
		ServiceName:         externalconstant.RiskProfile,
		ReferenceNo:         nil,
		RequestData:         req,
		ResponseCode:        http.StatusOK,
		ResponseData:        responseResult,
		ResponseDescription: "Success",
		TimeIN:              TimeIN,
		TimeOUT:             time.Now(),
	}
	h.externalLog.InsertExternalLog(c.IP(), infrastructureconfiguration.TenantCode, createLog)

	elapsed = time.Since(TimeIN)
	slog.Info(fmt.Sprintf("get riskprofile finished: %s", elapsed))

	return finalResponse
}

func (h *HttpRiskProfileHandler) GetRiskProfileSFT(c *fiber.Ctx) error {
	TimeIN := time.Now()
	correlationID := uuid.New().String()
	channel := "API"
	var req riskprofilerequest.RiskProfileSFTRequest

	if err := c.QueryParser(&req); err != nil {
		if req.ChannelID != "" {
			channel = req.ChannelID
		}
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        err.Error(),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        TimeIN,
			ServiceName:   externalconstant.RiskProfileSFT,
			Req:           req,
			StatusCode:    http.StatusUnprocessableEntity,
			ReferenceNo:   nil,
		})

		return errData
	}

	if req.ChannelID != "" {
		channel = req.ChannelID
	}

	if err := h.validate.Struct(req); err != nil {
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        infrastructureutilities.ParseRequiredFieldsResponse(err.Error()),
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        TimeIN,
			ServiceName:   externalconstant.RiskProfile,
			Req:           req,
			StatusCode:    http.StatusBadRequest,
			ReferenceNo:   nil,
		})

		return errData
	}

	response, isSuccess, msg, code := h.riskProfileSvc.GetRiskProfileSFT(applicationmodel.AuditInfo{UserName: req.ChannelID, RealIp: c.IP(), TenantCode: infrastructureconfiguration.TenantCode}, req)

	var responseResult infrastructureutilities.BaseResponseApi[riskprofileresponse.ResponseSFT]
	if !isSuccess {
		errData := h.externalLog.HandleErrorHandler(infrastructureexternallogrequest.HandleErrorExternalLog{
			Ctx:           c,
			Ip:            c.IP(),
			ErrMsg:        msg,
			Channel:       channel,
			UserName:      infrastructureconfiguration.TenantCode,
			CorrelationID: correlationID,
			TimeIn:        TimeIN,
			ServiceName:   externalconstant.RiskProfileSFT,
			Req:           req,
			StatusCode:    code,
			ReferenceNo:   nil,
		})

		return errData
	}

	c.Status(http.StatusOK)
	Tout := time.Now().Format(time.RFC3339Nano)
	responseResult.CorrelationID = correlationID
	responseResult.Tin = TimeIN.Format(time.RFC3339Nano)
	responseResult.Tout = Tout
	responseResult.Success = true
	responseResult.Error = ""
	responseResult.Data = &response
	finalResponse := c.JSON(responseResult)

	createLog := infrastructureexternallogrequest.ExternalLogRequestBody{
		TenantCode:          infrastructureconfiguration.TenantCode,
		Direction:           externalconstant.ApprovalNoteIn,
		Channel:             channel,
		ServiceName:         externalconstant.RiskProfileSFT,
		ReferenceNo:         nil,
		RequestData:         req,
		ResponseCode:        http.StatusOK,
		ResponseData:        responseResult,
		ResponseDescription: "Success",
		TimeIN:              TimeIN,
		TimeOUT:             time.Now(),
	}
	h.externalLog.InsertExternalLog(c.IP(), infrastructureconfiguration.TenantCode, createLog)

	return finalResponse
}
