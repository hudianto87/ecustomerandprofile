package externalusecase

import (
	applicationexception "E-CustomerAndProfile-Service/application/exception"
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	externalconstant "E-CustomerAndProfile-Service/external/constant"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	infrastructureexternallog "E-CustomerAndProfile-Service/infrastructure/logging/externalLog"
	infrastructureexternallogrequest "E-CustomerAndProfile-Service/infrastructure/logging/externalLog/request"
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	"net/http"
	"time"
)

type ErrorHandlerUseCase struct {
	logger applicationservice.ILogger
}

func NewErrorHandlerUseCase(
	logger applicationservice.ILogger,
) *ErrorHandlerUseCase {
	return &ErrorHandlerUseCase{
		logger: logger,
	}
}

func (uc *ErrorHandlerUseCase) HandleErrorHandler(payload infrastructureexternallogrequest.HandleErrorExternalLog) error {
	timeOut := time.Now()

	errorMsg := applicationexception.FormatError(payload.ErrMsg).Error()
	response := createErrorResponse(payload.CorrelationID, errorMsg, payload.TimeIn, timeOut)
	logData := uc.CreateLogData(infrastructureexternallogrequest.CreateLogData{
		Req:          payload.Req,
		Response:     response,
		ResponseCode: payload.StatusCode,
		Channel:      payload.Channel,
		ReferenceNo:  payload.ReferenceNo,
		TimeIn:       payload.TimeIn,
		TimeOut:      timeOut,
		ErrMsg:       errorMsg,
		ResponseDesc: "Failed",
		ServiceName:  payload.ServiceName,
	})

	go func() {
		defer func() {
			if r := recover(); r != nil {
				uc.logger.Error("InsertExternalLog() panic on InsertExternalLog", "", "InsertExternalLog", "error", r)
			}
		}()
		uc.InsertExternalLog(payload.Ip, payload.UserName, logData)
	}()

	if payload.StatusCode != 0 {
		payload.Ctx.Status(payload.StatusCode)
	} else {
		payload.Ctx.Status(http.StatusServiceUnavailable)
	}
	return payload.Ctx.JSON(response)
}

func createErrorResponse(correlationID, errMsg string, timeIn, timeOut time.Time) infrastructureutilities.BaseResponseApi[any] {
	return infrastructureutilities.BaseResponseApi[any]{
		CorrelationID: correlationID,
		Tin:           timeIn.Format(time.RFC3339Nano),
		Tout:          timeOut.Format(time.RFC3339Nano),
		Success:       false,
		Error:         errMsg,
		Data:          nil,
	}
}

func (uc *ErrorHandlerUseCase) CreateLogData(payload infrastructureexternallogrequest.CreateLogData) infrastructureexternallogrequest.ExternalLogRequestBody {
	var exception *string
	if payload.ErrMsg != "" {
		exception = &payload.ErrMsg
	}
	return infrastructureexternallogrequest.ExternalLogRequestBody{
		TenantCode:          infrastructureconfiguration.TenantCode,
		Direction:           externalconstant.ApprovalNoteIn,
		Channel:             payload.Channel,
		ServiceName:         payload.ServiceName,
		ReferenceNo:         payload.ReferenceNo,
		RequestData:         payload.Req,
		ResponseCode:        payload.ResponseCode,
		ResponseData:        payload.Response,
		ResponseDescription: payload.ResponseDesc,
		Exception:           exception,
		TimeIN:              payload.TimeIn,
		TimeOUT:             payload.TimeOut,
	}
}

func (uc *ErrorHandlerUseCase) InsertExternalLog(Ip, username string, logData infrastructureexternallogrequest.ExternalLogRequestBody) {
	insertLog := infrastructureexternallogrequest.ExternalLogInputRequest{
		Audit: applicationmodel.AuditInfo{
			UserName: username,
			RealIp:   Ip,
		},
		PayloadBody: logData,
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				uc.logger.Error("InsertExternalLog() panic on InsertExternalLog", "", "InsertExternalLog", "error", r)
			}
		}()
		infrastructureexternallog.InsertLogExternal(insertLog)
	}()
}
