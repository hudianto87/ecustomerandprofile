package infrastructurecontainer

import (
	applicationservice "E-CustomerAndProfile-Service/application/service"

	auditExternal "github.com/RumbiaID/pkg-library/app/pkg/external"
)

var LOGGER applicationservice.ILogger
var DATAPUBLISHER applicationservice.IDataPublisher

var AUDITTRAIL auditExternal.AuditSvcExternal
