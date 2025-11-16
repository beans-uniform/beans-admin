package service

import (
	"context"
	"errors"

	"beans/admin/global"
	"beans/admin/internal/dao"
	"beans/admin/internal/errcode"
	"beans/admin/internal/logger"
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/request"
	"beans/admin/internal/response"

	"gorm.io/gorm"
)

type MenuService interface {
	GetMenuList(ctx context.Context, req *request.GetMenuListRequest) (*response.MenuListResponse, errcode.ErrorCode)
	GetMenuTree(ctx context.Context, roleID int) (*response.MenuTreeResponse, errcode.ErrorCode)
	CreateMenu(ctx context.Context, req *request.CreateMenuRequest) (*response.MenuInfoResponse, errcode.ErrorCode)
	UpdateMenu(ctx context.Context, id int, req *request.UpdateMenuRequest) (*response.MenuInfoResponse, errcode.ErrorCode)
	DeleteMenu(ctx context.Context, id int) errcode.ErrorCode
}

type menuService struct {
}

func NewMenuService() MenuService {
	return &menuService{}
}

func (s *menuService) GetMenuList(ctx context.Context, req *request.GetMenuListRequest) (*response.MenuListResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	total, menuList, err := dao.GetMenuList(dao.Db.GetDB(), req.Page, req.PageSize, req.Level, req.ParentID)
	if err != nil {
		log.Errorf("get menu list: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}
	return &response.MenuListResponse{
		BasePageResponse: response.BasePageResponse{
			Total:    int(total),
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Items: s.convertMenuModelToResponseList(menuList),
	}, errcode.OK
}

func (s *menuService) GetMenuListByRoleID(ctx context.Context, roleID int) ([]*response.MenuInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	menus, err := dao.GetMenusByRoleID(dao.Db.GetDB(), roleID)
	if err != nil {
		log.Errorf("get menus by role ID: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}
	return s.convertMenuModelToResponseList(menus), errcode.OK
}

func (s *menuService) GetMenuTree(ctx context.Context, roleID int) (*response.MenuTreeResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	menus, err := dao.GetMenusByRoleID(dao.Db.GetDB(), roleID)
	if err != nil {
		log.Errorf("get menus by role ID: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}

	tree := s.buildMenuTree(menus)

	return &response.MenuTreeResponse{
		Root: &response.MenuTreeNode{
			ID:       0,
			Name:     "root",
			Title:    "root",
			Children: tree,
		},
	}, errcode.OK
}

func (s *menuService) CreateMenu(ctx context.Context, req *request.CreateMenuRequest) (*response.MenuInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var menuModel *model_core.CoreMenus
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		exist, err := dao.CheckMenuNameOrPathIsExist(tx, req.Name, req.Path, nil)
		if err != nil {
			log.Errorf("check menu name or path is exist: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}
		if exist {
			return errcode.MenuNameOrPathAlreadyExists
		}
		menuModel, err = dao.CreateMenu(tx, req.Name, req.Title, req.Icon, req.Path, req.Component, req.ParentID, req.Sort, req.Level, model_core.MenuType(req.MenuType))
		if err != nil {
			log.Errorf("create menu: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}
		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}

	return s.convertMenuModelToResponse(menuModel), errcode.OK
}

func (s *menuService) UpdateMenu(ctx context.Context, id int, req *request.UpdateMenuRequest) (*response.MenuInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var menuModel *model_core.CoreMenus
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error
		menuModel, innerErr = dao.GetMenuWithID(tx, id)
		if innerErr != nil {
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.MenuNotFound
			}
			log.Errorf("get menu with id: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if menuModel == nil {
			return errcode.MenuNotFound
		}

		// 判断是否更新了菜单名称或路径
		isUpdateNameOrPath := false
		if menuModel.Name != req.Name {
			isUpdateNameOrPath = true
		}
		if menuModel.Path != req.Path {
			isUpdateNameOrPath = true
		}
		// 如果更新了菜单名称或路径，则需要判断是否存在重复
		if isUpdateNameOrPath {
			exist, innerErr := dao.CheckMenuNameOrPathIsExist(tx, req.Name, req.Path, &id)
			if innerErr != nil {
				log.Errorf("check menu name or path is exist: %v", innerErr)
				return errcode.InternalServerErr.WithError(innerErr)
			}
			if exist {
				return errcode.MenuNameOrPathAlreadyExists
			}
		}

		menuModel.Name = req.Name
		menuModel.Title = req.Title
		menuModel.Icon = req.Icon
		menuModel.Path = req.Path
		menuModel.Component = req.Component
		menuModel.ParentID = req.ParentID
		menuModel.Sort = req.Sort
		menuModel.Level = req.Level
		menuModel.MenuType = model_core.MenuType(req.MenuType)
		innerErr = tx.Save(menuModel).Error
		if innerErr != nil {
			log.Errorf("update menu: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}
	return s.convertMenuModelToResponse(menuModel), errcode.OK
}

func (s *menuService) DeleteMenu(ctx context.Context, id int) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	err := dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		menuModel, err := dao.GetMenuWithID(tx, id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errcode.MenuNotFound
			}
			log.Errorf("get menu with id: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}
		if menuModel == nil {
			return errcode.MenuNotFound
		}

		// check if menu has children
		childrenCount, err := dao.GetMenuCountWithParentID(tx, id)
		if err != nil {
			log.Errorf("get menu count with parent id: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}
		if childrenCount > 0 {
			return errcode.MenuHasChildren
		}

		// delete role menus relationship
		err = dao.DeleteRoleMenusByMenuID(tx, id, global.GSettings.RoleAssignMenusPhysicalDelete)
		if err != nil {
			log.Errorf("delete role menus by menu id: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}

		// delete menu
		err = tx.Delete(menuModel).Error
		if err != nil {
			log.Errorf("delete menu: %v", err)
			return errcode.InternalServerErr.WithError(err)
		}
		return nil
	})
	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}
	return errcode.OK
}
