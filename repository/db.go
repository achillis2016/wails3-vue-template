package repository

import (
	"log/slog"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"demo01/config"
	"demo01/model"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dbPath := config.Get().DBPath
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		panic(err)
	}

	_ = DB.AutoMigrate(&model.Todo{})

	slog.Info("db initialized", "path", dbPath)
}
