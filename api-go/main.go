// Matrix API (API 1) — Go + Fiber.
// Recibe una matriz rectangular, calcula su rotación 90° y su factorización QR,
// y delega el cálculo de estadísticas a la Stats API (API 2). Protegida con JWT.
package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"reto-interseguro/api-go/internal/auth"
	"reto-interseguro/api-go/internal/client"
	"reto-interseguro/api-go/internal/config"
	"reto-interseguro/api-go/internal/handlers"
)

func main() {
	cfg := config.Load()

	statsClient := client.New(cfg.StatsAPIURL, cfg.JWTSecret)
	h := &handlers.Handler{
		JWTSecret: cfg.JWTSecret,
		AuthUser:  cfg.AuthUser,
		AuthPass:  cfg.AuthPass,
		Stats:     statsClient,
	}

	app := NewApp(h, cfg.JWTSecret)

	log.Printf("Matrix API escuchando en :%s (Stats API en %s)", cfg.Port, cfg.StatsAPIURL)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("error al iniciar el servidor: %v", err)
	}
}

// NewApp construye la aplicación Fiber con sus rutas y middlewares.
// Se expone para poder montarla en pruebas de integración.
func NewApp(h *handlers.Handler, jwtSecret string) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "matrix-api"})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", h.Health)
	app.Post("/login", h.Login)

	api := app.Group("/api/v1", auth.Middleware(jwtSecret))
	api.Post("/process", h.Process)

	return app
}
