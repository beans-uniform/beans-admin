package v1

import (
	"errors"
	"net/http"
	"strconv"

	"beans/admin/internal/errcode"
	"beans/admin/internal/jwt"
	"beans/admin/internal/logger"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
	"beans/admin/internal/service"

	"github.com/gin-gonic/gin"
)

type RoleApi interface {
	GetRoleList(c *gin.Context)
	CreateRole(c *gin.Context)
	UpdateRole(c *gin.Context)
	DeleteRole(c *gin.Context)
	RoleInfo(c *gin.Context)
}

type roleApi struct {
}

func NewRoleApi() RoleApi {
	return &roleApi{}
}

// GetRoleList
// @Tags     Role
// @Summary  获取角色列表
// @Produce   application/json
// @Success  200   {object}  response.Response{data=response.RoleListResponse,msg=string}  "返回角色列表"
// @Router   /api/v1/role/list [get]
func (a *roleApi) GetRoleList(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	var queryParams request.GetRoleListRequest
	if err := c.ShouldBindQuery(&queryParams); err != nil {
		log.Errorf("bind query params: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := queryParams.Validate(); err != nil {
		log.Errorf("validate query params: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	roleList, errCode := service.ServiceGroupApp.RoleService.GetRoleList(c.Request.Context(), &queryParams)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, roleList)
}

// CreateRole
// @Tags     Role
// @Summary  创建角色
// @Produce   application/json
// @Param    data  body      request.CreateRoleRequest                                             true  "角色信息"
// @Success  200   {object}  response.Response{data=response.RoleInfoResponse,msg=string}  "返回角色信息"
// @Router   /api/v1/role [post]
func (a *roleApi) CreateRole(c *gin.Context) {
	var req request.CreateRoleRequest
	log := logger.FromContext(c.Request.Context())
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if req.ParentID == 0 {
		roleIDs, err := jwt.GetRoleIDsFromContext(c.Request.Context())
		if err != nil {
			response.ErrorWithStatus(c, http.StatusInternalServerError, errcode.InternalServerErr.WithError(err))
			return
		}
		if len(roleIDs) == 0 {
			response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(errors.New("no role IDs found in context")))
			return
		}
		req.ParentID = roleIDs[0]
		log.Infof("find parent role ID: %v", req.ParentID)
	}

	if req.DisplayName == "" {
		req.DisplayName = req.Name
	}

	roleInfo, errCode := service.ServiceGroupApp.RoleService.CreateRole(c.Request.Context(), &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}

	response.Success(c, roleInfo)
}

// UpdateRole

// @Tags     Role
// @Summary  更新角色
// @Produce   application/json
// @Param    id  path      int                                             true  "角色ID"
// @Param    data  body      request.UpdateRoleRequest                                             true  "角色信息"
// @Success  200   {object}  response.Response{msg=string}  "返回更新成功"
// @Router   /api/v1/roles/{id} [put]
func (a *roleApi) UpdateRole(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Errorf("convert id to int: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	var req request.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Errorf("bind request body: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if err := req.Validate(); err != nil {
		log.Errorf("validate request body: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	roleInfo, errCode := service.ServiceGroupApp.RoleService.UpdateRole(c.Request.Context(), id, &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, roleInfo)
}

// DeleteRole
// @Tags     Role
// @Summary  删除角色
// @Produce   application/json
// @Param    id  path      int                                             true  "角色ID"
// @Success  200   {object}  response.Response{msg=string}  "返回删除成功"
// @Router   /api/v1/role/{id} [delete]
func (a *roleApi) DeleteRole(c *gin.Context) {
	// var req request.DeleteRoleRequest
	log := logger.FromContext(c.Request.Context())
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Errorf("convert id to int: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	errCode := service.ServiceGroupApp.RoleService.DeleteRole(c.Request.Context(), id)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}

	response.Success(c, nil)
}

// RoleInfo
// @Tags     Role
// @Summary  获取角色信息
// @Produce   application/json
// @Param    id  path      int                                             true  "角色ID"
// @Success  200   {object}  response.Response{data=response.RoleInfoResponse,msg=string}  "返回角色信息"
// @Router   /api/v1/role/{id} [get]
func (a *roleApi) RoleInfo(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Errorf("convert id to int: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	roleInfo, errCode := service.ServiceGroupApp.RoleService.GetRoleInfo(c.Request.Context(), id)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, roleInfo)
}
