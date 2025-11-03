package routes

import (
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/handlers"
	"github.com/gin-gonic/gin"
)

// SetupAuthRoutes configures all authentication-related routes
func SetupAuthRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler) {
	// Public auth routes
	if public != nil {
		auth := public.Group("/auth")
		{
			auth.POST("/login", userHandler.Login)
			auth.POST("/oauth", userHandler.OAuthLogin)
			auth.POST("/refresh", userHandler.RefreshToken)
			auth.POST("/forgot-password", userHandler.ForgotPassword)
			auth.GET("/validate-reset-token", userHandler.ValidateResetToken)
			auth.POST("/reset-password", userHandler.ResetPasswordWithToken)
		}
	}

	// Protected auth routes
	if protected != nil {
		protectedAuth := protected.Group("/auth")
		{
			protectedAuth.GET("/me", authHandler.GetCurrentUser)
			protectedAuth.POST("/logout", userHandler.Logout)
		}
	}
}

