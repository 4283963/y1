package main

import (
	"bee-service/internal/config"
	"bee-service/internal/handler"
	"bee-service/internal/middleware"
	"bee-service/internal/model"
	"bee-service/internal/repository"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}
	log.Println("MySQL 连接成功")

	if err := db.AutoMigrate(&model.HiveData{}, &model.HoneyLog{}); err != nil {
		log.Fatalf("自动迁移失败: %v", err)
	}
	log.Println("数据库迁移完成")

	repo := repository.NewHiveRepository(db)
	hiveHandler := handler.NewHiveHandler(repo)

	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api")
	{
		api.POST("/hive-data", hiveHandler.ReceiveData)
		api.GET("/hive-data/latest", hiveHandler.GetLatest)
		api.GET("/hive-data/:hive_id/history", hiveHandler.GetHistory)
		api.POST("/hive-data/extract-honey", hiveHandler.ExtractHoney)
	}

	log.Printf("bee-service 启动，监听端口 :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
