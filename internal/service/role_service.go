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
	"beans/admin/internal/response"

	"gorm.io/gorm"
)

type RoleService interface {
	CreateRole(ctx context.Context, req *request.CreateRoleRequest) (*response.RoleInfoResponse, errcode.ErrorCode)
	UpdateRole(ctx context.Context, id int, req *request.UpdateRoleRequest) (*response.RoleInfoResponse, errcode.ErrorCode)
	DeleteRole(ctx context.Context, id int) errcode.ErrorCode
	GetRoleInfo(ctx context.Context, id int) (*response.RoleInfoResponse, errcode.ErrorCode)
	GetRoleList(ctx context.Context, req *request.GetRoleListRequest) (*response.RoleListResponse, errcode.ErrorCode)
}

type roleService struct {
}

func NewRoleService() RoleService {
	return &roleService{}
}

func (s *roleService) GetRoleInfo(ctx context.Context, id int) (*response.RoleInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	roleModel, err := dao.GetRoleWithID(dao.Db.GetDB(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Errorf("role not found")
			return nil, errcode.RoleNotFound
		}
		log.Errorf("get role info: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}

	respInfo := s.convertRoleModelToResponse(roleModel)

	respInfo.MenuIDs, err = dao.GetMenuIDsByRoleID(dao.Db.GetDB(), id)
	if err != nil {
		log.Errorf("get menu ids by role id: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}

	respInfo.APIIDs, err = dao.GetAPIIDsByRoleID(dao.Db.GetDB(), id)
	if err != nil {
		log.Errorf("get APIs by role id: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}

	// response.PermissionIDs, err = dao.GetPermissionsByRoleID(dao.Db.GetDB(), id)
	// if err != nil {
	// 	log.Errorf("get permissions by role id: %v", err)
	// 	return nil, errcode.InternalServerErr.WithError(err)
	// }
	return respInfo, errcode.OK
}

func (s *roleService) GetRoleList(ctx context.Context, req *request.GetRoleListRequest) (*response.RoleListResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	total, roleList, err := dao.GetRoleList(
		dao.Db.GetDB(),
		req.Page, req.PageSize,
		req.Level,
		req.ParentID,
		req.Status,
		req.Name,
		req.DisplayName,
		req.Description,
	)
	if err != nil {
		log.Errorf("get role list: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}
	return &response.RoleListResponse{
		BasePageResponse: response.BasePageResponse{
			Total:    int(total),
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Items: s.convertRoleModelToResponseList(roleList),
	}, errcode.OK
}

func (s *roleService) CreateRole(ctx context.Context, req *request.CreateRoleRequest) (*response.RoleInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	var roleModel *model_core.CoreRole
	var err any = errcode.OK
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		exist, err := dao.ExistRoleWithName(tx, req.Name)
		if err != nil {
			log.Errorf("check role name exists: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}
		if exist {
			return errcode.RoleNameAlreadyExists
		}

		parentRole, err := dao.GetRoleWithID(tx, req.ParentID)
		if err != nil {
			log.Errorf("get parent role: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}
		if parentRole == nil {
			log.Errorf("parent role not found")
			return errcode.RoleParentNotFound
		}
		level := parentRole.Level + 1

		roleModel, err = dao.CreateRole(tx, req.Name, req.DisplayName, req.Description, req.ParentID, level)
		if err != nil {
			log.Errorf("create role: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}

		return nil
	})

	if err == nil {
		// sync role to casbin
		middleware.GetCasbinUpdater().UpdateRole(int(roleModel.ID), roleModel.Name)
	}

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}

	return s.convertRoleModelToResponse(roleModel), errcode.OK
}

func (s *roleService) UpdateRole(ctx context.Context, id int, req *request.UpdateRoleRequest) (*response.RoleInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var roleModel *model_core.CoreRole
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error

		// get role model
		roleModel, innerErr = dao.GetRoleWithID(tx, id)
		if innerErr != nil {
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.RoleNotFound
			}
			log.Errorf("get role model: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if roleModel == nil {
			log.Errorf("role not found")
			return errcode.RoleNotFound
		}

		// get parent role
		if req.ParentID != 0 {
			parentRole, innerErr := dao.GetRoleWithID(tx, req.ParentID)
			if innerErr != nil {
				log.Errorf("get parent role: %v", innerErr)
				return errcode.InternalServerErr.WithError(innerErr)
			}
			if parentRole == nil {
				log.Errorf("parent role not found")
				return errcode.RoleParentNotFound
			}
			roleModel.Level = parentRole.Level + 1
		} else {
			roleModel.Level = 0
		}

		// update role
		roleModel.DisplayName = req.DisplayName
		roleModel.Description = req.Description
		roleModel.ParentID = req.ParentID
		roleModel.Status = model_core.RoleStatus(req.Status)
		innerErr = tx.Save(roleModel).Error
		if innerErr != nil {
			log.Errorf("update role: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}

	return s.convertRoleModelToResponse(roleModel), errcode.OK
}

func (s *roleService) DeleteRole(ctx context.Context, id int) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var roleModel *model_core.CoreRole
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error
		// check if role has children
		childrens, innerErr := dao.GetChildrenRoles(tx, id)
		if innerErr != nil {
			log.Errorf("get children roles: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if len(childrens) > 0 {
			log.Errorf("role has children")
			return errcode.RoleHasChildren
		}

		// check if role is assigned to any users
		userCount, innerErr := dao.GetUserCountByRoleID(tx, id)
		if innerErr != nil {
			log.Errorf("get users by role id: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if userCount > 0 {
			log.Errorf("role is assigned to %d users", userCount)
			return errcode.RoleAssignedToUsers
		}

		// get role model
		roleModel, innerErr = dao.GetRoleWithID(tx, id)
		if innerErr != nil {
			log.Errorf("get role model: %v", innerErr)
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.RoleNotFound
			}
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if roleModel.IsSystem {
			log.Errorf("system role cannot be deleted")
			return errcode.RoleIsSystem
		}

		// delete role
		innerErr = tx.Delete(roleModel).Error
		if innerErr != nil {
			log.Errorf("delete role: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// delete role menus relationship
		innerErr = dao.DeleteRoleMenusByRoleID(tx, id, global.GSettings.RoleAssignMenusPhysicalDelete)
		if innerErr != nil {
			log.Errorf("delete role menus by role id: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// delete role users

		// delete role permissions

		// delete role menus

		// delete role APIs

		// delete role data scopes

		// delete casbin policies

		// log the operation
		return nil
	})

	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}

	// sync role to casbin
	middleware.GetCasbinUpdater().DeleteRole(roleModel.Name)

	return errcode.OK
	// err := dao.DeleteRole(ctx, id)
	// if err != nil {
	// 	log.Errorf("delete role: %v", err)
	// 	return errcode.InternalServerErr.WithError(err)
	// }
	// return errcode.OK
}
