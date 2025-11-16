package model_core

import (
	"time"

	"gorm.io/gorm"
)

type CoreBaseModel struct {
	ID        uint `gorm:"primarykey" json:"ID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
