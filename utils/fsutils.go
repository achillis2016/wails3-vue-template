package utils

import (
	"os"
	"path/filepath"
)

func GetExeDir() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Dir(exe)
	}
	return filepath.Dir(os.Args[0])
}
