package api

import (
	"go-ecommerce-app/config"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func StartServer(config config.AppConfig) {
	app := fiber.New()

	app.Get("/health", HealthCheck)

	app.Listen(config.ServerPort)
}

func HealthCheck(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "SubhanAllah",
	})
}
