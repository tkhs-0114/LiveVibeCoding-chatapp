package main

import (
	"log"
	"os"
	"path/filepath"

	"go-api-server/handler"
	"go-api-server/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// initDB はSQLiteへ接続し、マイグレーションと既定データの投入を行う
func initDB() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "chat.db"
	}
	if dir := filepath.Dir(dbPath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatalf("failed to create db directory: %v", err)
		}
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(&model.Room{}, &model.Chat{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// ルームを作成する
	rooms := []model.Room{
		{ID: 1, Name: "メイン"},
		{ID: 2, Name: "ルーム02"},
		{ID: 3, Name: "ルーム03"},
	}
	for _, room := range rooms {
		if err := db.FirstOrCreate(&model.Room{}, model.Room{ID: room.ID}).Updates(room).Error; err != nil {
			log.Fatalf("failed to seed default room: %v", err)
		}
	}

	handler.DB = db
}
