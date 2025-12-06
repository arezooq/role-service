package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (h *handler) RegisterRoutes(router *gin.Engine) {
	group := router.Group("/api/roles")

	// Entity:roles
	group.POST("/", h.CreateRole)
	group.GET("/", h.GetAllRoles)
	group.GET("/by-ids", h.GetRolesByIDs)
	group.GET("/:uuid", h.GetRole)
	group.PUT("/:uuid", h.UpdateRole)
	group.DELETE("/:uuid", h.DeleteRole)

	// Entity:permissions
	group.POST("/permissions", h.CreatePermission)
	group.GET("/permissions", h.GetAllPermissions)
	group.GET("/permissions/by-ids", h.GetPermissionsByIDs)
	group.GET("/permissions/:uuid", h.GetPermission)
	group.PUT("/permissions/:uuid", h.UpdatePermission)
	group.DELETE("/permissions/:uuid", h.DeletePermission)

	// Entity:role_permissions
	group.POST("/role-permissions", h.CreateRolePermission)
	group.GET("/role-permissions", h.GetAllRolesWithPermissions)
	group.GET("/role-permissions/:uuid", h.GetRoleWithPermissions)

	// Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
