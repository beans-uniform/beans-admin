package request

import "beans/admin/internal/utils"

type BasePageRequest struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}

func (r *BasePageRequest) Validate() error {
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
