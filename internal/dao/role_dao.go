package dao

import (
	"errors"

	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

func CreateRole(db *gorm.DB, name, displayName, description string, parentID int, level int) (*model_core.CoreRole, error) {
	role := &model_core.CoreRole{
		Name:        name,
		DisplayName: displayName,
		Description: description,
		ParentID:    parentID,
		Level:       level,
		Status:      model_core.RoleStatusActive,
		IsSystem:    false,
	}
	err := db.Create(role).Error
	if err != nil {
		return nil, err
	}
	return role, nil
}

func GetRoleWithID(db *gorm.DB, id int) (*model_core.CoreRole, error) {
	var role model_core.CoreRole
	err := db.Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func GetRoleWithName(db *gorm.DB, name string) (*model_core.CoreRole, error) {
	var role model_core.CoreRole
	err := db.Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func ExistRoleWithName(db *gorm.DB, name string) (bool, error) {
	var count int64
	err := db.Model(&model_core.CoreRole{}).Where("name = ?", name).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func DeleteRole(db *gorm.DB, id int) error {
	effected := db.Model(&model_core.CoreRole{}).Where("id = ?", id).Delete(&model_core.CoreRole{}).RowsAffected
	if effected == 0 {
		return errors.New("role not found")
	}
	return nil
}

func GetChildrenRoles(db *gorm.DB, parentID int) ([]*model_core.CoreRole, error) {
	var roles []*model_core.CoreRole
	err := db.Model(&model_core.CoreRole{}).Where("parent_id = ?", parentID).Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

// GetRoleList retrieves a paginated list of roles with optional filters
// Returns: total count, role list, error
func GetRoleList(
	db *gorm.DB,
	page, pageSize int, level *int, parentID *int, status int, name string, displayName string, description string) (int64, []*model_core.CoreRole, error) {
	var roles []*model_core.CoreRole
	var total int64

	// Build query with filters
	query := db.Model(&model_core.CoreRole{})

	// Apply filters if provided
	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	}
	if level != nil {
		query = query.Where("level = ?", *level)
	}
	if status != 0 {
		query = query.Where("status = ?", status)
	}
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	if displayName != "" {
		query = query.Where("display_name LIKE ?", "%"+displayName+"%")
	}
	if description != "" {
		query = query.Where("description LIKE ?", "%"+description+"%")
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	// Get paginated results
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("id ASC").Find(&roles).Error; err != nil {
		return 0, nil, err
	}

	return total, roles, nil
}

// GetAllRoles retrieves all roles without pagination
func GetAllRoles(db *gorm.DB) ([]*model_core.CoreRole, error) {
	var roles []*model_core.CoreRole
	err := db.Model(&model_core.CoreRole{}).Order("id ASC").Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

// UpdateRole updates a role's information
func UpdateRole(db *gorm.DB, id int, updates map[string]interface{}) error {
	result := db.Model(&model_core.CoreRole{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("role not found")
	}
	return nil
}

// GetRolesByIDs retrieves multiple roles by their IDs
func GetRolesByIDs(db *gorm.DB, ids []int) ([]*model_core.CoreRole, error) {
	var roles []*model_core.CoreRole
	err := db.Where("id IN ?", ids).Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

// GetRoleIDsByIDs retrieves role IDs by their IDs
func GetRoleIDsByIDs(db *gorm.DB, ids []int) ([]int, error) {
	var roleIDs []int
	err := db.Model(&model_core.CoreRole{}).Where("id IN ?", ids).Pluck("id", &roleIDs).Error
	if err != nil {
		return nil, err
	}
	return roleIDs, nil
}

func GetRoleNamesByIDs(db *gorm.DB, ids []int) ([]string, error) {
	var roleNames []string
	err := db.Model(&model_core.CoreRole{}).Where("id IN ?", ids).Pluck("name", &roleNames).Error
	if err != nil {
		return nil, err
	}
	return roleNames, nil
}

// CountRoles counts total number of roles with optional filters
func CountRoles(db *gorm.DB, level *int, parentID *int) (int64, error) {
	var count int64
	query := db.Model(&model_core.CoreRole{})

	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	}
	if level != nil {
		query = query.Where("level = ?", *level)
	}

	err := query.Count(&count).Error
	return count, err
}

func GetRolesByUserID(db *gorm.DB, userID int) ([]*model_core.CoreRole, error) {
	var roles []*model_core.CoreRole
	roleIDs, _, err := GetRoleIDAndNameListWithUserID(db, userID)
	if err != nil {
		return nil, err
	}

	roles, err = GetRolesByIDs(db, roleIDs)
	if err != nil {
		return nil, err
	}
	return roles, nil
}
