package blog

import (
	"context"
	"embed"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type migration struct {
	version string
	name    string
	up      string
	down    string
}

// OpenDB 打开 SQLite 并强制启用外键与忙等待；单连接避免多连接看到不同的内存库或触发 SQLITE_BUSY。
func OpenDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(withSQLitePragmas(dsn)), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetConnMaxLifetime(time.Hour)
	return db, nil
}

func withSQLitePragmas(dsn string) string {
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		return dsn + sep + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	q := u.Query()
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()
	return u.String()
}

func Migrate(db *gorm.DB) error {
	return MigrateContext(context.Background(), db)
}

// MigrateContext 按版本号顺序执行尚未应用的 SQL 迁移，已应用的版本不会重复执行。
func MigrateContext(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`).Error; err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	var applied []string
	if err := db.Table("schema_migrations").Order("version").Pluck("version", &applied).Error; err != nil {
		return fmt.Errorf("list applied migrations: %w", err)
	}
	done := make(map[string]bool, len(applied))
	for _, v := range applied {
		done[v] = true
	}
	for _, m := range migrations {
		if done[m.version] {
			continue
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := execSQL(tx, m.up); err != nil {
				return fmt.Errorf("apply migration %s: %w", m.version, err)
			}
			return tx.Exec("INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)",
				m.version, time.Now()).Error
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Rollback 回滚最近一个已应用的迁移版本，便于本地重置与生产紧急回退。
func Rollback(db *gorm.DB) error {
	return RollbackContext(context.Background(), db)
}

func RollbackContext(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	var version string
	err := db.Table("schema_migrations").Order("version DESC").Limit(1).Pluck("version", &version).Error
	if err != nil {
		return fmt.Errorf("list latest migration: %w", err)
	}
	if version == "" {
		return nil
	}
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}
	var target *migration
	for i := range migrations {
		if migrations[i].version == version {
			target = &migrations[i]
			break
		}
	}
	if target == nil || target.down == "" {
		return fmt.Errorf("migration %s has no down script", version)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := execSQL(tx, target.down); err != nil {
			return fmt.Errorf("rollback migration %s: %w", version, err)
		}
		return tx.Exec("DELETE FROM schema_migrations WHERE version = ?", version).Error
	})
}

func loadMigrations() ([]migration, error) {
	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	byVersion := make(map[string]*migration)
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		base := strings.TrimSuffix(name, ".sql")
		isDown := strings.HasSuffix(base, ".down")
		version := strings.SplitN(base, "_", 2)[0]
		m := byVersion[version]
		if m == nil {
			m = &migration{version: version, name: base}
			byVersion[version] = m
		}
		content, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", name, err)
		}
		if isDown {
			m.down = string(content)
		} else {
			m.up = string(content)
		}
	}
	result := make([]migration, 0, len(byVersion))
	for _, m := range byVersion {
		if m.up == "" {
			return nil, fmt.Errorf("migration %s has no up script", m.version)
		}
		result = append(result, *m)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].version < result[j].version })
	return result, nil
}

func execSQL(tx *gorm.DB, script string) error {
	for _, stmt := range strings.Split(script, ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if err := tx.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}
