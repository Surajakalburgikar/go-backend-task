package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	dbPool *pgxpool.Pool
}

func NewHealthHandler(dbPool *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{dbPool: dbPool}
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// HealthCheck handles GET /health and pings the database.
func (h *HealthHandler) HealthCheck(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
	defer cancel()

	err := h.dbPool.Ping(ctx)
	if err != nil {
		return c.Status(http.StatusServiceUnavailable).JSON(HealthResponse{
			Status:   "error",
			Database: "disconnected",
		})
	}

	return c.Status(http.StatusOK).JSON(HealthResponse{
		Status:   "ok",
		Database: "connected",
	})
}
