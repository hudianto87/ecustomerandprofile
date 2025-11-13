package repository

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/response"

	"github.com/gofiber/fiber/v2"
)

type MarketingRepository interface {
	InquiryMarketing(ctx *fiber.Ctx, channelID string, salesID string) response.MarketingResponse
}

func NewRiskMarketingRepository() *MarketingRepository {
	marketingRepository := new(MarketingRepository)
	return marketingRepository
}
