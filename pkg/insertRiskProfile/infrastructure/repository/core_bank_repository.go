package repository

import (
	customerresponse "E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	"github.com/gofiber/fiber/v2"
)

type CoreBankRepository interface {
	InquiryCoreBank(ctx *fiber.Ctx, channelID string, CIF string) (result customerresponse.CustomerResponse, error error)
}

func NewRiskCoreBankRepository() *CoreBankRepository {
	coreBankRepository := new(CoreBankRepository)
	return coreBankRepository
}
