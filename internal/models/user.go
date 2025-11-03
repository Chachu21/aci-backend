package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	FirstName   string    `json:"first_name" gorm:"column:first_name;not null" binding:"required"`
	LastName    string    `json:"last_name" gorm:"column:last_name;not null" binding:"required"`
	Email       string    `json:"email" gorm:"column:email;uniqueIndex;not null" binding:"required,email"`
	Password    string    `json:"-" gorm:"column:password;not null"` // Hidden from JSON
	Status      bool      `json:"status" gorm:"column:status;default:true"` // true = active, false = inactive
	Role        string    `json:"role" gorm:"column:role;not null"` // admin, employee
	GoogleID    *string   `json:"google_id,omitempty" gorm:"column:google_id;uniqueIndex;default:null"` // OAuth provider IDs - optional, only set via OAuth login
	MicrosoftID *string   `json:"microsoft_id,omitempty" gorm:"column:microsoft_id;uniqueIndex;default:null"` // OAuth provider IDs - optional, only set via OAuth login
    Departments []Department `json:"departments" gorm:"many2many:user_departments;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

// TableName specifies the table name for GORM
func (User) TableName() string {
	return "users"
}

type CreateUserRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	Role      string `json:"role" binding:"required,oneof=admin employee"`
    DepartmentIDs *[]uuid.UUID `json:"department_ids"`

}

type UpdateUserRequest struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     *string `json:"email" binding:"omitempty,email"`
	Role      *string `json:"role" binding:"omitempty,oneof=admin employee"`
    // If provided, replace the user's departments with these IDs (empty array clears)
    DepartmentIDs *[]uuid.UUID `json:"department_ids"`
}

type UpdateStatusRequest struct {
	Status bool `json:"status"`
}

type ChangePasswordRequest struct {
	CurrentPassword *string `json:"current_password,omitempty"` // Optional - only required for non-admin users
	NewPassword     string  `json:"new_password" binding:"required,min=6"`
}

type ResetPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type OAuthLoginRequest struct {
	Provider    string `json:"provider" binding:"required,oneof=google microsoft"`
	AccessToken string `json:"access_token" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Name        string `json:"name"`
	// Provider-specific user ID from OAuth
	ProviderUserID string `json:"provider_user_id" binding:"required"`
}

type AuthResponse struct {
	User         *User  `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRequest struct {
	AccessToken string `json:"access_token" binding:"required"`
}

// Response Models
type ErrorResponse struct {
	Error   string `json:"error" example:"Validation failed"`
	Message string `json:"message,omitempty" example:"Additional error details"`
	Code    int    `json:"code,omitempty" example:"400"`
}

type MessageResponse struct {
	Message string `json:"message" example:"Operation completed successfully"`
	Success bool   `json:"success" example:"true"`
}

type UsersResponse struct {
	Data []User `json:"data"`
}

type UserResponse struct {
	Data User `json:"data"`
}

type AuthResponseData struct {
	User         User  `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type AuthResponseWrapper struct {
	Data AuthResponseData `json:"data"`
}

// Pagination Models
type PaginationParams struct {
	Page  int `form:"page" binding:"min=1"`
	Limit int `form:"limit" binding:"min=1,max=100"`
}

// Sorting Models
type SortParams struct {
	SortField string `form:"sort_field"`
	SortOrder string `form:"sort_order" binding:"omitempty,oneof=asc desc"`
}

type PaginationWithSortParams struct {
	Page      int    `form:"page" binding:"min=1"`
	Limit     int    `form:"limit" binding:"min=1,max=100"`
	SortField string `form:"sort_field"`
	SortOrder string `form:"sort_order" binding:"omitempty,oneof=asc desc"`
}

// Search Models
type SearchParams struct {
	Query string `form:"search"`
	Page  int    `form:"page"`
	Limit int    `form:"limit"`
}

type PaginationInfo struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type PaginatedUsersResponse struct {
	Data       []User         `json:"data"`
	Pagination PaginationInfo `json:"pagination"`
}
