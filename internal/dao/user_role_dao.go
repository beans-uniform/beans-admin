package dao

import (
	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

func GetUserRoleListWithUserID(db *gorm.DB, userID int) ([]*model_core.CoreUserRoles, error) {
	var userRoles []*model_core.CoreUserRoles
	err := db.Model(&model_core.CoreUserRoles{}).Where("user_id = ?", userID).Find(&userRoles).Error
	if err != nil {
		return nil, err
	}
	return userRoles, nil
}

func GetRoleIDAndNameListWithUserID(db *gorm.DB, userID int) ([]int, []string, error) {
	var roleIDs []int
	var roleNames []string
	err := db.Model(&model_core.CoreUserRoles{}).Where("user_id = ?", userID).Pluck("role_id", &roleIDs).Error
	if err != nil {
		return nil, nil, err
	}
	roleNames, err = GetRoleNamesByIDs(db, roleIDs)
	if err != nil {
		return nil, nil, err
	}
	return roleIDs, roleNames, nil
}

func GetUserCountByRoleID(db *gorm.DB, roleID int) (int, error) {
	var count int64
	err := db.Model(&model_core.CoreUserRoles{}).Where("role_id = ?", roleID).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func AssignRolesToUser(db *gorm.DB, userID int, roleIDs []int) error {
	userRoles := make([]*model_core.CoreUserRoles, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		userRoles = append(userRoles, &model_core.CoreUserRoles{UserID: userID, RoleID: roleID})
	}
	return db.CreateInBatches(userRoles, 100).Error
}

func RemoveRolesFromUser(db *gorm.DB, userID int, roleIDs []int) error {
	return db.Model(&model_core.CoreUserRoles{}).Where("user_id = ?", userID).Where("role_id IN ?", roleIDs).Delete(&model_core.CoreUserRoles{}).Error
}

func RemoveAllRolesFromUser(db *gorm.DB, userID int, physicalDelete bool) error {
	ins := db.Model(&model_core.CoreUserRoles{}).Where("user_id = ?", userID)
	if physicalDelete {
		ins = ins.Unscoped()
	}
	return ins.Delete(&model_core.CoreUserRoles{}).Error
}
