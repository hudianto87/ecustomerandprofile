package repository

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	customerresponse "E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	v2questionanswerapplicationresponse "E-CustomerAndProfile-Service/pkg/questionanswer/application/response"
	"github.com/gofiber/fiber/v2"
)

type InsertRiskProfileRepository interface {
	InsertRiskProfile(ctx *fiber.Ctx, audit applicationmodel.AuditInfo, req request.InsertRiskProfileRequest, salesID string, dataCustomer customerresponse.CustomerResponse, isCustomerExist bool, configKeyValue string, inqAnswerByIds v2questionanswerapplicationresponse.QuestionAnswerResponse) (result customerresponse.CustomerRiskProfileResponse, error error)
	UpdateRiskProfile(ctx *fiber.Ctx, audit applicationmodel.AuditInfo, req request.InsertRiskProfileRequest, salesID string, dataCustomer customerresponse.CustomerResponse, configKeyValue string, inqAnswerByIds v2questionanswerapplicationresponse.QuestionAnswerResponse) (result customerresponse.CustomerRiskProfileResponse, error error)
}

func NewRiskProfileRepository() *InsertRiskProfileRepository {
	riskProfileRepository := new(InsertRiskProfileRepository)
	return riskProfileRepository
}
