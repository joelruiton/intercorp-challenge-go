package http

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// Validar un token y devolver el usuario
type TokenValidator interface {
	Validate(token string) (string, error)
}

// Retorna un middleware de Fiber que exige un header Authorization.
func JWTMiddleware(validator TokenValidator) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "se requiere el header Authorization: Bearer <token>",
			})
		}

		token := strings.TrimPrefix(header, "Bearer ")
		username, err := validator.Validate(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}

		c.Locals("username", username)
		return c.Next()
	}
}
