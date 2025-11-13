package sbninquiryinvestorhandler

import (
	applicationexception "E-CustomerAndProfile-Service/application/exception"
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	applicationservice "E-CustomerAndProfile-Service/application/service"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	sbninquiryinvestormodel "E-CustomerAndProfile-Service/pkg/sbninquiryinvestor/aplication/model"
	sbninquiryinvestorrequest "E-CustomerAndProfile-Service/pkg/sbninquiryinvestor/aplication/request"
	"context"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type sbninquiryinvestorhandler struct {
	validator                 *validator.Validate
	inquirySBNInvestorUsecase applicationservice.IUseCase[sbninquiryinvestormodel.SBNInquiryInvestorInput, sbninquiryinvestormodel.SBNInquiryInvestorOutput]
}

func NewSbninquiryinvestorHandler(
	validator *validator.Validate,
	inquirySBNInvestorUsecase applicationservice.IUseCase[sbninquiryinvestormodel.SBNInquiryInvestorInput, sbninquiryinvestormodel.SBNInquiryInvestorOutput],
) *sbninquiryinvestorhandler {
	return &sbninquiryinvestorhandler{validator: validator, inquirySBNInvestorUsecase: inquirySBNInvestorUsecase}

}

func (h *sbninquiryinvestorhandler) generateAuditInfo(c *fiber.Ctx, traceID string, spanID string) applicationmodel.AuditInfo {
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

func (handler *sbninquiryinvestorhandler) SBNInquiryInvestor(c *fiber.Ctx) error {
	timeIn := time.Now()
	// Use the global TracerProvider.
	tr := otel.Tracer("handler-bancassurancemappingHandler")
	ctx, span := tr.Start(c.UserContext(), "Select", oteltrace.WithAttributes(attribute.String("CorrelationID", uuid.NewString())))
	defer span.End()

	requestData := sbninquiryinvestorrequest.Sbninquiryinvestorrequest{}
	auditInfo := handler.generateAuditInfo(c, span.SpanContext().TraceID().String(), span.SpanContext().SpanID().String())
	ctx = context.WithValue(ctx, "CorrelationID", auditInfo.CorrelationID)
	ctx = context.WithValue(ctx, "TenantCode", auditInfo.TenantCode)
	ctx = context.WithValue(ctx, "RealIp", auditInfo.RealIp)
	ctx = context.WithValue(ctx, "UserName", auditInfo.UserName)
	if err := c.BodyParser(&requestData); err != nil {
		return applicationexception.GenerateErrorResponse(c, auditInfo.CorrelationID, err.Error(), timeIn, nil, http.StatusBadRequest)
	}

	if err := handler.validator.Struct(&requestData); err != nil {
		return applicationexception.GenerateErrorResponse(c, auditInfo.CorrelationID, err.Error(), timeIn, nil, http.StatusBadRequest)
	}

	input := sbninquiryinvestormodel.SBNInquiryInvestorInput{}
	input.AuditInfo = auditInfo
	input.CIF = requestData.CIF
	input.ChannelID = requestData.ChannelID

	output, err := handler.inquirySBNInvestorUsecase.Execute(ctx, input)
	if err != nil {
		return applicationexception.GenerateErrorResponseWithData[sbninquiryinvestormodel.SBNInquiryInvestorOutput](c, auditInfo.CorrelationID, err.Error(), timeIn, &output, http.StatusUnprocessableEntity)
	}

	result := applicationresponse.ApiResponseBase[sbninquiryinvestormodel.SBNInquiryInvestorOutput]{}
	result.CorrelationID = auditInfo.CorrelationID
	result.Error = ""
	result.Success = true
	result.Tin = timeIn
	result.Tout = time.Now()
	result.Data = &output

	return c.JSON(result)
}
