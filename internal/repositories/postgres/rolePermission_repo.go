package postgres

import (
	"role-service/internal/models"

	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"gorm.io/gorm"
)

// Get All Roles With Permissions
func (r *RoleRepository) GetAllRolesWithPermissionsRepository(request *api.Request, pagination *api.PaginationParams, query *api.QueryParams) ([]models.RoleWithPermission, int64, error) {
	var roles []models.Role

	db := r.DB.Model(&models.Role{}).Preload("Permissions")

	// Apply Search, Filter, Order
	db = api.ApplySearch(db, query.Search)
	db = api.ApplyFilters(db, query.Filters)
	db = api.ApplyOrder(db, query.Orders)

	// count
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, errors.ErrInternal
	}

	// pagination
	if pagination != nil {
		db = db.Limit(pagination.Limit).Offset(pagination.Offset)
	}

	// Execute
	if err := db.Find(&roles).Error; err != nil {
		return nil, 0, errors.ErrInternal
	}

	// result
	result := make([]models.RoleWithPermission, 0, len(roles))
	for _, role := range roles {
		result = append(result, models.RoleWithPermission{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			Permission:  role.Permissions,
		})
	}
	return result, total, nil
}

// Get Role With Permissions
func (r *RoleRepository) GetRoleWithPermissionsRepository(req *api.Request, uuid string) (*models.RoleWithPermission, error) {
	var role models.Role

	err := r.DB.Preload("Permissions").Where("id = ?", uuid).First(&role).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.ErrInternal
	}

	result := &models.RoleWithPermission{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permission:  role.Permissions,
	}

	return result, nil
}
