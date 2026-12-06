#!/bin/sh
set -eu

BACKEND_PID=""
NGINX_PID=""

stop_all() {
    if [ -n "$NGINX_PID" ] && kill -0 "$NGINX_PID" 2>/dev/null; then
        kill -QUIT "$NGINX_PID" 2>/dev/null || kill -TERM "$NGINX_PID" 2>/dev/null || true
    fi
    if [ -n "$BACKEND_PID" ] && kill -0 "$BACKEND_PID" 2>/dev/null; then
        kill -TERM "$BACKEND_PID" 2>/dev/null || true
    fi
}

on_signal() {
    stop_all
    if [ -n "$NGINX_PID" ]; then
        wait "$NGINX_PID" 2>/dev/null || true
    fi
    if [ -n "$BACKEND_PID" ]; then
        wait "$BACKEND_PID" 2>/dev/null || true
    fi
    exit 0
}

trap on_signal INT TERM

# 启动后端应用，日志输出到标准输出/错误
/app/datax-admin &
BACKEND_PID=$!

# 启动 nginx（前台模式，保留错误日志到 stderr）
nginx -g 'daemon off;' &
NGINX_PID=$!

# 监控两个核心进程：任一进程异常退出即终止另一进程并返回非零退出码
while kill -0 "$BACKEND_PID" 2>/dev/null && kill -0 "$NGINX_PID" 2>/dev/null; do
    sleep 1
done

EXIT_CODE=0
if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
    wait "$BACKEND_PID" || EXIT_CODE=$?
    echo "[start.sh] datax-admin exited unexpectedly (code: $EXIT_CODE), stopping nginx..." >&2
elif ! kill -0 "$NGINX_PID" 2>/dev/null; then
    wait "$NGINX_PID" || EXIT_CODE=$?
    echo "[start.sh] nginx exited unexpectedly (code: $EXIT_CODE), stopping datax-admin..." >&2
fi

stop_all
wait "$NGINX_PID" 2>/dev/null || true
wait "$BACKEND_PID" 2>/dev/null || true

if [ "$EXIT_CODE" -eq 0 ]; then
    EXIT_CODE=1
fi
exit "$EXIT_CODE"
