package versioning

import (
	"excel-processor/internal/models"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type TableSynchronizer struct {
	db *sqlx.DB
}

func NewTableSynchronizer(db *sqlx.DB) *TableSynchronizer {
	return &TableSynchronizer{db: db}
}

func (s *TableSynchronizer) SyncTables(dependencies []models.TableDependency) error {
	for _, dep := range dependencies {
		if err := s.syncDependency(dep); err != nil {
			return fmt.Errorf("failed to sync %s.%s -> %s.%s: %v",
				dep.SourceTable, dep.SourceField,
				dep.TargetTable, dep.TargetField, err)
		}
	}
	return nil
}

func (s *TableSynchronizer) syncDependency(dep models.TableDependency) error {
	// Обновляем данные в целевой таблице на основе исходной
	query := fmt.Sprintf(`
		UPDATE %s AS target
		SET row_data = jsonb_set(
			row_data,
			'{%s}',
			(SELECT row_data->$1 FROM %s AS source 
			 WHERE source.id = (target.row_data->>$2)::int)
		)
		WHERE target.row_data->>$2 IS NOT NULL
		AND EXISTS (
			SELECT 1 FROM %s AS source 
			WHERE source.id = (target.row_data->>$2)::int
		)
	`, dep.TargetTable, dep.TargetField, dep.SourceTable, dep.SourceTable)

	_, err := s.db.Exec(query, dep.SourceField, "id")
	return err
}

func (s *TableSynchronizer) DetectDependencies() ([]models.TableDependency, error) {
	var deps []models.TableDependency

	// Анализируем структуру таблиц для автоматического обнаружения зависимостей
	query := `
		WITH table_columns AS (
			SELECT 
				table_name,
				column_name,
				data_type
			FROM information_schema.columns 
			WHERE table_schema = 'public'
			AND table_name LIKE 'excel_%'
		)
		SELECT DISTINCT
			tc1.table_name as source_table,
			tc1.column_name as source_field,
			tc2.table_name as target_table,
			'id' as target_field
		FROM table_columns tc1
		CROSS JOIN table_columns tc2
		WHERE tc1.column_name = 'id'
		AND tc2.data_type = 'integer'
		AND tc2.column_name != 'id'
		AND tc1.table_name != tc2.table_name
	`

	err := s.db.Select(&deps, query)
	return deps, err
}

func (s *TableSynchronizer) ValidateDependency(dep models.TableDependency) error {
	// Проверяем существование таблиц
	var sourceExists, targetExists bool

	err := s.db.Get(&sourceExists,
		"SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)",
		dep.SourceTable)
	if err != nil {
		return err
	}

	err = s.db.Get(&targetExists,
		"SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)",
		dep.TargetTable)
	if err != nil {
		return err
	}

	if !sourceExists {
		return fmt.Errorf("source table %s does not exist", dep.SourceTable)
	}
	if !targetExists {
		return fmt.Errorf("target table %s does not exist", dep.TargetTable)
	}

	return nil
}
