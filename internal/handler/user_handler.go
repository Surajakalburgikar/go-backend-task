package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-backend-task/internal/logger"
	"go-backend-task/internal/models"
	"go-backend-task/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	svc       service.UserService
	validator *validator.Validate
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{
		svc:       svc,
		validator: validator.New(),
	}
}

// CreateUser handles POST /users
// @Summary Create a new user
// @Description Creates a new user record with validation (whitespace trimming, date formatting).
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.CreateUserRequest true "User request body"
// @Success 201 {object} models.UserResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users [post]
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	// Parse JSON body
	if err := c.BodyParser(&req); err != nil {
		return h.respondWithError(c, http.StatusBadRequest, "Invalid or malformed JSON body")
	}

	// Trim whitespace from name as required
	req.Name = strings.TrimSpace(req.Name)

	// Validate request body structure
	if err := h.validator.Struct(&req); err != nil {
		validationErrors := err.(validator.ValidationErrors)
		var errMsgs []string
		for _, ve := range validationErrors {
			switch ve.Field() {
			case "Name":
				errMsgs = append(errMsgs, "name is required and cannot be empty")
			case "DOB":
				errMsgs = append(errMsgs, "dob is required and must be a valid date in YYYY-MM-DD format")
			default:
				errMsgs = append(errMsgs, fmt.Sprintf("invalid value for field %s", ve.Field()))
			}
		}
		return h.respondWithError(c, http.StatusBadRequest, strings.Join(errMsgs, ", "))
	}

	// Validate date is not in the future (checked here as well to satisfy validator rules)
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return h.respondWithError(c, http.StatusBadRequest, "dob must be a valid date in YYYY-MM-DD format")
	}
	if dob.After(time.Now().UTC()) {
		return h.respondWithError(c, http.StatusBadRequest, "dob cannot be in the future")
	}

	// Call service layer
	res, err := h.svc.CreateUser(c.UserContext(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidDOB) || errors.Is(err, service.ErrFutureDOB) {
			return h.respondWithError(c, http.StatusBadRequest, err.Error())
		}
		logger.Log.Error("Failed to create user", zap.Error(err))
		return h.respondWithError(c, http.StatusInternalServerError, "Internal server error")
	}

	return c.Status(http.StatusCreated).JSON(res)
}

// GetUserByID handles GET /users/:id
// @Summary Retrieve user by ID
// @Description Fetches a user record and dynamically calculates their age.
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} models.UserWithAgeResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		return h.respondWithError(c, http.StatusBadRequest, "id must be a positive integer")
	}

	res, err := h.svc.GetUserByID(c.UserContext(), int32(id))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.respondWithError(c, http.StatusNotFound, "User not found")
		}
		logger.Log.Error("Failed to get user", zap.Int("id", id), zap.Error(err))
		return h.respondWithError(c, http.StatusInternalServerError, "Internal server error")
	}

	return c.Status(http.StatusOK).JSON(res)
}

// UpdateUser handles PUT /users/:id
// @Summary Update an existing user
// @Description Updates user details by ID. Checks if user exists first to guarantee 404 behavior.
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body models.UpdateUserRequest true "User update details"
// @Success 200 {object} models.UserResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		return h.respondWithError(c, http.StatusBadRequest, "id must be a positive integer")
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.respondWithError(c, http.StatusBadRequest, "Invalid or malformed JSON body")
	}

	req.Name = strings.TrimSpace(req.Name)

	if err := h.validator.Struct(&req); err != nil {
		validationErrors := err.(validator.ValidationErrors)
		var errMsgs []string
		for _, ve := range validationErrors {
			switch ve.Field() {
			case "Name":
				errMsgs = append(errMsgs, "name is required and cannot be empty")
			case "DOB":
				errMsgs = append(errMsgs, "dob is required and must be a valid date in YYYY-MM-DD format")
			default:
				errMsgs = append(errMsgs, fmt.Sprintf("invalid value for field %s", ve.Field()))
			}
		}
		return h.respondWithError(c, http.StatusBadRequest, strings.Join(errMsgs, ", "))
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return h.respondWithError(c, http.StatusBadRequest, "dob must be a valid date in YYYY-MM-DD format")
	}
	if dob.After(time.Now().UTC()) {
		return h.respondWithError(c, http.StatusBadRequest, "dob cannot be in the future")
	}

	res, err := h.svc.UpdateUser(c.UserContext(), int32(id), req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.respondWithError(c, http.StatusNotFound, "User not found")
		}
		if errors.Is(err, service.ErrInvalidDOB) || errors.Is(err, service.ErrFutureDOB) {
			return h.respondWithError(c, http.StatusBadRequest, err.Error())
		}
		logger.Log.Error("Failed to update user", zap.Int("id", id), zap.Error(err))
		return h.respondWithError(c, http.StatusInternalServerError, "Internal server error")
	}

	return c.Status(http.StatusOK).JSON(res)
}

// DeleteUser handles DELETE /users/:id
// @Summary Delete user by ID
// @Description Deletes a user record by ID.
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 204 "No Content"
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		return h.respondWithError(c, http.StatusBadRequest, "id must be a positive integer")
	}

	err = h.svc.DeleteUser(c.UserContext(), int32(id))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.respondWithError(c, http.StatusNotFound, "User not found")
		}
		logger.Log.Error("Failed to delete user", zap.Int("id", id), zap.Error(err))
		return h.respondWithError(c, http.StatusInternalServerError, "Internal server error")
	}

	// 204 No Content must have empty body (no json, no string)
	return c.SendStatus(http.StatusNoContent)
}

// ListUsers handles GET /users
// @Summary List all users with pagination
// @Description Retrieves all users, paginated by page and limit parameters, with dynamic age calculation.
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 10, max: 100)"
// @Success 200 {object} models.PaginatedUsersResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users [get]
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	pageStr := c.Query("page", "1")
	limitStr := c.Query("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		return h.respondWithError(c, http.StatusBadRequest, "page query parameter must be a positive integer")
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		return h.respondWithError(c, http.StatusBadRequest, "limit query parameter must be a positive integer")
	}

	if limit > 100 {
		limit = 100 // Cap limit at 100 to prevent resource abuse
	}

	res, err := h.svc.ListUsers(c.UserContext(), page, limit)
	if err != nil {
		logger.Log.Error("Failed to list users", zap.Error(err))
		return h.respondWithError(c, http.StatusInternalServerError, "Internal server error")
	}

	return c.Status(http.StatusOK).JSON(res)
}

// Helper function to return error response in standard envelope
func (h *UserHandler) respondWithError(c *fiber.Ctx, statusCode int, message string) error {
	requestID, _ := c.Locals("request_id").(string)
	return c.Status(statusCode).JSON(models.ErrorResponse{
		Success:   false,
		Message:   message,
		RequestID: requestID,
	})
}
