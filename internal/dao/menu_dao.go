package dao

import (
	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

func GetMenuList(db *gorm.DB, page, pageSize int, level *int, parentID *int) (int64, []*model_core.CoreMenus, error) {
	var menus []*model_core.CoreMenus
	var total int64

	// Build query with filters
	query := db.Model(&model_core.CoreMenus{})

	// Apply filters if provided
	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	}
	if level != nil {
		query = query.Where("level = ?", *level)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	// Get paginated results
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("id ASC").Find(&menus).Error; err != nil {
		return 0, nil, err
	}

	return total, menus, nil
}

func GetMenusByIDs(db *gorm.DB, ids []int) ([]*model_core.CoreMenus, error) {
	var menus []*model_core.CoreMenus
	err := db.Where("id IN ?", ids).Order("level ASC, sort ASC").Find(&menus).Error
	if err != nil {
		return nil, err
	}
	return menus, nil
}

func CheckMenuNameOrPathIsExist(db *gorm.DB, name, path string, excludeID *int) (bool, error) {
	var count int64
	query := db.Model(&model_core.CoreMenus{}).Where("name = ? OR path = ?", name, path)
	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}
	err := query.Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func GetMenuCountWithParentID(db *gorm.DB, parentID int) (int64, error) {
	var count int64
	err := db.Model(&model_core.CoreMenus{}).Where("parent_id = ?", parentID).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func GetMenuWithID(db *gorm.DB, id int) (*model_core.CoreMenus, error) {
	var menu model_core.CoreMenus
	err := db.Where("id = ?", id).First(&menu).Error
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

func GetMenuIDsByIDs(db *gorm.DB, ids []int) ([]int, error) {
	var menuIDs []int
	err := db.Model(&model_core.CoreMenus{}).Where("id IN ?", ids).Pluck("id", &menuIDs).Error
	if err != nil {
		return nil, err
	}
	return menuIDs, nil
}

func CreateMenu(
	db *gorm.DB,
	name, title, icon, path, component string,
	parentID, sort, level int,
	menuType model_core.MenuType,
) (*model_core.CoreMenus, error) {
	menu := &model_core.CoreMenus{
		Name:      name,
		Title:     title,
		Icon:      icon,
		Path:      path,
		Component: component,
		ParentID:  parentID,
		Sort:      sort,
		Level:     level,
		MenuType:  model_core.MenuType(menuType),
	}
	err := db.Create(menu).Error
	if err != nil {
		return nil, err
	}
	return menu, nil
}
