#!/usr/bin/env bash
# Start, stop, and inspect the Society Observatory local server.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

BIN="$ROOT/society-observatory"
PID_FILE="$ROOT/.society-observatory.pid"
LOG_FILE="$ROOT/.society-observatory.log"

PORT="${PORT:-8787}"
HOST="${HOST:-127.0.0.1}"
ADDR="${ADDR:-$HOST:$PORT}"
URL="http://$ADDR"

usage() {
  cat <<USAGE
Usage: ./server.sh <command>

Commands:
  start      Build if needed, then start the server in the background (default)
  stop       Stop the background server
  restart    Stop, then start again
  status     Show whether the server is running and print its URL
  logs       Print the last 40 log lines
  build      Compile the server binary without starting it
  run        Run the server in the foreground (Ctrl+C to stop)

Environment overrides:
  HOST=127.0.0.1  PORT=8787  ADDR=127.0.0.1:8787

Then open: $URL
USAGE
}

is_running() {
  if [[ -f "$PID_FILE" ]]; then
    local pid
    pid="$(cat "$PID_FILE" 2>/dev/null || true)"
    if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
      return 0
    fi
  fi
  return 1
}

build_if_needed() {
  local rebuild=0
  if [[ ! -x "$BIN" ]]; then
    rebuild=1
  elif [[ -f go.mod && go.mod -nt "$BIN" ]]; then
    rebuild=1
  elif find . -maxdepth 2 -name '*.go' -newer "$BIN" -print -quit | grep -q .; then
    rebuild=1
  elif [[ -f individual-vs-collective.html && individual-vs-collective.html -nt "$BIN" ]]; then
    rebuild=1
  fi
  if [[ "$rebuild" -eq 1 ]]; then
    echo "Building server..."
    go build -o "$BIN" .
  fi
}

start_server() {
  if is_running; then
    echo "Server is already running (PID $(cat "$PID_FILE")) at $URL"
    return 0
  fi
  rm -f "$PID_FILE"
  build_if_needed
  nohup "$BIN" -addr "$ADDR" >"$LOG_FILE" 2>&1 &
  local pid=$!
  echo "$pid" >"$PID_FILE"
  # Wait briefly for the process to bind and stay alive.
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    if ! kill -0 "$pid" 2>/dev/null; then
      echo "Server failed to start. Recent log:" >&2
      tail -n 20 "$LOG_FILE" >&2 || true
      rm -f "$PID_FILE"
      return 1
    fi
    if command -v curl >/dev/null 2>&1 && curl -fsS "$URL/api/health" >/dev/null 2>&1; then
      break
    fi
    sleep 0.2
  done
  echo "Server started (PID $pid)."
  echo "Open: $URL"
  echo "Stop with: ./server.sh stop"
}

stop_server() {
  if ! is_running; then
    echo "Server is not running."
    rm -f "$PID_FILE"
    return 0
  fi
  local pid
  pid="$(cat "$PID_FILE")"
  kill "$pid" 2>/dev/null || true
  for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
    if ! kill -0 "$pid" 2>/dev/null; then
      break
    fi
    sleep 0.1
  done
  if kill -0 "$pid" 2>/dev/null; then
    kill -9 "$pid" 2>/dev/null || true
  fi
  rm -f "$PID_FILE"
  echo "Server stopped."
}

status_server() {
  if is_running; then
    echo "Server is running (PID $(cat "$PID_FILE")) at $URL"
  else
    echo "Server is not running. Start with: ./server.sh start"
    return 1
  fi
}

case "${1:-start}" in
  start)   start_server ;;
  stop)    stop_server ;;
  restart) stop_server; start_server ;;
  status)  status_server ;;
  logs)    [[ -f "$LOG_FILE" ]] && tail -n 40 "$LOG_FILE" || echo "No log file yet." ;;
  build)   build_if_needed; echo "Build is up to date: $BIN" ;;
  run)     build_if_needed; echo "Running in foreground at $URL (Ctrl+C to stop)"; exec "$BIN" -addr "$ADDR" ;;
  -h|--help|help) usage ;;
  *) echo "Unknown command: $1" >&2; usage >&2; exit 2 ;;
esac
