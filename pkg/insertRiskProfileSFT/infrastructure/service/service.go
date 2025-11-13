package service

import "E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/infrastructure/repository"

func Register() {
	repository.NewRiskProfileRepository()
	repository.NewRiskEsBlogRepository()
	repository.NewRiskMarketingRepository()
}
