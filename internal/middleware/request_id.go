package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RequestID generates a unique ID for each incoming request and sets it in headers and context.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		rid := c.Get(fiber.HeaderXRequestID)
		if rid == "" {
			rid = uuid.New().String()
		}

		c.Set(fiber.HeaderXRequestID, rid)
		c.Locals("request_id", rid)

		return c.Next()
	}
}
