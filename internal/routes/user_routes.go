package routes

import (
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/handlers"
	"github.com/gin-gonic/gin"
)

// SetupUserRoutes configures all user-related routes
func SetupUserRoutes(router *gin.RouterGroup, userHandler *handlers.UserHandler) {
	users := router.Group("/users")
	{
		// User management
		users.GET("", userHandler.GetUsers)
		users.GET("/search", userHandler.SearchUsers)
		users.GET("/role/:role", userHandler.GetUsersByRole)
		users.GET("/:id", userHandler.GetUser)
		users.POST("", userHandler.CreateUser)
		users.PUT("/:id", userHandler.UpdateUser)
		users.DELETE("/:id", userHandler.DeleteUser)
		users.PATCH("/:id/status", userHandler.UpdateUserStatus)
		
		// Password management
		users.PUT("/:id/password", userHandler.ChangePassword)
		users.PUT("/:id/reset-password", userHandler.ResetPassword)
	}
}

