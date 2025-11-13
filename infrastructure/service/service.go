package infrastructureservice

import (
	"E-CustomerAndProfile-Service/infrastructure"
	infrastructurecontainer "E-CustomerAndProfile-Service/infrastructure/container"
	infrastructurelogging "E-CustomerAndProfile-Service/infrastructure/logging"
	insertRiskprofileinfrastructureservice "E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/service"
	insertRiskprofileinSFTfrastructureservice "E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/infrastructure/service"
)

func Register() {
	infrastructurecontainer.LOGGER = infrastructurelogging.NewLogger(infrastructure.ZAPLOGGER)
	//infrastructurecontainer.DATAPUBLISHER = infrastructuredatapublisher.NewDataPublisher(infrastructure.RDS, infrastructurecontainer.LOGGER)
	//infrastructurecontainer.AUDITTRAIL = infrastructureaudittrail.NewAuditTrail()

	//v2riskprofileinfrastructureservice.Register()

	//insertRiskProfile dev_nardi
	insertRiskprofileinfrastructureservice.Register()
	insertRiskprofileinSFTfrastructureservice.Register()
}
