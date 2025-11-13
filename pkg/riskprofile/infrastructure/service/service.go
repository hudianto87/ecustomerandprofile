package riskprofileservice

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	riskprofilerequest "E-CustomerAndProfile-Service/pkg/riskprofile/application/request"
	riskprofileresponse "E-CustomerAndProfile-Service/pkg/riskprofile/application/response"
)

type RiskProfileService interface {
	GetRiskProfile(audit applicationmodel.AuditInfo, payload riskprofilerequest.RiskProfileRequest) (response riskprofileresponse.ResponseNonSFT, isSuccess bool, message string, statusCode int)
	GetRiskProfileSFT(audit applicationmodel.AuditInfo, payload riskprofilerequest.RiskProfileSFTRequest) (response riskprofileresponse.ResponseSFT, isSuccess bool, err string, errCode int)
}
