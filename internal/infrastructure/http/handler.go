package http

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/interseguro/qr-api/internal/application"
	"github.com/interseguro/qr-api/internal/domain"
)

// Expone los endpoints relacionados a la factorización QR.
type MatrixHandler struct {
	useCase *application.QRUseCase
}

// Crea un nuevo handler.
func NewMatrixHandler(useCase *application.QRUseCase) *MatrixHandler {
	return &MatrixHandler{useCase: useCase}
}

// Registra las rutas del handler en la app de Fiber.
func (h *MatrixHandler) RegisterRoutes(app *fiber.App, authMiddleware fiber.Handler) {
	api := app.Group("/api/v1")
	api.Post("/matrix/qr", authMiddleware, h.HandleQR)
	app.Get("/health", h.HandleHealth)
}

type qrRequest struct {
	Matrix domain.Matrix `json:"matrix"`
}

// POST /api/v1/matrix/qr.
func (h *MatrixHandler) HandleQR(c *fiber.Ctx) error {
	var req qrRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cuerpo de la solicitud inválido, se espera { \"matrix\": [[...]] }",
		})
	}

	token := strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
	result, err := h.useCase.Execute(req.Matrix, token)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// Endpoint simple para verificar disponibilidad.
func (h *MatrixHandler) HandleHealth(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
}
