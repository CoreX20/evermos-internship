package config

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func NewFiber() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			message := "Internal Server Error"

			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				message = e.Message
			}

			return c.Status(code).JSON(model.WebResponse[any]{
				Status:  false,
				Message: message,
				Errors:  utils.StringPtr(err.Error()),
			})
		},
	})

	app.Use(logger.New())
	app.Use(cors.New())

	return app
}