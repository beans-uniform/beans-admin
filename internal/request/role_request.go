package request

import (
	"errors"

	"beans/admin/internal/utils"
)

type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	ParentID    int    `json:"parent_id"`
	Status      int    `json:"status" binding:"required"`
}

func (r *CreateRoleRequest) Validate() error {
	if err := utils.IsValidateParentID(r.ParentID); err != nil {
		return err
	}
	if err := utils.IsValidateRoleStatus(r.Status); err != nil {
		return err
	}
	return nil
}

type UpdateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	Description string `json:"description" binding:"required"`
	ParentID    int    `json:"parent_id" binding:"required"`
	Status      int    `json:"status" binding:"required"`
}

func (r *UpdateRoleRequest) Validate() error {
	if err := utils.IsValidateParentID(r.ParentID); err != nil {
		return err
	}

	if err := utils.IsValidateRoleStatus(r.Status); err != nil {
		return err
	}
	return nil
}

type GetRoleListRequest struct {
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
	Level       *int   `form:"level"`
	ParentID    *int   `form:"parent_id"`
	Status      int    `form:"status"`
	Name        string `form:"name"`
	DisplayName string `form:"display_name"`
	Description string `form:"description"`
}

func (r *GetRoleListRequest) Validate() error {
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PageSize == 0 {
		r.PageSize = 10
	}

	if r.Page < 1 {
		return errors.New("page must be greater than 0")
	}
	if r.PageSize < 1 {
		return errors.New("page_size must be greater than 0")
	}

	if r.Level != nil && *r.Level < 0 {
		return errors.New("level must be greater than or equal to 0")
	}
	if r.ParentID != nil && *r.ParentID < 0 {
		return errors.New("parent_id must be greater than or equal to 0")
	}

	return nil
}
