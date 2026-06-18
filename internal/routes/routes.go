package routes

import (
	"go-backend-task/internal/handler"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes registers handlers for the application.
func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler, healthHandler *handler.HealthHandler) {
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users/:id", userHandler.GetUserByID)
	app.Put("/users/:id", userHandler.UpdateUser)
	app.Delete("/users/:id", userHandler.DeleteUser)
	app.Get("/users", userHandler.ListUsers)
	app.Get("/health", healthHandler.HealthCheck)
}
