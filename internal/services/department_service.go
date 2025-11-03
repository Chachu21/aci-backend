package services

import (
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	"github.com/google/uuid"
)

// DepartmentServiceInterface defines business operations for departments
type DepartmentServiceInterface interface {
    // GetAllDepartments returns all departments
    GetAllDepartments() ([]models.Department, error)
    // GetDepartments returns a paginated list, optionally filtered by search
    GetDepartmentsWithPagination(page, limit int, search string) ([]models.Department, error)
    // GetDepartmentByID returns a department by UUID
    GetDepartmentByID(id uuid.UUID) (*models.Department, error)
    // CreateDepartment creates a new department from request data
    CreateDepartment(req *models.CreateDepartmentRequest) (*models.Department, error)
    // UpdateDepartment updates a department by UUID from request data
    UpdateDepartment(id uuid.UUID, req *models.UpdateDepartmentRequest) (*models.Department, error)
    // DeleteDepartment deletes a department by UUID
    DeleteDepartment(id uuid.UUID) error
}

type departmentService struct {
    repo repositories.DepartmentRepository
}

// NewDepartmentService creates a new department service
func NewDepartmentService(repo repositories.DepartmentRepository) DepartmentServiceInterface {
    return &departmentService{repo: repo}
}

func (s *departmentService) GetAllDepartments() ([]models.Department, error) {
    return s.repo.GetAll()
}

func (s *departmentService) GetDepartmentsWithPagination(page, limit int, search string) ([]models.Department, error) {
    if page < 1 {
        page = 1
    }
    if limit <= 0 || limit > 100 {
        limit = 10
    }
    return s.repo.GetAllPaginated(page, limit, search)
}

func (s *departmentService) GetDepartmentByID(id uuid.UUID) (*models.Department, error) {
    return s.repo.GetByID(id)
}

func (s *departmentService) CreateDepartment(req *models.CreateDepartmentRequest) (*models.Department, error) {
    department := &models.Department{
        Name:        req.Name,
        Description: req.Description,
        Resources:   req.Resources,
    }
    if err := s.repo.Create(department); err != nil {
        return nil, err
    }
    return department, nil
}

func (s *departmentService) UpdateDepartment(id uuid.UUID, req *models.UpdateDepartmentRequest) (*models.Department, error) {
    // Fetch existing to ensure it exists and to merge fields if needed
    existing, err := s.repo.GetByID(id)
    if err != nil {
        return nil, err
    }

    if req.Name != nil {
        existing.Name = *req.Name
    }
    if req.Description != nil {
        existing.Description = *req.Description
    }
    if req.Resources != nil {
        existing.Resources = *req.Resources
    }

    if err := s.repo.Update(id, existing); err != nil {
        return nil, err
    }
    
    // Reload with updated data
    updated, err := s.repo.GetByID(id)
    if err != nil {
        return nil, err
    }
    return updated, nil
}

func (s *departmentService) DeleteDepartment(id uuid.UUID) error {
    return s.repo.Delete(id)
}