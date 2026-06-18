package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"go-backend-task/internal/logger"
	"go-backend-task/internal/models"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// Recovery recovers from any panic occurring in route handlers, logging the stack trace and returning a 500 error envelope.
func Recovery() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				err, ok := r.(error)
				if !ok {
					err = fmt.Errorf("%v", r)
				}

				requestID, _ := c.Locals("request_id").(string)

				logger.Log.Error("Panic recovered during request handling",
					zap.Error(err),
					zap.String("request_id", requestID),
					zap.String("stack", string(debug.Stack())),
				)

				// Fiber might have already sent headers, but we check and set status 500
				_ = c.Status(http.StatusInternalServerError).JSON(models.ErrorResponse{
					Success:   false,
					Message:   "Internal server error",
					RequestID: requestID,
				})
			}
		}()

		return c.Next()
	}
}
