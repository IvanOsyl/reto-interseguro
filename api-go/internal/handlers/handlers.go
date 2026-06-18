// Package handlers contiene los controladores HTTP (Fiber) de la Matrix API.
package handlers

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"

	"reto-interseguro/api-go/internal/auth"
	"reto-interseguro/api-go/internal/client"
	"reto-interseguro/api-go/internal/matrix"
)

// StatsFetcher abstrae la llamada a la Stats API (permite inyectar un mock).
type StatsFetcher interface {
	FetchStatistics(matrices []client.NamedMatrix) (json.RawMessage, error)
}

// Handler agrupa las dependencias de los controladores.
type Handler struct {
	JWTSecret string
	AuthUser  string
	AuthPass  string
	Stats     StatsFetcher
}

// loginRequest representa el cuerpo de /login.
type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// processRequest representa el cuerpo de /api/v1/process.
type processRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

// Health responde el estado del servicio.
func (h *Handler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok", "service": "matrix-api"})
}

// Login valida credenciales demo y emite un JWT.
func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}
	if req.Username != h.AuthUser || req.Password != h.AuthPass {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "credenciales inválidas"})
	}
	token, err := auth.GenerateToken(h.JWTSecret, req.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "no se pudo emitir el token"})
	}
	return c.JSON(fiber.Map{"token": token, "expires_in": int(auth.TokenTTL.Seconds())})
}

// Process valida la matriz, calcula rotación 90° y QR, y agrega las estadísticas
// devueltas por la Stats API.
func (h *Handler) Process(c *fiber.Ctx) error {
	var req processRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "JSON inválido"})
	}
	if err := matrix.Validate(req.Matrix); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	rotated := matrix.Rotate90(req.Matrix)
	q, r := matrix.QR(req.Matrix)

	matrices := []client.NamedMatrix{
		{Name: "original", Data: req.Matrix},
		{Name: "rotated", Data: rotated},
		{Name: "Q", Data: q},
		{Name: "R", Data: r},
	}

	stats, err := h.Stats.FetchStatistics(matrices)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"original":   req.Matrix,
		"rotated":    rotated,
		"qr":         fiber.Map{"Q": q, "R": r},
		"statistics": json.RawMessage(stats),
	})
}
