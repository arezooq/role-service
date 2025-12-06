package services

import (
	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"role-service/internal/helpers"
	"role-service/internal/models"
)

func (r *roleService) CreateRolePermissionService(req *api.Request, rolePermission *models.RolePermission) (*models.RolePermission, error) {
	if err := helper.PreCreateRolePermission(req, rolePermission); err != nil {
		return nil, errors.ErrUnauthorized
	}

	rolePermission, err := r.roleRepo.RolePermissions.Create(rolePermission)

	if err != nil {
		r.log.Error("Failed to save rolePermission: " + err.Error())
		return nil, errors.ErrInternal
	}
	r.log.Info("Create new rolePermission successfully")
	return rolePermission, nil
}

// Get All Roles With Permissions Service
func (r *roleService) GetAllRolesWithPermissionsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.RoleWithPermission, int64, error) {
	roles, count, err := r.roleRepo.GetAllRolesWithPermissionsRepository(req, pagination, query)
	if err != nil {
		r.log.Error("Failed to fetch roles: " + err.Error())
		return nil, 0, errors.ErrInternal
	}

	r.log.Info("Fetched all Roles With Permissions successfully")
	return roles, count, nil
}

// Get Role With Permissions Service
func (r *roleService) GetRoleWithPermissionsService(req *api.Request, uuid string) (*models.RoleWithPermission, error) {
	role, err := r.roleRepo.GetRoleWithPermissionsRepository(req, uuid)
	if err != nil {
		r.log.Error("Failed to fetch role with permissions by id: " + err.Error())
		return nil, errors.ErrInternal
	}

	r.log.Info("Fetched Role With Permissions successfully")
	return role, nil
}
