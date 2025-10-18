package handlers

import (
	"excel-processor/internal/service"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	excelService *service.ExcelService
	uploadDir    string
}

func NewUploadHandler(excelService *service.ExcelService) *UploadHandler {
	return &UploadHandler{
		excelService: excelService,
		uploadDir:    "./storage/uploads",
	}
}

type UploadResponse struct {
	Message   string `json:"message"`
	FileID    int    `json:"file_id"`
	TableName string `json:"table_name"`
	Rows      int    `json:"rows_processed"`
	Columns   int    `json:"columns_processed"`
	Status    string `json:"status"`
}

func (h *UploadHandler) HandleUpload(c *gin.Context) {
	// Парсим multipart форму
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil { // 32MB
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	// Get file from form

	file, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided"})
		return
	}
	defer file.Close()

	// Validate file
	if fileHeader.Size == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty file"})
		return
	}

	// Create upload directory if not exists
	if err := os.MkdirAll(h.uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// Save file temporarily
	tempFilePath := filepath.Join(h.uploadDir, fmt.Sprintf("temp_%d_%s", time.Now().UnixNano(), fileHeader.Filename))
	tempFile, err := os.Create(tempFilePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create temporary file"})
		return
	}
	defer tempFile.Close()
	defer os.Remove(tempFilePath) // Clean up temp file

	// Copy file content
	if _, err := io.Copy(tempFile, file); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Process Excel file
	excelFile, err := h.excelService.ProcessExcelFile(tempFilePath, fileHeader.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to process file: %v", err)})
		return
	}

	// Prepare response
	response := UploadResponse{
		Message:   "File processed successfully",
		FileID:    excelFile.ID,
		TableName: excelFile.TableName,
		Rows:      excelFile.RowCount,
		Columns:   excelFile.ColumnCount,
		Status:    excelFile.Status,
	}

	c.JSON(http.StatusOK, response)
}
