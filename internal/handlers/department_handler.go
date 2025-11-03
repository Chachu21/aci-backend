package handlers

import (
	"net/http"
	"strconv"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/models"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/services"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DepartmentHandler exposes HTTP handlers for department endpoints.
type DepartmentHandler struct{
	service services.DepartmentServiceInterface
}

// NewDepartmentHandler constructs a new DepartmentHandler.
func NewDepartmentHandler(service services.DepartmentServiceInterface) *DepartmentHandler { return &DepartmentHandler{service: service} }


// GetAllDepartments returns all departments.
func (h *DepartmentHandler) GetAllDepartments(c *gin.Context){
	departments, err := h.service.GetAllDepartments()
	if err != nil {
		response.SendInternalError(c, "Failed to fetch departments")
		return
	}
	response.SendSuccess(c, "Departments retrieved successfully", departments)
}

// GetDepartments returns a list of departments.
func (h *DepartmentHandler) GetDepartmentsWithPagination(c *gin.Context) {
	page := 1
	limit := 10
	if v := c.Query("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 { page = p }
	}
	if v := c.Query("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil && l > 0 && l <= 100 { limit = l }
	}
	search := c.Query("search")

	departments, err := h.service.GetDepartmentsWithPagination(page, limit, search)
	if err != nil {
		response.SendInternalError(c, "Failed to fetch departments")
		return
	}
	response.SendSuccess(c, "Departments retrieved successfully", departments)
}

// GetDepartment returns a single department by ID.
func (h *DepartmentHandler) GetDepartment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid department ID format")
		return
	}
	department, err := h.service.GetDepartmentByID(id)
	if err != nil {
		response.SendNotFound(c, "Department not found")
		return
	}
	response.SendSuccess(c, "Department retrieved successfully", department)
}

// CreateDepartment creates a new department.
func (h *DepartmentHandler) CreateDepartment(c *gin.Context) {
	var req models.CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, "Invalid request data")
		return
	}
	dept, err := h.service.CreateDepartment(&req)
	if err != nil {
		response.SendInternalError(c, "Failed to create department")
		return
	}
	response.SendSuccess(c, "Department created successfully", dept, http.StatusCreated)
}

// UpdateDepartment updates an existing department by ID.
func (h *DepartmentHandler) UpdateDepartment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid department ID format")
		return
	}
	var req models.UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.SendValidationError(c, "Invalid request data")
		return
	}
	dept, err := h.service.UpdateDepartment(id, &req)
	if err != nil {
		response.SendInternalError(c, "Failed to update department")
		return
	}
	response.SendSuccess(c, "Department updated successfully", dept)
}

// DeleteDepartment deletes a department by ID.
func (h *DepartmentHandler) DeleteDepartment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.SendValidationError(c, "Invalid department ID format")
		return
	}
	if err := h.service.DeleteDepartment(id); err != nil {
		response.SendInternalError(c, "Failed to delete department")
		return
	}
	response.SendSuccess(c, "Department deleted successfully", nil)
}


