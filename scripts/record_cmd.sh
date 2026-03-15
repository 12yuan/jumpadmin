#!/bin/bash

CLIENT_IP="${SSH_CLIENT%% *}"
RECORD_API="http://localhost:8080/admin/api/record_command"
SESSION_ID="${SSH_CONNECTION}_$$"
USERNAME="${USER:-root}"

check_approved() {
    local ip="$1"
    local response=$(curl -s "http://localhost:8080/api/status/$ip" 2>/dev/null)
    local status=$(echo "$response" | grep -o '"status":"[^"]*"' | head -1 | cut -d'"' -f4)
    [ "$status" = "approved" ]
    return $?
}

log_cmd() {
    if [ -n "$1" ]; then
        nohup curl -s -X POST "$RECORD_API" \
            -H "Content-Type: application/json" \
            -d "{\"username\":\"$USERNAME\",\"ip\":\"$CLIENT_IP\",\"session_id\":\"$SESSION_ID\",\"command\":\"$1\"}" \
            </dev/null >/dev/null 2>&1 &
    fi
}

show_deny_message() {
    echo ""
    echo "=========================================="
    echo "  ⚠️  SSH访问被拒绝 - 需要申请授权"
    echo "=========================================="
    echo ""
    echo "  您的IP地址: $CLIENT_IP"
    echo ""
    echo "  请在浏览器中访问以下地址申请授权:"
    echo "    http://192.168.168.129:8080"
    echo ""
    echo "  申请提交后，系统将在30秒内自动审批"
    echo "  审批通过后，请重新连接SSH"
    echo "=========================================="
    echo ""
}

if [ -n "$SSH_ORIGINAL_COMMAND" ]; then
    if echo "$SSH_ORIGINAL_COMMAND" | grep -qE "^sftp|-sftp"; then
        log_cmd "SFTP_ACCESS"
        eval "$SSH_ORIGINAL_COMMAND"
    elif check_approved "$CLIENT_IP"; then
        log_cmd "$SSH_ORIGINAL_COMMAND"
        eval "$SSH_ORIGINAL_COMMAND"
    else
        show_deny_message
        log_cmd "DENIED_ACCESS"
        exit 1
    fi
else
    if check_approved "$CLIENT_IP"; then
        log_cmd "SESSION_START"
        exec /bin/bash -i
    else
        show_deny_message
        log_cmd "DENIED_ACCESS"
        exit 1
    fi
fi
