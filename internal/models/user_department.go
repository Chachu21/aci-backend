package models

import (
	"github.com/google/uuid"
)

// UserDepartment is the join table for many-to-many relation between users and departments
type UserDepartment struct {
    UserID       uuid.UUID  `json:"user_id" gorm:"type:uuid;primaryKey;column:user_id"`
    DepartmentID uuid.UUID  `json:"department_id" gorm:"type:uuid;primaryKey;column:department_id"`
}

// TableName overrides the default table name
func (UserDepartment) TableName() string {
    return "user_departments"
}


