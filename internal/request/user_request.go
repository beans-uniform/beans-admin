package request

import (
	"errors"

	"beans/admin/internal/utils"
)

type GetUserListRequest struct {
	BasePageRequest
	Username string `form:"username"`
	Nickname string `form:"nickname"`
	Email    string `form:"email"`
	Phone    string `form:"phone"`
}

func (r *GetUserListRequest) Validate() error {
	if err := r.BasePageRequest.Validate(); err != nil {
		return err
	}
	return nil
}

type CreateUserRequest struct {
	Username       string `json:"username" binding:"required"`
	Nickname       string `json:"nickname"`
	Email          string `json:"email" binding:"required"`
	Phone          string `json:"phone" binding:"required"`
	Password       string `json:"password" binding:"required"`
	SecondPassword string `json:"second_password" binding:"required"`
	Avatar         string `json:"avatar"`
}

func (r *CreateUserRequest) Validate() error {
	if r.Password != r.SecondPassword {
		return errors.New("password and second password do not match")
	}

	if err := utils.IsValidUsername(r.Username); err != nil {
		return err
	}

	if err := utils.IsValidEmail(r.Email); err != nil {
		return err
	}

	if err := utils.IsValidPhone(r.Phone); err != nil {
		return err
	}
	return nil
}

type UpdateUserRequest struct {
	// Username string `json:"username" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Status   int    `json:"status"`
	Avatar   string `json:"avatar"`
}

func (r *UpdateUserRequest) Validate() error {
	// if err := utils.IsValidUsername(r.Username); err != nil {
	// 	return err
	// }
	if err := utils.IsValidateUserStatus(r.Status); err != nil {
		return err
	}

	if err := utils.IsValidEmail(r.Email); err != nil {
		return err
	}

	if err := utils.IsValidPhone(r.Phone); err != nil {
		return err
	}

	return nil
}

type AssignRolesToUserRequest struct {
	RoleIDs []int `json:"role_ids" binding:"required"`
}

func (r *AssignRolesToUserRequest) Validate() error {
	return nil
}

type ResetPasswordRequest struct {
	Password       string `json:"password" binding:"required"`
	SecondPassword string `json:"second_password" binding:"required"`
}

func (r *ResetPasswordRequest) Validate() error {
	if r.Password != r.SecondPassword {
		return errors.New("password and second password do not match")
	}
	return nil
}
