package dao

import (
	"beans/admin/internal/model/model_core"
	"beans/admin/internal/utils"

	"gorm.io/gorm"
)

func GetMenusByRoleID(db *gorm.DB, roleID int) ([]*model_core.CoreMenus, error) {
	var menuIDs []int
	err := db.Model(&model_core.CoreRoleMenus{}).Where("role_id = ?", roleID).Pluck("menu_id", &menuIDs).Error
	if err != nil {
		return nil, err
	}
	uniqueMenuIDs := utils.RemoveDuplicates(menuIDs)
	menus, err := GetMenusByIDs(db, uniqueMenuIDs)
	if err != nil {
		return nil, err
	}
	return menus, nil
}

func GetMenuIDsByRoleID(db *gorm.DB, roleID int) ([]int, error) {
	var menuIDs []int
	err := db.Model(&model_core.CoreRoleMenus{}).Where("role_id = ?", roleID).Pluck("menu_id", &menuIDs).Error
	if err != nil {
		return nil, err
	}
	return menuIDs, nil
}

func DeleteRoleMenusByMenuID(db *gorm.DB, menuID int, physicalDelete bool) error {
	ins := db.Model(&model_core.CoreRoleMenus{}).Where("menu_id = ?", menuID)
	if physicalDelete {
		ins = ins.Unscoped()
	}
	return ins.Delete(&model_core.CoreRoleMenus{}).Error
}

func DeleteRoleMenusByRoleID(db *gorm.DB, roleID int, physicalDelete bool) error {
	ins := db.Model(&model_core.CoreRoleMenus{}).Where("role_id = ?", roleID)
	if physicalDelete {
		ins = ins.Unscoped()
	}
	return ins.Delete(&model_core.CoreRoleMenus{}).Error
}

func AssignMenusToRole(db *gorm.DB, roleID int, menuIDs []int) error {
	roleMenus := make([]*model_core.CoreRoleMenus, 0, len(menuIDs))
	for _, menuID := range menuIDs {
		roleMenus = append(roleMenus, &model_core.CoreRoleMenus{RoleID: roleID, MenuID: menuID})
	}
	return db.CreateInBatches(roleMenus, 100).Error
}
