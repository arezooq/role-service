package services

import (
	"github.com/arezooq/open-utils/api"
	"role-service/internal/models"
	"github.com/arezooq/open-utils/logger"
	"role-service/internal/repositories/postgres"
)

type roleService struct {
	roleRepo *postgres.RoleRepository
	log      *logger.Logger
}

// NewRoleService
func NewRoleService(roleRepo *postgres.RoleRepository, log *logger.Logger) RoleService {
	return &roleService{roleRepo: roleRepo, log: log}
}

type RoleService interface {
	// Role
	CreateRoleService(req *api.Request, role *models.Role) (*models.Role, error)
	GetRolesByIDsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, roleIDs []string) ([]models.Role, int64, error)
	GetAllRolesService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Role, int64, error)
	GetRoleByIdService(req *api.Request, uuid string) (*models.Role, error)
	UpdateRoleService(req *api.Request, uuid string, role *models.Role) (*models.Role, error)
	DeleteRoleService(req *api.Request, uuid string) error

	// Permission
	CreatePermissionService(req *api.Request, permission *models.Permission) (*models.Permission, error)
	GetPermissionsByIDsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, permissionIDs []string) ([]models.Permission, int64, error)
	GetAllPermissionsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Permission, int64, error)
	GetPermissionByIdService(req *api.Request, uuid string) (*models.Permission, error)
	UpdatePermissionService(req *api.Request, uuid string, permission *models.Permission) (*models.Permission, error)
	DeletePermissionService(req *api.Request, uuid string) error

	// Role Permission
	CreateRolePermissionService(req *api.Request, rolePermission *models.RolePermission) (*models.RolePermission, error)
	GetAllRolesWithPermissionsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.RoleWithPermission, int64, error)
	GetRoleWithPermissionsService(req *api.Request, uuid string) (*models.RoleWithPermission, error)
}
