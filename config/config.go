package config

import (
	"demo01/utils"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type AppConfig struct {
	DBPath   string `json:"dbPath"`
	LogLevel string `json:"logLevel"`
}

var (
	cfg  *AppConfig
	once sync.Once
)

func Get() *AppConfig {
	once.Do(func() {
		cfg = load()
	})
	return cfg
}

func load() *AppConfig {
	c := &AppConfig{
		DBPath:   "data/data.db",
		LogLevel: "info",
	}

	exeDir := utils.GetExeDir()

	// 从可执行文件同目录下的 conf/config.json 读取
	p := filepath.Join(exeDir, "conf", "config.json")
	if data, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(data, c)
	}

	// 数据库路径解析为绝对路径
	if !filepath.IsAbs(c.DBPath) {
		c.DBPath = filepath.Join(exeDir, c.DBPath)
	}

	// 确保数据目录存在
	_ = os.MkdirAll(filepath.Dir(c.DBPath), 0755)

	return c
}
