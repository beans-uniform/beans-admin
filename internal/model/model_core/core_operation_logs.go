package model_core

import "time"

type CoreOperationLogs struct {
	// CoreBaseModel
	ID           int    `gorm:"primaryKey"`
	UserID       int    `gorm:"index"`
	Username     string `gorm:"size:64"`
	Action       string `gorm:"size:128"`
	Method       string `gorm:"size:16"`
	Path         string `gorm:"size:256"`
	IP           string `gorm:"size:64"`
	UserAgent    string `gorm:"size:256"`
	RequestBody  string `gorm:"type:text"`
	ResponseBody string `gorm:"type:text"`
	StatusCode   int    `gorm:"default:200"`
	ErrorMessage string `gorm:"size:256"`
	LatencyMs    int    `gorm:"default:0"`
	CreatedAt    time.Time
}

func (CoreOperationLogs) TableName() string {
	return "operation_logs"
}
