package router

import (
	"beans/admin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	router := gin.Default()
	router.Use(gin.Recovery())

	apiGroup := router.Group("/api")
	v1Group := apiGroup.Group("/v1")

	publicGroup := v1Group.Group("/system")
	privateGroup := v1Group.Group("/system")

	publicGroup.Use(middleware.TraceMiddleware())
	publicGroup.Use(middleware.DetailedRequestMiddleware())

	privateGroup.Use(middleware.TraceMiddleware())
	privateGroup.Use(middleware.DetailedRequestMiddleware())
	privateGroup.Use(middleware.JWTAuthenticationMiddleware()) //.Use(middleware.CasbinHandler())
	privateGroup.Use(middleware.CasbinMiddleware())
	privateGroup.Use(middleware.OperationLogsMiddleware())
	// privateGroup := router.Group("/api/v1")

	RegisterAuthRoutes(publicGroup, privateGroup)
	RegisterUserRoutes(privateGroup)
	RegisterMenuRoutes(privateGroup)
	RegisterRoleRoutes(privateGroup)
	RegisterApiRoutes(privateGroup)
	RegisterLogsRoutes(privateGroup)
	// if config.GlobalConfig.Server.Env == "development" {
	// 	router.Use(gin.Logger())
	// }
	return router
}

// func RegisterRoutes(router *gin.Engine) {
// 	router.GET("/health", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{"message": "OK"})
// 	})
// }
