package excel

import (
	"excel-processor/internal/models"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) ParseFile(filePath string) (*models.ExcelFile, [][]interface{}, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	
	if ext == ".csv" {
		return p.parseCSVFile(filePath)
	} else {
		return p.parseExcelFile(filePath)
	}
}

func (p *Parser) parseExcelFile(filePath string) (*models.ExcelFile, [][]interface{}, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open excel file: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, nil, fmt.Errorf("no sheets found in excel file")
	}

	sheetName := sheets[0]
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get rows: %v", err)
	}

	if len(rows) == 0 {
		return nil, nil, fmt.Errorf("empty excel file")
	}

	// Analyze columns
	columns := p.analyzeColumns(rows[0])

	// Парсим строки данных
	data, err := p.parseDataRows(rows[1:], columns)
	if err != nil {
		return nil, nil, err
	}

	excelFile := &models.ExcelFile{
		SheetName:   sheetName,
		RowCount:    len(rows) - 1,
		ColumnCount: len(columns),
		Columns:     columns,
		Status:      "parsed",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return excelFile, data, nil
}

func (p *Parser) parseCSVFile(filePath string) (*models.ExcelFile, [][]interface{}, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open csv file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Настройка для более гибкой обработки CSV
	reader.FieldsPerRecord = -1 // разрешаем разное количество полей
	reader.LazyQuotes = true    // разрешаем кавычки в полях
	
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read csv file: %v", err)
	}

	if len(records) == 0 {
		return nil, nil, fmt.Errorf("empty csv file")
	}

	// Используем первую строку как заголовки, если это заголовки, иначе генерируем имена столбцов
	headers := records[0]
	
	// Если первая строка выглядит как заголовки (не все числа), используем их
	isHeaderRow := false
	for _, cell := range headers {
		if !p.isNumericValue(cell) {
			isHeaderRow = true
			break
		}
	}
	
	var dataStartIndex int
	var columns models.Columns
	
	if isHeaderRow {
		columns = p.analyzeColumns(headers)
		dataStartIndex = 1
	} else {
		// Если первая строка содержит данные, а не заголовки, генерируем имена столбцов
		columns = p.generateColumnNames(len(headers))
		dataStartIndex = 0
	}

	// Проверяем и корректируем количество полей в каждой строке
	adjustedRecords := make([][]string, 0, len(records)-dataStartIndex)
	for i := dataStartIndex; i < len(records); i++ {
		row := records[i]
		adjustedRow := p.adjustRowLength(row, len(columns))
		adjustedRecords = append(adjustedRecords, adjustedRow)
	}

	// Парсим строки данных
	data, err := p.parseDataRowsCSV(adjustedRecords, columns)
	if err != nil {
		return nil, nil, err
	}

	excelFile := &models.ExcelFile{
		SheetName:   "Sheet1", // Имя листа по умолчанию для CSV файлов
		RowCount:    len(adjustedRecords),
		ColumnCount: len(columns),
		Columns:     columns,
		Status:      "parsed",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return excelFile, data, nil
}

// Helper function to check if value is numeric
func (p *Parser) isNumericValue(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}
	// Проверяем, является ли значение числовым
	if _, err := strconv.ParseFloat(trimmed, 64); err == nil {
		return true
	}
	return false
}

// Helper function to generate generic column names
func (p *Parser) generateColumnNames(count int) models.Columns {
	columns := make(models.Columns, count)
	for i := 0; i < count; i++ {
		columns[i] = models.Column{
			Name:     fmt.Sprintf("column_%d", i+1),
			Type:     "string", // Will be refined later
			Original: fmt.Sprintf("Column %d", i+1),
			Index:    i,
		}
	}
	return columns
}

// Helper function to adjust row length to match column count
func (p *Parser) adjustRowLength(row []string, expectedLen int) []string {
	currentLen := len(row)
	
	if currentLen == expectedLen {
		return row
	}
	
	result := make([]string, expectedLen)
	
	// Copy existing values
	for i := 0; i < min(currentLen, expectedLen); i++ {
		result[i] = row[i]
	}
	
	// Fill missing values with empty strings
	for i := currentLen; i < expectedLen; i++ {
		result[i] = ""
	}
	
	return result
}

// Helper function to get minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (p *Parser) analyzeColumns(headers []string) models.Columns {
	columns := make(models.Columns, len(headers))

	for i, header := range headers {
		cleanHeader := strings.TrimSpace(header)
		columnName := p.normalizeColumnName(cleanHeader)

		columns[i] = models.Column{
			Name:     columnName,
			Type:     "string", // Will be refined later
			Original: cleanHeader,
			Index:    i,
		}
	}

	return columns
}

func (p *Parser) normalizeColumnName(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, ".", "_")
	name = strings.ReplaceAll(name, "(", "")
	name = strings.ReplaceAll(name, ")", "")
	return name
}

func (p *Parser) parseDataRows(rows [][]string, columns models.Columns) ([][]interface{}, error) {
	data := make([][]interface{}, len(rows))

	for i, row := range rows {
		if len(row) > len(columns) {
			row = row[:len(columns)]
		}

		parsedRow := make([]interface{}, len(columns))
		for j, cell := range row {
			if j >= len(columns) {
				break
			}

			// Auto-detect data type and convert
			value, err := p.convertCellValue(cell, columns[j].Type)
			if err != nil {
				return nil, fmt.Errorf("error parsing cell [%d,%d]: %v", i+2, j+1, err)
			}
			parsedRow[j] = value

			// Refine column type based on actual data
			if i == 0 {
				columns[j].Type = p.detectType(cell)
			}
		}

		// Fill missing cells with nil
		for j := len(row); j < len(columns); j++ {
			parsedRow[j] = nil
		}

		data[i] = parsedRow
	}

	return data, nil
}

func (p *Parser) convertCellValue(value string, targetType string) (interface{}, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	switch targetType {
	case "int":
		if val, err := strconv.Atoi(value); err == nil {
			return val, nil
		}
		return nil, fmt.Errorf("cannot convert '%s' to int", value)
	case "float":
		if val, err := strconv.ParseFloat(value, 64); err == nil {
			return val, nil
		}
		return nil, fmt.Errorf("cannot convert '%s' to float", value)
	case "bool":
		if val, err := strconv.ParseBool(value); err == nil {
			return val, nil
		}
		// Try common boolean representations
		lower := strings.ToLower(value)
		if lower == "yes" || lower == "y" || lower == "true" {
			return true, nil
		}
		if lower == "no" || lower == "n" || lower == "false" {
			return false, nil
		}
		return nil, fmt.Errorf("cannot convert '%s' to bool", value)
	case "date":
		// Try common date formats
		formats := []string{
			"2006-01-02",
			"02/01/2006",
			"01/02/2006",
			"2006/01/02",
		}
		for _, format := range formats {
			if t, err := time.Parse(format, value); err == nil {
				return t, nil
			}
		}
		return nil, fmt.Errorf("cannot convert '%s' to date", value)
	default: // string
		return value, nil
	}
}

func (p *Parser) parseDataRowsCSV(rows [][]string, columns models.Columns) ([][]interface{}, error) {
	data := make([][]interface{}, len(rows))

	for i, row := range rows {
		if len(row) > len(columns) {
			row = row[:len(columns)]
		}

		parsedRow := make([]interface{}, len(columns))
		for j, cell := range row {
			if j >= len(columns) {
				break
			}

			// Auto-detect data type and convert
			value, err := p.convertCellValue(cell, columns[j].Type)
			if err != nil {
				return nil, fmt.Errorf("error parsing cell [%d,%d]: %v", i+2, j+1, err)
			}
			parsedRow[j] = value

			// Refine column type based on actual data
			if i == 0 {
				columns[j].Type = p.detectType(cell)
			}
		}

		// Fill missing cells with nil
		for j := len(row); j < len(columns); j++ {
			parsedRow[j] = nil
		}

		data[i] = parsedRow
	}

	return data, nil
}

func (p *Parser) detectType(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "string"
	}

	// Try int
	if _, err := strconv.Atoi(value); err == nil {
		return "int"
	}

	// Try float
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return "float"
	}

	// Try bool
	if _, err := strconv.ParseBool(value); err == nil {
		return "bool"
	}
	lower := strings.ToLower(value)
	if lower == "yes" || lower == "no" || lower == "y" || lower == "n" {
		return "bool"
	}

	// Try date
	formats := []string{"2006-01-02", "02/01/2006", "01/02/2006"}
	for _, format := range formats {
		if _, err := time.Parse(format, value); err == nil {
			return "date"
		}
	}

	return "string"
}
