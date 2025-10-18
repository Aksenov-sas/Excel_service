package repository

import (
	"database/sql"
	"excel-processor/internal/models"

	"github.com/jmoiron/sqlx"
)

type BaseRepository struct {
	db *sqlx.DB
}

func NewBaseRepository(db *sqlx.DB) *BaseRepository {
	return &BaseRepository{db: db}
}

func (r *BaseRepository) GetDB() *sqlx.DB {
	return r.db
}

func (r *BaseRepository) BeginTransaction() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *BaseRepository) CheckTableExists(tableName string) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)
	`
	err := r.db.Get(&exists, query, tableName)
	return exists, err
}

func (r *BaseRepository) GetTableSchema(tableName string) ([]models.Column, error) {
	var columns []models.Column
	query := `
		SELECT 
			column_name as name,
			data_type as type,
			column_name as original,
			ordinal_position as index
		FROM information_schema.columns 
		WHERE table_schema = 'public' 
		AND table_name = $1
		ORDER BY ordinal_position
	`
	err := r.db.Select(&columns, query, tableName)
	return columns, err
}
