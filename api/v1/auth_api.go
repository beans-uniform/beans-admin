package v1

import (
	"net/http"

	"beans/admin/internal/errcode"
	"beans/admin/internal/jwt"
	"beans/admin/internal/logger"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
	"beans/admin/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthApi interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
	Logout(c *gin.Context)
	GetAuthInfo(c *gin.Context)
}

type authApi struct {
}

func NewAuthApi() AuthApi {
	return &authApi{}
}

// Register
// @Tags     Auth
// @Summary  用户注册接口
// @Produce   application/json
// @Param    data  body      request.RegisterRequest                                             true  "用户名, 密码, 确认密码, 邮箱, 手机号, 头像"
// @Success  200   {object}  response.Response{data=response.UserInfoResponse,msg=string}  "返回包括用户信息"
// @Router   /api/v1/auth/register [post]
func (a *authApi) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	userInfo, err := service.ServiceGroupApp.AuthService.Register(c.Request.Context(), &req)
	if err != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, err)
		return
	}
	response.Success(c, userInfo)
}

// Login
// @Tags     Auth
// @Summary  用户登录接口
// @Produce   application/json
// @Param    data  body      request.LoginRequest                                             true  "用户名, 密码"
// @Success  200   {object}  response.Response{data=response.UserInfoResponseWithToken,msg=string}  "返回包括用户信息,token"
// @Router   /api/v1/auth/login [post]
func (a *authApi) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if err := req.Validate(); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(err))
		return
	}

	userInfo, err := service.ServiceGroupApp.AuthService.Login(c.Request.Context(), &req)
	if err != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, err)
		return
	}
	response.Success(c, userInfo)
}

// Logout
// @Tags     Auth
// @Summary  用户登出接口
// @Produce   application/json
// @Success  200   {object}  response.Response{msg=string}  "返回登出成功"
// @Router   /api/v1/auth/logout [post]
func (a *authApi) Logout(c *gin.Context) {
	claims := c.Request.Context().Value("jwt_claims").(*jwt.CustomClaims)
	if claims == nil {
		response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized)
		return
	}

	isBlacklisted, err := jwt.GlobalBlackListManagement.IsTokenBlacklistedByUUID(claims.UUID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errcode.InternalServerErr)
		return
	}
	if isBlacklisted {
		response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.TokenInvalid)
		return
	}
	err = jwt.GlobalBlackListManagement.AddTokenToBlackList(claims)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errcode.InternalServerErr)
		return
	}
	response.Success(c, "logout success")
}

// GetAuthInfo
// @Tags     Auth
// @Summary  获取认证信息
// @Produce   application/json
// @Success  200   {object}  response.Response{data=response.AuthInfoResponse,msg=string}  "返回认证信息"
// @Router   /api/v1/auth/info [get]
func (a *authApi) GetAuthInfo(c *gin.Context) {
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
