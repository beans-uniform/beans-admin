package request

import (
	"beans/admin/internal/utils"
)

type GetApiListRequest struct {
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	Path     string `form:"path"`
	Method   string `form:"method"`
	Group    string `form:"group"`
}

func (r *GetApiListRequest) Validate() error {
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
	return nil
}

type CreateApiRequest struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Method      string `json:"method"`
	Description string `json:"description"`
	Group       string `json:"group"`
	Status      int    `json:"status"`
}

func (r *CreateApiRequest) Validate() error {
	if err := utils.IsValidatePath(r.Path); err != nil {
		return err
	}
	if err := utils.IsValidateMethod(r.Method); err != nil {
		return err
	}
	return nil
}

type UpdateApiRequest = CreateApiRequest
