package model_core

type RoleStatus int8

const (
	RoleStatusActive   RoleStatus = 1
	RoleStatusInactive RoleStatus = 2
)

type CoreRole struct {
	CoreBaseModel
	Name        string     `gorm:"uniqueIndex;size:64;not null"`
	DisplayName string     `gorm:"size:64;not null"`
	Description string     `gorm:"size:256;not null"`
	ParentID    int        `gorm:"index"`
	Level       int        `gorm:"default:0"`
	Status      RoleStatus `gorm:"default:1;comment:'1: active, 2: inactive'"`
	IsSystem    bool       `gorm:"default:false"`
}

func (CoreRole) TableName() string {
	return "core_roles"
}
