package response

import (
	"net/http"
	"time"

	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error"`
	TraceID string      `json:"trace_id"`

	CostTime int64 `json:"cost_time,omitempty"`
	// CostTimeForRequestArriveTime int64 `json:"cost_time_for_request_arrive_time,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	traceID := logger.GetTraceID(c.Request.Context())

	// for test request arrive time
	var CostTime int64 = 0
	// var CostTimeForRequestArriveTime int64 = 0
	requestStartTimeForClient := c.Request.Context().Value("request_start_time_for_client")
	if requestStartTimeForClient != nil {
		requestStartTimeForClient = requestStartTimeForClient.(string)
		requestStartTimeForClientTime := c.Request.Context().Value("request_start_time_for_client_time")
		if requestStartTimeForClientTime != nil {
			// requestStartTimeForClientTime = requestStartTimeForClientTime.(int64)
			CostTime = (time.Now().UnixMilli() - requestStartTimeForClientTime.(int64))
			// CostTimeForRequestArriveTime, _ = strconv.ParseInt(requestStartTimeForClient.(string), 10, 64)
			// CostTimeForRequestArriveTime = CostTime + CostTimeForRequestArriveTime
		} else {
			CostTime = 0
			// CostTimeForRequestArriveTime = 0
		}
	}
	c.JSON(http.StatusOK, APIResponse{
		Code:     errcode.OK.Code,
		Message:  errcode.OK.Message,
		Data:     data,
		TraceID:  traceID,
		CostTime: CostTime,
	})
}

func Error(c *gin.Context, e errcode.ErrorCode) {
	traceID := logger.GetTraceID(c.Request.Context())
	c.JSON(http.StatusOK, APIResponse{
		Code:    e.Code,
		Message: e.Message,
		Error:   e.Error(),
		TraceID: traceID,
	})
}

func ErrorWithStatus(c *gin.Context, statusCode int, e errcode.ErrorCode) {
	traceID := logger.GetTraceID(c.Request.Context())
	c.JSON(statusCode, APIResponse{
		Code:    e.Code,
		Message: e.Message,
		Error:   e.Error(),
		TraceID: traceID,
	})
}

type BasePageResponse struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}
