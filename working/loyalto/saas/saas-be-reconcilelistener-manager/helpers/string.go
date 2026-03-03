package helpers

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

func AddSpaceBetweenCapitals(input string) string {
	// Gunakan regex untuk mencari huruf kapital yang didahului oleh huruf atau angka
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	result := re.ReplaceAllString(input, `$1 $2`)
	return result
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func GetFilePath(fileName string) (string, error) {
	// Check relative path first (current working directory)
	relativePath := filepath.Join("image", fileName)
	if fileExists(relativePath) {
		return relativePath, nil
	}

	// Check absolute path based on executable's directory
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %v", err)
	}
	rootPath := filepath.Dir(exePath)
	absolutePath := filepath.Join(rootPath, "image", fileName)
	if fileExists(absolutePath) {
		return absolutePath, nil
	}

	return "", fmt.Errorf("file not found")
}
