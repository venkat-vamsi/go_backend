package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/yourusername/go-user-api/internal/logger"
	"go.uber.org/zap"
)

// RequestID middleware adds a unique request ID to each request
func RequestID(c *fiber.Ctx) error {
	requestID := c.Get("X-Request-ID")
	if requestID == "" {
		requestID = uuid.New().String()
	}
	c.Set("X-Request-ID", requestID)
	c.Locals("requestID", requestID)
	return c.Next()
}

// RequestLogger middleware logs request details and duration
func RequestLogger(c *fiber.Ctx) error {
	start := time.Now()
	requestID := c.Get("X-Request-ID")

	// Log request
	logger.Info("incoming request",
		zap.String("request_id", requestID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.String("ip", c.IP()),
	)

	// Continue to next handler
	err := c.Next()

	// Calculate duration
	duration := time.Since(start)

	// Log response
	logger.Info("request completed",
		zap.String("request_id", requestID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.Int("status", c.Response().StatusCode()),
		zap.Duration("duration", duration),
	)

	return err
}

// ErrorHandler middleware for handling errors
func ErrorHandler(c *fiber.Ctx, err error) error {
	requestID := c.Get("X-Request-ID")

	logger.Error("request error",
		zap.String("request_id", requestID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.Error(err),
	)

	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"error":      fiber.StatusText(code),
		"message":    err.Error(),
		"request_id": requestID,
	})
}
