package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

type ExcelFile struct {
	ID           int       `json:"id" db:"id"`
	Filename     string    `json:"filename" db:"filename"`
	OriginalName string    `json:"original_name" db:"original_name"`
	TableName    string    `json:"table_name" db:"table_name"`
	SheetName    string    `json:"sheet_name" db:"sheet_name"`
	RowCount     int       `json:"row_count" db:"row_count"`
	ColumnCount  int       `json:"column_count" db:"column_count"`
	Columns      Columns   `json:"columns" db:"columns"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Column struct {
	Name     string `json:"name" db:"name"`
	Type     string `json:"type" db:"type"`
	Original string `json:"original" db:"original"`
	Index    int    `json:"index" db:"index"`
}

type Columns []Column

func (c *Columns) Scan(value interface{}) error {
	if value == nil {
		*c = Columns{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, c)
}

func (c Columns) Value() (driver.Value, error) {
	return json.Marshal(c)
}

type ExcelData struct {
	ID        int             `json:"id" db:"id"`
	TableName string          `json:"table_name" db:"table_name"`
	RowData   json.RawMessage `json:"row_data" db:"row_data"`
	Version   int             `json:"version" db:"version"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt time.Time       `json:"updated_at" db:"updated_at"`
}

type MaterialTest struct {
	ID          int     `json:"id" db:"id"`
	Sample      string  `json:"sample" db:"sample"`
	Strength    float64 `json:"strength" db:"strength"`
	Temperature float64 `json:"temperature" db:"temperature"`
	Result      string  `json:"result" db:"result"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
