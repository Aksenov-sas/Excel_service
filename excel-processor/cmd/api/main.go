package main

import (
	"excel-processor/internal/config"
	"excel-processor/internal/database"
	"excel-processor/internal/handlers"
	"excel-processor/internal/service"
	"excel-processor/internal/versioning"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Загрузка конфигурации
	cfg := config.LoadConfig()

	// Инициализация БД
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	redisClient := database.NewRedisClient(cfg.Redis)
	defer redisClient.Close()

	// Инициализация сервисов
	versionSystem := versioning.NewGitLikeVersionSystem(db.DB)
	excelService := service.NewExcelService(db.DB, versionSystem)
	migrationService := service.NewMigrationService(db.DB)
	versionService := service.NewVersionService(versionSystem)

	// Применение миграций
	if err := migrationService.Migrate(); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// Инициализация обработчиков
	uploadHandler := handlers.NewUploadHandler(excelService)
	dataHandler := handlers.NewDataHandler(excelService)
	versionHandler := handlers.NewVersionHandler(versionService)

	// Настройка CORS
	router := gin.Default()
	router.Use(corsMiddleware())

	// Группа API для загрузки
	uploadGroup := router.Group("/api/v1")
	{
		uploadGroup.POST("/upload", uploadHandler.HandleUpload)
		uploadGroup.GET("/tables", dataHandler.GetTables)
		uploadGroup.GET("/tables/:table/data", dataHandler.GetTableData)
		uploadGroup.POST("/tables/:table/query", dataHandler.QueryTableData)
		uploadGroup.DELETE("/tables/:table", dataHandler.DeleteTable) // Добавляем endpoint для удаления
		uploadGroup.PUT("/tables/:table/data/:id", dataHandler.UpdateTableRow) // Endpoint для обновления строки
		uploadGroup.POST("/tables/:table/data", dataHandler.AddTableRow) // Endpoint для добавления новой строки
		uploadGroup.DELETE("/tables/:table/data/:id", dataHandler.DeleteTableRow) // Endpoint для удаления строки
	}

	// Группа API для испытаний материалов
	materialTestsGroup := router.Group("/api/v1/material-tests")
	{
		materialTestsGroup.POST("/", dataHandler.SaveMaterialTest)
		materialTestsGroup.GET("/", dataHandler.GetMaterialTests)
	}

	// Группа API для контроля версий
	versionGroup := router.Group("/api/v1/version")
	{
		versionGroup.POST("/commit", versionHandler.CommitChanges)
		versionGroup.GET("/history", versionHandler.GetHistory)
		versionGroup.POST("/rollback", versionHandler.Rollback)
		versionGroup.POST("/sync", versionHandler.SyncTables)
		versionGroup.GET("/diff", versionHandler.GetDiff)
	}
	
	// Группа API для статистики дашборда
	dashboardGroup := router.Group("/api/v1/dashboard")
	{
		dashboardGroup.GET("/stats", func(c *gin.Context) {
			// Получить общую статистику
			tables, err := excelService.GetAllTables()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			
			var totalRows int
			for _, table := range tables {
				totalRows += table.RowCount
			}
			
			c.JSON(http.StatusOK, gin.H{
				"total_projects": len(tables),
				"team_members": 0, // В реальном приложении это будет из базы
				"data_processed": totalRows,
				"processing_time": "2.4s",
				"change": len(tables) > 0,
			})
		})
	}

	log.Printf("Server starting on port %s", cfg.Server.Port)
	log.Fatal(router.Run(":" + cfg.Server.Port))
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "*")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

