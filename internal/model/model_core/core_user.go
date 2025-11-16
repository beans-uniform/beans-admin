package model_core

import (
	"encoding/json"
	"time"
)

type UserStatus int16

const (
	UserStatusActive   UserStatus = 1
	UserStatusInactive UserStatus = 2
)

type User struct {
	CoreBaseModel
	Username     string          `gorm:"uniqueIndex;size:64;not null"`
	Nickname     string          `gorm:"size:64"`
	PasswordHash string          `gorm:"size:256;not null"`
	Email        string          `gorm:"size:128"`
	Phone        string          `gorm:"size:32"`
	Status       UserStatus      `gorm:"default:1;comment:'1: active, 2: inactive'"`
	ExtraData    json.RawMessage `gorm:"type:jsonb;default:null;comment:'extra data'"`
	Avatar       string
	LastLoginAt  time.Time
}

func (User) TableName() string {
	return "core_users"
}
