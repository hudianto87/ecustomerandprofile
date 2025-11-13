package repository

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/application/request"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/application/response"

	"github.com/gofiber/fiber/v2"
)

type EsBlogRepository interface {
	EsBlogLog(req request.InsertRiskProfileRequestSFT) response.EsBlogLogResponse
	InsertLog(ctx *fiber.Ctx, channelID string, req interface{}) error
}

func NewRiskEsBlogRepository() *EsBlogRepository {
	esBlogRepository := new(EsBlogRepository)
	return esBlogRepository
}
