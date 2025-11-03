package routes

import (
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/handlers"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/middleware"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	"github.com/gin-gonic/gin"
)

func SetupDepartmentRoutes (router *gin.RouterGroup, departmentHandler *handlers.DepartmentHandler, userRepo repositories.UserRepository){
    departmentRoute:= router.Group("/departments")
    
    // Use resource-based permissions for all operations
    // All endpoints allow access if user has /departments resource OR is admin
    // This includes GET, POST, PUT, DELETE operations
    
    // GET endpoints - resource-based access
    departmentRoute.GET("", middleware.RequireResource(userRepo, "/departments"), departmentHandler.GetDepartmentsWithPagination)
    departmentRoute.GET("/all", middleware.RequireResource(userRepo, "/departments"), departmentHandler.GetAllDepartments)
    departmentRoute.GET("/:id", middleware.RequireResource(userRepo, "/departments"), departmentHandler.GetDepartment)
    
    // Write operations - resource-based access (any user with /departments resource can create/edit/delete)
    departmentRoute.POST("", middleware.RequireResource(userRepo, "/departments"), departmentHandler.CreateDepartment)
    departmentRoute.PUT("/:id", middleware.RequireResource(userRepo, "/departments"), departmentHandler.UpdateDepartment)
    departmentRoute.DELETE("/:id", middleware.RequireResource(userRepo, "/departments"), departmentHandler.DeleteDepartment)
}

