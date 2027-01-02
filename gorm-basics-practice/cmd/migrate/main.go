package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	blog "gorm-basics-practice"
)

func main() {
	if err := run(os.Args[1:], os.Getenv("DB_DSN")); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, dsn string) error {
	if dsn == "" {
		return fmt.Errorf("DB_DSN is required")
	}
	db, err := blog.OpenDBWithOptions(dsn, blog.PoolOptions{
		MaxOpenConns: 4,
		WAL:          true,
	})
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if len(args) > 0 && args[0] == "down" {
		return blog.RollbackContext(ctx, db)
	}
	return blog.MigrateContext(ctx, db)
}
