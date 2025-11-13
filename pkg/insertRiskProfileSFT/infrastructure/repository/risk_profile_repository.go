package repository

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	"E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/application/request"
	"github.com/gofiber/fiber/v2"
)

type InsertRiskProfileRepository interface {
	InsertRiskProfile(ctx *fiber.Ctx, audit applicationmodel.AuditInfo, req request.InsertRiskProfileRequestSFT, salesID string, dataCustomer customerresponse.CustomerResponse, isCustomerExist bool, configKeyValue string) (result customerresponse.CustomerRiskProfileResponse, error error)
	UpdateRiskProfile(ctx *fiber.Ctx, audit applicationmodel.AuditInfo, req request.InsertRiskProfileRequestSFT, salesID string, dataCustomer customerresponse.CustomerResponse, isCustomerExist bool, configKeyValue string) (result customerresponse.CustomerRiskProfileResponse, error error)
}

func NewRiskProfileRepository() *InsertRiskProfileRepository {
	riskProfileRepository := new(InsertRiskProfileRepository)
	return riskProfileRepository
}
