package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/interseguro/qr-api/internal/application"
	"github.com/interseguro/qr-api/internal/domain"
)

// Expone el endpoint de login.
type AuthHandler struct {
	useCase *application.AuthUseCase
}

// Crea un nuevo handler de autenticación.
func NewAuthHandler(useCase *application.AuthUseCase) *AuthHandler {
	return &AuthHandler{useCase: useCase}
}

// Registra las rutas públicas de autenticación.
func (h *AuthHandler) RegisterRoutes(app *fiber.App) {
	app.Post("/api/v1/auth/login", h.HandleLogin)
}

// HandleLogin procesa POST /api/v1/auth/login.
func (h *AuthHandler) HandleLogin(c *fiber.Ctx) error {
	var creds domain.Credentials
	if err := c.BodyParser(&creds); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cuerpo inválido, se espera { \"username\": \"...\", \"password\": \"...\" }",
		})
	}

	token, err := h.useCase.Login(creds)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"token": token})
}
