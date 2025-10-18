package models

import "time"

type QueryRequest struct {
	Filters   map[string]interface{} `json:"filters"`
	SortBy    string                 `json:"sort_by"`
	SortOrder string                 `json:"sort_order"`
	Page      int                    `json:"page"`
	PageSize  int                    `json:"page_size"`
	Search    string                 `json:"search"`
}

type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	Total      int         `json:"total"`
	TotalPages int         `json:"total_pages"`
}

type DatabaseStats struct {
	TotalTables  int       `json:"total_tables"`
	TotalRows    int       `json:"total_rows"`
	LastUpload   time.Time `json:"last_upload"`
	DatabaseSize string    `json:"database_size"`
}
