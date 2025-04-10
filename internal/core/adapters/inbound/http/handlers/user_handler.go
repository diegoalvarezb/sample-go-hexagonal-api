package handlers

import (
	"net/http"
	"strconv"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/application/dtos"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/application/ports/inbound"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

// UserHandler maneja las peticiones HTTP relacionadas con usuarios
type UserHandler struct {
	userService inbound.UserService
	validate    *validator.Validate
}

// NewUserHandler crea un nuevo controlador de usuarios
func NewUserHandler(userService inbound.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validate:    validator.New(),
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body dtos.CreateUserRequest true "User creation data"
// @Success 201 {object} dtos.UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users [post]
func (c *UserHandler) Register(ctx *gin.Context) {
	var req dtos.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request payload",
		})
		return
	}

	if err := c.validate.Struct(req); err != nil {
		validationErrors := err.(validator.ValidationErrors)
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation failed",
			Details: formatValidationErrors(validationErrors),
		})
		return
	}

	user, err := c.userService.CreateUser(ctx.Request.Context(), &req)
	if err != nil {
		// if errors.Is(err, entities.ErrInvalidEmail) || errors.Is(err, entities.ErrInvalidPassword) {
		// 	ctx.JSON(http.StatusBadRequest, ErrorResponse{
		// 		Error: err.Error(),
		// 	})
		// 	return
		// }
		ctx.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Failed to create user",
		})
		return
	}

	ctx.JSON(http.StatusCreated, user)
}

// GetUser godoc
// @Summary Get a user by ID
// @Description Get a user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} dtos.UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [get]
func (c *UserHandler) GetUser(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid user ID",
		})
		return
	}

	user, err := c.userService.GetUserByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, ErrorResponse{
			Error: "User not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, user)
}

// UpdateUser godoc
// @Summary Update a user
// @Description Update a user's information
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param user body dtos.UpdateUserRequest true "User update data"
// @Success 200 {object} dtos.UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [put]
func (c *UserHandler) UpdateUser(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid user ID",
		})
		return
	}

	var req dtos.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request payload",
		})
		return
	}

	if err := c.validate.Struct(req); err != nil {
		validationErrors := err.(validator.ValidationErrors)
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation failed",
			Details: formatValidationErrors(validationErrors),
		})
		return
	}

	user, err := c.userService.UpdateUser(ctx.Request.Context(), id, &req)
	if err != nil {
		ctx.JSON(http.StatusNotFound, ErrorResponse{
			Error: "User not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, user)
}

// DeleteUser godoc
// @Summary Delete a user
// @Description Delete a user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 204 "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [delete]
func (c *UserHandler) DeleteUser(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid user ID",
		})
		return
	}

	err = c.userService.DeleteUser(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Failed to delete user",
		})
		return
	}

	ctx.Status(http.StatusNoContent)
}

// ListUsers godoc
// @Summary List users
// @Description List users with pagination
// @Tags users
// @Accept json
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {array} dtos.UserResponse
// @Failure 500 {object} ErrorResponse
// @Router /users [get]
func (c *UserHandler) ListUsers(ctx *gin.Context) {
	limit := 10
	offset := 0

	if limitParam := ctx.Query("limit"); limitParam != "" {
		if val, err := strconv.Atoi(limitParam); err == nil {
			limit = val
		}
	}

	if offsetParam := ctx.Query("offset"); offsetParam != "" {
		if val, err := strconv.Atoi(offsetParam); err == nil {
			offset = val
		}
	}

	users, err := c.userService.ListUsers(ctx.Request.Context(), limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Failed to retrieve users",
		})
		return
	}

	ctx.JSON(http.StatusOK, users)
}

// ErrorResponse representa una respuesta de error
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// formatValidationErrors formatea errores de validación para respuestas API
func formatValidationErrors(errors validator.ValidationErrors) map[string]interface{} {
	result := make(map[string]interface{})

	for _, err := range errors {
		result[err.Field()] = map[string]interface{}{
			"tag":   err.Tag(),
			"value": err.Value(),
		}
	}

	return result
}
