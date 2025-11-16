package dao

import (
	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

func CreateOperationLog(db *gorm.DB, log *model_core.CoreOperationLogs) error {
	return db.Create(log).Error
}

func GetOperationLogs(db *gorm.DB, page int, pageSize int, method string, path string, statusCode *int) (int64, []*model_core.CoreOperationLogs, error) {
	var logs []*model_core.CoreOperationLogs
	query := db.Model(&model_core.CoreOperationLogs{})
	if method != "" {
		query = query.Where("method = ?", method)
	}
	if path != "" {
		query = query.Where("path like ?", "%"+path+"%")
	}
	if statusCode != nil {
		query = query.Where("status_code = ?", *statusCode)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&logs).Error; err != nil {
		return 0, nil, err
	}
	return total, logs, nil
}
