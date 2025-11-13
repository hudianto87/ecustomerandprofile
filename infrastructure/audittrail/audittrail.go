package infrastructureaudittrail

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"

	auditExternal "github.com/RumbiaID/pkg-library/app/pkg/external"
)

func NewAuditTrail() auditExternal.AuditSvcExternal {
	return auditExternal.NewAuditSvcExternalImpl(&auditExternal.AuditSvcExternalImpl{
		AuditSvcURL:    infrastructureconfiguration.AuditTrailEndpoint,
		AuditSvcAPIKey: infrastructureconfiguration.AuditTrailApiKey,
	})
}
