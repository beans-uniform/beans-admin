package model_core

type CoreLoginLogs struct {
	CoreBaseModel
	UserID    int    `gorm:"index"`
	Username  string `gorm:"size:64"`
	LoginType int    `gorm:"default:1"`
	IP        string `gorm:"size:64"`
	UserAgent string `gorm:"size:256"`
	Location  string `gorm:"size:128"`
	Status    int    `gorm:"default:1"`
	Message   string `gorm:"size:256"`
}

func (CoreLoginLogs) TableName() string {
	return "login_logs"
}
