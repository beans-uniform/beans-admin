package router

import (
	apiV1 "beans/admin/api/v1"

	"github.com/gin-gonic/gin"
)

func RegisterMenuRoutes(router *gin.RouterGroup) {
	menuRouter := router.Group("/menus")
	menuRouter.POST("", apiV1.ApiV1GroupApp.MenuApi.CreateMenu)
	menuRouter.PUT("/:id", apiV1.ApiV1GroupApp.MenuApi.UpdateMenu)
	menuRouter.DELETE("/:id", apiV1.ApiV1GroupApp.MenuApi.DeleteMenu)
	menuRouter.GET("", apiV1.ApiV1GroupApp.MenuApi.GetMenuList)
	menuRouter.GET("/tree", apiV1.ApiV1GroupApp.MenuApi.GetMenuTree)
}
