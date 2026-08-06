#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

BIN="$ROOT/house-price-bot"
PID_FILE="$ROOT/house-price-bot.pid"
LOG_FILE="$ROOT/house-price-bot.log"

stop_server() {
  if [[ -f "$PID_FILE" ]]; then
    local pid
    pid="$(cat "$PID_FILE" 2>/dev/null || true)"
    if [[ -n "${pid:-}" ]] && kill -0 "$pid" 2>/dev/null; then
      echo "Stopping house-price-bot (pid $pid)..."
      kill "$pid" 2>/dev/null || true
      for _ in $(seq 1 20); do
        kill -0 "$pid" 2>/dev/null || break
        sleep 0.1
      done
      if kill -0 "$pid" 2>/dev/null; then
        kill -9 "$pid" 2>/dev/null || true
      fi
    fi
    rm -f "$PID_FILE"
  fi

  # fallback: any leftover binary process from this dir
  if pgrep -f "$BIN" >/dev/null 2>&1; then
    echo "Stopping leftover house-price-bot processes..."
    pkill -f "$BIN" 2>/dev/null || true
    sleep 0.2
  fi
}

stop_server

echo "Building..."
go build -o "$BIN" ./cmd/server

if [[ -f "$ROOT/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$ROOT/.env"
  set +a
fi

PORT="${PORT:-8000}"
echo "Starting house-price-bot on :$PORT (detached)..."
nohup "$BIN" >>"$LOG_FILE" 2>&1 &
echo $! >"$PID_FILE"
disown || true

echo "OK pid=$(cat "$PID_FILE") log=$LOG_FILE"
echo "Open http://127.0.0.1:${PORT}/"
