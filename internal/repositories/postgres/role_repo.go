package postgres

import (
	"role-service/internal/models"

	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"gorm.io/gorm"
)

// GetRoleByName
func (r *RoleRepository) GetRoleByName(name string) (*models.Role, error) {
	var role models.Role
	result := r.Roles.DB.Where("name = ?", name).First(&role)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			r.logger.Error("Role not found with name: " + name)
			return nil, errors.ErrNotFound
		}
		r.logger.Error("Failed to check role existence: " + result.Error.Error())
		return nil, errors.ErrInternal
	}
	return &role, nil
}

// Get Roles By IDs Repository
func (r *RoleRepository) GetRolesByIDsRepository(request *api.Request, pagination *api.PaginationParams, query *api.QueryParams, roleIDs []string) ([]models.Role, int64, error) {
	filters := []api.Filter{
		{Field: "id", Op: "in", Value: roleIDs},
	}

	roles, total, err := r.Roles.GetAll(pagination, filters, query.Search, query.Orders)
	if err != nil {
		r.logger.Error("failed to get roles by IDs: " + err.Error())

		if err == gorm.ErrRecordNotFound {
			return nil, 0, errors.ErrNotFound
		}
		return nil, 0, errors.ErrInternal
	}

	if len(roles) == 0 {
		r.logger.Warn("no roles found for given IDs")
		return nil, 0, errors.ErrNotFound
	}

	r.logger.Info("fetched roles by IDs successfully")
	return roles, total, nil
}
