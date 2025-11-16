package service

import (
	"context"
	"errors"

	"beans/admin/global"
	"beans/admin/internal/dao"
	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"
	"beans/admin/internal/middleware"
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/request"
	"beans/admin/internal/utils"

	"gorm.io/gorm"
)

type RoleAssignService interface {
	AssignMenusToRole(ctx context.Context, roleID int, req *request.AssignMenusToRoleRequest) errcode.ErrorCode
	AssignAPIsToRole(ctx context.Context, roleID int, req *request.AssignAPIsToRoleRequest) errcode.ErrorCode
	AssignPermissionsToRole(ctx context.Context, roleID int, req *request.AssignPermissionsToRoleRequest) errcode.ErrorCode
}

type roleAssignService struct {
}

func NewRoleAssignService() RoleAssignService {
	return &roleAssignService{}
}

func (s *roleAssignService) AssignMenusToRole(ctx context.Context, roleID int, req *request.AssignMenusToRoleRequest) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var roleModel *model_core.CoreRole
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error
		roleModel, innerErr = dao.GetRoleWithID(tx, roleID)
		if innerErr != nil {
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.RoleNotFound
			}
			log.Errorf("get role with id: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if roleModel == nil {
			log.Errorf("role not found")
			return errcode.RoleNotFound
		}

		// check if all menus exist
		uniqueMenuIDs := utils.RemoveDuplicates(req.MenuIDs)
		menuModels, innerErr := dao.GetMenusByIDs(tx, uniqueMenuIDs)
		if len(menuModels) != len(uniqueMenuIDs) {
			log.Errorf("some menus not found")
			return errcode.MenuNotFound
		}

		// check menu parent is in the role menu list
		for _, menuModel := range menuModels {
			if menuModel.ParentID != 0 {
				if !utils.Contains(req.MenuIDs, menuModel.ParentID) {
					log.Errorf("menu parent not in the role menu list")
					return errcode.MenuParentNotFound
				}
			}
		}

		// delete old role menus
		innerErr = dao.DeleteRoleMenusByRoleID(tx, roleID, global.GSettings.RoleAssignMenusPhysicalDelete)
		if innerErr != nil {
			log.Errorf("delete role menus by role id: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// assign new role menus
		innerErr = dao.AssignMenusToRole(tx, roleID, uniqueMenuIDs)
		if innerErr != nil {
			log.Errorf("assign menus to role: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err == nil {
		// sync role menus to casbin
		middleware.GetCasbinUpdater().UpdateRole(roleID, roleModel.Name)
	}

	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}

	return errcode.OK
}

func (s *roleAssignService) AssignAPIsToRole(ctx context.Context, roleID int, req *request.AssignAPIsToRoleRequest) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var roleModel *model_core.CoreRole
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error
		roleModel, innerErr = dao.GetRoleWithID(tx, roleID)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if roleModel == nil {
			return errcode.RoleNotFound
		}

		// check if all APIs exist
		uniqueAPIIDs := utils.RemoveDuplicates(req.APIIDs)
		apiIDsFromDB, innerErr := dao.GetAPIIDsByIDs(tx, uniqueAPIIDs)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if !utils.EqualLists(uniqueAPIIDs, apiIDsFromDB, true) {
			log.Errorf("some APIs not found")
			return errcode.ApiNotFound
		}

		// delete old role APIs
		innerErr = dao.DeleteRoleApisByRoleID(tx, roleID, global.GSettings.RoleAssignAPIsPhysicalDelete)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// assign new role APIs
		innerErr = dao.AssignAPIsToRole(tx, roleID, uniqueAPIIDs)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err == nil {
		// sync role APIs to casbin
		middleware.GetCasbinUpdater().UpdateRole(roleID, roleModel.Name)
	}

	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}

	return errcode.OK
}

func (s *roleAssignService) AssignPermissionsToRole(ctx context.Context, roleID int, req *request.AssignPermissionsToRoleRequest) errcode.ErrorCode {
	return errcode.OK
}
