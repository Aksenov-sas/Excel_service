package versioning

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"excel-processor/internal/models"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

type GitLikeVersionSystem struct {
	db *sqlx.DB
}

func NewGitLikeVersionSystem(db *sqlx.DB) *GitLikeVersionSystem {
	return &GitLikeVersionSystem{db: db}
}

func (g *GitLikeVersionSystem) GenerateCommitHash(message, author string, changes models.VersionChanges) string {
	timestamp := time.Now().UnixNano()
	data := fmt.Sprintf("%s-%s-%v-%v", message, author, timestamp, changes)

	hash := sha1.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (g *GitLikeVersionSystem) CommitChanges(message, author string, changes models.VersionChanges, deps models.TableDependencies) (string, error) {
	commitHash := g.GenerateCommitHash(message, author, changes)

	commit := models.VersionCommit{
		ID:        commitHash,
		Message:   message,
		Author:    author,
		Timestamp: time.Now(),
		Changes:   changes,
		TableDeps: deps,
	}

	// Получаем родительский хэш (последний коммит)
	var parentHash *string
	var lastHash string
	err := g.db.Get(&lastHash, "SELECT id FROM version_commits ORDER BY timestamp DESC LIMIT 1")
	if err == nil {
		parentHash = &lastHash
	}
	commit.ParentHash = parentHash

	// Сохраняем коммит
	_, err = g.db.NamedExec(`
		INSERT INTO version_commits (id, message, author, timestamp, parent_hash, changes, table_deps)
		VALUES (:id, :message, :author, :timestamp, :parent_hash, :changes, :table_deps)
	`, commit)

	if err != nil {
		return "", fmt.Errorf("failed to commit changes: %v", err)
	}

	// Обновляем версию данных в таблицах
	for _, change := range changes {
		_, err = g.db.Exec(`
			UPDATE excel_data 
			SET version = version + 1, updated_at = $1
			WHERE table_name = $2 AND id = $3
		`, time.Now(), change.TableName, change.RowID)

		if err != nil {
			return "", fmt.Errorf("failed to update data version: %v", err)
		}
	}

	return commitHash, nil
}

func (g *GitLikeVersionSystem) GetCommitHistory(limit int) ([]models.VersionCommit, error) {
	var commits []models.VersionCommit

	query := "SELECT * FROM version_commits ORDER BY timestamp DESC"
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}

	err := g.db.Select(&commits, query)
	return commits, err
}

func (g *GitLikeVersionSystem) RollbackToCommit(commitHash string) error {
	// Находим коммит для отката
	var commit models.VersionCommit
	err := g.db.Get(&commit, "SELECT * FROM version_commits WHERE id = $1", commitHash)
	if err != nil {
		return fmt.Errorf("commit not found: %v", err)
	}

	// Откатываем изменения в обратном порядке
	for i := len(commit.Changes) - 1; i >= 0; i-- {
		change := commit.Changes[i]

		switch change.Operation {
		case "INSERT":
			// Удаляем вставленные данные
			_, err = g.db.Exec("DELETE FROM excel_data WHERE table_name = $1 AND id = $2",
				change.TableName, change.RowID)
		case "UPDATE":
			// Восстанавливаем старые данные
			oldDataJSON, _ := json.Marshal(change.OldData)
			_, err = g.db.Exec(`
				UPDATE excel_data 
				SET row_data = $1, version = version - 1, updated_at = $2
				WHERE table_name = $3 AND id = $4
			`, oldDataJSON, time.Now(), change.TableName, change.RowID)
		case "DELETE":
			// Восстанавливаем удаленные данные
			oldDataJSON, _ := json.Marshal(change.OldData)
			_, err = g.db.Exec(`
				INSERT INTO excel_data (table_name, row_data, version, created_at, updated_at)
				VALUES ($1, $2, (SELECT COALESCE(MAX(version), 0) FROM excel_data WHERE table_name = $1), $3, $3)
			`, change.TableName, oldDataJSON, time.Now())
		}

		if err != nil {
			return fmt.Errorf("failed to rollback change: %v", err)
		}
	}

	return nil
}

func (g *GitLikeVersionSystem) SyncDependentTables(sourceTable string, sourceField string, targetTable string, targetField string) error {
	// Находим зависимости между таблицами и синхронизируем данные
	query := `
		UPDATE excel_data AS target
		SET row_data = jsonb_set(
			row_data,
			{$2},
			(SELECT row_data->$3 FROM excel_data AS source 
			 WHERE source.table_name = $4 AND source.id = (target.row_data->>$5)::int)
		)
		WHERE target.table_name = $1
		AND target.row_data->>$2 IS NOT NULL
	`

	_, err := g.db.Exec(query, targetTable, targetField, sourceField, sourceTable, "id")
	return err
}

func (g *GitLikeVersionSystem) GetDiff(commitHash1, commitHash2 string) ([]models.VersionDiff, error) {
	var diffs []models.VersionDiff

	query := `
		WITH commit1 AS (SELECT * FROM version_commits WHERE id = $1),
		     commit2 AS (SELECT * FROM version_commits WHERE id = $2)
		SELECT 
			c1.id as commit_hash,
			c.change->>'table_name' as table_name,
			ARRAY_AGG(c.change->>'operation') as changes,
			c1.timestamp
		FROM version_commits c1
		CROSS JOIN LATERAL jsonb_array_elements(c1.changes) AS c(change)
		WHERE c1.id = $1 OR c1.id = $2
		GROUP BY c1.id, c.change->>'table_name', c1.timestamp
	`

	err := g.db.Select(&diffs, query, commitHash1, commitHash2)
	return diffs, err
}
