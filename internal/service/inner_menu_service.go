package service

import (
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/response"
)

func (s *menuService) convertMenuModelToResponse(menuModel *model_core.CoreMenus) *response.MenuInfoResponse {
	return &response.MenuInfoResponse{
		ID:        int(menuModel.ID),
		Name:      menuModel.Name,
		Title:     menuModel.Title,
		Icon:      menuModel.Icon,
		Path:      menuModel.Path,
		Component: menuModel.Component,
		ParentID:  int(menuModel.ParentID),
		Sort:      int(menuModel.Sort),
		Level:     int(menuModel.Level),
		MenuType:  int(menuModel.MenuType),
		IsHidden:  menuModel.IsHidden,
	}
}

func (s *menuService) convertMenuModelToResponseList(menuModels []*model_core.CoreMenus) []*response.MenuInfoResponse {
	responseList := make([]*response.MenuInfoResponse, 0, len(menuModels))
	for _, menuModel := range menuModels {
		responseList = append(responseList, s.convertMenuModelToResponse(menuModel))
	}
	return responseList
}

func (s *menuService) buildMenuTree(menus []*model_core.CoreMenus) []*response.MenuTreeNode {
	if len(menus) == 0 {
		return []*response.MenuTreeNode{}
	}

	menuMap := make(map[int]*response.MenuTreeNode, len(menus))
	var roots []*response.MenuTreeNode

	for _, menu := range menus {
		node := &response.MenuTreeNode{
			ID:        int(menu.ID),
			Name:      menu.Name,
			Title:     menu.Title,
			Icon:      menu.Icon,
			Path:      menu.Path,
			Component: menu.Component,
			MenuType:  int(menu.MenuType),
			IsHidden:  menu.IsHidden,
			IsCached:  menu.IsCached,
			IsAffix:   menu.IsAffix,
			Status:    int(menu.Status),
			Children:  []*response.MenuTreeNode{},
		}
		menuMap[int(menu.ID)] = node
	}

	for _, menu := range menus {
		node := menuMap[int(menu.ID)]
		if menu.ParentID == 0 {
			roots = append(roots, node)
		} else if parent, exists := menuMap[menu.ParentID]; exists {
			parent.Children = append(parent.Children, node)
		}
	}

	return roots
}
