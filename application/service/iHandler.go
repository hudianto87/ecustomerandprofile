package applicationservice

import "github.com/gofiber/fiber/v2"

type IHandler interface {
	Health(fiberCtx *fiber.Ctx) error
}
