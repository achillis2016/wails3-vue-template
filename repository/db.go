package repository

// SQLite 数据库初始化（模板代码，按需启用）。
//
// 使用方式：
//   1. 安装依赖：go get gorm.io/gorm gorm.io/driver/sqlite
//   2. 取消下方注释
//   3. 在 main.go 中调用 repository.InitDB(app)
//
// import (
// 	"log"
//
// 	"gorm.io/driver/sqlite"
// 	"gorm.io/gorm"
// 	"github.com/wailsapp/wails/v3/pkg/application"
//
// 	"demo01/model"
// )
//
// var DB *gorm.DB
//
// func InitDB(app *application.App) {
// 	dbPath := config.Get().DBPath
// 	// 使用应用数据目录，确保跨平台路径正确
// 	if dataDir := app.DataDir(); dataDir != "" {
// 		dbPath = filepath.Join(dataDir, dbPath)
// 	}
//
// 	var err error
// 	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
// 	if err != nil {
// 		log.Fatal("failed to connect database:", err)
// 	}
//
// 	// 自动迁移
// 	_ = DB.AutoMigrate(&model.User{})
// }
