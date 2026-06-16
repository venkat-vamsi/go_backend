package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/go-user-api/internal/handler"
)

// SetupRoutes sets up all API routes
func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// Health check route
	app.Get("/health", userHandler.HealthCheck)

	// API routes
	api := app.Group("/api")

	// User routes
	users := api.Group("/users")
	users.Post("", userHandler.CreateUser)
	users.Get("", userHandler.GetAllUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)

	// 404 handler
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Not found",
		})
	})
}
