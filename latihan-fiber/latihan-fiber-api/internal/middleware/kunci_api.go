package middleware

import (
	"crypto/subtle"

	"github.com/gofiber/fiber/v3"
)

func KunciApi(kunciValid string) fiber.Handler {
	return func(c fiber.Ctx) error {
		kirim := c.Get("X-Api-Key")

		if kunciValid == "" ||
			subtle.ConstantTimeCompare([]byte(kirim), []byte(kunciValid)) != 1 {
			return fiber.NewError(fiber.StatusUnauthorized, "API key tidak valid atau tidak disertakan")
		}

		return c.Next()
	}
}