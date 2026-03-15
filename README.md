# JumpAdmin 跳板机监控系统

一个功能完善的SSH访问授权管理系统，支持用户申请、自动审批、命令记录等功能。

## 功能特性

- 🌐 **Web申请界面** - 用户通过浏览器申请SSH访问权限
- ⚡ **自动审批** - 支持自动审批和手动审批
- 📊 **管理后台** - 实时查看用户列表、审批状态、在线用户
- 🎮 **交互式游戏** - 申请过程中可玩撞击游戏
- 🔒 **命令记录** - 记录用户SSH会话中的所有命令
- 🌈 **赛博朋克视觉** - 霓虹风格UI设计

## 系统架构

```
┌─────────────────┐     ┌─────────────────┐
│   用户设备       │────▶│   跳板机(SSH)   │
└─────────────────┘     └────────┬────────┘
                                 │
                    ┌────────────┼────────────┐
                    ▼            ▼            ▼
             ┌──────────┐ ┌──────────┐ ┌──────────┐
             │  CMD服务  │ │ Monitor  │ │  Web服务  │
             │  (8080)  │ │  监控   │ │  (8081)  │
             └──────────┘ └──────────┘ └──────────┘
                    │            │
                    ▼            ▼
             ┌──────────────────────┐
             │   SQLite 数据库      │
             │  (用户/日志/命令)    │
             └──────────────────────┘
```

## 快速开始

### 1. 安装依赖

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install -y golang sqlite3 git

# CentOS/RHEL
sudo yum install -y golang sqlite git
```

### 2. 部署安装

```bash
# 克隆或下载项目
cd /home/gyuan/jumpadmin

# 一键安装（需要root权限）
sudo ./install.sh

# 启动服务
sudo ./start.sh
```

### 3. 访问系统

- 申请页面: http://192.168.168.129:8080
- 管理后台: http://192.168.168.129:8080/admin
- 默认管理员: admin / admin

## 配置说明

配置文件位于 `config/monitor.conf`:

```ini
[server]
web_port = 8080           # 用户申请页面端口
admin_port = 8081         # 管理后台端口

[admin]
username = admin          # 管理员用户名
password = admin          # 管理员密码

[monitor]
watch_network = eth0       # 监控网络接口
admin_whitelist = 192.168.168.1  # 管理员IP白名单
match_config = /home/gyuan/.ssh/dynamic_match.conf  # SSH配置
auth_log = /var/log/auth.log  # 认证日志

[ssh]
auto_approve_delay = 30    # 自动审批延迟(秒)
default_duration = 2      # 默认授权时长(小时)
```

## 使用流程

### 用户申请SSH访问

1. 打开 http://192.168.168.129:8080
2. 填写用户名、选择授权时长、输入用途
3. 点击提交申请
4. 等待自动审批（30秒内）
5. 审批通过后SSH连接到跳板机

### 管理员审批

1. 打开 http://192.168.168.129:8080/admin
2. 登录管理员账号
3. 查看待审批列表
4. 点击"批准"或"拒绝"

## SSH连接方式

### 密码连接

```bash
ssh username@192.168.168.129
```

### 私钥连接

```bash
ssh -i ~/.ssh/your_key username@192.168.168.129
```

## 目录结构

```
jumpadmin/
├── bin/                  # 编译后的可执行文件
├── cmd/                  # 主服务代码
├── config/               # 配置文件
├── data/                 # SQLite数据库
├── logs/                 # 日志文件
├── monitor/              # 监控服务代码
├── scripts/              # 辅助脚本
│   ├── record_cmd.sh     # SSH命令记录脚本
│   └── deny.sh           # 拒绝访问脚本
├── web/
│   ├── css/              # 样式文件
│   ├── js/               # JavaScript文件
│   └── dist/             # 编译后的前端文件
├── install.sh            # 安装脚本
├── start.sh              # 启动脚本
└── stop.sh               # 停止脚本
```

## 管理命令

```bash
# 启动服务
sudo ./start.sh

# 停止服务
sudo ./stop.sh

# 查看日志
tail -f logs/cmd.log
tail -f logs/monitor.log

# 重新编译
go build -o bin/cmd cmd/main.go
go build -o bin/monitor monitor/main.go
```

## 安全特性

1. **IP白名单** - 管理员IP无需审批直接放行
2. **自动审批** - 支持配置自动审批延迟
3. **会话超时** - 用户授权自动过期
4. **命令审计** - 记录所有SSH命令操作

## 开发版本特性

- 默认授权时长: 5分钟（开发测试用）
- 调试模式: 详细日志输出

## 常见问题

### Q: SSH连接被拒绝
A: 确保已在跳板机申请并获得审批，30秒内自动审批

### Q: 管理员无法登录
A: 检查config/monitor.conf中的admin用户名密码配置

### Q: 私钥连接失败
A: 确保跳板机上authorized_keys配置正确，且IP在白名单或已审批

## 更新日志

### v1.0.0
- 初始版本
- Web申请界面
- 管理后台
- 自动审批
- 命令记录
- 赛博朋克UI

## 许可证

MIT License
