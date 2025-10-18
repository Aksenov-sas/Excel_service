package versioning

import (
	"excel-processor/internal/models"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type DiffCalculator struct {
	db *sqlx.DB
}

func NewDiffCalculator(db *sqlx.DB) *DiffCalculator {
	return &DiffCalculator{db: db}
}

func (d *DiffCalculator) CalculateTableDiff(tableName string, oldVersion, newVersion int) ([]models.VersionChange, error) {
	var changes []models.VersionChange

	// Получаем изменения между версиями
	query := `
		WITH old_data AS (
			SELECT * FROM excel_data 
			WHERE table_name = $1 AND version = $2
		),
		new_data AS (
			SELECT * FROM excel_data 
			WHERE table_name = $1 AND version = $3
		)
		SELECT 
			'UPDATE' as operation,
			od.row_data as old_data,
			nd.row_data as new_data,
			od.id as row_id
		FROM old_data od
		INNER JOIN new_data nd ON od.id = nd.id
		WHERE od.row_data != nd.row_data
		
		UNION ALL
		
		SELECT 
			'INSERT' as operation,
			NULL as old_data,
			nd.row_data as new_data,
			nd.id as row_id
		FROM new_data nd
		LEFT JOIN old_data od ON nd.id = od.id
		WHERE od.id IS NULL
		
		UNION ALL
		
		SELECT 
			'DELETE' as operation,
			od.row_data as old_data,
			NULL as new_data,
			od.id as row_id
		FROM old_data od
		LEFT JOIN new_data nd ON od.id = nd.id
		WHERE nd.id IS NULL
	`

	rows, err := d.db.Queryx(query, tableName, oldVersion, newVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate diff: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var change models.VersionChange
		var oldData, newData []byte

		if err := rows.Scan(&change.Operation, &oldData, &newData, &change.RowID); err != nil {
			return nil, err
		}

		change.TableName = tableName
		changes = append(changes, change)
	}

	return changes, nil
}

func (d *DiffCalculator) GenerateDiffSummary(changes []models.VersionChange) string {
	summary := strings.Builder{}
	summary.WriteString("Changes Summary:\n")

	operations := make(map[string]int)
	tables := make(map[string]int)

	for _, change := range changes {
		operations[change.Operation]++
		tables[change.TableName]++
	}

	for op, count := range operations {
		summary.WriteString(fmt.Sprintf("  %s: %d\n", op, count))
	}

	summary.WriteString("Affected Tables:\n")
	for table, count := range tables {
		summary.WriteString(fmt.Sprintf("  %s: %d changes\n", table, count))
	}

	return summary.String()
}
