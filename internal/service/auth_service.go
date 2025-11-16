package service

import (
	"context"
	"errors"
	"strconv"

	"beans/admin/internal/dao"
	"beans/admin/internal/errcode"
	"beans/admin/internal/jwt"
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/request"
	"beans/admin/internal/response"
	"beans/admin/internal/utils"

	"gorm.io/gorm"
)

type AuthService interface {
	// Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)
	// Logout(ctx context.Context, req *LogoutRequest) (*LogoutResponse, error)
	Register(ctx context.Context, req *request.RegisterRequest) (*response.UserInfoResponse, errcode.ErrorCode)
	Login(ctx context.Context, req *request.LoginRequest) (*response.UserInfoResponseWithToken, errcode.ErrorCode)
	// RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*RefreshTokenResponse, error)
}

type authService struct {
}

func NewAuthService() AuthService {
	return &authService{}
}

func (s *authService) Register(ctx context.Context, req *request.RegisterRequest) (*response.UserInfoResponse, errcode.ErrorCode) {
	var userModel *model_core.User
	var err any = errcode.OK
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		equalUserNameModelList, err := dao.GetUserListWithUsername(tx, req.Username)
		if err != nil {
			return errcode.InternalServerErr.WithError(err)
		}
		if len(equalUserNameModelList) > 0 {
			return errcode.UsernameAlreadyExists
		}

		passwordHash, err := utils.HashPassword(req.Password)
		if err != nil {
			return errcode.InternalServerErr.WithError(err)
		}

		userModel, err = dao.CreateUser(tx, req.Username, req.Nickname, passwordHash, req.Email, req.Phone, req.Avatar)
		if err != nil {
			return errcode.InternalServerErr.WithError(err)
		}

		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}

	return &response.UserInfoResponse{
		ID:       userModel.ID,
		Username: userModel.Username,
		Nickname: userModel.Nickname,
		Avatar:   userModel.Avatar,
		Email:    userModel.Email,
		Phone:    userModel.Phone,
	}, errcode.OK
}

func (s *authService) Login(ctx context.Context, req *request.LoginRequest) (*response.UserInfoResponseWithToken, errcode.ErrorCode) {
	var userModel *model_core.User
	var tokenStr string
	var err error

	userModel, err = dao.GetUserByUsername(dao.Db.GetDB(), req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.UserNotFound
		}
		return nil, errcode.InternalServerErr.WithError(err)
	}

	if userModel.Status != model_core.UserStatusActive {
		return nil, errcode.UserInactive
	}

	userIDStr := strconv.FormatUint(uint64(userModel.ID), 10)

	// check password
	if !utils.VerifyPassword(req.Password, userModel.PasswordHash) {
		return nil, errcode.InvalidPassword
	}

	// get user role list
	roleIDs, roleNames, err := dao.GetRoleIDAndNameListWithUserID(dao.Db.GetDB(), int(userModel.ID))
	if err != nil {
		return nil, errcode.InternalServerErr.WithError(err)
	}

	// generate user token
	tokenStr, err = jwt.GlobalManager.GenerateUserToken(userIDStr, userModel.Username, roleIDs)
	if err != nil {
		return nil, errcode.InternalServerErr.WithError(err)
	}

	respInfo := ConvertUserModelToResponse(userModel, roleIDs)
	respInfo.Roles = roleNames
	respInfo.RoleIDs = roleIDs

	return &response.UserInfoResponseWithToken{
		UserInfoResponse: *respInfo,
		Token:            tokenStr,
	}, errcode.OK
}
