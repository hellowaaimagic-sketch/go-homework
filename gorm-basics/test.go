package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/gorm"

	"gorm-basics/cloudsqlite"
)

type User struct {
	ID   uint
	Name string
}

func main() {
	if err := cloudsqlite.LoadEnv(); err != nil {
		log.Fatal("failed to load .env: ", err)
	}
	// 连接"云端"数据库的 DSN，实际由本地 dbsrv 模拟
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN 未设置：请检查 gorm-basics/.env，并确保先运行 go run ./dbsrv")
	}
	db, err := gorm.Open(cloudsqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	if err := db.AutoMigrate(&User{}); err != nil {
		panic(err)
	}
	if err := db.Create(&User{Name: "Alice"}).Error; err != nil {
		panic(err)
	}
	fmt.Println("connected and migrated")
}
