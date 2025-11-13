package service

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/infrastructure/repository"
)

func Register() {
	repository.NewRiskProfileRepository()
	repository.NewRiskCustomerRepository()
	repository.NewRiskQuestionnerRepository()
	repository.NewRiskEsBlogRepository()
	repository.NewRiskMarketingRepository()
	repository.NewRiskCoreBankRepository()
}
