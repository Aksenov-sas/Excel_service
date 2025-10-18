package service

import (
	"excel-processor/internal/models"
	"excel-processor/internal/versioning"
)

type VersionService struct {
	versionSystem *versioning.GitLikeVersionSystem
}

func NewVersionService(versionSystem *versioning.GitLikeVersionSystem) *VersionService {
	return &VersionService{
		versionSystem: versionSystem,
	}
}

func (s *VersionService) CommitChanges(message, author string, changes []models.VersionChange, deps []models.TableDependency) (string, error) {
	versionChanges := models.VersionChanges(changes)
	tableDeps := models.TableDependencies(deps)

	return s.versionSystem.CommitChanges(message, author, versionChanges, tableDeps)
}

func (s *VersionService) GetCommitHistory(limit int) ([]models.VersionCommit, error) {
	return s.versionSystem.GetCommitHistory(limit)
}

func (s *VersionService) RollbackToCommit(commitHash string) error {
	return s.versionSystem.RollbackToCommit(commitHash)
}

func (s *VersionService) SyncDependentTables(sourceTable, sourceField, targetTable, targetField string) error {
	return s.versionSystem.SyncDependentTables(sourceTable, sourceField, targetTable, targetField)
}

func (s *VersionService) GetDiff(commitHash1, commitHash2 string) ([]models.VersionDiff, error) {
	return s.versionSystem.GetDiff(commitHash1, commitHash2)
}
