package infrastructureutilities

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func GenerateAuditInfo(fiberCtx *fiber.Ctx, traceID string, spanID string) applicationmodel.AuditInfo {
	auditInfo := applicationmodel.AuditInfo{
		TenantCode:    infrastructureconfiguration.TenantCode,
		UserName:      infrastructureconfiguration.HeaderUserNameValue,
		RoleName:      infrastructureconfiguration.HeaderRoleValue,
		RealIp:        "",
		CorrelationID: "",
		TraceID:       traceID,
		SpanID:        spanID,
	}

	if auditInfo.CorrelationID == "" {
		auditInfo.CorrelationID = uuid.NewString()
	}

	if auditInfo.TraceID == "" {
		auditInfo.TraceID = uuid.NewString()
	}
	if auditInfo.SpanID == "" {
		auditInfo.SpanID = uuid.NewString()
	}

	if auditInfo.RealIp == "" {
		auditInfo.RealIp = fiberCtx.IP()
	}

	if auditInfo.UserName == "" {
		auditInfo.UserName = "System"
	}

	if auditInfo.TenantCode == "" {
		auditInfo.TenantCode = "DefaultTenant"
	}

	if auditInfo.RoleName == "" {
		auditInfo.RoleName = "System-Role"
	}

	return auditInfo
}
