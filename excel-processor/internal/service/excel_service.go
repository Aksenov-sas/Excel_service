package service

import (
	"encoding/json"
	"excel-processor/internal/excel"
	"excel-processor/internal/models"
	"excel-processor/internal/versioning"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type ExcelService struct {
	db            *sqlx.DB
	versionSystem *versioning.GitLikeVersionSystem
	parser        *excel.Parser
}

func NewExcelService(db *sqlx.DB, versionSystem *versioning.GitLikeVersionSystem) *ExcelService {
	return &ExcelService{
		db:            db,
		versionSystem: versionSystem,
		parser:        excel.NewParser(),
	}
}

func (s *ExcelService) ProcessExcelFile(filePath, originalFilename string) (*models.ExcelFile, error) {
	// Парсим файл с помощью нового парсера, который поддерживает как Excel, так и CSV
	parsedFile, data, err := s.parser.ParseFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %v", err)
	}

	tableName := s.generateTableName(originalFilename)

	// Создаем таблицу в БД
	if err := s.createTable(tableName, parsedFile.Columns); err != nil {
		return nil, fmt.Errorf("failed to create table: %v", err)
	}

	// Сохраняем информацию о файле
	excelFile := &models.ExcelFile{
		Filename:     filepath.Base(filePath),
		OriginalName: originalFilename,
		TableName:    tableName,
		SheetName:    parsedFile.SheetName,
		RowCount:     parsedFile.RowCount,
		ColumnCount:  parsedFile.ColumnCount,
		Columns:      parsedFile.Columns,
		Status:       "processing",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Сохраняем метаданные файла
	query := `
		INSERT INTO excel_files (filename, original_name, table_name, sheet_name, row_count, column_count, columns, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`

	err = s.db.QueryRow(query,
		excelFile.Filename,
		excelFile.OriginalName,
		excelFile.TableName,
		excelFile.SheetName,
		excelFile.RowCount,
		excelFile.ColumnCount,
		excelFile.Columns,
		excelFile.Status,
		excelFile.CreatedAt,
		excelFile.UpdatedAt,
	).Scan(&excelFile.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to save file metadata: %v", err)
	}

	if err := s.processAndSaveData(tableName, data, parsedFile.Columns); err != nil {
		return nil, fmt.Errorf("failed to process data: %v", err)
	}

	// Обновляем статус
	_, err = s.db.Exec("UPDATE excel_files SET status = $1, updated_at = $2 WHERE id = $3",
		"completed", time.Now(), excelFile.ID)

	return excelFile, err
}

func (s *ExcelService) analyzeColumns(headers []string) models.Columns {
	columns := make(models.Columns, len(headers))

	for i, header := range headers {
		cleanHeader := strings.TrimSpace(header)
		columnName := s.normalizeColumnName(cleanHeader)

		columns[i] = models.Column{
			Name:     columnName,
			Type:     "string", // начальный тип, будет уточнен позже
			Original: cleanHeader,
			Index:    i,
		}
	}

	return columns
}

func (s *ExcelService) normalizeColumnName(name string) string {
	// Убираем специальные символы, заменяем пробелы на подчеркивания
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, ".", "_")
	return name
}

func (s *ExcelService) generateTableName(filename string) string {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	tableName := s.normalizeColumnName(base)
	return "excel_" + tableName + "_" + fmt.Sprintf("%d", time.Now().Unix())
}

func (s *ExcelService) createTable(tableName string, columns models.Columns) error {
	// Создаем SQL для создания таблицы
	columnsSQL := []string{
		"id SERIAL PRIMARY KEY",
		"row_data JSONB NOT NULL",
		"version INTEGER DEFAULT 1",
		"created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP",
		"updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP",
	}

	// Добавляем индексы для часто используемых полей
	indexColumns := []string{}

	for _, col := range columns {
		if col.Type == "string" || col.Type == "int" {
			indexColumns = append(indexColumns, col.Name)
		}
	}

	// Создаем таблицу
	createTableSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			%s
		)
	`, tableName, strings.Join(columnsSQL, ", "))

	_, err := s.db.Exec(createTableSQL)
	if err != nil {
		return err
	}

	// Создаем индексы
	for _, col := range indexColumns {
		indexSQL := fmt.Sprintf(`
			CREATE INDEX IF NOT EXISTS idx_%s_%s ON %s USING gin((row_data->>'%s'))
		`, tableName, col, tableName, col)

		s.db.Exec(indexSQL)
	}

	return nil
}

func (s *ExcelService) GetAllTables() ([]models.ExcelFile, error) {
	var tables []models.ExcelFile
	err := s.db.Select(&tables, "SELECT * FROM excel_files ORDER BY created_at DESC")
	return tables, err
}

func (s *ExcelService) GetTableData(tableName string, page, pageSize int) ([]map[string]interface{}, int, error) {
	var data []map[string]interface{}
	var total int

	// Get total count
	err := s.db.Get(&total, fmt.Sprintf("SELECT COUNT(*) FROM %s", tableName))
	if err != nil {
		return nil, 0, err
	}

	// Get paginated data
	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, row_data, version, created_at, updated_at FROM %s ORDER BY id LIMIT $1 OFFSET $2", tableName)

	rows, err := s.db.Queryx(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		row := make(map[string]interface{})
		if err := rows.MapScan(row); err != nil {
			return nil, 0, err
		}
		data = append(data, row)
	}

	return data, total, nil
}

func (s *ExcelService) QueryTableData(tableName string, query models.QueryRequest) ([]map[string]interface{}, int, error) {
	var data []map[string]interface{}
	var total int

	// Build WHERE clause
	whereClause := "1=1"
	args := []interface{}{}
	argIndex := 1

	for field, value := range query.Filters {
		whereClause += fmt.Sprintf(" AND row_data->>$%d = $%d", argIndex, argIndex+1)
		args = append(args, field, value)
		argIndex += 2
	}

	if query.Search != "" {
		whereClause += " AND row_data::text ILIKE $%d"
		args = append(args, "%"+query.Search+"%")
		argIndex++
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", tableName, whereClause)
	err := s.db.Get(&total, countQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	// Build ORDER BY clause
	orderBy := "id"
	if query.SortBy != "" {
		orderBy = fmt.Sprintf("row_data->>'%s'", query.SortBy)
	}
	if query.SortOrder == "" {
		query.SortOrder = "ASC"
	}

	// Get paginated data
	offset := (query.Page - 1) * query.PageSize
	dataQuery := fmt.Sprintf(
		"SELECT id, row_data, version, created_at, updated_at FROM %s WHERE %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		tableName, whereClause, orderBy, query.SortOrder, argIndex, argIndex+1,
	)
	args = append(args, query.PageSize, offset)

	rows, err := s.db.Queryx(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		row := make(map[string]interface{})
		if err := rows.MapScan(row); err != nil {
			return nil, 0, err
		}
		data = append(data, row)
	}

	return data, total, nil
}

func (s *ExcelService) processAndSaveData(tableName string, data [][]interface{}, columns models.Columns) error {
	// Start transaction
	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Prepare batch insert
	batchSize := 1000
	for i := 0; i < len(data); i += batchSize {
		end := i + batchSize
		if end > len(data) {
			end = len(data)
		}

		batch := data[i:end]
		if err := s.insertBatch(tx, tableName, batch, columns); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *ExcelService) insertBatch(tx *sqlx.Tx, tableName string, batch [][]interface{}, columns models.Columns) error {
	// Build JSON data for each row
	for _, row := range batch {
		rowData := make(map[string]interface{})
		for j, col := range columns {
			if j < len(row) {
				rowData[col.Name] = row[j]
			}
		}

		jsonData, err := json.Marshal(rowData)
		if err != nil {
			return err
		}

		// Insert row
		query := fmt.Sprintf(`
			INSERT INTO %s (row_data, created_at, updated_at) 
			VALUES ($1, $2, $3)
		`, tableName)

		_, err = tx.Exec(query, jsonData, time.Now(), time.Now())
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *ExcelService) DeleteTable(tableName string) error {
	// Delete the table
	query := fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName)
	_, err := s.db.Exec(query)
	return err
}

func (s *ExcelService) DeleteExcelFileRecord(tableName string) error {
	// Удаляем запись из таблицы excel_files
	query := "DELETE FROM excel_files WHERE table_name = $1"
	_, err := s.db.Exec(query, tableName)
	return err
}

func (s *ExcelService) UpdateTableRow(tableName, rowID string, rowData map[string]interface{}) error {
	// Convert row data to JSON
	jsonData, err := json.Marshal(rowData)
	if err != nil {
		return fmt.Errorf("failed to marshal row data: %v", err)
	}

	// Update the row in the table
	query := fmt.Sprintf("UPDATE %s SET row_data = $1, updated_at = $2 WHERE id = $3", tableName)
	_, err = s.db.Exec(query, jsonData, time.Now(), rowID)
	if err != nil {
		return fmt.Errorf("failed to update row: %v", err)
	}

	return nil
}

func (s *ExcelService) AddTableRow(tableName string, rowData map[string]interface{}) (int, error) {
	// Convert row data to JSON
	jsonData, err := json.Marshal(rowData)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal row data: %v", err)
	}

	// Insert the new row into the table
	query := fmt.Sprintf(
		"INSERT INTO %s (row_data, created_at, updated_at) VALUES ($1, $2, $3) RETURNING id",
		tableName,
	)
	var id int
	err = s.db.QueryRow(query, jsonData, time.Now(), time.Now()).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to add row: %v", err)
	}

	return id, nil
}

func (s *ExcelService) DeleteTableRow(tableName, rowID string) error {
	// Delete the row from the table
	query := fmt.Sprintf("DELETE FROM %s WHERE id = $1", tableName)
	_, err := s.db.Exec(query, rowID)
	if err != nil {
		return fmt.Errorf("failed to delete row: %v", err)
	}

	return nil
}

func (s *ExcelService) SaveMaterialTest(test models.MaterialTest) (int, error) {
	// Создать таблицу для испытаний материалов, если её нет
	query := `
		CREATE TABLE IF NOT EXISTS material_tests (
			id SERIAL PRIMARY KEY,
			sample VARCHAR(100) NOT NULL,
			strength DECIMAL(10,2) NOT NULL,
			temperature DECIMAL(10,2),
			result VARCHAR(10) NOT NULL CHECK (result IN ('OK', 'Сломан')),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err := s.db.Exec(query)
	if err != nil {
		return 0, err
	}

	// Вставить новую запись
	insertQuery := `
		INSERT INTO material_tests (sample, strength, temperature, result, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	
	var id int
	err = s.db.QueryRow(insertQuery, test.Sample, test.Strength, test.Temperature, test.Result, time.Now(), time.Now()).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *ExcelService) GetMaterialTests() ([]models.MaterialTest, error) {
	query := "SELECT id, sample, strength, temperature, result, created_at, updated_at FROM material_tests ORDER BY id DESC"
	
	var tests []models.MaterialTest
	err := s.db.Select(&tests, query)
	if err != nil {
		return nil, err
	}

	return tests, nil
}
