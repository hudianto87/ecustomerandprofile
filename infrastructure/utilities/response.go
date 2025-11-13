package infrastructureutilities

import (
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	"time"

	"github.com/gofiber/fiber/v2"
)

func GenerateErrorResponse(c *fiber.Ctx, correlationId string, err string, tin time.Time, data *string, code int) error {
	response := applicationresponse.ApiResponseBase[string]{}
	response.CorrelationID = correlationId
	response.Success = false
	response.Error = err
	response.Tin = tin
	response.Tout = time.Now()
	response.Data = data

	return c.Status(code).JSON(&response)
}

type BaseResponseApi[T any] struct {
	CorrelationID string `json:"correlationId"`
	Success       bool   `json:"success"`
	Error         string `json:"error"`
	Tin           string `json:"tin"`
	Tout          string `json:"tout"`
	Data          *T     `json:"data"`
}
