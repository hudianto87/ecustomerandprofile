package repository

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/response"

	"github.com/gofiber/fiber/v2"
)

type CustomerRepository interface {
	SearchCustomerByCIF(ctx *fiber.Ctx, channelID string, CIF string) response.SearchCustomerByCIFResponse
	InisialisasiInsertCustomer(req request.InsertRiskProfileRequest, salesID string, dataCoreBank interface{}, customerId int64) response.InsertCustomerResponse
	InsertCustomer(ctx *fiber.Ctx, salesID string, channelID string, dataCustomer interface{}) response.InsertCustomerResponse
	UpdateCustomer(ctx *fiber.Ctx, salesID string, channelID string, dataCustomer interface{}) error
}

func NewRiskCustomerRepository() *CustomerRepository {
	customerRepository := new(CustomerRepository)
	return customerRepository
}
