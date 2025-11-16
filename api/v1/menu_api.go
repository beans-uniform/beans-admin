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

type MenuApi interface {
	GetMenuList(c *gin.Context)
	GetMenuTree(c *gin.Context)
	CreateMenu(c *gin.Context)
	UpdateMenu(c *gin.Context)
	DeleteMenu(c *gin.Context)
}

type menuApi struct {
}

func NewMenuApi() MenuApi {
	return &menuApi{}
}

// GetMenuList
// @Tags     Menu
// @Summary  获取菜单列表
// @Produce   application/json
// @Success  200   {object}  response.Response{data=response.MenuListResponse,msg=string}  "返回菜单列表"
// @Router   /api/v1/menu/list [get]
func (a *menuApi) GetMenuList(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	var queryParams request.GetMenuListRequest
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
	menuList, errCode := service.ServiceGroupApp.MenuService.GetMenuList(c.Request.Context(), &queryParams)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, menuList)
}

// GetMenuTree
// @Tags     Menu
// @Summary  获取菜单树
// @Produce   application/json
// @Success  200   {object}  response.Response{data=response.MenuTreeResponse,msg=string}  "返回菜单树"
// @Router   /api/v1/menu/tree [get]
func (a *menuApi) GetMenuTree(c *gin.Context) {
	roleIDs, err := jwt.GetRoleIDsFromContext(c.Request.Context())
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errcode.InternalServerErr.WithError(err))
		return
	}
	if len(roleIDs) == 0 {
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam.WithError(errors.New("no role IDs found in context")))
		return
	}

	menuTree, errCode := service.ServiceGroupApp.MenuService.GetMenuTree(c.Request.Context(), roleIDs[0])
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, menuTree)
}

// CreateMenu
// @Tags     Menu
// @Summary  创建菜单
// @Produce   application/json
// @Param    data  body      request.CreateMenuRequest                                             true  "菜单信息"
// @Success  200   {object}  response.Response{data=response.MenuInfoResponse,msg=string}  "返回菜单信息"
// @Router   /api/v1/menu [post]
func (a *menuApi) CreateMenu(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	var req request.CreateMenuRequest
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
	menu, errCode := service.ServiceGroupApp.MenuService.CreateMenu(c.Request.Context(), &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, menu)
}

// UpdateMenu
// @Tags     Menu
// @Summary  更新菜单
// @Produce   application/json
// @Param    data  body      request.UpdateMenuRequest                                             true  "菜单信息"
// @Success  200   {object}  response.Response{data=response.MenuInfoResponse,msg=string}  "返回菜单信息"
// @Router   /api/v1/menu/{id} [put]
func (a *menuApi) UpdateMenu(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Errorf("convert id to int: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	var req request.UpdateMenuRequest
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
	menu, errCode := service.ServiceGroupApp.MenuService.UpdateMenu(c.Request.Context(), id, &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, menu)
}

// DeleteMenu
// @Tags     Menu
// @Summary  删除菜单
// @Produce   application/json
// @Param    id  path      int                                             true  "菜单ID"
// @Success  200   {object}  response.Response{msg=string}  "返回删除成功"
// @Router   /api/v1/menu/{id} [delete]
func (a *menuApi) DeleteMenu(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Errorf("convert id to int: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}
	errCode := service.ServiceGroupApp.MenuService.DeleteMenu(c.Request.Context(), id)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, nil)
}
