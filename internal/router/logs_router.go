package router

import (
	apiV1 "beans/admin/api/v1"

	"github.com/gin-gonic/gin"
)

func RegisterLogsRoutes(router *gin.RouterGroup) {
	logsRouter := router.Group("/logs")
	logsRouter.GET("/operations", apiV1.ApiV1GroupApp.LogsApi.GetOperationLogs)
	// logsRouter.GET("/logins", apiV1.ApiV1GroupApp.LogsApi.GetLoginLogs)
}
