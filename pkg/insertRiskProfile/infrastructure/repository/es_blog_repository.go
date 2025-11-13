package repository

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/request"
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/response"

	"github.com/gofiber/fiber/v2"
)

type EsBlogRepository interface {
	EsBlogLog(req request.InsertRiskProfileRequest) response.EsBlogLogResponse
	InsertLog(ctx *fiber.Ctx, channelID string, req interface{}) error
}

func NewRiskEsBlogRepository() *EsBlogRepository {
	esBlogRepository := new(EsBlogRepository)
	return esBlogRepository
}
