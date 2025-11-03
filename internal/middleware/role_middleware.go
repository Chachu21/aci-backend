package middleware

import (
	"net/http"
	"strings"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequireRoles enforces that the authenticated user has one of the allowed roles
func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
    allowed := make(map[string]struct{}, len(allowedRoles))
    for _, r := range allowedRoles {
        allowed[r] = struct{}{}
    }
    return func(c *gin.Context) {
        roleVal, exists := c.Get("role")
        if !exists {
            response.SendError(c, "User not authenticated", http.StatusUnauthorized)
            c.Abort()
            return
        }
        role, _ := roleVal.(string)
        if _, ok := allowed[role]; !ok {
            response.SendError(c, "Forbidden: insufficient role", http.StatusForbidden)
            c.Abort()
            return
        }
        c.Next()
    }
}

// RequireAdminFromDB ensures the current authenticated user (from context) is admin by querying DB
func RequireAdminFromDB(userRepo repositories.UserRepository) gin.HandlerFunc {
    return func(c *gin.Context) {
        userIDVal, ok := c.Get("userID")
        if !ok {
            response.SendError(c, "User not authenticated", http.StatusUnauthorized)
            c.Abort()
            return
        }
        userIDStr, _ := userIDVal.(string)
        // userID may be uuid.UUID already depending on AuthMiddleware
        var id uuid.UUID
        if u, isUUID := userIDVal.(uuid.UUID); isUUID {
            id = u
        } else {
            parsed, err := uuid.Parse(userIDStr)
            if err != nil {
                response.SendError(c, "Invalid user ID in token", http.StatusUnauthorized)
                c.Abort()
                return
            }
            id = parsed
        }

        user, err := userRepo.GetByID(id)
        if err != nil {
            response.SendError(c, "User not found", http.StatusUnauthorized)
            c.Abort()
            return
        }
        if user.Role != "admin" {
            response.SendError(c, "Forbidden: admin only", http.StatusForbidden)
            c.Abort()
            return
        }
        c.Next()
    }
}

// RequireResource checks if user has access to a specific resource
// Admins have access to all resources
// Employees need to have the resource in their department's resources array
func RequireResource(userRepo repositories.UserRepository, requiredResource string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userIDVal, ok := c.Get("userID")
        if !ok {
            response.SendError(c, "User not authenticated", http.StatusUnauthorized)
            c.Abort()
            return
        }

        // Parse user ID
        var id uuid.UUID
        if u, isUUID := userIDVal.(uuid.UUID); isUUID {
            id = u
        } else if userIDStr, ok := userIDVal.(string); ok {
            parsed, err := uuid.Parse(userIDStr)
            if err != nil {
                response.SendError(c, "Invalid user ID in token", http.StatusUnauthorized)
                c.Abort()
                return
            }
            id = parsed
        } else {
            response.SendError(c, "Invalid user ID format", http.StatusUnauthorized)
            c.Abort()
            return
        }

        // Get user with departments
        user, err := userRepo.GetByID(id)
        if err != nil {
            response.SendError(c, "User not found", http.StatusUnauthorized)
            c.Abort()
            return
        }

        // Admins have access to all resources
        if user.Role == "admin" {
            c.Next()
            return
        }

        // Check if user has the required resource in any of their departments
        hasAccess := false
        for _, dept := range user.Departments {
            for _, resource := range dept.Resources {
                // Normalize resource path (remove trailing slashes for comparison)
                normalizedResource := strings.TrimRight(resource, "/")
                normalizedRequired := strings.TrimRight(requiredResource, "/")
                
                if normalizedResource == normalizedRequired {
                    hasAccess = true
                    break
                }
            }
            if hasAccess {
                break
            }
        }

        if !hasAccess {
            response.SendError(c, "Forbidden: insufficient permissions", http.StatusForbidden)
            c.Abort()
            return
        }

        c.Next()
    }
}

// RequireActiveUser ensures the current authenticated user (from context) has active status
// This middleware should be applied to all protected routes to prevent inactive users from performing any actions
func RequireActiveUser(userRepo repositories.UserRepository) gin.HandlerFunc {
    return func(c *gin.Context) {
        userIDVal, ok := c.Get("userID")
        if !ok {
            response.SendError(c, "User not authenticated", http.StatusUnauthorized)
            c.Abort()
            return
        }

        // Parse user ID
        var id uuid.UUID
        if u, isUUID := userIDVal.(uuid.UUID); isUUID {
            id = u
        } else if userIDStr, ok := userIDVal.(string); ok {
            parsed, err := uuid.Parse(userIDStr)
            if err != nil {
                response.SendError(c, "Invalid user ID in token", http.StatusUnauthorized)
                c.Abort()
                return
            }
            id = parsed
        } else {
            response.SendError(c, "Invalid user ID format", http.StatusUnauthorized)
            c.Abort()
            return
        }

        // Get user from database
        user, err := userRepo.GetByID(id)
        if err != nil {
            response.SendError(c, "User not found", http.StatusUnauthorized)
            c.Abort()
            return
        }

        // Check if user status is active
        if !user.Status {
            response.SendError(c, "Your account has been deactivated. Please contact an administrator", http.StatusForbidden)
            c.Abort()
            return
        }

        c.Next()
    }
}


