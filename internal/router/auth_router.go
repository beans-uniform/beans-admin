package router

import (
	apiV1 "beans/admin/api/v1"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(publicGroup *gin.RouterGroup, privateGroup *gin.RouterGroup) {
	authRouter := publicGroup.Group("/auth")
	authRouterPrivate := privateGroup.Group("/auth")
	// authRouter.POST("/login", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, gin.H{"message": "OK"})
	// })
	authRouter.POST("/register", apiV1.ApiV1GroupApp.AuthApi.Register)
	authRouter.POST("/login", apiV1.ApiV1GroupApp.AuthApi.Login)
	authRouterPrivate.POST("/logout", apiV1.ApiV1GroupApp.AuthApi.Logout)
	authRouterPrivate.GET("/info", apiV1.ApiV1GroupApp.AuthApi.GetAuthInfo)
	// authRouter.POST("/logout", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, gin.H{"message": "OK"})
	// })
}
