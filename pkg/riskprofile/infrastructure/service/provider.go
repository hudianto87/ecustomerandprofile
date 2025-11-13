package riskprofileservice

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	riskprofilerequest "E-CustomerAndProfile-Service/pkg/riskprofile/application/request"
	riskprofileresponse "E-CustomerAndProfile-Service/pkg/riskprofile/application/response"
	riskprofileusecase "E-CustomerAndProfile-Service/pkg/riskprofile/application/usecase"
	"log/slog"
	"net/http"
)

type serviceRiskProfileProvider struct{}

func NewRiskProfileService() RiskProfileService {
	return &serviceRiskProfileProvider{}
}

func (p *serviceRiskProfileProvider) GetRiskProfile(audit applicationmodel.AuditInfo, payload riskprofilerequest.RiskProfileRequest) (response riskprofileresponse.ResponseNonSFT, isSuccess bool, err string, errCode int) {
	executeGetProfile, isSuccess, errMsg, errCode := riskprofileusecase.Execute(audit, payload)

	if !isSuccess {
		slog.Warn("get risk profile not success", "error", errMsg, "error_code", errCode, "response", response)
		return response, false, errMsg, errCode
	}
	slog.Info("get risk profile success")
	return executeGetProfile, true, "", http.StatusOK
}

func (p *serviceRiskProfileProvider) GetRiskProfileSFT(audit applicationmodel.AuditInfo, payload riskprofilerequest.RiskProfileSFTRequest) (response riskprofileresponse.ResponseSFT, isSuccess bool, err string, errCode int) {
	executeSFT, isSuccess, errMsg, errCode := riskprofileusecase.ExecuteSFT(audit, payload)

	if !isSuccess {
		return response, false, errMsg, errCode
	}

	return executeSFT, true, "", http.StatusOK
}
