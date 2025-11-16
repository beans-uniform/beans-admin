package dao

import (
	"context"

	"beans/admin/internal/config"
)

var Db *DbWrapper

func Init() error {
	var err error
	Db, err = New(context.Background(), config.GlobalConfig.Database)
	if err != nil {
		return err
	}
	return nil
}
