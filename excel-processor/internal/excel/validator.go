package excel

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
)

type Validator struct {
	allowedTypes []string
	maxSize      int64
}

func NewValidator(allowedTypes []string, maxSize int64) *Validator {
	return &Validator{
		allowedTypes: allowedTypes,
		maxSize:      maxSize,
	}
}

func (v *Validator) ValidateFile(fileHeader *multipart.FileHeader) error {
	// Проверяем размер файла
	if fileHeader.Size > v.maxSize {
		return fmt.Errorf("file size %d exceeds maximum allowed size %d", fileHeader.Size, v.maxSize)
	}

	// Проверяем расширение файла
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowed := false
	for _, allowedExt := range v.allowedTypes {
		if ext == allowedExt {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("file type %s is not allowed. Allowed types: %v", ext, v.allowedTypes)
	}

	// Check MIME type (basic check)
	if !strings.Contains(fileHeader.Header.Get("Content-Type"), "spreadsheet") {
		return fmt.Errorf("invalid file type: %s", fileHeader.Header.Get("Content-Type"))
	}

	return nil
}

func (v *Validator) ValidateColumns(columns []string) error {
	if len(columns) == 0 {
		return fmt.Errorf("no columns found in file")
	}

	// Check for duplicate column names
	seen := make(map[string]bool)
	for _, col := range columns {
		normalized := strings.ToLower(strings.TrimSpace(col))
		if normalized == "" {
			return fmt.Errorf("empty column name found")
		}
		if seen[normalized] {
			return fmt.Errorf("duplicate column name: %s", col)
		}
		seen[normalized] = true
	}

	return nil
}
