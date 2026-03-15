#!/bin/bash

set -e

echo "========================================="
echo "  跳板机监控系统 - 环境检查"
echo "========================================="

check_command() {
    if command -v $1 &> /dev/null; then
        echo "✅ $1 已安装"
        return 0
    else
        echo "❌ $1 未安装"
        return 1
    fi
}

check_file() {
    if [ -f "$1" ]; then
        echo "✅ $1 存在"
        return 0
    else
        echo "⚠️  $1 不存在"
        return 1
    fi
}

echo ""
echo "1. 检查必要软件..."
check_command go
check_command sqlite3
check_command systemctl

echo ""
echo "2. 检查SSH服务..."
if systemctl is-active --quiet sshd; then
    echo "✅ sshd 服务运行中"
else
    echo "❌ sshd 服务未运行"
fi

echo ""
echo "3. 检查日志文件权限..."
if [ -r /var/log/auth.log ]; then
    echo "✅ 可以读取 /var/log/auth.log"
else
    echo "⚠️  无法读取 /var/log/auth.log"
    echo "   执行: sudo setfacl -m u:$USER:r /var/log/auth.log"
fi

echo ""
echo "4. 检查sudo权限..."
if sudo -n systemctl reload sshd 2>/dev/null; then
    echo "✅ 可以免密执行 systemctl reload sshd"
else
    echo "⚠️  需要配置sudoers免密权限"
    echo "   执行: echo '$USER ALL=(root) NOPASSWD: /bin/systemctl reload sshd' | sudo tee /etc/sudoers.d/jumpadmin"
fi

echo ""
echo "5. 检查SSH配置..."
if grep -q "Include.*dynamic_match" /etc/ssh/sshd_config 2>/dev/null; then
    echo "✅ sshd_config 已包含动态配置"
else
    echo "⚠️  需要在 /etc/ssh/sshd_config 添加:"
    echo "   Include /home/$USER/.ssh/dynamic_match.conf"
fi

echo ""
echo "========================================="
echo "  检查完成"
echo "========================================="
