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

// CreateRole godoc
// @Summary Create a new role
// @Description Create a new role
// @Tags roles
// @Accept json
// @Produce json
// @Param role body models.Role true "Role info"
// @Success 201 {object} models.Role
// @Router /roles [post]
func (h *handler) CreateRole(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	_, err := jwt.ExtractTokenFromHeader(req)
	if err != nil {
		api.FromAppError(c, errors.ErrUnauthorized, nil)
		return
	}

	role := &models.Role{}
	if err := req.BindJSON(role); err != nil {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": err.Error(),
		})

		return
	}

	role, appErr := h.roleService.CreateRoleService(req, role)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusCreated, "Role created successfully", role)
}

// GetRolesByIDs godoc
// @Summary Get all roles by IDs
// @Description Retrieve a list of all roles IDs
// @Tags roles
// @Produce json
// @Param uuids path string true "Roles IDs"
// @Success 200 {object} models.Role
// @Router /roles/{uuids} [get]
func (h *handler) GetRolesByIDs(c *gin.Context) {
	pagination := api.NewPaginationFromRequest(c)
	query := api.NewQueryFromRequest(c)
	req := api.New(c, "role-service", "v1")

	// Read from query ?ids=1,2,3
	raw := c.Query("ids")
	if raw == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing role IDs",
		})
		return
	}

	roleIDs := strings.Split(raw, ",")

	roles, total, appErr := h.roleService.GetRolesByIDsService(req, pagination, query, roleIDs)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	pagination.SetTotal(total)
	api.Success(c, http.StatusOK, "Roles fetched successfully", pagination.JSON(roles))
}


// GetAllRoles godoc
// @Summary Get all roles
// @Description Retrieve a list of all roles
// @Tags roles
// @Produce json
// @Success 200 {array} models.Role
// @Router /roles [get]
func (h *handler) GetAllRoles(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	pagination := api.NewPaginationFromRequest(c)
	query := api.NewQueryFromRequest(c)

	roles, total, appErr := h.roleService.GetAllRolesService(req, pagination, query)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	pagination.SetTotal(total)
	api.Success(c, http.StatusOK, "Roles fetched successfully", pagination.JSON(roles))
}

// GetRole godoc
// @Summary Get a role by ID
// @Description Get role details by role ID
// @Tags roles
// @Produce json
// @Param roleId path string true "Role ID"
// @Success 200 {object} models.Role
// @Router /roles/{roleId} [get]
func (h *handler) GetRole(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	roleID := c.Param("uuid")
	if roleID == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing role ID",
		})
		return
	}

	role, appErr := h.roleService.GetRoleByIdService(req, roleID)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusOK, "Role fetched successfully", role)
}

// UpdateRole godoc
// @Summary Update a role
// @Description Update role fields like name, description
// @Tags roles
// @Accept json
// @Produce json
// @Param roleId path string true "Role ID"
// @Param role body models.Role true "Updated role info"
// @Success 200 {object} models.Role
// @Router /roles/{roleId} [put]
func (h *handler) UpdateRole(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	role := &models.Role{}
	if err := req.BindJSON(role); err != nil {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": err.Error(),
		})
		return
	}

	roleId := c.Param("uuid")
	if roleId == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing role ID",
		})
		return
	}

	updatedRole, appErr := h.roleService.UpdateRoleService(req, roleId, role)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusOK, "Role updated successfully", updatedRole)
}

// DeleteRole godoc
// @Summary Delete a role
// @Description Remove role by ID
// @Tags roles
// @Produce json
// @Param roleId path string true "Role ID"
// @Success 204
// @Router /roles/{roleId} [delete]
func (h *handler) DeleteRole(c *gin.Context) {
	req := api.New(c, "role-service", "v1")

	roleId := c.Param("uuid")
	if roleId == "" {
		api.FromAppError(c, errors.ErrInvalidateInput, map[string]string{
			"detail": "missing role ID",
		})
		return
	}

	appErr := h.roleService.DeleteRoleService(req, roleId)
	if appErr != nil {
		api.FromAppError(c, appErr, nil)
		return
	}

	api.Success(c, http.StatusOK, "Role deleted successfully", nil)
}
