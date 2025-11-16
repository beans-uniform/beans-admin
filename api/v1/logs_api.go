package v1

import (
	"net/http"

	"beans/admin/internal/errcode"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
	"beans/admin/internal/service"

	"github.com/gin-gonic/gin"
)

type LogsApi interface {
	GetOperationLogs(c *gin.Context)
	// GetLoginLogs(c *gin.Context)
}

type operationLogsApi struct {
}

func NewLogsApi() LogsApi {
	return &operationLogsApi{}
}

// GetOperationLogs
// @Tags     OperationLogs
// @Summary  获取操作日志列表
// @Produce   application/json
// @Param    page  query     int  false  "页码"
// @Param    page_size  query     int  false  "每页条数"
// @Success  200   {object}  response.Response{data=[]model_core.CoreOperationLogs,msg=string}  "返回操作日志列表"
// @Router   /api/v1/system/operation-logs [get]
func (a *operationLogsApi) GetOperationLogs(c *gin.Context) {
	var req request.GetOperationLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	operationLogs, errCode := service.ServiceGroupApp.OperationLogsService.GetOperationLogs(c.Request.Context(), &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, operationLogs)
}
