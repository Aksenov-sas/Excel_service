package handlers

import (
	"excel-processor/internal/models"
	"excel-processor/internal/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type VersionHandler struct {
	versionService *service.VersionService
}

func NewVersionHandler(versionService *service.VersionService) *VersionHandler {
	return &VersionHandler{versionService: versionService}
}

type CommitRequest struct {
	Message string                   `json:"message" binding:"required"`
	Author  string                   `json:"author" binding:"required"`
	Changes []models.VersionChange   `json:"changes" binding:"required"`
	Deps    []models.TableDependency `json:"deps"`
}

type RollbackRequest struct {
	CommitHash string `json:"commit_hash" binding:"required"`
}

type SyncRequest struct {
	SourceTable string `json:"source_table" binding:"required"`
	SourceField string `json:"source_field" binding:"required"`
	TargetTable string `json:"target_table" binding:"required"`
	TargetField string `json:"target_field" binding:"required"`
}

func (h *VersionHandler) CommitChanges(c *gin.Context) {
	var req CommitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	commitHash, err := h.versionService.CommitChanges(req.Message, req.Author, req.Changes, req.Deps)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"commit_hash": commitHash,
		"message":     "Changes committed successfully",
	})
}

func (h *VersionHandler) GetHistory(c *gin.Context) {
	limit := c.DefaultQuery("limit", "50")
	var limitInt int
	fmt.Sscanf(limit, "%d", &limitInt)

	history, err := h.versionService.GetCommitHistory(limitInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"history": history})
}

func (h *VersionHandler) Rollback(c *gin.Context) {
	var req RollbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.versionService.RollbackToCommit(req.CommitHash); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Rollback completed successfully"})
}

func (h *VersionHandler) SyncTables(c *gin.Context) {
	var req SyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.versionService.SyncDependentTables(
		req.SourceTable, req.SourceField, req.TargetTable, req.TargetField); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tables synchronized successfully"})
}

func (h *VersionHandler) GetDiff(c *gin.Context) {
	commit1 := c.Query("commit1")
	commit2 := c.Query("commit2")

	if commit1 == "" || commit2 == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Both commit1 and commit2 parameters are required"})
		return
	}

	diff, err := h.versionService.GetDiff(commit1, commit2)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"diff": diff})
}
