package repositories

import (
	"errors"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	GetAll() ([]models.User, error)
	GetAllPaginated(page, limit int) ([]models.User, int, error)
	GetAllPaginatedWithSort(page, limit int, sortField, sortOrder string) ([]models.User, int, error)
	GetByID(id uuid.UUID) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetByGoogleID(googleID string) (*models.User, error)
	GetByMicrosoftID(microsoftID string) (*models.User, error)
	GetByRole(role string) ([]models.User, error)
	GetByRolePaginated(role string, page, limit int) ([]models.User, int, error)
	SearchUsers(query string, page, limit int) ([]models.User, int, error)
	Create(user *models.User) error
	Update(id uuid.UUID, user *models.User) error
	UpdateStatus(id uuid.UUID, status bool) error
	UpdatePassword(id uuid.UUID, hashedPassword string) error
	Delete(id uuid.UUID) error
    ReplaceDepartments(id uuid.UUID, departmentIDs []uuid.UUID) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetAll() ([]models.User, error) {
	var users []models.User
    err := r.db.Preload("Departments").Order("created_at DESC").Find(&users).Error
	return users, err
}

func (r *userRepository) GetAllPaginated(page, limit int) ([]models.User, int, error) {
	var users []models.User
	var total int64

	// Get total count of all users
    err := r.db.Model(&models.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated users
	offset := (page - 1) * limit
    err = r.db.Preload("Departments").Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&users).Error

	return users, int(total), err
}

func (r *userRepository) GetAllPaginatedWithSort(page, limit int, sortField, sortOrder string) ([]models.User, int, error) {
	var users []models.User
	var total int64

	// Get total count of all users
	err := r.db.Model(&models.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Build order clause
	var orderClause string
	switch sortField {
	case "name":
		if sortOrder == "desc" {
			orderClause = "first_name DESC, last_name DESC"
		} else {
			orderClause = "first_name ASC, last_name ASC"
		}
	case "email":
		if sortOrder == "desc" {
			orderClause = "email DESC"
		} else {
			orderClause = "email ASC"
		}
	case "status":
		if sortOrder == "desc" {
			orderClause = "status DESC"
		} else {
			orderClause = "status ASC"
		}
	case "role":
		if sortOrder == "desc" {
			orderClause = "role DESC"
		} else {
			orderClause = "role ASC"
		}
	case "created_at":
		if sortOrder == "desc" {
			orderClause = "created_at DESC"
		} else {
			orderClause = "created_at ASC"
		}
	default:
		orderClause = "created_at DESC"
	}

	// Get paginated users with sorting (all users)
	offset := (page - 1) * limit
    err = r.db.Preload("Departments").Order(orderClause).
		Offset(offset).
		Limit(limit).
		Find(&users).Error

	return users, int(total), err
}

func (r *userRepository) GetByID(id uuid.UUID) (*models.User, error) {
	var user models.User
    err := r.db.Preload("Departments").First(&user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
    err := r.db.Preload("Departments").First(&user, "email = ?", email).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByGoogleID(googleID string) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Departments").First(&user, "google_id = ?", googleID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByMicrosoftID(microsoftID string) (*models.User, error) {
	var user models.User
	
	// Microsoft IDs can be stored in different formats:
	// 1. Full UUID without dashes: "0000000000000000aed4759185da1729" (32 chars)
	// 2. Last 16 chars: "aed4759185da1729"
	// Try exact match first
	err := r.db.Preload("Departments").First(&user, "microsoft_id = ?", microsoftID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If not found and the ID is 16 chars, try finding by last 16 chars of stored IDs
			// This handles case where DB stores full UUID but we're searching with last 16
			if len(microsoftID) == 16 {
				// Try to find where microsoft_id ends with these 16 characters
				// Use PostgreSQL's RIGHT function or LIKE pattern
				err = r.db.Preload("Departments").Where("RIGHT(microsoft_id, 16) = ? OR microsoft_id LIKE ?", microsoftID, "%"+microsoftID).First(&user).Error
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return nil, ErrUserNotFound
					}
					return nil, err
				}
			} else {
				return nil, ErrUserNotFound
			}
		} else {
			return nil, err
		}
	}
	return &user, nil
}

func (r *userRepository) GetByRole(role string) ([]models.User, error) {
	var users []models.User
    err := r.db.Preload("Departments").Where("role = ?", role).Order("created_at DESC").Find(&users).Error
	return users, err
}

func (r *userRepository) GetByRolePaginated(role string, page, limit int) ([]models.User, int, error) {
	var users []models.User
	var total int64

	// Get total count for role
	err := r.db.Model(&models.User{}).Where("role = ?", role).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated users by role
	offset := (page - 1) * limit
    err = r.db.Preload("Departments").Where("role = ?", role).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&users).Error

	return users, int(total), err
}

func (r *userRepository) SearchUsers(query string, page, limit int) ([]models.User, int, error) {
	var users []models.User
	var total int64

	// Build search query
	searchPattern := "%" + query + "%"

	// Get total count for search results (all users)
	err := r.db.Model(&models.User{}).
		Where("first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ? OR role ILIKE ?", 
			searchPattern, searchPattern, searchPattern, searchPattern).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated search results (all users)
	offset := (page - 1) * limit
    err = r.db.Preload("Departments").Where("first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ? OR role ILIKE ?", 
		searchPattern, searchPattern, searchPattern, searchPattern).
		Order("first_name ASC, last_name ASC").
		Offset(offset).
		Limit(limit).
		Find(&users).Error

	return users, int(total), err
}

func (r *userRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) Update(id uuid.UUID, user *models.User) error {
	result := r.db.Model(&models.User{}).Where("id = ?", id).Updates(user)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *userRepository) UpdateStatus(id uuid.UUID, status bool) error {
	result := r.db.Model(&models.User{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *userRepository) UpdatePassword(id uuid.UUID, hashedPassword string) error {
	result := r.db.Model(&models.User{}).Where("id = ?", id).Update("password", hashedPassword)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *userRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&models.User{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ReplaceDepartments replaces a user's departments association with the provided department IDs.
func (r *userRepository) ReplaceDepartments(id uuid.UUID, departmentIDs []uuid.UUID) error {
    // Ensure user exists
    var user models.User
    if err := r.db.First(&user, "id = ?", id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return ErrUserNotFound
        }
        return err
    }

    // Load departments by IDs (empty list allowed to clear associations)
    var departments []models.Department
    if len(departmentIDs) > 0 {
        if err := r.db.Where("id IN ?", departmentIDs).Find(&departments).Error; err != nil {
            return err
        }
    }

    // Replace associations
    if err := r.db.Model(&user).Association("Departments").Replace(departments); err != nil {
        return err
    }

    return nil
}
