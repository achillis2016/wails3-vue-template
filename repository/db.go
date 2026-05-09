package repository

import (
	"log/slog"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"demo01/config"
	apperr "demo01/errors"
	"demo01/model"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dbPath := config.Get().DBPath
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		panic(apperr.Newf(apperr.CodeDBError, "failed to connect database: %v", err))
	}

	_ = DB.AutoMigrate(&model.Todo{}, &model.User{})

	slog.Info("db initialized", "path", dbPath)
}
