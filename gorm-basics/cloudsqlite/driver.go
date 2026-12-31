// Package cloudsqlite 把 GORM 的 SQLite 方言接到一个 TCP "数据库服务器"上。
//
// 包内这些小写类型都由 database/sql 按接口回调，不是业务代码直接 new 出来的，调用链是：
//
//	gorm.Open(Open(dsn)) -> Dialector.Initialize -> sql.OpenDB(&connector{...})
//	首次查询/exec -> connector.Connect -> &conn（TCP 拨号，token 保存在 conn 里）
//	database/sql 准备语句 -> conn.Prepare -> &stmt -> stmt.Exec/Query（收发 JSON 帧）
//	开启事务 -> conn.Begin -> &tx -> Commit/Rollback（发送 BEGIN/COMMIT/ROLLBACK）
//	Exec 返回 result，Query 返回 rows，由 database/sql 通过 Next/Columns 读取
//
// 它们只需满足 driver.* 接口，外部拿不到也不必拿到具体类型名。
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

// connector 实现 driver.Connector：sql.DB 需要新物理连接时回调 Connect；
// Driver 供 sql.DB.Driver() 查询，不是为了 sql.Register 注册驱动。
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

// drv 实现 driver.Driver，仅为了满足 connector.Driver() 的返回值；
// 刻意让 Open 报错，避免有人绕过 Open(dsn) 直接用 sql.Open 连接。
type drv struct{}

func (drv) Open(string) (driver.Conn, error) {
	return nil, errors.New("use cloudsqlite.Open(dsn)")
}

// conn 实现 driver.Conn：对应一条到服务器的 TCP 连接，token 随每个请求发出。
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

// tx 实现 driver.Tx：GORM 开启事务时由 conn.Begin 创建，只负责发送 COMMIT/ROLLBACK。
type tx struct{ c *conn }

func (t *tx) Commit() error   { _, err := (&stmt{c: t.c, sql: "COMMIT"}).Exec(nil); return err }
func (t *tx) Rollback() error { _, err := (&stmt{c: t.c, sql: "ROLLBACK"}).Exec(nil); return err }

// stmt 实现 driver.Stmt：把 SQL 和参数编码成一帧请求，经 roundTrip 发给服务器。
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

// result 实现 driver.Result：Exec 成功后返回，供 sql.Result 读取自增 ID 和影响行数。
type result struct{ lastID, affected int64 }

func (r result) LastInsertId() (int64, error) { return r.lastID, nil }
func (r result) RowsAffected() (int64, error) { return r.affected, nil }

// rows 实现 driver.Rows：Query 成功后返回，database/sql 通过 Columns/Next 逐行取数据。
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
