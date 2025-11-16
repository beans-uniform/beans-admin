package dao

import (
	"strings"

	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

func GetApiList(db *gorm.DB, page int, pageSize int, path string, method string, group string) (int64, []*model_core.CoreApis, error) {
	var apis []*model_core.CoreApis
	var total int64
	query := db.Model(&model_core.CoreApis{})
	if path != "" {
		query = query.Where("path like ?", "%"+path+"%")
	}
	if method != "" {
		query = query.Where("method = ?", strings.ToUpper(method))
	}
	if group != "" {
		query = query.Where("api_group = ?", group)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	if err := query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id asc").Find(&apis).Error; err != nil {
		return 0, nil, err
	}
	return total, apis, nil
}

func CheckApiNameOrPathIsExist(db *gorm.DB, name, path string, excludeID *int) (bool, error) {
	var count int64
	query := db.Model(&model_core.CoreApis{}).Where("name = ? OR path = ?", name, path)
	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}
	err := query.Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func CreateApi(db *gorm.DB, name, path, method, description, group string) (*model_core.CoreApis, error) {
	api := &model_core.CoreApis{
		Name:        name,
		Path:        path,
		Method:      method,
		Description: description,
		ApiGroup:    group,
		Status:      model_core.ApiStatusActive,
	}
	err := db.Create(api).Error
	if err != nil {
		return nil, err
	}
	return api, nil
}

func GetApiWithID(db *gorm.DB, id int) (*model_core.CoreApis, error) {
	var api model_core.CoreApis
	err := db.Where("id = ?", id).First(&api).Error
	if err != nil {
		return nil, err
	}
	return &api, nil
}

func GetAPIIDsByIDs(db *gorm.DB, ids []int) ([]int, error) {
	var apiIDs []int
	err := db.Model(&model_core.CoreApis{}).Where("id IN ?", ids).Pluck("id", &apiIDs).Error
	if err != nil {
		return nil, err
	}
	return apiIDs, nil
}
