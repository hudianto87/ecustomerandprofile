package repository

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfile/application/response"

	"github.com/gofiber/fiber/v2"
)

type QuestionnerRepository interface {
	InquiryGetAnswer(ctx *fiber.Ctx, channelID string) response.GetAnswerResponse
	InquiryGetAnswerById(ctx *fiber.Ctx, channelID string, id string) response.GetAnswerResponse
	InquiryGetAnswerBySeqNo(ctx *fiber.Ctx, channelID string, id string, seqNo int, investorType string) response.GetAnswerResponse
	InsertAnswer(ctx *fiber.Ctx, channelID string, req interface{}, investorType string) response.GetAnswerResponse
}

func NewRiskQuestionnerRepository() *QuestionnerRepository {
	questionnerRepository := new(QuestionnerRepository)
	return questionnerRepository
}
