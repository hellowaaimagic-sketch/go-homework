#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

usage() {
  cat <<'EOF'
用法：
  DB_DSN=/var/lib/blog/app.db ./scripts/migrate.sh [up|down]
  ./scripts/migrate.sh build [输出路径]

up（默认）/ down 在 DB_DSN 指向的库上执行迁移或回滚；
迁移前会为已存在的本地 SQLite 文件留一份带时间戳的备份。
build 交叉编译 linux/amd64 迁移二进制，供上传到服务器执行。
EOF
}

db_file_from_dsn() {
  local dsn="${1%%\?*}"
  dsn="${dsn#file:}"
  case "$dsn" in
    :memory:*|*mode=memory*) return 0 ;;
  esac
  printf '%s' "$dsn"
}

cmd="${1:-up}"
case "$cmd" in
  build)
    out="${2:-dist/migrate}"
    mkdir -p "$(dirname "$out")"
    GOOS="${TARGET_OS:-linux}" GOARCH="${TARGET_ARCH:-amd64}" go build -o "$out" ./cmd/migrate
    echo "built $out"
    exit 0
    ;;
  -h|--help|help)
    usage
    exit 0
    ;;
  up|down) ;;
  *)
    echo "未知命令: $cmd" >&2
    usage >&2
    exit 1
    ;;
esac

if [[ -z "${DB_DSN:-}" ]]; then
  echo "DB_DSN is required" >&2
  usage >&2
  exit 1
fi

db_file="$(db_file_from_dsn "$DB_DSN")"
if [[ -n "$db_file" && -f "$db_file" ]]; then
  backup="${db_file}.bak.$(date +%Y%m%d%H%M%S)"
  if [[ -e "$backup" ]]; then
    backup="$(mktemp "${backup}.XXXXXX")"
  fi
  cp "$db_file" "$backup"
  echo "backup: $backup"
fi

if [[ -x ./migrate ]]; then
  ./migrate "$cmd"
else
  go run ./cmd/migrate "$cmd"
fi
