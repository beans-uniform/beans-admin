package model_core

type CoreRoleMenus struct {
	CoreBaseModel
	RoleID int `gorm:"index"`
	MenuID int `gorm:"index"`
}

func (CoreRoleMenus) TableName() string {
	return "core_role_menus"
}
