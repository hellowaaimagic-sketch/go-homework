// server.go 实现"数据库服务器"侧：校验 token、解码请求并执行本地 SQLite 的
// query/exec，再把结果编码成帧返回；由 dbsrv/main.go 为每个 TCP 连接调用 HandleConn。
package cloudsqlite

import (
	"database/sql"
	"encoding/json"
	"net"
)

// HandleConn 在"数据库服务器"上处理一个客户端连接
func HandleConn(conn net.Conn, db *sql.DB, token string) {
	defer conn.Close()
	for {
		buf, err := readFrame(conn)
		if err != nil {
			return
		}
		var req request
		if err := json.Unmarshal(buf, &req); err != nil {
			_ = writeFrame(conn, mustJSON(response{Error: err.Error()}))
			return
		}
		if token != "" && req.Token != token {
			_ = writeFrame(conn, mustJSON(response{Error: "unauthorized"}))
			return
		}
		res := serveRequest(db, req)
		if err := writeFrame(conn, mustJSON(res)); err != nil {
			return
		}
	}
}

func serveRequest(db *sql.DB, req request) response {
	args := make([]interface{}, len(req.Args))
	for i, a := range req.Args {
		v, err := decodeValue(a)
		if err != nil {
			return response{Error: err.Error()}
		}
		args[i] = v
	}

	if req.Mode == "query" {
		rows, err := db.Query(req.SQL, args...)
		if err != nil {
			return response{Error: err.Error()}
		}
		defer rows.Close()
		cols, err := rows.Columns()
		if err != nil {
			return response{Error: err.Error()}
		}
		res := response{Columns: cols}
		for rows.Next() {
			raw := make([]interface{}, len(cols))
			ptrs := make([]interface{}, len(cols))
			for i := range raw {
				ptrs[i] = &raw[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return response{Error: err.Error()}
			}
			row := make([]value, len(cols))
			for i, v := range raw {
				ev, err := encodeValue(v)
				if err != nil {
					return response{Error: err.Error()}
				}
				row[i] = ev
			}
			res.Rows = append(res.Rows, row)
		}
		if err := rows.Err(); err != nil {
			return response{Error: err.Error()}
		}
		return res
	}

	r, err := db.Exec(req.SQL, args...)
	if err != nil {
		return response{Error: err.Error()}
	}
	res := response{}
	if res.RowsAffected, err = r.RowsAffected(); err != nil {
		return response{Error: err.Error()}
	}
	if res.LastInsertID, err = r.LastInsertId(); err != nil {
		return response{Error: err.Error()}
	}
	return res
}

func mustJSON(v response) []byte {
	b, _ := json.Marshal(v)
	return b
}
