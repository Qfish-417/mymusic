package util

import (
	"os"
	"path/filepath"
)

var projectRoot = ""

// findProjectRoot searches upwards from the current working directory to find the project root,
// which is identified by the presence of a go.mod file.
func findProjectRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd, nil
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			// Reached the filesystem root, fallback to executable dir
			exe, err := os.Executable()
			if err != nil {
				return ".", nil // Fallback to relative
			}
			return filepath.Dir(exe), nil
		}
		wd = parent
	}
}

// GetProjectRoot returns the cached project root directory.
// It finds it on the first call.
func GetProjectRoot() string {
	if projectRoot == "" {
		root, err := findProjectRoot()
		if err != nil {
			// Fallback to current working directory on error
			projectRoot, _ = os.Getwd()
			if projectRoot == "" {
				projectRoot = "."
			}
		} else {
			projectRoot = root
		}
	}
	return projectRoot
}

// GetUploadsDir returns the absolute path to the uploads directory.
func GetUploadsDir() string {
	return filepath.Join(GetProjectRoot(), "uploads")
}
