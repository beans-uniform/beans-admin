package request

import (
	"errors"

	"beans/admin/internal/utils"
)

type RegisterRequest struct {
	Username       string `json:"username" binding:"required"`
	Nickname       string `json:"nickname"`
	Password       string `json:"password" binding:"required"`
	SecondPassword string `json:"second_password" binding:"required"`
	Email          string `json:"email" binding:"required"`
	Phone          string `json:"phone" binding:"required"`
	Avatar         string `json:"avatar"`
}

func (r *RegisterRequest) Validate() error {
	// check password equal second password
	if r.Password != r.SecondPassword {
		return errors.New("password and second password do not match")
	}

	// check username
	if err := utils.IsValidUsername(r.Username); err != nil {
		return err
	}

	// check email
	if err := utils.IsValidEmail(r.Email); err != nil {
		return err
	}

	// check phone
	if err := utils.IsValidPhone(r.Phone); err != nil {
		return err
	}

	if r.Nickname == "" {
		r.Nickname = r.Username
	}

	return nil
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (r *LoginRequest) Validate() error {
	if err := utils.IsValidUsername(r.Username); err != nil {
		return err
	}

	return nil
}
