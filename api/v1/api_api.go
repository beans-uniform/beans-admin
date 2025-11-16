package v1

import (
	"net/http"

	"beans/admin/internal/errcode"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
	"beans/admin/internal/service"

	"github.com/gin-gonic/gin"
)

type ApiApi interface {
	GetApiList(c *gin.Context)
	GetApiInfo(c *gin.Context)
	CreateApi(c *gin.Context)
	UpdateApi(c *gin.Context)
	DeleteApi(c *gin.Context)
}

type apiApi struct {
}

func NewApiApi() ApiApi {
	return &apiApi{}
}

// GetApiInfo
// @Tags     Api
// @Summary  获取Api信息
// @Produce   application/json
// @Param    id  path      int                                             true  "Api ID"
// @Success  200   {object}  response.Response{data=response.ApiInfoResponse,msg=string}  "返回Api信息"
// @Router   /api/v1/api/{id} [get]
func (a *apiApi) GetApiInfo(c *gin.Context) {
	id, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	apiInfo, errCode := service.ServiceGroupApp.ApiService.GetApiInfo(c.Request.Context(), id)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, apiInfo)
}

// GetApiList
// @Tags     Api
// @Summary  获取Api列表
// @Produce   application/json
// @Success  200   {object}  response.Response{data=response.ApiListResponse,msg=string}  "返回Api列表"
// @Router   /api/v1/api/list [get]
func (a *apiApi) GetApiList(c *gin.Context) {
	var queryParams request.GetApiListRequest
	if err := c.ShouldBindQuery(&queryParams); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := queryParams.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	apiList, errCode := service.ServiceGroupApp.ApiService.GetApiList(c.Request.Context(), &queryParams)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}

	response.Success(c, apiList)
}

// CreateApi
// @Tags     Api
// @Summary  创建Api
// @Produce   application/json
// @Param    data  body      request.CreateApiRequest                                             true  "Api信息"
// @Success  200   {object}  response.Response{data=response.ApiInfoResponse,msg=string}  "返回Api信息"
// @Router   /api/v1/api [post]
func (a *apiApi) CreateApi(c *gin.Context) {
	var req request.CreateApiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := req.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	apiInfo, errCode := service.ServiceGroupApp.ApiService.CreateApi(c.Request.Context(), &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, apiInfo)
}

// UpdateApi
// @Tags     Api
// @Summary  更新Api
// @Produce   application/json
// @Param    id  path      int                                             true  "Api ID"
// @Param    data  body      request.UpdateApiRequest                                             true  "Api信息"
// @Success  200   {object}  response.Response{data=response.ApiInfoResponse,msg=string}  "返回Api信息"
// @Router   /api/v1/api/{id} [put]
func (a *apiApi) UpdateApi(c *gin.Context) {
	var req request.UpdateApiRequest
	apiID, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	apiInfo, errCode := service.ServiceGroupApp.ApiService.UpdateApi(c.Request.Context(), apiID, &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, apiInfo)
}

// DeleteApi
// @Tags     Api
// @Summary  删除Api
// @Produce   application/json
// @Param    id  path      int                                             true  "Api ID"
// @Success  200   {object}  response.Response{msg=string}  "返回删除结果"
// @Router   /api/v1/api/{id} [delete]
func (a *apiApi) DeleteApi(c *gin.Context) {
	// log := logger.FromContext(c.Request.Context())
	id, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	errCode := service.ServiceGroupApp.ApiService.DeleteApi(c.Request.Context(), id)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, nil)
}
