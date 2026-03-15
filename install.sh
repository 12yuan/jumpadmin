#!/bin/bash

echo "========================================="
echo "  跳板机监控系统 - 安装脚本"
echo "========================================="

cd "$(dirname "$0")"

check_root() {
    if [ "$EUID" -ne 0 ]; then
        echo ""
        echo "⚠️  此脚本需要root权限运行"
        echo ""
        echo "请使用: sudo ./install.sh"
        echo ""
        exit 1
    fi
}

install_deps() {
    echo ""
    echo "正在检查并安装系统依赖..."

    if command -v apt-get &> /dev/null; then
        apt-get update -qq

        if ! command -v go &> /dev/null; then
            echo "安装 Go 语言..."
            apt-get install -y -qq golang-go
        fi

        if ! command -v sqlite3 &> /dev/null; then
            echo "安装 SQLite3..."
            apt-get install -y -qq sqlite3
        fi

        if ! command -v git &> /dev/null; then
            echo "安装 Git..."
            apt-get install -y -qq git
        fi

        echo "安装 build-essential..."
        apt-get install -y -qq build-essential

        echo "✅ 系统依赖安装完成"
    elif command -v yum &> /dev/null; then
        yum install -y -q golang sqlite git gcc gcc-c++ make

        echo "✅ 系统依赖安装完成"
    else
        echo "⚠️  无法自动安装依赖，请手动安装: go, sqlite3, git, gcc"
    fi
}

install_jumpadmin() {
    echo ""
    echo "1. 创建必要目录..."
    mkdir -p logs data bin

    echo ""
    echo "2. 编译程序..."
    if [ ! -f "go.mod" ]; then
        echo "初始化 Go 模块..."
        go mod init jumpadmin
    fi

    go mod tidy
    go build -o bin/monitor ./monitor
    go build -o bin/cmd ./cmd
    echo "✅ 编译完成"

    echo ""
    echo "3. 配置sudoers免密权限..."
    DEPLOY_USER=$(whoami | grep -v root || echo $SUDO_USER)
    if [ -z "$DEPLOY_USER" ]; then
        DEPLOY_USER=$(logname 2>/dev/null || echo "gyuan")
    fi

    if ! grep -q "jumpadmin" /etc/sudoers.d/* 2>/dev/null; then
        echo "$DEPLOY_USER ALL=(root) NOPASSWD: /bin/systemctl reload sshd" > /tmp/jumpadmin_sudoers
        chmod 440 /tmp/jumpadmin_sudoers
        mv /tmp/jumpadmin_sudoers /etc/sudoers.d/jumpadmin
        echo "✅ sudoers配置完成"
    fi

    echo ""
    echo "4. 配置sshd..."
    if ! grep -q "Include.*dynamic_match" /etc/ssh/sshd_config 2>/dev/null; then
        echo "Include /home/$DEPLOY_USER/.ssh/dynamic_match.conf" >> /etc/ssh/sshd_config
        echo "✅ sshd配置完成"
    fi

    echo ""
    echo "5. 创建SSH动态匹配配置..."
    mkdir -p /home/$DEPLOY_USER/.ssh
    chown $DEPLOY_USER:$DEPLOY_USER /home/$DEPLOY_USER/.ssh
    chmod 700 /home/$DEPLOY_USER/.ssh

    cat > /home/$DEPLOY_USER/.ssh/dynamic_match.conf << 'EOF'
# Dynamic SSH Match Configuration
# JumpServer Auth - Auto-generated, DO NOT EDIT MANUALLY
# Monitor service will update this file automatically

Match Address 192.168.168.1
    PermitTTY yes
EOF
    chown $DEPLOY_USER:$DEPLOY_USER /home/$DEPLOY_USER/.ssh/dynamic_match.conf
    chmod 600 /home/$DEPLOY_USER/.ssh/dynamic_match.conf
    echo "✅ SSH配置完成"

    echo ""
    echo "6. 配置record_cmd.sh权限..."
    chmod +x scripts/record_cmd.sh

    echo ""
    echo "7. 重载SSH服务..."
    systemctl reload sshd
    echo "✅ SSH服务已重载"

    echo ""
    echo "8. 初始化数据库..."
    if [ ! -f "data/jumpadmin.db" ]; then
        sqlite3 data/jumpadmin.db << 'EOF'
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    ip TEXT NOT NULL,
    duration INTEGER NOT NULL,
    purpose TEXT,
    status TEXT DEFAULT 'pending',
    auto_approved INTEGER DEFAULT 0,
    rejected_by TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    expire_time DATETIME
);

CREATE TABLE IF NOT EXISTS ssh_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    ip TEXT NOT NULL,
    session_id TEXT,
    login_time DATETIME DEFAULT CURRENT_TIMESTAMP,
    logout_time DATETIME,
    duration INTEGER
);

CREATE TABLE IF NOT EXISTS bash_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    ip TEXT NOT NULL,
    session_id TEXT,
    command TEXT NOT NULL,
    execute_time DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);
CREATE INDEX IF NOT EXISTS idx_users_ip ON users(ip);
CREATE INDEX IF NOT EXISTS idx_users_expire ON users(expire_time);
CREATE INDEX IF NOT EXISTS idx_ssh_logs_login ON ssh_logs(login_time);
CREATE INDEX IF NOT EXISTS idx_bash_history_time ON bash_history(execute_time);
EOF
        echo "✅ 数据库初始化完成"
    else
        echo "✅ 数据库已存在"
    fi
}

show_summary() {
    echo ""
    echo "========================================="
    echo "  安装完成!"
    echo "========================================="
    echo ""
    echo "启动服务:"
    echo "  ./start.sh"
    echo ""
    echo "停止服务:"
    echo "  ./stop.sh"
    echo ""
    echo "查看日志:"
    echo "  tail -f logs/cmd.log logs/monitor.log"
    echo ""
    echo "访问地址:"
    echo "  Web申请: http://192.168.168.129:8080"
    echo "  管理后台: http://192.168.168.129:8081"
    echo ""
    echo "首次使用:"
    echo "  1. 打开 http://192.168.168.129:8080 申请SSH访问"
    echo "  2. 等待自动审批（或管理员手动审批）"
    echo "  3. 使用SSH连接到跳板机"
    echo ""
}

check_root
install_deps
install_jumpadmin
show_summary
