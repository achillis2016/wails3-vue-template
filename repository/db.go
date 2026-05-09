package repository

import (
	"log"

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
		log.Fatal("failed to connect database:", err)
	}

	_ = DB.AutoMigrate(&model.Todo{})

	log.Println("[db] initialized, path:", dbPath)
}
