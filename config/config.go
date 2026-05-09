package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// AppConfig 应用配置结构，可根据业务需要扩展字段
type AppConfig struct {
	DBPath   string `json:"dbPath"`   // SQLite 数据库文件路径
	LogLevel string `json:"logLevel"` // 日志级别：debug/info/warn/error
}

var (
	cfg  *AppConfig
	once sync.Once
)

// Get 返回全局配置单例，首次调用时从 config.json 加载
func Get() *AppConfig {
	once.Do(func() {
		cfg = load()
	})
	return cfg
}

func load() *AppConfig {
	c := &AppConfig{
		DBPath:   "data.db",
		LogLevel: "info",
	}

	// 尝试从可执行文件同目录的 config.json 读取
	exe, err := os.Executable()
	if err != nil {
		return c
	}
	path := filepath.Join(filepath.Dir(exe), "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return c // 配置文件不存在则使用默认值
	}
	_ = json.Unmarshal(data, c)
	return c
}
