package service

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
)

type MigrationService struct {
	db *sqlx.DB
}

func NewMigrationService(db *sqlx.DB) *MigrationService {
	return &MigrationService{db: db}
}

func (s *MigrationService) Migrate() error {
	migrations := []string{
		// Создание таблицы excel_files
		`CREATE TABLE IF NOT EXISTS excel_files (
			id SERIAL PRIMARY KEY,
			filename VARCHAR(255) NOT NULL,
			original_name VARCHAR(255) NOT NULL,
			table_name VARCHAR(255) UNIQUE NOT NULL,
			sheet_name VARCHAR(255) NOT NULL,
			row_count INTEGER NOT NULL,
			column_count INTEGER NOT NULL,
			columns JSONB NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'processing',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Создание таблицы version_commits
		`CREATE TABLE IF NOT EXISTS version_commits (
			id VARCHAR(40) PRIMARY KEY,
			message TEXT NOT NULL,
			author VARCHAR(255) NOT NULL,
			timestamp TIMESTAMP NOT NULL,
			parent_hash VARCHAR(40),
			changes JSONB NOT NULL,
			table_deps JSONB,
			FOREIGN KEY (parent_hash) REFERENCES version_commits(id)
		)`,

		// Создание таблицы table_dependencies
		`CREATE TABLE IF NOT EXISTS table_dependencies (
			id SERIAL PRIMARY KEY,
			source_table VARCHAR(255) NOT NULL,
			source_field VARCHAR(255) NOT NULL,
			target_table VARCHAR(255) NOT NULL,
			target_field VARCHAR(255) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(source_table, source_field, target_table, target_field)
		)`,

		// Создание индексов
		`CREATE INDEX IF NOT EXISTS idx_excel_files_table_name ON excel_files(table_name)`,
		`CREATE INDEX IF NOT EXISTS idx_excel_files_created_at ON excel_files(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_version_commits_timestamp ON version_commits(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_version_commits_author ON version_commits(author)`,
		`CREATE INDEX IF NOT EXISTS idx_table_dependencies_source ON table_dependencies(source_table, source_field)`,
		`CREATE INDEX IF NOT EXISTS idx_table_dependencies_target ON table_dependencies(target_table, target_field)`,

		// Функция для обновления updated_at
		`CREATE OR REPLACE FUNCTION update_updated_at_column()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = CURRENT_TIMESTAMP;
			RETURN NEW;
		END;
		$$ language 'plpgsql'`,

		// Триггер для excel_files
		`DROP TRIGGER IF EXISTS update_excel_files_updated_at ON excel_files;
		CREATE TRIGGER update_excel_files_updated_at BEFORE UPDATE ON excel_files
		FOR EACH ROW EXECUTE FUNCTION update_updated_at_column()`,
	}

	for i, migration := range migrations {
		if _, err := s.db.Exec(migration); err != nil {
			return fmt.Errorf("failed to execute migration %d: %v", i+1, err)
		}
	}

	return nil
}

func (s *MigrationService) RunMigrationsFromFiles(migrationsDir string) error {
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %v", err)
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".up.sql" {
			content, err := os.ReadFile(filepath.Join(migrationsDir, file.Name()))
			if err != nil {
				return fmt.Errorf("failed to read migration file %s: %v", file.Name(), err)
			}

			if _, err := s.db.Exec(string(content)); err != nil {
				return fmt.Errorf("failed to execute migration %s: %v", file.Name(), err)
			}
		}
	}

	return nil
}
