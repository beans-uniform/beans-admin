package router

import (
	apiV1 "beans/admin/api/v1"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(router *gin.RouterGroup) {
	userRouter := router.Group("/users")
	userRouter.GET("/current", apiV1.ApiV1GroupApp.UserApi.GetCurrentUserInfo)
	userRouter.GET("", apiV1.ApiV1GroupApp.UserApi.GetUserList)
	userRouter.GET("/:id", apiV1.ApiV1GroupApp.UserApi.GetUserInfo)
	userRouter.POST("", apiV1.ApiV1GroupApp.UserApi.CreateUser)
	userRouter.PUT("/:id", apiV1.ApiV1GroupApp.UserApi.UpdateUser)
	userRouter.DELETE("/:id", apiV1.ApiV1GroupApp.UserApi.DeleteUser)
	userRouter.POST("/:id/roles", apiV1.ApiV1GroupApp.UserApi.AssignRolesToUser)
	userRouter.POST("/:id/reset-password", apiV1.ApiV1GroupApp.UserApi.ResetPassword)
}
