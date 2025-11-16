package router

import (
	apiV1 "beans/admin/api/v1"

	"github.com/gin-gonic/gin"
)

func RegisterApiRoutes(router *gin.RouterGroup) {
	apiRouter := router.Group("/apis")
	apiRouter.GET("", apiV1.ApiV1GroupApp.ApiApi.GetApiList)
	apiRouter.GET("/:id", apiV1.ApiV1GroupApp.ApiApi.GetApiInfo)
	apiRouter.POST("", apiV1.ApiV1GroupApp.ApiApi.CreateApi)
	apiRouter.PUT("/:id", apiV1.ApiV1GroupApp.ApiApi.UpdateApi)
	apiRouter.DELETE("/:id", apiV1.ApiV1GroupApp.ApiApi.DeleteApi)
}
