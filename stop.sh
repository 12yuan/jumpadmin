#!/bin/bash

echo "停止跳板机监控服务..."

if [ "$EUID" -ne 0 ] && ! sudo -v 2>/dev/null; then
    echo ""
    echo "⚠️  警告：服务需要使用root权限运行"
    echo ""
    echo "请使用以下方式运行："
    echo "  sudo ./stop.sh"
    echo ""
    echo "或者切换到root账户："
    echo "  sudo su -"
    echo "  ./stop.sh"
    echo ""
    exit 1
fi

echo "正在停止CMD服务..."
CMD_PIDS=$(ps aux | grep -E "bin/cmd" | grep -v grep | awk '{print $2}')
if [ -n "$CMD_PIDS" ]; then
    for pid in $CMD_PIDS; do
        sudo kill -9 $pid 2>/dev/null
    done
    echo "✅ CMD服务已停止"
else
    echo "CMD服务未运行"
fi

echo "正在停止Monitor服务..."
MONITOR_PIDS=$(ps aux | grep -E "bin/monitor" | grep -v grep | awk '{print $2}')
if [ -n "$MONITOR_PIDS" ]; then
    for pid in $MONITOR_PIDS; do
        sudo kill -9 $pid 2>/dev/null
    done
    echo "✅ Monitor服务已停止"
else
    echo "Monitor服务未运行"
fi

sleep 1

echo ""
echo "服务状态:"
CMD_PID=$(ps aux | grep "./bin/cmd" | grep -v grep | awk '{print $2}' | head -1)
MONITOR_PID=$(ps aux | grep "./bin/monitor" | grep -v grep | awk '{print $2}' | head -1)
if [ -n "$CMD_PID" ]; then
    echo "  CMD:     运行中"
else
    echo "  CMD:     已停止"
fi

if [ -n "$MONITOR_PID" ]; then
    echo "  Monitor: 运行中"
else
    echo "  Monitor: 已停止"
fi
