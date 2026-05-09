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
	LogDir   string `json:"logDir"`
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
		LogDir:   "logs",
		LogLevel: "info",
	}

	exeDir := utils.GetExeDir()

	// 从可执行文件同目录下的 conf/config.json 读取
	p := filepath.Join(exeDir, "conf", "config.json")
	if data, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(data, c)
	}

	// 路径解析为绝对路径（相对 exe 目录）
	if !filepath.IsAbs(c.DBPath) {
		c.DBPath = filepath.Join(exeDir, c.DBPath)
	}
	if !filepath.IsAbs(c.LogDir) {
		c.LogDir = filepath.Join(exeDir, c.LogDir)
	}

	return c
}
