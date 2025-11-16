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
	"beans/admin/internal/utils"

	"gorm.io/gorm"
)

type UserService interface {
	GetUserInfo(ctx context.Context, userID uint) (*response.UserInfoResponse, errcode.ErrorCode)
	GetUserList(ctx context.Context, req *request.GetUserListRequest) (*response.UserListResponse, errcode.ErrorCode)
	CreateUser(ctx context.Context, req *request.CreateUserRequest) (*response.UserInfoResponse, errcode.ErrorCode)
	UpdateUser(ctx context.Context, userID uint, req *request.UpdateUserRequest) (*response.UserInfoResponse, errcode.ErrorCode)
	DeleteUser(ctx context.Context, userID uint) errcode.ErrorCode

	AssignRolesToUser(ctx context.Context, userID uint, roleIDs []int) errcode.ErrorCode
	ResetPassword(ctx context.Context, userID uint, req *request.ResetPasswordRequest) errcode.ErrorCode
}

type userService struct {
}

func NewUserService() UserService {
	return &userService{}
}

func (s *userService) GetUserInfo(ctx context.Context, userID uint) (*response.UserInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	userModel, err := dao.GetUserByID(dao.Db.GetDB(), userID)
	if err != nil {
		log.Errorf("get user by ID: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}

	// roleIDs, err := jwt.GetRoleIDsFromContext(ctx)
	roleIDs, roleNames, err := dao.GetRoleIDAndNameListWithUserID(dao.Db.GetDB(), int(userID))

	if err != nil {
		log.Errorf("get role IDs and names by user ID: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}

	respInfo := ConvertUserModelToResponse(userModel, roleIDs)
	respInfo.RoleIDs = roleIDs
	respInfo.Roles = roleNames

	return respInfo, errcode.OK
}

func (s *userService) GetUserList(ctx context.Context, req *request.GetUserListRequest) (*response.UserListResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	total, userList, err := dao.GetUserList(dao.Db.GetDB(), req.Page, req.PageSize, req.Username, req.Nickname, req.Email, req.Phone)
	if err != nil {
		log.Errorf("get user list: %v", err)
		return nil, errcode.InternalServerErr.WithError(err)
	}
	return &response.UserListResponse{
		BasePageResponse: response.BasePageResponse{
			Total:    int(total),
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Items: ConvertUserModelToResponseList(userList),
	}, errcode.OK
}

func (s *userService) CreateUser(ctx context.Context, req *request.CreateUserRequest) (*response.UserInfoResponse, errcode.ErrorCode) {
	var userModel *model_core.User
	var err any = errcode.OK
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error

		// check username exists
		exists, innerErr := dao.CheckUsernameExists(tx, req.Username, nil)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if exists {
			return errcode.UsernameAlreadyExists
		}

		// hash password
		passwordHash, innerErr := utils.HashPassword(req.Password)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// create user
		userModel, innerErr = dao.CreateUser(tx, req.Username, req.Nickname, passwordHash, req.Email, req.Phone, req.Avatar)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}
	return ConvertUserModelToResponse(userModel, nil), errcode.OK
}

func (s *userService) UpdateUser(ctx context.Context, userID uint, req *request.UpdateUserRequest) (*response.UserInfoResponse, errcode.ErrorCode) {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var userModel *model_core.User
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error

		// get user by ID
		userModel, innerErr = dao.GetUserByID(tx, userID)
		if innerErr != nil {
			log.Errorf("get user by ID: %v", innerErr)
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.UserNotFound
			}
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if userModel == nil {
			return errcode.UserNotFound
		}

		// check username exists  // not allowed to update username
		// isUpdateUsername := false
		// if userModel.Username != req.Username {
		// 	isUpdateUsername = true
		// }
		// if isUpdateUsername {
		// 	exists, innerErr := dao.CheckUsernameExists(tx, req.Username, &userID)
		// 	if innerErr != nil {
		// 		return errcode.InternalServerErr.WithError(innerErr)
		// 	}
		// 	if exists {
		// 		return errcode.UsernameAlreadyExists
		// 	}
		// }

		// update user
		// userModel.Username = req.Username
		userModel.Nickname = req.Nickname
		userModel.Email = req.Email
		userModel.Phone = req.Phone
		userModel.Avatar = req.Avatar
		if req.Status != 0 {
			userModel.Status = model_core.UserStatus(req.Status)
		}
		innerErr = tx.Save(userModel).Error
		if innerErr != nil {
			log.Errorf("update user: %v", innerErr)
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err != nil {
		return nil, errcode.ConvertToErrorCode(err)
	}
	return ConvertUserModelToResponse(userModel, nil), errcode.OK
}

func (s *userService) DeleteUser(ctx context.Context, userID uint) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error

		// get user by ID
		userModel, innerErr := dao.GetUserByID(tx, userID)
		if innerErr != nil {
			log.Errorf("get user by ID: %v", innerErr)
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.UserNotFound
			}
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if userModel == nil {
			return errcode.UserNotFound
		}

		// check if user is system or root user
		roleModels, innerErr := dao.GetRolesByUserID(tx, int(userID))
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if HasSystemOrRootRole(roleModels) {
			return errcode.UserHasSystemOrRootRole
		}

		// delete user
		innerErr = tx.Delete(userModel).Error
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// delete user roles
		innerErr = dao.RemoveAllRolesFromUser(tx, int(userID), global.GSettings.RoleAssignUsersPhysicalDelete)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}

		return nil
	})

	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}

	return errcode.OK
}

func (s *userService) AssignRolesToUser(ctx context.Context, userID uint, roleIDs []int) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	var userModel *model_core.User
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error

		// get user by ID
		userModel, innerErr = dao.GetUserByID(tx, userID)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if userModel == nil {
			return errcode.UserNotFound
		}

		// check roles exist
		uniqueRoleIDs := utils.RemoveDuplicates(roleIDs)
		roleModels, innerErr := dao.GetRolesByIDs(tx, uniqueRoleIDs)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		roleIDsFromDB := make([]int, 0, len(roleModels))
		roleNames := make([]string, 0, len(roleModels))
		for _, roleModel := range roleModels {
			roleIDsFromDB = append(roleIDsFromDB, int(roleModel.ID))
			roleNames = append(roleNames, roleModel.Name)
		}
		if !utils.EqualLists(uniqueRoleIDs, roleIDsFromDB, true) {
			log.Errorf("some roles not found")
			return errcode.RoleNotFound
		}

		// delete old user roles
		innerErr = dao.RemoveAllRolesFromUser(tx, int(userID), global.GSettings.RoleAssignUsersPhysicalDelete)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}

		// assign new user roles
		innerErr = dao.AssignRolesToUser(tx, int(userID), uniqueRoleIDs)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}

		return nil
	})

	if err == nil {
		// sync user roles to casbin
		// var innerErr error
		// innerErr = middleware.GetCasbinUpdater().ImmediateUpdateUserRole(int(userID), userModel.Username)
		// if innerErr != nil {
		// 	log.Errorf("Failed to sync user roles to Casbin: %v", innerErr)
		// 	return errcode.InternalServerErr.WithError(innerErr)
		// }
		middleware.GetCasbinUpdater().UpdateUserRole(int(userID), userModel.Username)

		// verify sync (debug)
		// manager := middleware.GetCasbinManager()
		// if manager != nil {
		// 	log.Infof("Verifying Casbin sync for user: %s (ID: %d)", userModel.Username, userID)
		// 	if err := manager.VerifySync(int(userID), userModel.Username); err != nil {
		// 		log.Errorf("Verify sync failed: %v", err)
		// 	}
		// 	// Print user's current permissions
		// 	manager.DebugUserPermissions(userModel.Username)
		// }
	}

	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}

	return errcode.OK
}

func (s *userService) ResetPassword(ctx context.Context, userID uint, req *request.ResetPasswordRequest) errcode.ErrorCode {
	log := logger.FromContext(ctx)
	var err any = errcode.OK
	err = dao.Db.Transaction(ctx, func(tx *gorm.DB) error {
		var innerErr error

		// get user by ID
		userModel, innerErr := dao.GetUserByID(tx, userID)
		if innerErr != nil {
			log.Errorf("get user by ID: %v", innerErr)
			if errors.Is(innerErr, gorm.ErrRecordNotFound) {
				return errcode.UserNotFound
			}
			return errcode.InternalServerErr.WithError(innerErr)
		}
		if userModel == nil {
			return errcode.UserNotFound
		}

		// reset password
		passwordHash, innerErr := utils.HashPassword(req.Password)
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		userModel.PasswordHash = passwordHash
		innerErr = tx.Save(userModel).Error
		if innerErr != nil {
			return errcode.InternalServerErr.WithError(innerErr)
		}
		return nil
	})

	if err != nil {
		return errcode.ConvertToErrorCode(err)
	}

	return errcode.OK
}
