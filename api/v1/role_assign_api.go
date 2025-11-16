package v1

import (
	"net/http"
	"strconv"

	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
	"beans/admin/internal/service"

	"github.com/gin-gonic/gin"
)

type RoleAssignApi interface {
	AssignMenusToRole(c *gin.Context)
	AssignAPIsToRole(c *gin.Context)
	AssignPermissionsToRole(c *gin.Context)
}

type roleAssignApi struct {
}

func NewRoleAssignApi() RoleAssignApi {
	return &roleAssignApi{}
}

func (a *roleAssignApi) AssignMenusToRole(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	var req request.AssignMenusToRoleRequest
	roleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Errorf("convert role id to int: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Errorf("bind request body: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	errCode := service.ServiceGroupApp.RoleAssignService.AssignMenusToRole(c.Request.Context(), roleID, &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, nil)
}

// AssignAPIsToRole
// @Tags     Role
// @Summary  分配API到角色
// @Produce   application/json
// @Param    id  path      int                                             true  "角色ID"
// @Param    data  body      request.AssignAPIsToRoleRequest                                             true  "API信息"
// @Success  200   {object}  response.Response{msg=string}  "返回分配成功"
// @Router   /api/v1/roles/{id}/apis [post]
func (a *roleAssignApi) AssignAPIsToRole(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	var req request.AssignAPIsToRoleRequest
	roleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Errorf("convert role id to int: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Errorf("bind request body: %v", err)
		response.ErrorWithStatus(c, http.StatusBadRequest, errcode.InvalidParam)
		return
	}

	errCode := service.ServiceGroupApp.RoleAssignService.AssignAPIsToRole(c.Request.Context(), roleID, &req)
	if errCode != errcode.OK {
		response.ErrorWithStatus(c, http.StatusInternalServerError, errCode)
		return
	}
	response.Success(c, nil)
}

func (a *roleAssignApi) AssignPermissionsToRole(c *gin.Context) {

	response.Success(c, nil)
}
