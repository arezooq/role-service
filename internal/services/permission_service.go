package services

import (
	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"role-service/internal/helpers"
	"role-service/internal/models"
)



func (r *roleService) CreatePermissionService(req *api.Request, permission *models.Permission) (*models.Permission, error) {
	if err := helper.PreCreatePermission(req, permission); err != nil {
		return nil, errors.ErrUnauthorized
	}

	permission, err := r.roleRepo.Permissions.Create(permission)

	if err != nil {
		r.log.Error("Failed to save permission: " + err.Error())
		return nil, errors.ErrInternal
	}
	r.log.Info("Create new permission successfully")
	return permission, nil
}

func (r *roleService) GetPermissionsByIDsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, permissionIDs []string) ([]models.Permission, int64, error) {
	permissions, count, err := r.roleRepo.GetPermissionsByIDsRepository(req, pagination, query, permissionIDs)
	if err != nil {
		r.log.Error("Failed to fetch permissions: " + err.Error())
		return nil, 0, errors.ErrInternal
	}

	r.log.Info("Fetched all permissions by successfully")
	return permissions, count, nil
}

// Get All Permissions Service
func (r *roleService) GetAllPermissionsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Permission, int64, error) {
	permissions, count, err := r.roleRepo.Permissions.GetAll(pagination, query.Filters, query.Search, query.Orders)
	if err != nil {
		r.log.Error("Failed to fetch permissions: " + err.Error())
		return nil, 0, errors.ErrInternal
	}

	r.log.Info("Fetched all permissions successfully")
	return permissions, count, nil
}

// Get Permission By Id Service
func (r *roleService) GetPermissionByIdService(req *api.Request, uuid string) (*models.Permission, error) {
	permission, err := r.roleRepo.Permissions.GetById(uuid)
	if err != nil {
		r.log.Error("Failed to fetch permission: " + err.Error())
		return nil, errors.ErrInternal
	}

	r.log.Info("Fetched permission successfully")
	return permission, nil
}

// Update Permission Service
func (r *roleService) UpdatePermissionService(req *api.Request, uuid string, permission *models.Permission) (*models.Permission, error) {

	// check exist by id
	_, errExist := r.roleRepo.Permissions.GetById(uuid)
	if errExist != nil {
		r.log.Warn("Permission not found by id: " + uuid)
		return nil, errors.ErrNotFound
	}

	permissionUpdate, err := helper.PreUpdatePermission(req, permission);
	if err != nil {
		return nil, errors.ErrUnauthorized
	}

	// update permission
	updatedPermission, err := r.roleRepo.Permissions.Update(uuid, permissionUpdate)

	if err != nil {
		r.log.Error("Failed to update permission: " + err.Error())
		return nil, errors.ErrInternal
	}

	r.log.Info("Updated permission successfully: " + permission.Service)
	return updatedPermission, nil
}

// Delete Permission Service
func (r *roleService) DeletePermissionService(req *api.Request, uuid string) error {
	permission, errExist := r.roleRepo.Permissions.GetById(uuid)
	if errExist != nil {
		r.log.Warn("Permission not found by id: " + uuid)
		return errors.ErrNotFound
	}

	if err := helper.PreDeletePermission(req, permission); err != nil {
		return errors.ErrUnauthorized
	}

	err := r.roleRepo.Permissions.Delete(uuid)

	if err != nil {
		r.log.Error("Failed to delete permission: " + err.Error())
		return errors.ErrInternal
	}
	r.log.Info("Deleted permission successfully")
	return nil
}
