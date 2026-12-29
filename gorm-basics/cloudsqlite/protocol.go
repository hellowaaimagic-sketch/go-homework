package cloudsqlite

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"time"

	"database/sql"
)

// value 带类型的 JSON 值，避免整数、浮点、字节串在网络传输中丢失类型
type value struct {
	Type  string      `json:"t"`
	Value interface{} `json:"v,omitempty"`
}

type request struct {
	Token string  `json:"token"`
	Mode  string  `json:"mode"` // "exec" 或 "query"
	SQL   string  `json:"sql"`
	Args  []value `json:"args"`
}

type response struct {
	Columns      []string  `json:"columns,omitempty"`
	Rows         [][]value `json:"rows,omitempty"`
	RowsAffected int64     `json:"rows_affected,omitempty"`
	LastInsertID int64     `json:"last_insert_id,omitempty"`
	Error        string    `json:"error,omitempty"`
}

// ParseDSN 解析 cloudsqlite://token@host:port/dbname
func ParseDSN(dsn string) (addr, token string, err error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", "", err
	}
	if u.Scheme != "cloudsqlite" || u.Host == "" {
		return "", "", fmt.Errorf("invalid dsn: %s", dsn)
	}
	if u.User != nil {
		token = u.User.Username()
	}
	return u.Host, token, nil
}

func encodeValue(v interface{}) (value, error) {
	switch x := v.(type) {
	case nil:
		return value{Type: "null"}, nil
	case int64:
		return value{Type: "int", Value: strconv.FormatInt(x, 10)}, nil
	case float64:
		return value{Type: "float", Value: x}, nil
	case bool:
		return value{Type: "bool", Value: x}, nil
	case string:
		return value{Type: "string", Value: x}, nil
	case []byte:
		return value{Type: "bytes", Value: base64.StdEncoding.EncodeToString(x)}, nil
	case time.Time:
		return value{Type: "time", Value: x.Format(time.RFC3339Nano)}, nil
	default:
		return value{}, fmt.Errorf("unsupported value type %T", v)
	}
}

func decodeValue(v value) (interface{}, error) {
	switch v.Type {
	case "null":
		return nil, nil
	case "int":
		s, _ := v.Value.(string)
		return strconv.ParseInt(s, 10, 64)
	case "float":
		f, _ := v.Value.(float64)
		return f, nil
	case "bool":
		b, _ := v.Value.(bool)
		return b, nil
	case "string":
		s, _ := v.Value.(string)
		return s, nil
	case "bytes":
		s, _ := v.Value.(string)
		return base64.StdEncoding.DecodeString(s)
	case "time":
		s, _ := v.Value.(string)
		return time.Parse(time.RFC3339Nano, s)
	default:
		return nil, fmt.Errorf("unknown value type %q", v.Type)
	}
}

func writeFrame(w io.Writer, data []byte) error {
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(data)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err := w.Write(data)
	return err
}

func readFrame(r io.Reader) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > 16<<20 {
		return nil, fmt.Errorf("frame too large: %d", n)
	}
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

func roundTrip(conn net.Conn, req request) (response, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return response{}, err
	}
	if err := writeFrame(conn, data); err != nil {
		return response{}, err
	}
	buf, err := readFrame(conn)
	if err != nil {
		return response{}, err
	}
	var res response
	if err := json.Unmarshal(buf, &res); err != nil {
		return response{}, err
	}
	if res.Error != "" {
		return res, fmt.Errorf("%s", res.Error)
	}
	return res, nil
}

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
