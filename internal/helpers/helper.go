package helper

import (
	"github.com/arezooq/open-utils/api"
	"role-service/internal/models"
	"time"

	"github.com/arezooq/open-utils/jwt"
	"github.com/arezooq/open-utils/uuid"
)

type AuditFields struct {
	CreatedBy string
	CreatedAt time.Time
	UpdatedBy string
	UpdatedAt time.Time
}

// Pre Create Permission
func PreCreatePermission(req *api.Request, permission *models.Permission) error {
	token, err := jwt.ExtractTokenFromHeader(req)

	userID, err := jwt.ExtractUserIDFromToken(token)
	if err != nil {
		return err
	}

	permission.ID = uuid.UUIDString()

	now := time.Now().UTC()

	permission.CreatedBy = userID
	permission.CreatedAt = now
	permission.Status = 0

	return nil
}

// Pre Create Role
func PreCreateRole(req *api.Request, role *models.Role) error {
	token, err := jwt.ExtractTokenFromHeader(req)

	userID, err := jwt.ExtractUserIDFromToken(token)
	if err != nil {
		return err
	}

	role.ID = uuid.UUIDString()

	now := time.Now().UTC()

	role.CreatedBy = userID
	role.CreatedAt = now
	role.Status = 0

	return nil
}

// Pre Create RolePermission
func PreCreateRolePermission(req *api.Request, rolePermission *models.RolePermission) error {
	token, err := jwt.ExtractTokenFromHeader(req)

	userID, err := jwt.ExtractUserIDFromToken(token)
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	rolePermission.CreatedBy = userID
	rolePermission.CreatedAt = now

	return nil
}

// Pre Update role
func PreUpdateRole(req *api.Request, role *models.Role) (map[string]any, error) {
	token, err := jwt.ExtractTokenFromHeader(req)
	if err != nil {
		return nil, err
	}

	userID, err := jwt.ExtractUserIDFromToken(token)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	updates := map[string]any{
		"name":        role.Name,
		"description": role.Description,
		"updated_by":  userID,
		"updated_at":  now,
	}

	return updates, nil
}


// Pre Delete role
func PreDeleteRole(req *api.Request, role *models.Role) error {
	token, err := jwt.ExtractTokenFromHeader(req)

	userID, err := jwt.ExtractUserIDFromToken(token)
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	role.UpdatedBy = userID
	role.UpdatedAt = now
	role.Status = -1

	return nil
}

// Pre Update Permission
func PreUpdatePermission(req *api.Request, permission *models.Permission) (map[string]any, error) {
	token, err := jwt.ExtractTokenFromHeader(req)
	if err != nil {
		return nil, err
	}

	userID, err := jwt.ExtractUserIDFromToken(token)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	updates := map[string]any{
		"service":        permission.Service,
		"action":        permission.Action,
		"description": permission.Description,
		"updated_by":  userID,
		"updated_at":  now,
	}

	return updates, nil
}


// Pre Delete Permission
func PreDeletePermission(req *api.Request, permission *models.Permission) error {
	token, err := jwt.ExtractTokenFromHeader(req)

	userID, err := jwt.ExtractUserIDFromToken(token)
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	permission.UpdatedBy = userID
	permission.UpdatedAt = now
	permission.Status = -1

	return nil
}
