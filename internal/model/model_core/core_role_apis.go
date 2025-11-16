package model_core

type CoreRoleApis struct {
	CoreBaseModel
	RoleID int `gorm:"index"`
	APIID  int `gorm:"index"`
}

func (CoreRoleApis) TableName() string {
	return "core_role_apis"
}
