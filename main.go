package main

import (
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/interseguro/qr-api/internal/application"
	authInfra "github.com/interseguro/qr-api/internal/infrastructure/auth"
	"github.com/interseguro/qr-api/internal/infrastructure/client"
	"github.com/interseguro/qr-api/internal/infrastructure/decomposer"
	httpAdapter "github.com/interseguro/qr-api/internal/infrastructure/http"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := getEnv("PORT", "3000")
	nodeAPIURL := getEnv("NODE_API_URL", "http://localhost:3001")
	jwtSecret := getEnv("JWT_SECRET", "dev-secret-change-me")
	demoUsername := getEnv("DEMO_USERNAME", "admin")
	demoPassword := getEnv("DEMO_PASSWORD", "admin123")

	// Composición de dependencias (inyección manual): la capa de aplicación recibe implementaciones concretas de sus puertos.
	qrDecomposer := decomposer.NewGramSchmidtDecomposer()
	statsClient := client.NewNodeStatsClient(nodeAPIURL)
	qrUseCase := application.NewQRUseCase(qrDecomposer, statsClient)

	jwtService := authInfra.NewJWTService(jwtSecret, time.Hour)
	authUseCase := application.NewAuthUseCase(jwtService, demoUsername, demoPassword)

	matrixHandler := httpAdapter.NewMatrixHandler(qrUseCase)
	authHandler := httpAdapter.NewAuthHandler(authUseCase)
	authMiddleware := httpAdapter.JWTMiddleware(jwtService)

	app := fiber.New(fiber.Config{
		AppName: "QR Matrix API",
	})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	authHandler.RegisterRoutes(app)
	matrixHandler.RegisterRoutes(app, authMiddleware)

	log.Printf("QR API escuchando en el puerto %s (Node API en %s)", port, nodeAPIURL)
	log.Fatal(app.Listen(":" + port))
}
