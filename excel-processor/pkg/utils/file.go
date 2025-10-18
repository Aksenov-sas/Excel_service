package utils

import (
	"crypto/rand"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

func SaveUploadedFile(file multipart.File, fileHeader *multipart.FileHeader, uploadDir string) (string, error) {
	// Create upload directory if not exists
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}

	// Generate unique filename
	ext := filepath.Ext(fileHeader.Filename)
	filename := GenerateRandomFilename(ext)
	filePath := filepath.Join(uploadDir, filename)

	// Create file
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %v", err)
	}
	defer dst.Close()

	// Copy file content
	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to save file: %v", err)
	}

	return filePath, nil
}

func GenerateRandomFilename(extension string) string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x%s", b, extension)
}

func CleanFilename(filename string) string {
	// Remove path components and invalid characters
	filename = filepath.Base(filename)
	filename = strings.ReplaceAll(filename, "..", "")
	filename = strings.ReplaceAll(filename, "/", "")
	filename = strings.ReplaceAll(filename, "\\", "")
	return filename
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func GetFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func RemoveFile(path string) error {
	return os.Remove(path)
}

func EnsureDirectory(dir string) error {
	return os.MkdirAll(dir, 0755)
}
