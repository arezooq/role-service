package http

import (
	"net/http"

	"role-service/internal/models"

	"github.com/arezooq/open-utils/api"
	"github.com/arezooq/open-utils/errors"
	"github.com/arezooq/open-utils/jwt"
	"github.com/gin-gonic/gin"
)

// CreateRolePermission godoc
// @Summary Create a new rolePermission
// @Description Create a new rolePermission
// @Tags permissions
// @Accept json
// @Produce json
// @Param rolePermission body models.RolePermission true "Role Permission info"
// @Success 201 {object} models.RolePermission
// @Router /role-permissions [post]
func (h *handler) CreateRolePermission(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	_, err := jwt.ExtractTokenFromHeader(req)
	if err != nil {
		api.FromAppError(c, errors.ErrUnauthorized, nil)
		return
	}

	rolePermission := &models.RolePermission{}
	if err := req.BindJSON(rolePermission); err != nil {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": err.Error(),
		})

		return
	}

	rolePermission, appErr := h.roleService.CreateRolePermissionService(req, rolePermission)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusCreated, "Role Permission created successfully", rolePermission)
}

// GetAllRolesWithPermissions godoc
// @Summary Get all roles with permissions
// @Description Retrieve a list of all roles with permissions
// @Tags permissions
// @Produce json
// @Param uuids path string true "Permissions IDs"
// @Success 200 {object} models.Permission
// @Router /permissions/{uuids} [get]
func (h *handler) GetAllRolesWithPermissions(c *gin.Context) {
	pagination := api.NewPaginationFromRequest(c)

	query := api.NewQueryFromRequest(c)
	req := api.New(c, "role-service", "v1")

	rolePermissions, total, appErr := h.roleService.GetAllRolesWithPermissionsService(req, pagination, query)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	pagination.SetTotal(total)
	api.Success(c, http.StatusOK, "Permissions fetched successfully", pagination.JSON(rolePermissions))
}

// GetRoleWithPermissions godoc
// @Summary Get a role with permissions by ID
// @Description Get role with permissions details by role ID
// @Tags permissions
// @Produce json
// @Param permissionId path string true "Role ID"
// @Success 200 {object} models.RoleWithPermission
// @Router /role-permissions/{uuid} [get]
func (h *handler) GetRoleWithPermissions(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	roleID := c.Param("uuid")
	if roleID == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing role ID",
		})
		return
	}

	roleWithPermissions, appErr := h.roleService.GetRoleWithPermissionsService(req, roleID)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusOK, "Role With Permissions fetched successfully", roleWithPermissions)
}