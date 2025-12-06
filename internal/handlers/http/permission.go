package http

import (
	"net/http"
	"strings"

	"role-service/internal/models"

	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"github.com/arezooq/open-utils/jwt"
	"github.com/gin-gonic/gin"
)

// CreatePermission godoc
// @Summary Create a new permission
// @Description Create a new permission
// @Tags permissions
// @Accept json
// @Produce json
// @Param permission body models.Permission true "Permission info"
// @Success 201 {object} models.Permission
// @Router /permissions [post]
func (h *handler) CreatePermission(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	_, err := jwt.ExtractTokenFromHeader(req)
	if err != nil {
		api.FromAppError(c, errors.ErrUnauthorized, nil)
		return
	}

	permission := &models.Permission{}
	if err := req.BindJSON(permission); err != nil {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": err.Error(),
		})

		return
	}

	permission, appErr := h.roleService.CreatePermissionService(req, permission)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusCreated, "Permission created successfully", permission)
}

// GetPermissionsByIDs godoc
// @Summary Get all permissions by IDs
// @Description Retrieve a list of all permissions IDs
// @Tags permissions
// @Produce json
// @Param uuids path string true "Permissions IDs"
// @Success 200 {object} models.Permission
// @Router /permissions/{uuids} [get]
func (h *handler) GetPermissionsByIDs(c *gin.Context) {
	pagination := api.NewPaginationFromRequest(c)

	query := api.NewQueryFromRequest(c)
	req := api.New(c, "role-service", "v1")

	// Read from query ?ids=1,2,3
	raw := c.Query("ids")

	if raw == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing permission IDs",
		})
		return
	}

	permissionIDs := strings.Split(raw, ",")

	permissions, total, appErr := h.roleService.GetPermissionsByIDsService(req, pagination, query, permissionIDs)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	pagination.SetTotal(total)
	api.Success(c, http.StatusOK, "Permissions fetched successfully", pagination.JSON(permissions))
}

// GetAllPermissions godoc
// @Summary Get all permissions
// @Description Retrieve a list of all permissions
// @Tags permissions
// @Produce json
// @Success 200 {array} models.Permission
// @Router /permissions [get]
func (h *handler) GetAllPermissions(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	pagination := api.NewPaginationFromRequest(c)
	query := api.NewQueryFromRequest(c)

	permissions, total, appErr := h.roleService.GetAllPermissionsService(req, pagination, query)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	pagination.SetTotal(total)
	api.Success(c, http.StatusOK, "Permissions fetched successfully", pagination.JSON(permissions))
}

// GetPermission godoc
// @Summary Get a permission by ID
// @Description Get permission details by permission ID
// @Tags permissions
// @Produce json
// @Param permissionId path string true "Permissions ID"
// @Success 200 {object} models.Permission
// @Router /permissions/{permissionId} [get]
func (h *handler) GetPermission(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	permissionID := c.Param("uuid")
	if permissionID == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing permission ID",
		})
		return
	}

	permission, appErr := h.roleService.GetPermissionByIdService(req, permissionID)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusOK, "Permission fetched successfully", permission)
}

// UpdatePermission godoc
// @Summary Update a permission
// @Description Update permission fields
// @Tags permissions
// @Accept json
// @Produce json
// @Param permissionId path string true "Permission ID"
// @Param permission body models.Permission true "Updated permission info"
// @Success 200 {object} models.Permission
// @Router /permissions/{permissionId} [put]
func (h *handler) UpdatePermission(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	permission := &models.Permission{}
	if err := req.BindJSON(permission); err != nil {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": err.Error(),
		})
		return
	}

	permissionId := c.Param("uuid")
	if permissionId == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing permission ID",
		})
		return
	}

	updatedPermission, appErr := h.roleService.UpdatePermissionService(req, permissionId, permission)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusOK, "Permission updated successfully", updatedPermission)
}

// DeletePermission godoc
// @Summary Delete a permission
// @Description Remove permission by ID
// @Tags permissions
// @Produce json
// @Param permissionId path string true "Permission ID"
// @Success 204
// @Router /permissions/{permissionId} [delete]
func (h *handler) DeletePermission(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	permissionId := c.Param("uuid")
	if permissionId == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing permission ID",
		})
		return
	}

	appErr := h.roleService.DeletePermissionService(req, permissionId)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusOK, "Permission deleted successfully", nil)
}
