package repositories

import (
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DepartmentRepository defines data-access operations for departments.
type DepartmentRepository interface {
    // GetAll returns all departments without pagination.
    GetAll() ([]models.Department, error)
    // GetAllPaginated returns a subset of departments for the given page and limit.
    // If search is non-empty, it filters by name or description containing the query (case-insensitive).
    GetAllPaginated(page, limit int, search string) ([]models.Department, error)
    // GetByID returns a department by its UUID.
    GetByID(id uuid.UUID) (*models.Department, error)
    // Create inserts a new department record.
    Create(department *models.Department) error
    // Update updates an existing department by ID.
    Update(id uuid.UUID, department *models.Department) error
    // Delete removes a department by ID.
    Delete(id uuid.UUID) error
}

// departmentRepository is a concrete implementation backed by gorm.
type departmentRepository struct {
    db *gorm.DB
}

// NewDepartmentRepository creates a new repository with the provided gorm DB.
func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
    return &departmentRepository{db: db}
}

// GetAll fetches every department.
func (r *departmentRepository) GetAll() ([]models.Department, error) {
    var departments []models.Department
    if err := r.db.Find(&departments).Error; err != nil {
        return nil, err
    }
    return departments, nil
}

// GetAllPaginated fetches departments using limit/offset pagination.
// When search is provided, it applies ILIKE filters on name and description.
func (r *departmentRepository) GetAllPaginated(page, limit int, search string) ([]models.Department, error) {
    var departments []models.Department
    offset := (page - 1) * limit
    q := r.db
    if search != "" {
        like := "%" + search + "%"
        q = q.Where("name ILIKE ? OR description ILIKE ?", like, like)
    }
    if err := q.Limit(limit).Offset(offset).Find(&departments).Error; err != nil {
        return nil, err
    }
    return departments, nil
}

// GetByID fetches a single department by UUID.
func (r *departmentRepository) GetByID(id uuid.UUID) (*models.Department, error) {
    var department models.Department
    if err := r.db.First(&department, "id = ?", id).Error; err != nil {
        return nil, err
    }
    return &department, nil
}

// Create inserts a new department row.
func (r *departmentRepository) Create(department *models.Department) error {
    return r.db.Create(department).Error
}

// Update modifies the department identified by id with the provided fields.
func (r *departmentRepository) Update(id uuid.UUID, department *models.Department) error {
    return r.db.Model(&models.Department{}).Where("id = ?", id).Updates(department).Error
}

// Delete removes the department identified by id.
func (r *departmentRepository) Delete(id uuid.UUID) error {
    return r.db.Delete(&models.Department{}, "id = ?", id).Error
}