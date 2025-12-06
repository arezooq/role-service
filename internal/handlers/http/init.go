package http

import (
	"role-service/internal/services"
	"github.com/gin-gonic/gin"
)

type HandlerRoleInterface interface {
	RegisterRoutes(router *gin.Engine)

	// Entity:role
	CreateRole(c *gin.Context)
	GetAllRoles(c *gin.Context)
	GetRole(c *gin.Context)
	UpdateRole(c *gin.Context)
	DeleteRole(c *gin.Context)

	// Entity:permission
	CreatePermission(c *gin.Context)
	GetAllPermissions(c *gin.Context)
	GetPermission(c *gin.Context)
	UpdatePermission(c *gin.Context)
	DeletePermission(c *gin.Context)
}

type handler struct {
	roleService services.RoleService
}

func InitRoleHandler(roleService services.RoleService) HandlerRoleInterface {
	return &handler{roleService: roleService}
}