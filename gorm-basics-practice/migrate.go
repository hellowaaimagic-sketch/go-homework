package blog

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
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
	version      string
	name         string
	up           string
	down         string
	upChecksum   string
	downChecksum string
}

// PoolOptions 供生产文件库调优连接池与 WAL；零值由 OpenDBWithOptions 填默认值。
type PoolOptions struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	WAL             bool
}

// OpenDB 打开 SQLite 并强制启用外键与忙等待；单连接避免多连接看到不同的内存库或触发 SQLITE_BUSY。
func OpenDB(dsn string) (*gorm.DB, error) {
	return OpenDBWithOptions(dsn, PoolOptions{
		MaxOpenConns:    1,
		MaxIdleConns:    1,
		ConnMaxLifetime: time.Hour,
	})
}

// OpenDBWithOptions 在 OpenDB 的基础上允许生产文件库开启 WAL 并调整连接池。
func OpenDBWithOptions(dsn string, opts PoolOptions) (*gorm.DB, error) {
	if opts.MaxOpenConns <= 0 {
		opts.MaxOpenConns = 1
	}
	if opts.MaxIdleConns <= 0 {
		opts.MaxIdleConns = opts.MaxOpenConns
	}
	if opts.MaxIdleConns > opts.MaxOpenConns {
		opts.MaxIdleConns = opts.MaxOpenConns
	}
	if opts.ConnMaxLifetime == 0 {
		opts.ConnMaxLifetime = time.Hour
	}
	db, err := gorm.Open(sqlite.Open(withSQLitePragmas(dsn, opts.WAL)), &gorm.Config{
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
	sqlDB.SetMaxOpenConns(opts.MaxOpenConns)
	sqlDB.SetMaxIdleConns(opts.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(opts.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(opts.ConnMaxIdleTime)
	return db, nil
}

func withSQLitePragmas(dsn string, wal bool) string {
	pragmas := []string{"foreign_keys(1)", "busy_timeout(5000)", "temp_store(MEMORY)"}
	if wal && !isMemoryDSN(dsn) {
		pragmas = append(pragmas, "journal_mode(WAL)", "synchronous(NORMAL)")
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		parts := make([]string, 0, len(pragmas))
		for _, p := range pragmas {
			parts = append(parts, "_pragma="+p)
		}
		return dsn + sep + strings.Join(parts, "&")
	}
	q := u.Query()
	for _, p := range pragmas {
		q.Add("_pragma", p)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func isMemoryDSN(dsn string) bool {
	return strings.Contains(dsn, ":memory:") || strings.Contains(dsn, "mode=memory")
}

// withImmediateTx 用 BEGIN IMMEDIATE 在进程间抢 SQLite 写锁，保证迁移的原子性与互斥。
func withImmediateTx(ctx context.Context, db *gorm.DB, fn func(conn *sql.Conn) error) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql db: %w", err)
	}
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return fmt.Errorf("begin immediate: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	if err := fn(conn); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	committed = true
	return nil
}

func Migrate(db *gorm.DB) error {
	return MigrateContext(context.Background(), db)
}

// MigrateContext 按版本号顺序在单个写锁事务内执行尚未应用的 SQL 迁移，并记录校验和。
func MigrateContext(ctx context.Context, db *gorm.DB) error {
	return withImmediateTx(ctx, db.WithContext(ctx), func(conn *sql.Conn) error {
		if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME NOT NULL
		)`); err != nil {
			return fmt.Errorf("create schema_migrations: %w", err)
		}
		migrations, err := loadMigrations()
		if err != nil {
			return err
		}
		applied, checksums, err := readAppliedVersions(ctx, conn)
		if err != nil {
			return err
		}
		done := make(map[string]bool, len(applied))
		for _, v := range applied {
			done[v] = true
		}
		for _, m := range migrations {
			if !done[m.version] {
				continue
			}
			if want := checksums[m.version]; want != "" && want != m.upChecksum {
				return fmt.Errorf("migration %s checksum mismatch: applied %s, embedded %s", m.version, want, m.upChecksum)
			}
		}
		for _, m := range migrations {
			if done[m.version] {
				continue
			}
			if err := execSQL(ctx, conn, m.up); err != nil {
				return fmt.Errorf("apply migration %s: %w", m.version, err)
			}
			// checksum 列由 003 引入；应用 003 后该列才存在，此后版本记录并校验 checksum。
			hasChecksum, err := schemaHasChecksum(ctx, conn)
			if err != nil {
				return err
			}
			if hasChecksum {
				_, err = conn.ExecContext(ctx,
					"INSERT INTO schema_migrations (version, applied_at, checksum) VALUES (?, ?, ?)",
					m.version, time.Now(), m.upChecksum)
			} else {
				_, err = conn.ExecContext(ctx,
					"INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)",
					m.version, time.Now())
			}
			if err != nil {
				return fmt.Errorf("record migration %s: %w", m.version, err)
			}
		}
		return nil
	})
}

// Rollback 回滚最近一个已应用的迁移版本，便于本地重置与生产紧急回退。
func Rollback(db *gorm.DB) error {
	return RollbackContext(context.Background(), db)
}

func RollbackContext(ctx context.Context, db *gorm.DB) error {
	return withImmediateTx(ctx, db.WithContext(ctx), func(conn *sql.Conn) error {
		applied, checksums, err := readAppliedVersions(ctx, conn)
		if err != nil {
			return err
		}
		if len(applied) == 0 {
			return nil
		}
		version := applied[len(applied)-1]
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
		if target == nil {
			return fmt.Errorf("applied migration %s is missing from embedded files", version)
		}
		if want := checksums[version]; want != "" && want != target.upChecksum {
			return fmt.Errorf("migration %s checksum mismatch: applied %s, embedded %s", version, want, target.upChecksum)
		}
		if target.down == "" {
			return fmt.Errorf("migration %s has no down script", version)
		}
		if err := execSQL(ctx, conn, target.down); err != nil {
			return fmt.Errorf("rollback migration %s: %w", version, err)
		}
		if _, err := conn.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version = ?", version); err != nil {
			return fmt.Errorf("delete migration record %s: %w", version, err)
		}
		return nil
	})
}

func schemaHasChecksum(ctx context.Context, conn *sql.Conn) (bool, error) {
	info, err := conn.QueryContext(ctx, "PRAGMA table_info(schema_migrations)")
	if err != nil {
		return false, fmt.Errorf("inspect schema_migrations: %w", err)
	}
	defer info.Close()
	for info.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := info.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return false, fmt.Errorf("scan schema_migrations info: %w", err)
		}
		if name == "checksum" {
			return true, info.Close()
		}
	}
	return false, info.Err()
}

func readAppliedVersions(ctx context.Context, conn *sql.Conn) ([]string, map[string]string, error) {
	hasChecksum, err := schemaHasChecksum(ctx, conn)
	if err != nil {
		return nil, nil, err
	}
	query := "SELECT version FROM schema_migrations ORDER BY version"
	if hasChecksum {
		query = "SELECT version, checksum FROM schema_migrations ORDER BY version"
	}
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("list applied migrations: %w", err)
	}
	defer rows.Close()
	var versions []string
	checksums := make(map[string]string)
	for rows.Next() {
		var version string
		if hasChecksum {
			var sum sql.NullString
			if err := rows.Scan(&version, &sum); err != nil {
				return nil, nil, fmt.Errorf("scan applied migration: %w", err)
			}
			checksums[version] = sum.String
		} else if err := rows.Scan(&version); err != nil {
			return nil, nil, fmt.Errorf("scan applied migration: %w", err)
		}
		versions = append(versions, version)
	}
	return versions, checksums, rows.Err()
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
		sum := sha256.Sum256(content)
		checksum := hex.EncodeToString(sum[:])
		if isDown {
			m.down = string(content)
			m.downChecksum = checksum
		} else {
			m.up = string(content)
			m.upChecksum = checksum
		}
	}
	result := make([]migration, 0, len(byVersion))
	for _, m := range byVersion {
		if m.up == "" {
			return nil, fmt.Errorf("migration %s has no up script", m.version)
		}
		if m.down == "" {
			return nil, fmt.Errorf("migration %s has no down script", m.version)
		}
		result = append(result, *m)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].version < result[j].version })
	return result, nil
}

func execSQL(ctx context.Context, conn *sql.Conn, script string) error {
	for _, stmt := range splitSQLStatements(script) {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// splitSQLStatements 按顶层分号拆分迁移脚本，保留字符串字面量、注释和 BEGIN...END 块内的分号。
func splitSQLStatements(script string) []string {
	var stmts []string
	var buf strings.Builder
	var inSingle, inDouble, inBacktick, inBracket, inLineComment, inBlockComment, inTriggerBody bool
	var caseDepth int

	flush := func() {
		if s := strings.TrimSpace(buf.String()); s != "" {
			stmts = append(stmts, s)
		}
		buf.Reset()
	}

	for i := 0; i < len(script); i++ {
		c := script[i]
		next := byte(0)
		if i+1 < len(script) {
			next = script[i+1]
		}
		switch {
		case inLineComment:
			buf.WriteByte(c)
			if c == '\n' {
				inLineComment = false
			}
		case inBlockComment:
			buf.WriteByte(c)
			if c == '*' && next == '/' {
				buf.WriteByte(next)
				i++
				inBlockComment = false
			}
		case inSingle:
			buf.WriteByte(c)
			if c == '\'' {
				if next == '\'' {
					buf.WriteByte(next)
					i++
				} else {
					inSingle = false
				}
			}
		case inDouble:
			buf.WriteByte(c)
			if c == '"' {
				if next == '"' {
					buf.WriteByte(next)
					i++
				} else {
					inDouble = false
				}
			}
		case inBacktick:
			buf.WriteByte(c)
			if c == '`' {
				inBacktick = false
			}
		case inBracket:
			buf.WriteByte(c)
			if c == ']' {
				inBracket = false
			}
		default:
			switch {
			case c == '-' && next == '-':
				inLineComment = true
				buf.WriteString("--")
				i++
			case c == '/' && next == '*':
				inBlockComment = true
				buf.WriteString("/*")
				i++
			case c == '\'':
				inSingle = true
				buf.WriteByte(c)
			case c == '"':
				inDouble = true
				buf.WriteByte(c)
			case c == '`':
				inBacktick = true
				buf.WriteByte(c)
			case c == '[':
				inBracket = true
				buf.WriteByte(c)
			case c == ';':
				if inTriggerBody {
					buf.WriteByte(c)
				} else {
					flush()
				}
			default:
				if matchWord(script, i, "BEGIN") && strings.Contains(strings.ToUpper(buf.String()), "TRIGGER") {
					inTriggerBody = true
				} else if inTriggerBody && matchWord(script, i, "CASE") {
					caseDepth++
				} else if inTriggerBody && matchWord(script, i, "END") {
					if caseDepth > 0 {
						caseDepth--
					} else {
						inTriggerBody = false
					}
				}
				buf.WriteByte(c)
			}
		}
	}
	flush()
	return stmts
}

func matchWord(s string, i int, word string) bool {
	if i+len(word) > len(s) || !strings.EqualFold(s[i:i+len(word)], word) {
		return false
	}
	if i > 0 && isWordChar(s[i-1]) {
		return false
	}
	return i+len(word) >= len(s) || !isWordChar(s[i+len(word)])
}

func isWordChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}
