#!/bin/bash

cd "$(dirname "$0")"

echo "启动跳板机监控服务..."

if [ "$EUID" -ne 0 ] && ! sudo -v 2>/dev/null; then
    echo ""
    echo "⚠️  警告：服务需要使用root权限运行"
    echo ""
    echo "请使用以下方式运行："
    echo "  sudo ./start.sh"
    echo ""
    echo "或者切换到root账户："
    echo "  sudo su -"
    echo "  ./start.sh"
    echo ""
    exit 1
fi

mkdir -p logs

if [ -f bin/cmd ]; then
    if ps aux | grep "./bin/cmd" | grep -v grep > /dev/null; then
        echo "CMD服务已在运行中"
    else
        sudo nohup ./bin/cmd > logs/cmd.log 2>&1 &
        echo "✅ CMD服务已启动 (PID: $!)"
    fi
else
    echo "❌ 找不到bin/cmd，请先运行 ./install.sh"
    exit 1
fi

if [ -f bin/monitor ]; then
    if ps aux | grep "./bin/monitor" | grep -v grep > /dev/null; then
        echo "Monitor服务已在运行中"
    else
        sudo nohup ./bin/monitor > logs/monitor.log 2>&1 &
        echo "✅ Monitor服务已启动 (PID: $!)"
    fi
else
    echo "❌ 找不到bin/monitor，请先运行 ./install.sh"
    exit 1
fi

sleep 2

echo ""
echo "服务状态:"
CMD_PID=$(ps aux | grep "./bin/cmd" | grep -v grep | awk '{print $2}' | head -1)
MONITOR_PID=$(ps aux | grep "./bin/monitor" | grep -v grep | awk '{print $2}' | head -1)
if [ -n "$CMD_PID" ]; then
    echo "  CMD:     运行中"
else
    echo "  CMD:     未运行"
fi

if [ -n "$MONITOR_PID" ]; then
    echo "  Monitor: 运行中"
else
    echo "  Monitor: 未运行"
fi

echo ""
echo "查看日志: tail -f logs/cmd.log logs/monitor.log"
