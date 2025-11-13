package repository

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/application/response"

	"github.com/gofiber/fiber/v2"
)

type MarketingRepository interface {
	InquiryMarketing(ctx *fiber.Ctx, channelID string, salesID string, salesCode string) response.MarketingResponse
}

func NewRiskMarketingRepository() *MarketingRepository {
	marketingRepository := new(MarketingRepository)
	return marketingRepository
}
