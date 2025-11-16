package router

import (
	apiV1 "beans/admin/api/v1"

	"github.com/gin-gonic/gin"
)

func RegisterRoleRoutes(router *gin.RouterGroup) {
	roleRouter := router.Group("/roles")
	roleRouter.GET("", apiV1.ApiV1GroupApp.RoleApi.GetRoleList)
	roleRouter.POST("", apiV1.ApiV1GroupApp.RoleApi.CreateRole)
	roleRouter.GET("/:id", apiV1.ApiV1GroupApp.RoleApi.RoleInfo)
	roleRouter.DELETE("/:id", apiV1.ApiV1GroupApp.RoleApi.DeleteRole)
	roleRouter.PUT("/:id", apiV1.ApiV1GroupApp.RoleApi.UpdateRole)

	// assign menus to role
	roleRouter.POST("/:id/menus", apiV1.ApiV1GroupApp.RoleAssignApi.AssignMenusToRole)
	roleRouter.POST("/:id/apis", apiV1.ApiV1GroupApp.RoleAssignApi.AssignAPIsToRole)
	roleRouter.POST("/:id/permissions", apiV1.ApiV1GroupApp.RoleAssignApi.AssignPermissionsToRole)
}
