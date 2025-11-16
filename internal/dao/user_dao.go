package dao

import (
	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

func CreateUser(
	db *gorm.DB,
	username string,
	nickname string,
	password string,
	email string,
	phone string,
	avatar string,
) (*model_core.User, error) {
	user := &model_core.User{
		Username:     username,
		Nickname:     nickname,
		PasswordHash: password,
		Email:        email,
		Phone:        phone,
		Avatar:       avatar,
		Status:       model_core.UserStatusActive,
	}
	err := db.Create(user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserListWithUsername(db *gorm.DB, username string) ([]*model_core.User, error) {
	var users []*model_core.User
	if err := db.Where("username = ?", username).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func GetUserByUsername(db *gorm.DB, username string) (*model_core.User, error) {
	var user model_core.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByID(db *gorm.DB, id uint) (*model_core.User, error) {
	var user model_core.User
	if err := db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserList(db *gorm.DB, page int, pageSize int, username string, nickname string, email string, phone string) (int64, []*model_core.User, error) {
	var users []*model_core.User
	query := db.Model(&model_core.User{})
	if username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}
	if nickname != "" {
		query = query.Where("nickname LIKE ?", "%"+nickname+"%")
	}
	if email != "" {
		query = query.Where("email LIKE ?", "%"+email+"%")
	}
	if phone != "" {
		query = query.Where("phone LIKE ?", "%"+phone+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("id ASC").Find(&users).Error; err != nil {
		return 0, nil, err
	}
	return total, users, nil
}

func CheckUsernameExists(db *gorm.DB, username string, excludeID *uint) (bool, error) {
	query := db.Model(&model_core.User{}).Where("username = ?", username)
	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
