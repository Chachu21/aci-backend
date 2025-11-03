package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Department struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name        string     `json:"name" gorm:"column:name;not null" binding:"required"`
	Description string     `json:"description" gorm:"column:description"`
	Resources   StringArray `json:"resources" gorm:"type:jsonb;column:resources"`
    Users       []User     `json:"users,omitempty" gorm:"many2many:user_departments;"`
	CreatedAt   time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

// StringArray is a custom type for handling JSON arrays in PostgreSQL
type StringArray []string

// Value implements the driver.Valuer interface
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return "[]", nil
	}
	return json.Marshal(a)
}

// Scan implements the sql.Scanner interface
func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = StringArray{}
		return nil
	}
	return json.Unmarshal(value.([]byte), a)
}

// TableName specifies the table name for GORM
func (Department) TableName() string {
	return "departments"
}

type CreateDepartmentRequest struct {
	Name        string      `json:"name" binding:"required"`
	Description string      `json:"description"`
	Resources   StringArray `json:"resources"`
}

type UpdateDepartmentRequest struct {
	Name        *string      `json:"name"`
	Description *string      `json:"description"`
	Resources   *StringArray `json:"resources"`
}

type DepartmentResponse struct {
	Data Department `json:"data"`
}

type DepartmentsResponse struct {
	Data []Department `json:"data"`
}

type PaginatedDepartmentsResponse struct {
	Data       []Department   `json:"data"`
	Pagination PaginationInfo `json:"pagination"`
}
