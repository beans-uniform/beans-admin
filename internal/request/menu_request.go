package request

import (
	"beans/admin/internal/utils"
)

type GetMenuListRequest struct {
	Page     int  `form:"page"`
	PageSize int  `form:"page_size"`
	Level    *int `form:"level"`
	ParentID *int `form:"parent_id"`
}

func (r *GetMenuListRequest) Validate() error {
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PageSize == 0 {
		r.PageSize = 10
	}

	if err := utils.IsValidatePage(r.Page); err != nil {
		return err
	}
	if err := utils.IsValidatePageSize(r.PageSize); err != nil {
		return err
	}

	if r.Level != nil {
		if err := utils.IsValidateLevel(*r.Level); err != nil {
			return err
		}
	}
	if r.ParentID != nil {
		if err := utils.IsValidateParentID(*r.ParentID); err != nil {
			return err
		}
	}
	return nil
}

type CreateMenuRequest struct {
	Name      string `json:"name" binding:"required"`
	Title     string `json:"title" binding:"required"`
	Icon      string `json:"icon"`
	Path      string `json:"path" binding:"required"`
	Component string `json:"component" binding:"required"`
	ParentID  int    `json:"parent_id" binding:"required"`
	Sort      int    `json:"sort" binding:"required"`
	Level     int    `json:"level" binding:"required"`
	MenuType  int    `json:"menu_type" binding:"required"`
}

func (r *CreateMenuRequest) Validate() error {
	if err := utils.IsValidateParentID(r.ParentID); err != nil {
		return err
	}
	if err := utils.IsValidateSort(r.Sort); err != nil {
		return err
	}
	if err := utils.IsValidateLevel(r.Level); err != nil {
		return err
	}
	if err := utils.IsValidatePath(r.Path); err != nil {
		return err
	}
	if err := utils.IsValidateMenuType(r.MenuType); err != nil {
		return err
	}
	return nil
}

type UpdateMenuRequest struct {
	Name      string `json:"name" binding:"required"`
	Title     string `json:"title" binding:"required"`
	Icon      string `json:"icon"`
	Path      string `json:"path" binding:"required"`
	Component string `json:"component" binding:"required"`
	ParentID  int    `json:"parent_id" binding:"required"`
	Sort      int    `json:"sort" binding:"required"`
	Level     int    `json:"level" binding:"required"`
	MenuType  int    `json:"menu_type" binding:"required"`
}

func (r *UpdateMenuRequest) Validate() error {
	if err := utils.IsValidateParentID(r.ParentID); err != nil {
		return err
	}

	if err := utils.IsValidateSort(r.Sort); err != nil {
		return err
	}

	if err := utils.IsValidateLevel(r.Level); err != nil {
		return err
	}

	if err := utils.IsValidateMenuType(r.MenuType); err != nil {
		return err
	}

	if err := utils.IsValidatePath(r.Path); err != nil {
		return err
	}
	return nil
}
