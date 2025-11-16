package model_core

type CasbinRule struct {
	ID    int    `gorm:"primaryKey"`
	PType string `gorm:"size:32"`
	V0    string `gorm:"size:128"`
	V1    string `gorm:"size:128"`
	V2    string `gorm:"size:128"`
	V3    string `gorm:"size:128"`
	V4    string `gorm:"size:128"`
	V5    string `gorm:"size:128"`
}
