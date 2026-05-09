package config

import (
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

	// 依次尝试：工作目录/conf/config.json → 可执行文件目录/conf/config.json
	paths := []string{
		filepath.Join("conf", "config.json"),
	}
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), "conf", "config.json"))
	}

	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		_ = json.Unmarshal(data, c)
		break
	}

	// 确保数据目录存在
	dir := filepath.Dir(c.DBPath)
	if dir != "." {
		_ = os.MkdirAll(dir, 0755)
	}

	return c
}
