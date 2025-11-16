package dao

import (
	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

func GetAPIIDsByRoleID(db *gorm.DB, roleID int) ([]int, error) {
	var apiIDs []int
	err := db.Model(&model_core.CoreRoleApis{}).Where("role_id = ?", roleID).Pluck("api_id", &apiIDs).Error
	if err != nil {
		return nil, err
	}
	return apiIDs, nil
}

func DeleteRoleApisByAPIID(db *gorm.DB, apiID int, physicalDelete bool) error {
	ins := db.Model(&model_core.CoreRoleApis{}).Where("api_id = ?", apiID)
	if physicalDelete {
		ins = ins.Unscoped()
	}
	return ins.Delete(&model_core.CoreRoleApis{}).Error
}

func DeleteRoleApisByRoleID(db *gorm.DB, roleID int, physicalDelete bool) error {
	ins := db.Model(&model_core.CoreRoleApis{}).Where("role_id = ?", roleID)
	if physicalDelete {
		ins = ins.Unscoped()
	}
	return ins.Delete(&model_core.CoreRoleApis{}).Error
}

func AssignAPIsToRole(db *gorm.DB, roleID int, apiIDs []int) error {
	roleApis := make([]*model_core.CoreRoleApis, 0, len(apiIDs))
	for _, apiID := range apiIDs {
		roleApis = append(roleApis, &model_core.CoreRoleApis{RoleID: roleID, APIID: apiID})
	}
	return db.CreateInBatches(roleApis, 100).Error
}
