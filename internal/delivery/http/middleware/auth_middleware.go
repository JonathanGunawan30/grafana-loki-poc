package middleware

import (
	"jonathangunawan30/rately/internal/entity/response"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/valyala/fasthttp"
)

func AuthMiddleware(log *logrus.Logger, config *viper.Viper) fiber.Handler {
	return func(c fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		secretKey := config.GetString("X_API_KEY")
		if apiKey != secretKey {
			log.Warnf("Unauthorized access attempt with API Key: %s", apiKey)
			status := fiber.StatusUnauthorized

			return c.Status(status).JSON(response.WebResponseError{
				Code:   status,
				Status: fasthttp.StatusMessage(status),
				Error:  "Unauthorized",
			})
		}
		return c.Next()
	}
}
