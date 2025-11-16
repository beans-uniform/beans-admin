package model_core

type CoreUserRoles struct {
	CoreBaseModel
	UserID int `gorm:"index"`
	RoleID int `gorm:"index"`
}

func (CoreUserRoles) TableName() string {
	return "core_user_roles"
}
