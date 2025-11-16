package v1

import (
	"net/http"

	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
	"beans/admin/internal/service"

	"github.com/gin-gonic/gin"
)

type UserApi interface {
	GetCurrentUserInfo(c *gin.Context)
	GetUserInfo(c *gin.Context)
	GetUserList(c *gin.Context)
	CreateUser(c *gin.Context)
	UpdateUser(c *gin.Context)
	DeleteUser(c *gin.Context)

	AssignRolesToUser(c *gin.Context)
	ResetPassword(c *gin.Context)
}

type userApi struct {
}

func NewUserApi() UserApi {
	return &userApi{}
}

// GetUserInfo
// @Tags     User
// @Summary  获取当前用户信息
// @Produce   application/json
// @Success  200   {object}  response.Response{data=response.UserInfoResponse,msg=string}  "返回当前用户信息"
// @Router   /api/v1/users/current [get]
func (a *userApi) GetCurrentUserInfo(c *gin.Context) {
	userID := logger.GetUserIDUint64(c.Request.Context())
	if userID == 0 {
		response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized)
		return
	}
	userInfo, errCode := service.ServiceGroupApp.UserService.GetUserInfo(c.Request.Context(), uint(userID))
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, userInfo)
}

// GetUserInfo
// @Tags     User
// @Summary  获取用户信息
// @Produce   application/json
// @Param    id  path      int                                             true  "用户ID"
// @Success  200   {object}  response.Response{data=response.UserInfoResponse,msg=string}  "返回用户信息"
// @Router   /api/v1/users/{id} [get]
func (a *userApi) GetUserInfo(c *gin.Context) {
	id, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	userInfo, errCode := service.ServiceGroupApp.UserService.GetUserInfo(c.Request.Context(), uint(id))
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, userInfo)
}

// GetUserList
// @Tags     User
// @Summary  获取用户列表
// @Produce   application/json
// @Success  200   {object}  response.Response{data=response.UserListResponse,msg=string}  "返回用户列表"
// @Router   /api/v1/users/list [get]
func (a *userApi) GetUserList(c *gin.Context) {
	var queryParams request.GetUserListRequest
	if err := c.ShouldBindQuery(&queryParams); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := queryParams.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	userList, errCode := service.ServiceGroupApp.UserService.GetUserList(c.Request.Context(), &queryParams)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, userList)
}

// CreateUser
// @Tags     User
// @Summary  创建用户
// @Produce   application/json
// @Param    data  body      request.CreateUserRequest                                             true  "用户信息"
// @Success  200   {object}  response.Response{data=response.UserInfoResponse,msg=string}  "返回用户信息"
// @Router   /api/v1/users [post]
func (a *userApi) CreateUser(c *gin.Context) {
	var createUserRequest request.CreateUserRequest
	if err := c.ShouldBindJSON(&createUserRequest); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := createUserRequest.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	userInfo, errCode := service.ServiceGroupApp.UserService.CreateUser(c.Request.Context(), &createUserRequest)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, userInfo)
}

// UpdateUser
// @Tags     User
// @Summary  更新用户
// @Produce   application/json
// @Param    id  path      int                                             true  "用户ID"
// @Param    data  body      request.UpdateUserRequest                                             true  "用户信息"
// @Success  200   {object}  response.Response{data=response.UserInfoResponse,msg=string}  "返回用户信息"
// @Router   /api/v1/users/{id} [put]
func (a *userApi) UpdateUser(c *gin.Context) {
	id, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	var updateUserRequest request.UpdateUserRequest
	if err := c.ShouldBindJSON(&updateUserRequest); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := updateUserRequest.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	userInfo, errCode := service.ServiceGroupApp.UserService.UpdateUser(c.Request.Context(), uint(id), &updateUserRequest)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, userInfo)
}

// DeleteUser
// @Tags     User
// @Summary  删除用户
// @Produce   application/json
// @Param    id  path      int                                             true  "用户ID"
// @Success  200   {object}  response.Response{msg=string}  "返回删除成功"
// @Router   /api/v1/users/{id} [delete]
func (a *userApi) DeleteUser(c *gin.Context) {
	id, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	errCode := service.ServiceGroupApp.UserService.DeleteUser(c.Request.Context(), uint(id))
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, nil)
}

// AssignRolesToUser
// @Tags     User
// @Summary  分配角色到用户
// @Produce   application/json
// @Param    id  path      int                                             true  "用户ID"
// @Param    data  body      request.AssignRolesToUserRequest                                             true  "角色信息"
// @Success  200   {object}  response.Response{msg=string}  "返回分配成功"
// @Router   /api/v1/user/{id}/roles [post]
func (a *userApi) AssignRolesToUser(c *gin.Context) {
	id, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	var assignRolesToUserRequest request.AssignRolesToUserRequest
	if err := c.ShouldBindJSON(&assignRolesToUserRequest); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := assignRolesToUserRequest.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	errCode := service.ServiceGroupApp.UserService.AssignRolesToUser(c.Request.Context(), uint(id), assignRolesToUserRequest.RoleIDs)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, nil)
}

// ResetPassword
// @Tags     User
// @Summary  重置用户密码
// @Produce   application/json
// @Param    id  path      int                                             true  "用户ID"
// @Param    data  body      request.ResetPasswordRequest                                             true  "密码信息"
// @Success  200   {object}  response.Response{msg=string}  "返回重置成功"
// @Router   /api/v1/users/{id}/reset-password [post]
func (a *userApi) ResetPassword(c *gin.Context) {
	id, err := getIDFromParam(c)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}
	var resetPasswordRequest request.ResetPasswordRequest
	if err := c.ShouldBindJSON(&resetPasswordRequest); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	if err := resetPasswordRequest.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	errCode := service.ServiceGroupApp.UserService.ResetPassword(c.Request.Context(), uint(id), &resetPasswordRequest)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, nil)
}
