package handlers

import (
	"net/http"
	"strings"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	services "github.com/Twin-Byte-Solution/employeelist-backend/internal/services"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authService services.AuthService
	userService services.UserServiceInterface
}

func NewAuthHandler(authService services.AuthService, userService services.UserServiceInterface) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendError(c, "Invalid request format", http.StatusBadRequest, err.Error())
		return
	}

	tokenPair, userInfo, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		response.SendError(c, "Invalid credentials", http.StatusUnauthorized, err.Error())
		return
	}

	response.SendSuccess(c, "Login successful", gin.H{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"user": gin.H{
			"id":         userInfo.ID,
			"email":      userInfo.Email,
			"first_name": userInfo.FirstName,
			"last_name":  userInfo.LastName,
			"role":       userInfo.Role,
		},
	})
}

// AuthMiddleware validates JWT tokens
func (h *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.SendError(c, "Authorization header required", http.StatusUnauthorized)
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.SendError(c, "Invalid authorization header format", http.StatusUnauthorized)
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate token
		claims, err := h.authService.ValidateToken(tokenString)
		if err != nil {
			response.SendError(c, "Invalid or expired token", http.StatusUnauthorized)
			c.Abort()
			return
		}

		// Add user info to context
		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// GetCurrentUser returns current authenticated user info
// Includes OAuth authentication status (whether user is linked to Google/Microsoft)
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.SendError(c, "User not authenticated", http.StatusUnauthorized)
		return
	}

	// Get full user info to check OAuth status
	userIDUUID, ok := userID.(uuid.UUID)
	if !ok {
		// Try to parse if it's a string
		if userIDStr, ok := userID.(string); ok {
			parsedID, err := uuid.Parse(userIDStr)
			if err != nil {
				response.SendError(c, "Invalid user ID", http.StatusBadRequest)
				return
			}
			userIDUUID = parsedID
		} else {
			response.SendError(c, "Invalid user ID format", http.StatusBadRequest)
			return
		}
	}

	user, err := h.userService.GetUserByID(userIDUUID)
	if err != nil {
		response.SendError(c, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// Determine authentication method
	authMethods := []string{"password"} // Default: password authentication
	
	if user.GoogleID != nil && *user.GoogleID != "" {
		authMethods = append(authMethods, "google")
	}
	
	if user.MicrosoftID != nil && *user.MicrosoftID != "" {
		authMethods = append(authMethods, "microsoft")
	}

	response.SendSuccess(c, "User info retrieved", gin.H{
		"id":            user.ID,
		"email":         user.Email,
		"role":          user.Role,
		"first_name":    user.FirstName,
		"last_name":     user.LastName,
		"auth_methods":  authMethods, // List of authentication methods available
		"has_google":    user.GoogleID != nil && *user.GoogleID != "",
		"has_microsoft": user.MicrosoftID != nil && *user.MicrosoftID != "",
	})
}
