package handlers

import (
	"excel-processor/internal/models"
	"excel-processor/internal/service"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DataHandler struct {
	excelService *service.ExcelService
}

func NewDataHandler(excelService *service.ExcelService) *DataHandler {
	return &DataHandler{
		excelService: excelService,
	}
}

// Используем общую структуру запроса из моделей для избежания дублирования/несоответствия
type QueryRequest = models.QueryRequest

func (h *DataHandler) GetTables(c *gin.Context) {
	tables, err := h.excelService.GetAllTables()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tables": tables})
}

func (h *DataHandler) GetTableData(c *gin.Context) {
	tableName := c.Param("table")
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Table name is required"})
		return
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 50
	}

	data, total, err := h.excelService.GetTableData(tableName, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"pagination": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (total + pageSize - 1) / pageSize,
		},
	})
}

func (h *DataHandler) QueryTableData(c *gin.Context) {
	tableName := c.Param("table")
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Table name is required"})
		return
	}

	var query QueryRequest
	if err := c.ShouldBindJSON(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set defaults
	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = 50
	}
	if query.SortOrder == "" {
		query.SortOrder = "ASC"
	}

	data, total, err := h.excelService.QueryTableData(tableName, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"pagination": gin.H{
			"page":        query.Page,
			"page_size":   query.PageSize,
			"total":       total,
			"total_pages": (total + query.PageSize - 1) / query.PageSize,
		},
	})
}

func (h *DataHandler) DeleteTable(c *gin.Context) {
	tableName := c.Param("table")
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Table name is required"})
		return
	}

	// Delete the table from database
	err := h.excelService.DeleteTable(tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Also delete the record from excel_files table
	err = h.excelService.DeleteExcelFileRecord(tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Table %s deleted successfully", tableName),
	})
}

// Структура для данных испытаний материалов
type MaterialTest struct {
	ID          int     `json:"id,omitempty"`
	Sample      string  `json:"sample" validate:"required,max=100"`
	Strength    float64 `json:"strength" validate:"required,min=0"`
	Temperature float64 `json:"temperature"`
	Result      string  `json:"result" validate:"required,oneof=OK Сломан"`
}

func (h *DataHandler) SaveMaterialTest(c *gin.Context) {
	var test models.MaterialTest
	if err := c.ShouldBindJSON(&test); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid data: %v", err)})
		return
	}

	// Валидация данных
	if test.Sample == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Образец обязателен"})
		return
	}
	
	if test.Strength < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Предел прочности должен быть положительным числом"})
		return
	}
	
	if test.Result != "OK" && test.Result != "Сломан" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Результат должен быть 'OK' или 'Сломан'"})
		return
	}

	// Сохраняем тест через сервис
	id, err := h.excelService.SaveMaterialTest(test)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to save test: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Material test saved successfully",
		"id":      id,
	})
}

func (h *DataHandler) GetMaterialTests(c *gin.Context) {
	tests, err := h.excelService.GetMaterialTests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to get tests: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tests": tests,
	})
}

type UpdateRowRequest struct {
	RowData map[string]interface{} `json:"row_data"`
}

func (h *DataHandler) UpdateTableRow(c *gin.Context) {
	tableName := c.Param("table")
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Table name is required"})
		return
	}

	rowID := c.Param("id")
	if rowID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Row ID is required"})
		return
	}

	var req UpdateRowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request body: %v", err)})
		return
	}

	// Обновляем строку
	err := h.excelService.UpdateTableRow(tableName, rowID, req.RowData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to update row: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Row updated successfully",
	})
}

type AddRowRequest struct {
	RowData map[string]interface{} `json:"row_data"`
}

func (h *DataHandler) AddTableRow(c *gin.Context) {
	tableName := c.Param("table")
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Table name is required"})
		return
	}

	var req AddRowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request body: %v", err)})
		return
	}

	id, err := h.excelService.AddTableRow(tableName, req.RowData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to add row: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Row added successfully",
		"id":      id,
	})
}

func (h *DataHandler) DeleteTableRow(c *gin.Context) {
	tableName := c.Param("table")
	if tableName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Table name is required"})
		return
	}

	rowID := c.Param("id")
	if rowID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Row ID is required"})
		return
	}

	// Удаляем строку
	err := h.excelService.DeleteTableRow(tableName, rowID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to delete row: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Row deleted successfully",
	})
}
