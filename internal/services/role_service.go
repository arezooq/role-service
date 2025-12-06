package services

import (
	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"role-service/internal/helpers"
	"role-service/internal/models"
)

// Create Role Service
func (r *roleService) CreateRoleService(req *api.Request, role *models.Role) (*models.Role, error) {

	existing, _ := r.roleRepo.GetRoleByName(role.Name)
	if existing != nil {
		r.log.Warn("Role already exist: " + role.Name)
		return nil, errors.ErrDuplicate
	}

	if err := helper.PreCreateRole(req, role); err != nil {
		return nil, errors.ErrUnauthorized
	}

	role, err := r.roleRepo.Roles.Create(role)

	if err != nil {
		r.log.Error("Failed to save role: " + err.Error())
		return nil, errors.ErrInternal
	}
	r.log.Info("Create new role successfully: " + role.Name)
	return role, nil
}

// Get Roles By Array of IDs Service
func (r *roleService) GetRolesByIDsService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams, roleIDs []string) ([]models.Role, int64, error) {
	roles, count, err := r.roleRepo.GetRolesByIDsRepository(req, pagination, query, roleIDs)
	if err != nil {
		r.log.Error("Failed to fetch roles: " + err.Error())
		return nil, 0, errors.ErrInternal
	}

	r.log.Info("Fetched all roles by ids successfully")
	return roles, count, nil
}

// Get All Roles Service
func (r *roleService) GetAllRolesService(req *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.Role, int64, error) {
	roles, count, err := r.roleRepo.Roles.GetAll(pagination, query.Filters, query.Search, query.Orders)
	if err != nil {
		r.log.Error("Failed to fetch roles: " + err.Error())
		return nil, 0, errors.ErrInternal
	}

	r.log.Info("Fetched all roles successfully")
	return roles, count, nil
}

// Get Role By Id Service
func (r *roleService) GetRoleByIdService(req *api.Request, uuid string) (*models.Role, error) {
	role, err := r.roleRepo.Roles.GetById(uuid)
	if err != nil {
		r.log.Error("Failed to fetch role: " + err.Error())
		return nil, errors.ErrInternal
	}

	r.log.Info("Fetched role successfully")
	return role, nil
}

// Update Role Service
func (r *roleService) UpdateRoleService(req *api.Request, uuid string, role *models.Role) (*models.Role, error) {

	// check exist by id
	_, errExist := r.roleRepo.Roles.GetById(uuid)
	if errExist != nil {
		r.log.Warn("Role not found by id: " + uuid)
		return nil, errors.ErrNotFound
	}

	roleUpdate, err := helper.PreUpdateRole(req, role);
	if err != nil {
		return nil, errors.ErrUnauthorized
	}

	// update role
	updatedRole, err := r.roleRepo.Roles.Update(uuid, roleUpdate)

	if err != nil {
		r.log.Error("Failed to update role: " + err.Error())
		return nil, errors.ErrInternal
	}

	r.log.Info("Updated role successfully: " + role.Name)
	return updatedRole, nil
}

// Delete Role Service
func (r *roleService) DeleteRoleService(req *api.Request, uuid string) error {
	role, errExist := r.roleRepo.Roles.GetById(uuid)
	if errExist != nil {
		r.log.Warn("Role not found by id: " + uuid)
		return errors.ErrNotFound
	}

	if err := helper.PreDeleteRole(req, role); err != nil {
		return errors.ErrUnauthorized
	}

	err := r.roleRepo.Roles.Delete(uuid)

	if err != nil {
		r.log.Error("Failed to delete role: " + err.Error())
		return errors.ErrInternal
	}
	r.log.Info("Deleted role successfully")
	return nil
}
