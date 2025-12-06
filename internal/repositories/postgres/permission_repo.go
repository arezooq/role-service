package postgres

import (
	"role-service/internal/models"

	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"gorm.io/gorm"
)

// Get Permissions By IDs Repository
func (r *RoleRepository) GetPermissionsByIDsRepository(request *api.Request, pagination *api.PaginationParams, query *api.QueryParams, permissionIDs []string) ([]models.Permission, int64, error) {
	filters := []api.Filter{
		{Field: "id", Op: "in", Value: permissionIDs},
	}

	permissions, total, err := r.Permissions.GetAll(pagination, filters, query.Search, query.Orders)
	if err != nil {
		r.logger.Error("failed to get permissions by IDs: " + err.Error())

		if err == gorm.ErrRecordNotFound {
			return nil, 0, errors.ErrNotFound
		}
		return nil, 0, errors.ErrInternal
	}

	if len(permissions) == 0 {
		r.logger.Warn("no permissions found for given IDs")
		return nil, 0, errors.ErrNotFound
	}

	r.logger.Info("fetched permissions by IDs successfully")
	return permissions, total, nil
}
