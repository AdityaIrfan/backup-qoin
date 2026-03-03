package controllers

import (
	"backend/contracts"
	"backend/helpers"
	"backend/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthController handles authentication HTTP requests
type AuthController struct {
	userService contracts.UserService
}

// NewAuthController creates a new auth controller instance
func NewAuthController(userService contracts.UserService) *AuthController {
	return &AuthController{
		userService: userService,
	}
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Username             string `json:"username" binding:"required"`
	Password             string `json:"password" binding:"required"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required"`
}

// Login handles user login requests
// @Summary Login
// @Description Authenticate user with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} models.LoginResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req LoginRequest

	// Bind JSON request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "invalid request format",
		})
		return
	}

	// Validate password confirmation
	if req.Password != req.PasswordConfirmation {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "password confirmation does not match",
			Details: []models.ValidationErrorField{
				{
					Field:   "password_confirmation",
					Message: "does not match password",
				},
			},
		})
		return
	}

	// Validate username requirements
	usernameErrors := helpers.ValidateUsernameRequirements(req.Username)
	if len(usernameErrors) > 0 {
		details := make([]models.ValidationErrorField, 0, len(usernameErrors))
		for _, msg := range usernameErrors {
			details = append(details, models.ValidationErrorField{
				Field:   "username",
				Message: msg,
			})
		}
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation failed",
			Details: details,
		})
		return
	}

	// Validate password requirements
	passwordErrors := helpers.ValidatePasswordRequirements(req.Password)
	if len(passwordErrors) > 0 {
		details := make([]models.ValidationErrorField, 0, len(passwordErrors))
		for _, msg := range passwordErrors {
			details = append(details, models.ValidationErrorField{
				Field:   "password",
				Message: msg,
			})
		}
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation failed",
			Details: details,
		})
		return
	}

	// Call service layer
	token, err := c.userService.Login(req.Username, req.Password)
	if err != nil {
		errorMessage := err.Error()

		// Check if user needs to register
		if strings.Contains(errorMessage, "please register first") {
			ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error: errorMessage,
			})
			return
		}

		// Check for invalid password
		if strings.Contains(errorMessage, "invalid password") {
			ctx.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "invalid credentials",
			})
			return
		}

		// Internal server error
		ctx.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "internal server error",
		})
		return
	}

	// Return success response
	ctx.JSON(http.StatusOK, models.LoginResponse{
		Token: token,
	})
}

// RegisterRequest represents the registration request body
type RegisterRequest struct {
	Username             string `json:"username" binding:"required"`
	Password             string `json:"password" binding:"required"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required"`
}

// Register handles user registration requests
// @Summary Register
// @Description Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req RegisterRequest

	// Bind JSON request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "invalid request format",
		})
		return
	}

	// Validate password confirmation
	if req.Password != req.PasswordConfirmation {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "password confirmation does not match",
			Details: []models.ValidationErrorField{
				{
					Field:   "password_confirmation",
					Message: "does not match password",
				},
			},
		})
		return
	}

	// Validate username requirements
	usernameErrors := helpers.ValidateUsernameRequirements(req.Username)
	if len(usernameErrors) > 0 {
		details := make([]models.ValidationErrorField, 0, len(usernameErrors))
		for _, msg := range usernameErrors {
			details = append(details, models.ValidationErrorField{
				Field:   "username",
				Message: msg,
			})
		}
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation failed",
			Details: details,
		})
		return
	}

	// Validate password requirements
	passwordErrors := helpers.ValidatePasswordRequirements(req.Password)
	if len(passwordErrors) > 0 {
		details := make([]models.ValidationErrorField, 0, len(passwordErrors))
		for _, msg := range passwordErrors {
			details = append(details, models.ValidationErrorField{
				Field:   "password",
				Message: msg,
			})
		}
		ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "validation failed",
			Details: details,
		})
		return
	}

	// Call service layer
	err := c.userService.Register(req.Username, req.Password)
	if err != nil {
		errorMessage := err.Error()

		// Check if username already exists
		if strings.Contains(errorMessage, "username already exists") {
			ctx.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error: "username already exists",
			})
			return
		}

		// Internal server error
		ctx.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "internal server error",
		})
		return
	}

	// Return success response
	ctx.JSON(http.StatusOK, gin.H{
		"message": "registration successful",
	})
}
