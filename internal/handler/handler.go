package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/go-user-api/internal/logger"
	"github.com/yourusername/go-user-api/internal/models"
	"github.com/yourusername/go-user-api/internal/service"
	"go.uber.org/zap"
)

type UserHandler struct {
	service   *service.UserService
	validator *models.CustomValidator
}

// NewUserHandler creates a new user handler
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{
		service:   svc,
		validator: models.NewCustomValidator(),
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestID")

	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		logger.Error("invalid request body", zap.String("request_id", requestID.(string)))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
	}

	// Validate request
	if err := h.validator.Validate(&req); err != nil {
		validationErrors := models.FormatValidationError(err)
		logger.Warn("validation failed", zap.String("request_id", requestID.(string)))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":  "Validation failed",
			"fields": validationErrors,
		})
	}

	// Create user
	user, err := h.service.CreateUser(c.Context(), &req)
	if err != nil {
		logger.Error("failed to create user", zap.String("request_id", requestID.(string)), zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "Failed to create user",
			Message: err.Error(),
		})
	}

	logger.Info("user created via API", zap.String("request_id", requestID.(string)), zap.Int32("user_id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestID")

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invalid user id", zap.String("request_id", requestID.(string)))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Invalid user ID",
			Message: "User ID must be a valid integer",
		})
	}

	user, err := h.service.GetUserByID(c.Context(), int32(id))
	if err != nil {
		logger.Error("failed to get user", zap.String("request_id", requestID.(string)), zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error:   "User not found",
			Message: err.Error(),
		})
	}

	logger.Info("user retrieved via API", zap.String("request_id", requestID.(string)), zap.Int32("user_id", user.ID))
	return c.Status(fiber.StatusOK).JSON(user)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestID")

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invalid user id", zap.String("request_id", requestID.(string)))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Invalid user ID",
			Message: "User ID must be a valid integer",
		})
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		logger.Error("invalid request body", zap.String("request_id", requestID.(string)))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
	}

	// Validate request
	if err := h.validator.Validate(&req); err != nil {
		validationErrors := models.FormatValidationError(err)
		logger.Warn("validation failed", zap.String("request_id", requestID.(string)))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":  "Validation failed",
			"fields": validationErrors,
		})
	}

	user, err := h.service.UpdateUser(c.Context(), int32(id), &req)
	if err != nil {
		logger.Error("failed to update user", zap.String("request_id", requestID.(string)), zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error:   "User not found",
			Message: err.Error(),
		})
	}

	logger.Info("user updated via API", zap.String("request_id", requestID.(string)), zap.Int32("user_id", user.ID))
	return c.Status(fiber.StatusOK).JSON(user)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	requestID := c.Locals("requestID")

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invalid user id", zap.String("request_id", requestID.(string)))
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Invalid user ID",
			Message: "User ID must be a valid integer",
		})
	}

	if err := h.service.DeleteUser(c.Context(), int32(id)); err != nil {
		logger.Error("failed to delete user", zap.String("request_id", requestID.(string)), zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
			Error:   "User not found",
			Message: err.Error(),
		})
	}

	logger.Info("user deleted via API", zap.String("request_id", requestID.(string)), zap.Int("user_id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

// GetAllUsers handles GET /users
func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {
	requestID := c.Locals("requestID")

	// Parse pagination parameters
	page := 1
	pageSize := 10

	if p := c.Query("page"); p != "" {
		if parsedPage, err := strconv.Atoi(p); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}

	if ps := c.Query("page_size"); ps != "" {
		if parsedPageSize, err := strconv.Atoi(ps); err == nil && parsedPageSize > 0 && parsedPageSize <= 100 {
			pageSize = parsedPageSize
		}
	}

	users, err := h.service.GetAllUsers(c.Context(), page, pageSize)
	if err != nil {
		logger.Error("failed to get users", zap.String("request_id", requestID.(string)), zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "Failed to get users",
			Message: err.Error(),
		})
	}

	logger.Info("users list retrieved via API", zap.String("request_id", requestID.(string)), zap.Int("count", len(users.Data)))
	return c.Status(fiber.StatusOK).JSON(users)
}

// HealthCheck handles GET /health
func (h *UserHandler) HealthCheck(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "healthy",
		"message": "API is running",
	})
}
