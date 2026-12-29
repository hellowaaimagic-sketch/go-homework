package cloudsqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Open 返回 GORM Dialector，用法和 mysql.Open / postgres.Open 一致
func Open(dsn string) gorm.Dialector {
	return &Dialector{DSN: dsn}
}

// Dialector 复用 sqlite 的 SQL 生成逻辑，但连接走 TCP 到"数据库服务器"
type Dialector struct {
	sqlite.Dialector
	DSN string
}

func (d *Dialector) Name() string { return "cloudsqlite" }

func (d *Dialector) Initialize(db *gorm.DB) error {
	addr, token, err := ParseDSN(d.DSN)
	if err != nil {
		return err
	}
	sqlDB := sql.OpenDB(&connector{addr: addr, token: token})
	sqlDB.SetMaxOpenConns(1)
	d.Conn = sqlDB
	return d.Dialector.Initialize(db)
}

type connector struct {
	addr, token string
}

func (c *connector) Connect(ctx context.Context) (driver.Conn, error) {
	var dialer net.Dialer
	nc, err := dialer.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return nil, err
	}
	return &conn{netConn: nc, token: c.token}, nil
}

func (c *connector) Driver() driver.Driver { return drv{} }

type drv struct{}

func (drv) Open(string) (driver.Conn, error) {
	return nil, errors.New("use cloudsqlite.Open(dsn)")
}

type conn struct {
	netConn net.Conn
	token   string
}

func (c *conn) Prepare(query string) (driver.Stmt, error) {
	return &stmt{c: c, sql: query}, nil
}

func (c *conn) Close() error { return c.netConn.Close() }

func (c *conn) Begin() (driver.Tx, error) {
	if _, err := (&stmt{c: c, sql: "BEGIN"}).Exec(nil); err != nil {
		return nil, err
	}
	return &tx{c: c}, nil
}

type tx struct{ c *conn }

func (t *tx) Commit() error   { _, err := (&stmt{c: t.c, sql: "COMMIT"}).Exec(nil); return err }
func (t *tx) Rollback() error { _, err := (&stmt{c: t.c, sql: "ROLLBACK"}).Exec(nil); return err }

type stmt struct {
	c   *conn
	sql string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }

func (s *stmt) argsToValues(args []driver.Value) ([]value, error) {
	values := make([]value, len(args))
	for i, a := range args {
		v, err := encodeValue(a)
		if err != nil {
			return nil, err
		}
		values[i] = v
	}
	return values, nil
}

func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	values, err := s.argsToValues(args)
	if err != nil {
		return nil, err
	}
	res, err := roundTrip(s.c.netConn, request{
		Token: s.c.token, Mode: "exec", SQL: s.sql, Args: values,
	})
	if err != nil {
		return nil, err
	}
	return result{lastID: res.LastInsertID, affected: res.RowsAffected}, nil
}

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	values, err := s.argsToValues(args)
	if err != nil {
		return nil, err
	}
	res, err := roundTrip(s.c.netConn, request{
		Token: s.c.token, Mode: "query", SQL: s.sql, Args: values,
	})
	if err != nil {
		return nil, err
	}
	data := make([][]driver.Value, len(res.Rows))
	for i, row := range res.Rows {
		data[i] = make([]driver.Value, len(row))
		for j, v := range row {
			dv, err := decodeValue(v)
			if err != nil {
				return nil, err
			}
			data[i][j] = dv
		}
	}
	return &rows{columns: res.Columns, data: data}, nil
}

type result struct{ lastID, affected int64 }

func (r result) LastInsertId() (int64, error) { return r.lastID, nil }
func (r result) RowsAffected() (int64, error) { return r.affected, nil }

type rows struct {
	columns []string
	data    [][]driver.Value
	pos     int
}

func (r *rows) Columns() []string { return r.columns }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.pos >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.pos])
	r.pos++
	return nil
}
