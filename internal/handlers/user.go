package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	repositories "github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	services "github.com/Twin-Byte-Solution/employeelist-backend/internal/services"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {

	userService services.UserServiceInterface
}

func NewUserHandler(userService services.UserServiceInterface) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// formatValidationError formats validation errors into user-friendly messages
func formatValidationError(err error) string {
	errStr := err.Error()
	
	// Handle specific validation errors
	if strings.Contains(errStr, "Email") && strings.Contains(errStr, "email") {
		return "Please provide a valid email address (e.g., user@example.com)"
	}
	if strings.Contains(errStr, "FirstName") && strings.Contains(errStr, "required") {
		return "First name is required"
	}
	if strings.Contains(errStr, "LastName") && strings.Contains(errStr, "required") {
		return "Last name is required"
	}
	if strings.Contains(errStr, "Password") && strings.Contains(errStr, "min") {
		return "Password must be at least 6 characters long"
	}
	if strings.Contains(errStr, "Password") && strings.Contains(errStr, "required") {
		return "Password is required"
	}
	if strings.Contains(errStr, "Role") && strings.Contains(errStr, "oneof") {
		return "Role must be one of: admin, employee"
	}
	if strings.Contains(errStr, "Role") && strings.Contains(errStr, "required") {
		return "Role is required"
	}
	if strings.Contains(errStr, "Status") && strings.Contains(errStr, "required") {
		return "Status is required"
	}
	
	// Default fallback - clean up the technical error message
	if strings.Contains(errStr, "Key:") {
		// Extract field name and error type
		parts := strings.Split(errStr, "Error:Field validation for '")
		if len(parts) > 1 {
			fieldPart := strings.Split(parts[1], "'")
			if len(fieldPart) > 0 {
				fieldName := fieldPart[0]
				// Convert field name to user-friendly format
				fieldName = strings.Replace(fieldName, "CreateUserRequest.", "", 1)
				fieldName = strings.Replace(fieldName, "UpdateUserRequest.", "", 1)
				fieldName = strings.Replace(fieldName, "UpdateStatusRequest.", "", 1)
				
				if strings.Contains(errStr, "required") {
					return strings.Title(fieldName) + " is required"
				}
				if strings.Contains(errStr, "email") {
					return "Please provide a valid email address"
				}
				if strings.Contains(errStr, "min") {
					return strings.Title(fieldName) + " is too short"
				}
			}
		}
	}
	
	// Fallback to a generic message
	return "Please check your input and try again"
}

// Get all users
// @Summary Get all users
// @Description Retrieve a list of all users with optional pagination and sorting
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number (default: 1)" minimum(1)
// @Param limit query int false "Number of users per page (default: 10, max: 100)" minimum(1) maximum(100)
// @Param sort_field query string false "Field to sort by (name, email, status, role, created_at)" Enums(name, email, status, role, created_at)
// @Param sort_order query string false "Sort order (asc, desc)" Enums(asc, desc)
// @Success 200 {object} models.PaginatedUsersResponse "Users retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid pagination or sorting parameters"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	var sortParams models.PaginationWithSortParams
	
	// Set default values
	sortParams.Page = 1
	sortParams.Limit = 10
	sortParams.SortOrder = "asc"
	
	// Bind query parameters
	if err := c.ShouldBindQuery(&sortParams); err != nil {
		response.SendValidationError(c, "Invalid pagination or sorting parameters")
		return
	}

	users, err := h.userService.GetAllUsersPaginatedWithSort(sortParams.Page, sortParams.Limit, sortParams.SortField, sortParams.SortOrder)
	if err != nil {
		response.SendInternalError(c, "Failed to fetch users")
		return
	}

	response.SendSuccess(c, "Users retrieved successfully", users)
}

// Search users
// @Summary Search users
// @Description Search users by name, email, or role with pagination
// @Tags users
// @Accept json
// @Produce json
// @Param search query string true "Search query (name, email, or role)" minlength(1) maxlength(100)
// @Param page query int false "Page number (default: 1)" minimum(1)
// @Param limit query int false "Number of users per page (default: 10, max: 100)" minimum(1) maximum(100)
// @Success 200 {object} models.PaginatedUsersResponse "Search results retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid search parameters"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/search [get]
func (h *UserHandler) SearchUsers(c *gin.Context) {
	var searchParams models.SearchParams
	
	// Manually parse query parameters
	searchQuery := c.Query("search")
	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	
	// Set default values
	searchParams.Page = 1
	searchParams.Limit = 10
	
	// Parse page parameter
	if pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			searchParams.Page = page
		}
	}
	
	// Parse limit parameter
	if limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 100 {
			searchParams.Limit = limit
		}
	}
	
	// Set search query
	searchParams.Query = strings.TrimSpace(searchQuery)
	
	// Validate search query
	if searchParams.Query == "" {
		response.SendValidationError(c, "Search query is required")
		return
	}
	
	if len(searchParams.Query) < 1 || len(searchParams.Query) > 100 {
		response.SendValidationError(c, "Search query must be between 1 and 100 characters")
		return
	}

	users, err := h.userService.SearchUsers(searchParams.Query, searchParams.Page, searchParams.Limit)
	if err != nil {
		if err == repositories.ErrUserNotFound {
			// Return empty results instead of error for no matches
			emptyResponse := &models.PaginatedUsersResponse{
				Data: []models.User{},
				Pagination: models.PaginationInfo{
					Page:       searchParams.Page,
					Limit:      searchParams.Limit,
					Total:      0,
					TotalPages: 0,
				},
			}
			response.SendSuccess(c, "No users found matching your search", emptyResponse)
			return
		}
		response.SendInternalError(c, "Failed to search users")
		return
	}

	response.SendSuccess(c, "Search results retrieved successfully", users)
}

// Get user by ID
// @Summary Get user by ID
// @Description Retrieve a specific user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} models.UserResponse "User retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid user ID"
// @Failure 404 {object} models.ErrorResponse "User not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid user ID format")
		return
	}

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		if err == repositories.ErrUserNotFound {
			response.SendNotFound(c, "User not found")
			return
		}
		response.SendInternalError(c, "Failed to fetch user")
		return
	}

	response.SendSuccess(c, "User retrieved successfully", user)
}

// Get users by role
// @Summary Get users by role
// @Description Retrieve users filtered by role with optional pagination
// @Tags users
// @Accept json
// @Produce json
// @Param role path string true "User role"
// @Param page query int false "Page number (default: 1)" minimum(1)
// @Param limit query int false "Number of users per page (default: 10, max: 100)" minimum(1) maximum(100)
// @Success 200 {object} models.PaginatedUsersResponse "Users retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid role parameter or pagination parameters"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/role/{role} [get]
func (h *UserHandler) GetUsersByRole(c *gin.Context) {
	role := c.Param("role")
	if role == "" {
		response.SendValidationError(c, "Role parameter is required")
		return
	}

	var paginationParams models.PaginationParams
	
	// Set default values
	paginationParams.Page = 1
	paginationParams.Limit = 15
	
	// Bind query parameters
	if err := c.ShouldBindQuery(&paginationParams); err != nil {
		response.SendValidationError(c, "Invalid pagination parameters")
		return
	}

	users, err := h.userService.GetUsersByRolePaginated(role, paginationParams.Page, paginationParams.Limit)
	if err != nil {
		response.SendInternalError(c, "Failed to fetch users by role")
		return
	}

	response.SendSuccess(c, "Users retrieved successfully", users)
}

// Create new user
// @Summary Create new user
// @Description Create a new user account
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.CreateUserRequest true "User creation data"
// @Success 201 {object} models.UserResponse "User created successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request data"
// @Failure 409 {object} models.ErrorResponse "User already exists"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, formatValidationError(err))
		return
	}

	user, err := h.userService.CreateUser(&req)
	if err != nil {
		if err == repositories.ErrUserExists {
			response.SendConflict(c, "User with this email already exists")
			return
		}
		response.SendInternalError(c, "Failed to create user")
		return
	}

	response.SendSuccess(c, "User created successfully", user, http.StatusCreated)
}

// Update user info
// @Summary Update user information
// @Description Update user details (name, email, role)
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body models.UpdateUserRequest true "User update data"
// @Success 200 {object} models.UserResponse "User updated successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request data"
// @Failure 404 {object} models.ErrorResponse "User not found"
// @Failure 409 {object} models.ErrorResponse "Email already exists"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid user ID format")
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, formatValidationError(err))
		return
	}

	user, err := h.userService.UpdateUser(id, &req)
	if err != nil {
		if err == repositories.ErrUserNotFound {
			response.SendNotFound(c, "User not found")
			return
		}
		if err == repositories.ErrUserExists {
			response.SendConflict(c, "User with this email already exists")
			return
		}
		response.SendInternalError(c, "Failed to update user")
		return
	}

	response.SendSuccess(c, "User updated successfully", user)
}

// Update user status
// @Summary Update user status
// @Description Update user active/inactive status
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body models.UpdateStatusRequest true "Status update data"
// @Success 200 {object} models.MessageResponse "User status updated successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request data"
// @Failure 404 {object} models.ErrorResponse "User not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/{id}/status [put]
func (h *UserHandler) UpdateUserStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid user ID format")
		return
	}

	var req models.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, formatValidationError(err))
		return
	}

	if err := h.userService.UpdateUserStatus(id, req.Status); err != nil {
		if err == repositories.ErrUserNotFound {
			response.SendNotFound(c, "User not found")
			return
		}
		response.SendInternalError(c, "Failed to update user status")
		return
	}

	response.SendSuccess(c, "User status updated successfully", nil)
}

// Change password
// @Summary Change password
// @Description Change user password (current password is optional for admin users)
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body models.ChangePasswordRequest true "Password change data"
// @Success 200 {object} models.MessageResponse "Password changed successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request data or incorrect current password"
// @Failure 404 {object} models.ErrorResponse "User not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/{id}/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid user ID format")
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Log the actual error for debugging
		log.Printf("Password change binding error: %v", err)
		response.SendValidationError(c, formatValidationError(err))
		return
	}

	// Log for debugging
	log.Printf("Password change request for user %s - CurrentPassword provided: %v, NewPassword length: %d", 
		id.String(), req.CurrentPassword != nil, len(req.NewPassword))

	if err := h.userService.ChangePassword(id, &req); err != nil {
		if err == repositories.ErrUserNotFound {
			response.SendNotFound(c, "User not found")
			return
		}
		response.SendValidationError(c, "Current password is incorrect")
		return
	}

	response.SendSuccess(c, "Password changed successfully", nil)
}

// Reset password (admin function)
// @Summary Reset password
// @Description Reset user password (admin function)
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body models.ResetPasswordRequest true "Password reset data"
// @Success 200 {object} models.MessageResponse "Password reset successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request data"
// @Failure 404 {object} models.ErrorResponse "User not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/{id}/reset-password [put]
func (h *UserHandler) ResetPassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	var req models.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": formatValidationError(err),
		})
		return
	}

	if err := h.userService.ResetPassword(id, &req); err != nil {
		if err == repositories.ErrUserNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to reset password",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password reset successfully",
	})
}

// Forgot password
// @Summary Forgot password
// @Description Send password reset email
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.ForgotPasswordRequest true "Email for password reset"
// @Success 200 {object} models.MessageResponse "Password reset email sent"
// @Failure 400 {object} models.ErrorResponse "Invalid request data"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /auth/forgot-password [post]
func (h *UserHandler) ForgotPassword(c *gin.Context) {
	var req models.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, formatValidationError(err))
		return
	}

	err := h.userService.ForgotPassword(&req)
	if err != nil {
		// User not found - return short message without revealing user existence
		if err.Error() == "user_not_found_silent" {
			response.SendSuccess(c, "Contact your administrator to create an account.", nil)
			return
		}
		
		// Email sending error
		if strings.Contains(err.Error(), "email sending failed:") {
			log.Printf("[HANDLER] [ERROR] Email sending failed: %v", err)
			response.SendError(c, "Failed to send email. Please try again.", http.StatusInternalServerError, err.Error())
			return
		}
		
		// Other errors
		log.Printf("[HANDLER] [ERROR] Unexpected error: %v", err)
		response.SendError(c, "An error occurred. Please try again.", http.StatusInternalServerError, err.Error())
		return
	}

	// Email sent successfully
	response.SendSuccess(c, "Reset link sent to your email.", nil)
}

// Validate reset token
// @Summary Validate reset token
// @Description Check if a password reset token is valid and not expired
// @Tags authentication
// @Accept json
// @Produce json
// @Param token query string true "Reset token"
// @Success 200 {object} models.MessageResponse "Token is valid"
// @Failure 400 {object} models.ErrorResponse "Token parameter missing"
// @Failure 401 {object} models.ErrorResponse "Invalid or expired token"
// @Router /auth/validate-reset-token [get]
func (h *UserHandler) ValidateResetToken(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		response.SendError(c, "Token parameter is required", http.StatusBadRequest, "missing_token")
		return
	}

	err := h.userService.ValidateResetToken(token)
	if err != nil {
		if err.Error() == "invalid or expired reset token" {
			// Check if token exists but is expired or used
			resetToken, tokenErr := h.userService.GetResetTokenDetails(token)
			if tokenErr == nil && resetToken != nil {
				if resetToken.Used {
					response.SendError(c, "This reset token has already been used. Please request a new password reset.", http.StatusUnauthorized, "token_already_used")
					return
				}
				if time.Now().After(resetToken.ExpiresAt) {
					response.SendError(c, "This reset token has expired. Please request a new password reset.", http.StatusUnauthorized, "token_expired")
					return
				}
			}
			response.SendError(c, "Invalid or expired reset token. Please request a new password reset.", http.StatusUnauthorized, err.Error())
			return
		}
		response.SendInternalError(c, "Failed to validate token")
		return
	}

	response.SendSuccess(c, "Token is valid", nil)
}

// Reset password with token
// @Summary Reset password with token
// @Description Reset user password using a reset token and return auth tokens for auto-login
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body models.ResetPasswordWithTokenRequest true "Reset password data"
// @Success 200 {object} models.AuthResponseWrapper "Password reset successfully, user logged in"
// @Failure 400 {object} models.ErrorResponse "Invalid request data"
// @Failure 401 {object} models.ErrorResponse "Invalid or expired token"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /auth/reset-password [post]
func (h *UserHandler) ResetPasswordWithToken(c *gin.Context) {
	var req models.ResetPasswordWithTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, formatValidationError(err))
		return
	}

	authResponse, err := h.userService.ResetPasswordWithToken(&req)
	if err != nil {
		if err.Error() == "invalid or expired reset token" || err.Error() == "user not found" {
			response.SendError(c, "Invalid or expired reset token", http.StatusUnauthorized, err.Error())
			return
		}
		response.SendInternalError(c, "Failed to reset password")
		return
	}

	// Return auth response like login endpoint - allows frontend to auto-login
	response.SendSuccess(c, "Password reset successfully. You have been logged in.", authResponse)
}

// Delete user
// @Summary Delete user
// @Description Delete a user account
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} models.MessageResponse "User deleted successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid user ID"
// @Failure 404 {object} models.ErrorResponse "User not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid user ID format")
		return
	}

	if err := h.userService.DeleteUser(id); err != nil {
		if err == repositories.ErrUserNotFound {
			response.SendNotFound(c, "User not found")
			return
		}
		response.SendInternalError(c, "Failed to delete user")
		return
	}

	response.SendSuccess(c, "User deleted successfully", nil)
}

// Login user
// @Summary Login user
// @Description Authenticate user and return JWT tokens
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login credentials"
// @Success 200 {object} models.AuthResponseWrapper "Login successful"
// @Failure 400 {object} models.ErrorResponse "Invalid request"
// @Failure 401 {object} models.ErrorResponse "Invalid credentials"
// @Router /auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {

		response.SendValidationError(c, formatValidationError(err))
		return
	}

	authResponse, err := h.userService.Login(&req)
	if err != nil {
		response.SendError(c, err.Error(), http.StatusUnauthorized, err.Error())
		return
	}

	response.SendSuccess(c, "Login successful", authResponse)
}

// OAuth Login
// @Summary OAuth login (Google/Microsoft)
// @Description Authenticate user using OAuth provider (Google or Microsoft)
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body models.OAuthLoginRequest true "OAuth credentials"
// @Success 200 {object} models.AuthResponseWrapper "OAuth login successful"
// @Failure 400 {object} models.ErrorResponse "Invalid request"
// @Failure 401 {object} models.ErrorResponse "Authentication failed"
// @Router /auth/oauth [post]
func (h *UserHandler) OAuthLogin(c *gin.Context) {
	var req models.OAuthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, formatValidationError(err))
		return
	}

	authResponse, err := h.userService.OAuthLogin(&req)
	if err != nil {
		response.SendError(c, err.Error(), http.StatusUnauthorized, err.Error())
		return
	}

	response.SendSuccess(c, "OAuth login successful", authResponse)
}

// Refresh token
// @Summary Refresh access token
// @Description Generate new access token using refresh token
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body models.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} models.AuthResponseWrapper "Token refreshed successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request"
// @Failure 401 {object} models.ErrorResponse "Invalid refresh token"
// @Router /auth/refresh [post]
func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": formatValidationError(err),
		})
		return
	}

	response, err := h.userService.RefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

// Logout user
// @Summary Logout user
// @Description Logout user and invalidate tokens
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body models.LogoutRequest true "Logout request with access token"
// @Success 200 {object} models.MessageResponse "Logout successful"
// @Router /auth/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	var req models.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, "Invalid request data")
		return
	}

	// Validate that access token is provided
	if req.AccessToken == "" {
		response.SendValidationError(c, "Access token is required")
		return
	}

	// For now, we'll just return success since JWT tokens are stateless
	// In a more advanced implementation, you might want to blacklist tokens
	response.SendSuccess(c, "Logout successful", nil)
}