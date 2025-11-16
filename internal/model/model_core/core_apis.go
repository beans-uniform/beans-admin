package model_core

type ApiStatus int8

const (
	ApiStatusActive   ApiStatus = 1
	ApiStatusInactive ApiStatus = 2
)

type CoreApis struct {
	CoreBaseModel
	Name        string    `gorm:"size:64;not null"`
	Path        string    `gorm:"size:256;not null"`
	Method      string    `gorm:"size:16;not null"`
	Description string    `gorm:"type:text;not null"`
	ApiGroup    string    `gorm:"size:64;not null"`
	Status      ApiStatus `gorm:"default:1;comment:'1: active, 2: inactive'"`
}

func (CoreApis) TableName() string {
	return "core_apis"
}
