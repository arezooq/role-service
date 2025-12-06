package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	httphandler "role-service/internal/handlers/http"
	"testing"

	"role-service/internal/models"

	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/uuid"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type MockRoleService struct {
	// role
	CreateRoleFn    func(req *api.Request, role *models.Role) (*models.Role, error)
	GetRolesByIDsFn func(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, roleIDs []string) ([]models.Role, int64, error)
	GetAllRolesFn   func(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Role, int64, error)
	GetRoleByIdFn   func(req *api.Request, uuid string) (*models.Role, error)
	UpdateRoleFn    func(req *api.Request, uuid string, role *models.Role) (*models.Role, error)
	DeleteRoleFn    func(req *api.Request, uuid string) error

	// permission
	CreatePermissionFn    func(req *api.Request, permission *models.Permission) (*models.Permission, error)
	GetPermissionsByIDsFn func(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, permissionIDs []string) ([]models.Permission, int64, error)
	GetAllPermissionsFn   func(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Permission, int64, error)
	GetPermissionByIdFn   func(req *api.Request, uuid string) (*models.Permission, error)
	UpdatePermissionFn    func(req *api.Request, uuid string, permission *models.Permission) (*models.Permission, error)
	DeletePermissionFn    func(req *api.Request, uuid string) error

	// role permission
	CreateRolePermissionFn       func(req *api.Request, rolePermission *models.RolePermission) (*models.RolePermission, error)
	GetAllRolesWithPermissionsFn func(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.RoleWithPermission, int64, error)
	GetRoleWithPermissionsFn     func(req *api.Request, uuid string) (*models.RoleWithPermission, error)
}

// Implement all methods

// Create Role
func (m *MockRoleService) CreateRoleService(req *api.Request, role *models.Role) (*models.Role, error) {
	return m.CreateRoleFn(req, role)
}

// Get Roles By IDs
func (m *MockRoleService) GetRolesByIDsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, roleIDs []string) ([]models.Role, int64, error) {
	return m.GetRolesByIDsFn(req, pagination, query, roleIDs)
}

// Get All Roles
func (m *MockRoleService) GetAllRolesService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Role, int64, error) {
	return m.GetAllRolesFn(req, pagination, query)
}

// Get Role By Id
func (m *MockRoleService) GetRoleByIdService(req *api.Request, uuid string) (*models.Role, error) {
	return m.GetRoleByIdFn(req, uuid)
}

// Update Role
func (m *MockRoleService) UpdateRoleService(req *api.Request, uuid string, role *models.Role) (*models.Role, error) {
	return m.UpdateRoleFn(req, uuid, role)
}

// Delete Role
func (m *MockRoleService) DeleteRoleService(req *api.Request, uuid string) error {
	return m.DeleteRoleFn(req, uuid)
}

// Create Permission
func (m *MockRoleService) CreatePermissionService(req *api.Request, permission *models.Permission) (*models.Permission, error) {
	return m.CreatePermissionFn(req, permission)
}

// Get Permissions By IDs
func (m *MockRoleService) GetPermissionsByIDsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, permissionIDs []string) ([]models.Permission, int64, error) {
	return m.GetPermissionsByIDsFn(req, pagination, query, permissionIDs)
}

// Get All Roles
func (m *MockRoleService) GetAllPermissionsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Permission, int64, error) {
	return m.GetAllPermissionsFn(req, pagination, query)
}

// Get Permission By Id
func (m *MockRoleService) GetPermissionByIdService(req *api.Request, uuid string) (*models.Permission, error) {
	return m.GetPermissionByIdFn(req, uuid)
}

// Update Permission
func (m *MockRoleService) UpdatePermissionService(req *api.Request, uuid string, permission *models.Permission) (*models.Permission, error) {
	return m.UpdatePermissionFn(req, uuid, permission)
}

// Delete Permission
func (m *MockRoleService) DeletePermissionService(req *api.Request, uuid string) error {
	return m.DeletePermissionFn(req, uuid)
}

// Create Role Permission
func (m *MockRoleService) CreateRolePermissionService(req *api.Request, rolePermission *models.RolePermission) (*models.RolePermission, error) {
	return m.CreateRolePermissionFn(req, rolePermission)
}

// Get Roles By IDs
func (m *MockRoleService) GetAllRolesWithPermissionsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.RoleWithPermission, int64, error) {
	return m.GetAllRolesWithPermissionsFn(req, pagination, query)
}

// Get Role By Id
func (m *MockRoleService) GetRoleWithPermissionsService(req *api.Request, uuid string) (*models.RoleWithPermission, error) {
	return m.GetRoleWithPermissionsFn(req, uuid)
}

// Create role
func TestCreateRole_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &MockRoleService{
		CreateRoleFn: func(req *api.Request, role *models.Role) (*models.Role, error) {
			return &models.Role{ID: uuid.UUIDString(), Name: role.Name}, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	// JSON body
	body, _ := json.Marshal(models.Role{Name: "test", Description: "test"})
	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest("POST", "/api/roles", bytes.NewReader(body))
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 201, w.Code)
	assert.Contains(t, w.Body.String(), "test")
}

// Get all Roles by array ids
func TestGetRolesByIDs_WithFiltersAndPagination_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	id1 := uuid.UUIDString()
	id2 := uuid.UUIDString()
	id3 := uuid.UUIDString()

	mockSvc := &MockRoleService{
		GetRolesByIDsFn: func(req *api.Request, p *api.PaginationParams, q *api.QueryParams, roleIDs []string) ([]models.Role, int64, error) {

			assert.Equal(t, []string{id1, id2, id3}, roleIDs)

			roles := []models.Role{
				{ID: id1, Name: "test1", Description: "test1"},
				{ID: id2, Name: "test2", Description: "test2"},
				{ID: id3, Name: "test3", Description: "test3"},
			}

			for _, f := range q.Filters {
				if f.Field == "name" {
					filtered := []models.Role{}
					for _, r := range roles {
						if r.Name == f.Value {
							filtered = append(filtered, r)
						}
					}
					roles = filtered
				}
			}

			total := int64(len(roles))
			return roles, total, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest(
		"GET",
		fmt.Sprintf("/api/roles/%s,%s,%s?page=1&limit=2&name=test1&search=test1&order=name", id1, id2, id3),
		nil,
	)
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "test1")
	assert.NotContains(t, w.Body.String(), "test2")
	assert.NotContains(t, w.Body.String(), "test3")
}

// Get all role
func TestGetAllRole_WithFiltersAndPagination_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &MockRoleService{
		GetAllRolesFn: func(req *api.Request, p *api.PaginationParams, q *api.QueryParams) ([]models.Role, int64, error) {
			roles := []models.Role{
				{ID: uuid.UUIDString(), Name: "test1", Description: "test1"},
				{ID: uuid.UUIDString(), Name: "test2", Description: "test2"},
				{ID: uuid.UUIDString(), Name: "test3", Description: "test3"},
			}

			for _, f := range q.Filters {
				if f.Field == "name" {
					filtered := []models.Role{}
					for _, r := range roles {
						if r.Name == f.Value {
							filtered = append(filtered, r)
						}
					}
					roles = filtered
				}
			}

			total := int64(len(roles))
			return roles, total, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest(
		"GET",
		"/api/roles?page=1&limit=2&name=test1&search=test1&order=name",
		nil,
	)
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "test1")
	assert.NotContains(t, w.Body.String(), "test2")
	assert.NotContains(t, w.Body.String(), "test3")
}

// Update role
func TestUpdateRole_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &MockRoleService{
		UpdateRoleFn: func(req *api.Request, uuid string, role *models.Role) (*models.Role, error) {
			return &models.Role{ID: uuid, Name: role.Name}, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	body, _ := json.Marshal(&models.Role{Name: "testupdate", Description: "testupdate"})
	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest("PUT", "/api/roles/"+uuid.UUIDString(), bytes.NewReader(body))
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "test1")
}

// Delete role
func TestDeleteRole_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &MockRoleService{
		DeleteRoleFn: func(req *api.Request, uuid string) error {
			return nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest("DELETE", "/api/roles/"+uuid.UUIDString(), nil)
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}

// Create Permission
func TestCreatePermission_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &MockRoleService{
		CreatePermissionFn: func(req *api.Request, permission *models.Permission) (*models.Permission, error) {
			return &models.Permission{ID: uuid.UUIDString(), Service: permission.Service}, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	// JSON body
	body, _ := json.Marshal(models.Permission{Service: "test", Action: "test", Description: "test"})
	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest("POST", "/api/roles/permissions", bytes.NewReader(body))
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 201, w.Code)
	assert.Contains(t, w.Body.String(), "test")
}

// Get all Permissions by array ids
func TestGetPermissionsByIDs_WithFiltersAndPagination_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	id1 := uuid.UUIDString()
	id2 := uuid.UUIDString()
	id3 := uuid.UUIDString()

	mockSvc := &MockRoleService{
		GetPermissionsByIDsFn: func(req *api.Request, p *api.PaginationParams, q *api.QueryParams, permissionIDs []string) ([]models.Permission, int64, error) {

			assert.Equal(t, []string{id1, id2, id3}, permissionIDs)

			permissions := []models.Permission{
				{ID: id1, Service: "test1", Action: "test1", Description: "test1"},
				{ID: id2, Service: "test2", Action: "test2", Description: "test2"},
				{ID: id3, Service: "test3", Action: "test3", Description: "test3"},
			}

			for _, f := range q.Filters {
				if f.Field == "service" {
					filtered := []models.Permission{}
					for _, p := range permissions {
						if p.Service == f.Value {
							filtered = append(filtered, p)
						}
					}
					permissions = filtered
				}
			}

			total := int64(len(permissions))
			return permissions, total, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest(
		"GET",
		fmt.Sprintf("/api/roles/permissions/%s,%s,%s?page=1&limit=2&service=test1&search=test1&order=service", id1, id2, id3),
		nil,
	)
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "test1")
	assert.NotContains(t, w.Body.String(), "test2")
	assert.NotContains(t, w.Body.String(), "test3")
}

// Get all Permission
func TestGetAllPermission_WithFiltersAndPagination_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	id1 := uuid.UUIDString()
	id2 := uuid.UUIDString()
	id3 := uuid.UUIDString()

	mockSvc := &MockRoleService{
		GetAllPermissionsFn: func(req *api.Request, p *api.PaginationParams, q *api.QueryParams) ([]models.Permission, int64, error) {
			permissions := []models.Permission{
				{ID: id1, Service: "test1", Action: "test1", Description: "test1"},
				{ID: id2, Service: "test2", Action: "test2", Description: "test2"},
				{ID: id3, Service: "test3", Action: "test3", Description: "test3"},
			}

			for _, f := range q.Filters {
				if f.Field == "service" {
					filtered := []models.Permission{}
					for _, p := range permissions {
						if p.Service == f.Value {
							filtered = append(filtered, p)
						}
					}
					permissions = filtered
				}
			}

			total := int64(len(permissions))
			return permissions, total, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest(
		"GET",
		"/api/roles/permissions?page=1&limit=2&service=test1&search=test1&order=service",
		nil,
	)
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "test1")
	assert.NotContains(t, w.Body.String(), "test2")
	assert.NotContains(t, w.Body.String(), "test3")
}

// Update Permission
func TestUpdatePermission_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &MockRoleService{
		UpdatePermissionFn: func(req *api.Request, uuid string, permission *models.Permission) (*models.Permission, error) {
			return &models.Permission{ID: uuid, Service: permission.Service}, nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	body, _ := json.Marshal(&models.Permission{Service: "testupdate", Action: "testupdate", Description: "testupdate"})
	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest("PUT", "/api/roles/permissions"+uuid.UUIDString(), bytes.NewReader(body))
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "test1")
}

// Delete Permission
func TestDeletePermission_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &MockRoleService{
		DeletePermissionFn: func(req *api.Request, uuid string) error {
			return nil
		},
	}

	h := httphandler.InitRoleHandler(mockSvc)

	w := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest("DELETE", "/api/roles/permission"+uuid.UUIDString(), nil)
	reqHTTP.Header.Set("Content-Type", "application/json")

	r := gin.New()
	h.RegisterRoutes(r)
	r.ServeHTTP(w, reqHTTP)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}
