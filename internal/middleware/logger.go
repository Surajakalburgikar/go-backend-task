package middleware

import (
	"time"

	"go-backend-task/internal/logger"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// Logger middleware intercepts requests and logs metrics using structured Uber Zap logs.
func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Continue processing
		err := c.Next()

		latency := time.Since(start)
		status := c.Response().StatusCode()
		requestID, _ := c.Locals("request_id").(string)

		logger.Log.Info("HTTP Request Log",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("request_id", requestID),
		)

		return err
	}
}
