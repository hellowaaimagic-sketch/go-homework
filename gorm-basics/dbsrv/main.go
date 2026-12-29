package main

import (
	"database/sql"
	"log"
	"net"
	"os"

	_ "github.com/mattn/go-sqlite3"

	"gorm-basics/cloudsqlite"
)

// 本地模拟"云端 SQLite 数据库服务器"：监听 TCP 端口，把 SQL 转发给本地 SQLite 文件
func main() {
	if err := cloudsqlite.LoadEnv(); err != nil {
		log.Fatal("failed to load .env: ", err)
	}

	addr := envOr("DB_ADDR", "127.0.0.1:3307")
	dbPath := envOr("DB_PATH", "cloud-server.db")
	token := envOr("DB_TOKEN", "devtoken")

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	log.Printf("cloud sqlite server listening on %s, storage=%s", addr, dbPath)
	for {
		nc, err := ln.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		// 每个客户端连接独立打开一个 SQLite 连接，保证事务绑定在同一条连接上
		db, err := sql.Open("sqlite3", dbPath)
		if err != nil {
			log.Print(err)
			nc.Close()
			continue
		}
		db.SetMaxOpenConns(1)
		if _, err := db.Exec("PRAGMA busy_timeout=5000"); err != nil {
			log.Print(err)
		}
		go cloudsqlite.HandleConn(nc, db, token)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
