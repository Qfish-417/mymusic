package music

import (
	"os"
	"path/filepath"
)

func getUploadsBaseDir() string {
	// 以可执行程序所在目录为基准，保证无论工作目录在哪都一致
	exe, err := os.Executable()
	if err != nil {
		return "uploads"
	}
	return filepath.Join(filepath.Dir(exe), "uploads")
}
