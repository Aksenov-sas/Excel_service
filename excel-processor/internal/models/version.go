package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

type VersionCommit struct {
	ID         string            `json:"id" db:"id"`
	Message    string            `json:"message" db:"message"`
	Author     string            `json:"author" db:"author"`
	Timestamp  time.Time         `json:"timestamp" db:"timestamp"`
	ParentHash *string           `json:"parent_hash,omitempty" db:"parent_hash"`
	Changes    VersionChanges    `json:"changes" db:"changes"`
	TableDeps  TableDependencies `json:"table_deps" db:"table_deps"`
}

type VersionChange struct {
	TableName string      `json:"table_name" db:"table_name"`
	Operation string      `json:"operation" db:"operation"` // INSERT, UPDATE, DELETE
	OldData   interface{} `json:"old_data,omitempty" db:"old_data"`
	NewData   interface{} `json:"new_data,omitempty" db:"new_data"`
	RowID     int         `json:"row_id" db:"row_id"`
}

type VersionChanges []VersionChange

func (vc *VersionChanges) Scan(value interface{}) error {
	if value == nil {
		*vc = VersionChanges{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, vc)
}

func (vc VersionChanges) Value() (driver.Value, error) {
	return json.Marshal(vc)
}

type TableDependency struct {
	SourceTable string `json:"source_table" db:"source_table"`
	SourceField string `json:"source_field" db:"source_field"`
	TargetTable string `json:"target_table" db:"target_table"`
	TargetField string `json:"target_field" db:"target_field"`
}

type TableDependencies []TableDependency

func (td *TableDependencies) Scan(value interface{}) error {
	if value == nil {
		*td = TableDependencies{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, td)
}

func (td TableDependencies) Value() (driver.Value, error) {
	return json.Marshal(td)
}

type VersionDiff struct {
	CommitHash string    `json:"commit_hash" db:"commit_hash"`
	TableName  string    `json:"table_name" db:"table_name"`
	Changes    []string  `json:"changes" db:"changes"`
	Timestamp  time.Time `json:"timestamp" db:"timestamp"`
}
