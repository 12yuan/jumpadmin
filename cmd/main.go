package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	_ "github.com/mattn/go-sqlite3"
	"gopkg.in/ini.v1"
)

type User struct {
	ID               int            `json:"id"`
	Username         string         `json:"username"`
	IP               string         `json:"ip"`
	Duration         int            `json:"duration"`
	Purpose         string         `json:"purpose"`
	Status           string         `json:"status"`
	ApprovedBy       sql.NullString `json:"approved_by"`
	AutoApproved     int            `json:"auto_approved"`
	RejectedBy       sql.NullString `json:"rejected_by"`
	AdminActionTime  sql.NullTime   `json:"admin_action_time"`
	ExpireTime       sql.NullTime   `json:"expire_time"`
	CreatedAt        time.Time      `json:"created_at"`
	IsOnline         bool           `json:"is_online"`
	LoginTime        *time.Time     `json:"login_time"`
	LogoutTime       *time.Time     `json:"logout_time"`
	Remaining        int            `json:"remaining"`
}

type SSHLog struct {
	ID         int        `json:"id"`
	Username   string     `json:"username"`
	IP         string     `json:"ip"`
	LoginTime  time.Time  `json:"login_time"`
	LogoutTime *time.Time `json:"logout_time"`
	SessionID  string     `json:"session_id"`
	Action     string     `json:"action"`
}

type Config struct {
	AutoApproveDelay int
	DefaultDuration  int
	WebPort          int
	AdminPort        int
	AdminUsername    string
	AdminPassword    string
	WatchNetwork     string
	AdminWhitelist   string
}

type Server struct {
	db           *sql.DB
	config       *Config
	wsClients    map[*websocket.Conn]bool
	wsClientsMu  sync.RWMutex
	pendingTimer map[int]*time.Timer
	pendingMu    sync.Mutex
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	cfg, err := loadConfig("config/monitor.conf")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := initDB("data/jumpadmin.db")
	if err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	defer db.Close()

	server := &Server{
		db:           db,
		config:       cfg,
		wsClients:    make(map[*websocket.Conn]bool),
		pendingTimer: make(map[int]*time.Timer),
	}

	go server.startAutoApproval()
	go server.checkExpiredUsers()
	go server.cleanOldLogs()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.Static("/static", "./web/dist")
	r.Static("/js", "./web/js")
	r.Static("/assets", "./web/dist/assets")
	r.StaticFile("/index.html", "web/dist/index.html")
	r.StaticFile("/eve.html", "web/dist/eve.html")

	r.GET("/admin.html", func(c *gin.Context) {
		ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		if err != nil {
			ip = c.Request.RemoteAddr
		}
		if c.Request.Header.Get("X-Forwarded-For") != "" {
			ip = c.Request.Header.Get("X-Forwarded-For")
		}
		
		if ip != server.config.AdminWhitelist {
			c.String(http.StatusForbidden, "禁止访问：只有白名单IP可以访问管理后台")
			return
		}
		c.File("web/dist/admin.html")
	})

	r.Any("/admin", func(c *gin.Context) {
		c.Redirect(302, "/admin.html")
	})
	r.Any("/admin/", func(c *gin.Context) {
		c.Redirect(302, "/admin.html")
	})

	r.NoRoute(func(c *gin.Context) {
		c.File("web/dist/index.html")
	})

	api := r.Group("/api")
	{
		api.POST("/apply", server.handleApply)
		api.GET("/status/:ip", server.handleStatus)
		api.GET("/ws", server.handleWebSocket)
		api.GET("/myip", server.handleMyIP)
	}

	admin := r.Group("/admin")
	{
		admin.GET("/ws", server.handleAdminWebSocket)
		admin.GET("/api/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
		admin.Use(server.authMiddleware())
		{
			admin.GET("/api/pending", server.handlePendingList)
			admin.GET("/api/approved", server.handleApprovedList)
			admin.GET("/api/rejected", server.handleRejectedList)
			admin.POST("/api/approve/:id", server.handleApprove)
			admin.POST("/api/reject/:id", server.handleReject)
			admin.GET("/api/logs", server.handleLogs)
			admin.POST("/api/kick/:id", server.handleKick)
			admin.GET("/api/download/:id", server.handleDownloadLog)
			admin.GET("/api/online", server.handleOnlineUsers)
			admin.GET("/api/user/:id", server.handleUserDetail)
			admin.GET("/api/stats", server.handleStats)
			admin.GET("/api/history/:session_id", server.handleBashHistory)
			admin.POST("/api/record_command", server.handleRecordCommand)
		}
	}

	go func() {
		log.Printf("Starting admin server on port %d", cfg.AdminPort)
		adminRouter := gin.Default()
		adminRouter.LoadHTMLFiles("web/dist/index.html")
		adminRouter.NoRoute(func(c *gin.Context) {
			c.File("web/dist/index.html")
		})
		if err := adminRouter.Run(fmt.Sprintf(":%d", cfg.AdminPort)); err != nil {
			log.Printf("Failed to start admin server: %v", err)
		}
	}()

	log.Printf("Starting server on port %d", cfg.WebPort)
	if err := r.Run(fmt.Sprintf(":%d", cfg.WebPort)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func loadConfig(path string) (*Config, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, err
	}

	return &Config{
		AutoApproveDelay: cfg.Section("ssh").Key("auto_approve_delay").MustInt(30),
		DefaultDuration:  cfg.Section("ssh").Key("default_duration").MustInt(2),
		WebPort:          cfg.Section("server").Key("web_port").MustInt(8080),
		AdminPort:        cfg.Section("server").Key("admin_port").MustInt(8081),
		AdminUsername:    cfg.Section("admin").Key("username").MustString("admin"),
		AdminPassword:    cfg.Section("admin").Key("password").MustString("admin"),
		WatchNetwork:     cfg.Section("monitor").Key("watch_network").String(),
		AdminWhitelist:   cfg.Section("monitor").Key("admin_whitelist").String(),
	}, nil
}

func initDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll("data", 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		ip TEXT NOT NULL,
		duration INTEGER DEFAULT 2,
		purpose TEXT DEFAULT '',
		status TEXT DEFAULT 'pending',
		approved_by TEXT,
		auto_approved INTEGER DEFAULT 0,
		rejected_by TEXT,
		admin_action_time DATETIME,
		expire_time DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		login_time DATETIME,
		logout_time DATETIME,
		is_online INTEGER DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS ssh_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT,
		ip TEXT,
		login_time DATETIME,
		logout_time DATETIME,
		session_id TEXT UNIQUE,
		action TEXT
	);

	CREATE TABLE IF NOT EXISTS bash_history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		ip TEXT NOT NULL,
		session_id TEXT NOT NULL,
		command TEXT NOT NULL,
		execute_time DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_bash_session ON bash_history(session_id);
	CREATE INDEX IF NOT EXISTS idx_bash_time ON bash_history(execute_time);

	CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);
	CREATE INDEX IF NOT EXISTS idx_users_ip ON users(ip);
	CREATE INDEX IF NOT EXISTS idx_users_created ON users(created_at);
	`

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to initialize database schema: %w", err)
	}

	log.Printf("Database initialized successfully at %s", path)
	return db, nil
}

func (s *Server) handleIndex(c *gin.Context) {
	ip, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
	if ip == "" {
		ip = c.Request.RemoteAddr
	}
	if c.Request.Header.Get("X-Forwarded-For") != "" {
		ip = c.Request.Header.Get("X-Forwarded-For")
	}

	isAdmin := false
	if ip == s.config.AdminWhitelist {
		isAdmin = true
	}

	data := gin.H{
		"isAdmin":        isAdmin,
		"adminWhitelist": s.config.AdminWhitelist,
		"webPort":        s.config.WebPort,
		"adminPort":      s.config.AdminPort,
	}
	c.HTML(http.StatusOK, "index.html", data)
}

func (s *Server) handleAdmin(c *gin.Context) {
	ip, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
	if ip == "" {
		ip = c.Request.RemoteAddr
	}
	if c.Request.Header.Get("X-Forwarded-For") != "" {
		ip = c.Request.Header.Get("X-Forwarded-For")
	}

	isAdmin := false
	if ip == s.config.AdminWhitelist {
		isAdmin = true
	}

	if !isAdmin {
		c.String(http.StatusForbidden, "禁止访问：只有白名单IP可以访问管理后台")
		return
	}

	c.HTML(http.StatusOK, "admin.html", gin.H{
		"isAdmin":        isAdmin,
		"adminWhitelist": s.config.AdminWhitelist,
	})
}

func (s *Server) handleMyIP(c *gin.Context) {
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		ip = c.Request.RemoteAddr
	}
	if c.Request.Header.Get("X-Forwarded-For") != "" {
		ip = c.Request.Header.Get("X-Forwarded-For")
	}

	isAdmin := false
	if ip == s.config.AdminWhitelist {
		isAdmin = true
	}

	var status string
	var expireTime sql.NullTime
	err = s.db.QueryRow(
		"SELECT status, expire_time FROM users WHERE ip = ? AND status = 'approved' ORDER BY created_at DESC LIMIT 1",
		ip,
	).Scan(&status, &expireTime)

	isApproved := false
	if err == nil && status == "approved" {
		if expireTime.Valid && expireTime.Time.After(time.Now()) {
			isApproved = true
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"ip":         ip,
		"isAdmin":    isAdmin,
		"isApproved": isApproved,
	})
}

func (s *Server) handleApply(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		IP       string `json:"ip" binding:"required"`
		Duration int    `json:"duration"`
		Purpose  string `json:"purpose"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Duration <= 0 {
		req.Duration = s.config.DefaultDuration
	}

	if req.Purpose == "" {
		req.Purpose = "未填写"
	}

	var existingID int
	err := s.db.QueryRow(
		"SELECT id FROM users WHERE ip = ? AND status IN ('pending', 'approved')",
		req.IP,
	).Scan(&existingID)

	if err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "申请已存在",
			"id":    existingID,
		})
		return
	}

	result, err := s.db.Exec(
		"INSERT INTO users (username, ip, duration, purpose, status) VALUES (?, ?, ?, ?, 'pending')",
		req.Username, req.IP, req.Duration, req.Purpose,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	id, _ := result.LastInsertId()

	s.broadcastToClients(map[string]interface{}{
		"type":     "new_application",
		"id":       id,
		"username": req.Username,
		"ip":       req.IP,
		"duration": req.Duration,
	})

	s.pendingMu.Lock()
	timer := time.AfterFunc(time.Duration(s.config.AutoApproveDelay)*time.Second, func() {
		s.autoApprove(int(id))
	})
	s.pendingTimer[int(id)] = timer
	s.pendingMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"id":      id,
		"status":  "pending",
		"message": fmt.Sprintf("申请已提交，%d秒后自动审批", s.config.AutoApproveDelay),
	})
}

func (s *Server) handleStatus(c *gin.Context) {
	ip := c.Param("ip")

	if ip == s.config.AdminWhitelist {
		c.JSON(http.StatusOK, gin.H{
			"status":     "approved",
			"ip":          ip,
			"is_whitelist": true,
		})
		return
	}

	var user User
	err := s.db.QueryRow(
		"SELECT id, username, ip, duration, status, approved_by, expire_time, created_at FROM users WHERE ip = ? ORDER BY id DESC LIMIT 1",
		ip,
	).Scan(&user.ID, &user.Username, &user.IP, &user.Duration, &user.Status, &user.ApprovedBy, &user.ExpireTime, &user.CreatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"status": "not_found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (s *Server) handleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	s.wsClientsMu.Lock()
	s.wsClients[conn] = true
	s.wsClientsMu.Unlock()

	defer func() {
		s.wsClientsMu.Lock()
		delete(s.wsClients, conn)
		s.wsClientsMu.Unlock()
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (s *Server) handleAdminWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	s.wsClientsMu.Lock()
	s.wsClients[conn] = true
	s.wsClientsMu.Unlock()

	defer func() {
		s.wsClientsMu.Lock()
		delete(s.wsClients, conn)
		s.wsClientsMu.Unlock()
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/admin" || c.Request.URL.Path == "/admin/" {
			c.Next()
			return
		}

		user, pass, hasAuth := c.Request.BasicAuth()
		if !hasAuth {
			c.Header("WWW-Authenticate", `Basic realm="Admin"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if user != s.config.AdminUsername || pass != s.config.AdminPassword {
			c.Header("WWW-Authenticate", `Basic realm="Admin"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Next()
	}
}

func (s *Server) handlePendingList(c *gin.Context) {
	rows, err := s.db.Query(
		"SELECT id, username, ip, duration, purpose, status, created_at FROM users WHERE status = 'pending' ORDER BY created_at DESC",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.IP, &u.Duration, &u.Purpose, &u.Status, &u.CreatedAt); err != nil {
			continue
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}

func (s *Server) handleRejectedList(c *gin.Context) {
	rows, err := s.db.Query(
		"SELECT id, username, ip, duration, purpose, status, rejected_by, created_at FROM users WHERE status = 'rejected' ORDER BY created_at DESC LIMIT 50",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type RejectedUser struct {
		ID          int       `json:"id"`
		Username    string    `json:"username"`
		IP          string    `json:"ip"`
		Duration    int       `json:"duration"`
		Purpose     string    `json:"purpose"`
		Status      string    `json:"status"`
		RejectedBy  string    `json:"rejected_by"`
		CreatedAt   time.Time `json:"created_at"`
	}

	var users []RejectedUser
	for rows.Next() {
		var u RejectedUser
		if err := rows.Scan(&u.ID, &u.Username, &u.IP, &u.Duration, &u.Purpose, &u.Status, &u.RejectedBy, &u.CreatedAt); err != nil {
			continue
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}

func (s *Server) handleApprovedList(c *gin.Context) {
	rows, err := s.db.Query(
		"SELECT id, username, ip, duration, purpose, status, approved_by, auto_approved, expire_time, created_at, login_time, logout_time, is_online FROM users WHERE status = 'approved' AND (expire_time IS NULL OR expire_time > datetime('now')) ORDER BY created_at DESC",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.IP, &u.Duration, &u.Purpose, &u.Status, &u.ApprovedBy, &u.AutoApproved, &u.ExpireTime, &u.CreatedAt, &u.LoginTime, &u.LogoutTime, &u.IsOnline); err != nil {
			continue
		}
		u.IsOnline = s.checkUserOnline(u.IP)
		if u.ExpireTime.Valid {
			remaining := int(time.Until(u.ExpireTime.Time).Seconds())
			if remaining > 0 {
				u.Remaining = remaining
			}
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}

func (s *Server) handleUserDetail(c *gin.Context) {
	id := c.Param("id")
	
	var u User
	err := s.db.QueryRow(
		"SELECT id, username, ip, duration, status, approved_by, expire_time, created_at, login_time, logout_time FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Username, &u.IP, &u.Duration, &u.Status, &u.ApprovedBy, &u.ExpireTime, &u.CreatedAt, &u.LoginTime, &u.LogoutTime)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	u.IsOnline = s.checkUserOnline(u.IP)
	if u.ExpireTime.Valid {
		remaining := int(time.Until(u.ExpireTime.Time).Seconds())
		if remaining > 0 {
			u.Remaining = remaining
		}
	}

	c.JSON(http.StatusOK, u)
}

func (s *Server) checkUserOnline(ip string) bool {
	cmd := exec.Command("sh", "-c", "who | grep '"+ip+"' | wc -l")
	output, _ := cmd.Output()
	var count int
	fmt.Sscanf(string(output), "%d", &count)
	return count > 0
}

func (s *Server) handleKick(c *gin.Context) {
	id := c.Param("id")

	var ip string
	err := s.db.QueryRow("SELECT ip FROM users WHERE id = ?", id).Scan(&ip)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	cmd := exec.Command("sh", "-c",
		"ps aux | grep 'sshd.*"+ip+"' | grep -v grep | awk '{print $2}' | xargs -r kill -9")
	cmd.Run()

	s.db.Exec("DELETE FROM ssh_logs WHERE ip = ?", ip)
	s.db.Exec("DELETE FROM bash_history WHERE ip = ?", ip)
	s.db.Exec("DELETE FROM users WHERE id = ?", id)

	s.broadcastToClients(map[string]interface{}{
		"type":    "kicked",
		"id":      parseInt(id),
		"ip":      ip,
		"message": "用户已被踢出并删除",
	})

	c.JSON(http.StatusOK, gin.H{"status": "kicked"})
}

func (s *Server) handleDownloadLog(c *gin.Context) {
	id := c.Param("id")

	var user User
	err := s.db.QueryRow(
		"SELECT id, username, ip, duration, purpose, status, approved_by, auto_approved, expire_time, created_at, login_time, logout_time FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Username, &user.IP, &user.Duration, &user.Purpose, &user.Status, &user.ApprovedBy, &user.AutoApproved, &user.ExpireTime, &user.CreatedAt, &user.LoginTime, &user.LogoutTime)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	rows, err := s.db.Query(
		"SELECT id, username, ip, session_id, action, login_time, logout_time FROM ssh_logs WHERE ip = ? ORDER BY login_time DESC LIMIT 100",
		user.IP,
	)
	if err != nil {
		rows = nil
	}
	defer func() {
		if rows != nil {
			rows.Close()
		}
	}()

	var logs []string
	if rows != nil {
		for rows.Next() {
			var logID int
			var logUsername, logIP, sessionID, action string
			var loginTime, logoutTime sql.NullTime
			if err := rows.Scan(&logID, &logUsername, &logIP, &sessionID, &action, &loginTime, &logoutTime); err == nil {
				loginStr := ""
				if loginTime.Valid {
					loginStr = loginTime.Time.Format("2006-01-02 15:04:05")
				}
				logs = append(logs, fmt.Sprintf(`<tr><td>%d</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>`,
					logID, logUsername, action, loginStr, sessionID))
			}
		}
	}

	approvedBy := "系统"
	if user.ApprovedBy.Valid {
		approvedBy = user.ApprovedBy.String
	}

	expireStr := "-"
	if user.ExpireTime.Valid {
		expireStr = user.ExpireTime.Time.Format("2006-01-02 15:04:05")
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <title>用户日志 | User Log</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { 
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; 
            background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%%); 
            color: #eee; 
            min-height: 100vh; 
            padding: 20px; 
        }
        .container { max-width: 1200px; margin: 0 auto; }
        h1 { 
            color: #4fc3f7; 
            margin-bottom: 30px; 
            font-weight: 300;
            letter-spacing: 2px;
        }
        .info-grid { 
            display: grid; 
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); 
            gap: 15px; 
            margin-bottom: 30px; 
        }
        .info-card { 
            background: rgba(255,255,255,0.05); 
            padding: 15px; 
            border-radius: 8px; 
            border-left: 3px solid #4fc3f7;
        }
        .info-label { color: #888; font-size: 12px; margin-bottom: 5px; }
        .info-value { font-size: 16px; color: #fff; }
        table { 
            width: 100%%; 
            border-collapse: collapse; 
            background: rgba(255,255,255,0.03); 
            border-radius: 8px; 
            overflow: hidden; 
        }
        th, td { padding: 12px 15px; text-align: left; border-bottom: 1px solid rgba(255,255,255,0.1); }
        th { background: rgba(79, 195, 247, 0.2); color: #4fc3f7; font-weight: 500; }
        tr:hover { background: rgba(255,255,255,0.05); }
        .btn { 
            background: #4fc3f7; color: #1a1a2e; padding: 10px 20px; 
            border: none; border-radius: 5px; cursor: pointer; text-decoration: none;
            display: inline-block; margin-top: 20px;
        }
        .btn:hover { background: #29b6f6; }
    </style>
</head>
<body>
    <div class="container">
        <h1>📋 用户访问日志</h1>
        <div class="info-grid">
            <div class="info-card"><div class="info-label">用户ID</div><div class="info-value">%d</div></div>
            <div class="info-card"><div class="info-label">用户名</div><div class="info-value">%s</div></div>
            <div class="info-card"><div class="info-label">IP地址</div><div class="info-value">%s</div></div>
            <div class="info-card"><div class="info-label">授权时长</div><div class="info-value">%d小时</div></div>
            <div class="info-card"><div class="info-label">状态</div><div class="info-value">%s</div></div>
            <div class="info-card"><div class="info-label">审批人</div><div class="info-value">%s</div></div>
            <div class="info-card"><div class="info-label">过期时间</div><div class="info-value">%s</div></div>
            <div class="info-card"><div class="info-label">创建时间</div><div class="info-value">%s</div></div>
        </div>
        <h2 style="color: #4fc3f7; margin: 20px 0;">📝 操作日志</h2>
        <table>
            <thead><tr><th>ID</th><th>用户名</th><th>操作</th><th>时间</th><th>会话ID</th></tr></thead>
            <tbody>
                %s
            </tbody>
        </table>
        <a href="/admin" class="btn">← 返回管理后台</a>
    </div>
</body>
</html>`, user.ID, user.Username, user.IP, user.Duration, user.Status, approvedBy, expireStr, user.CreatedAt.Format("2006-01-02 15:04:05"), strings.Join(logs, ""))

	c.HTML(http.StatusOK, "", html)
}

func (s *Server) handleOnlineUsers(c *gin.Context) {
	rows, err := s.db.Query(
		"SELECT ip FROM users WHERE status = 'approved' AND expire_time > datetime('now')",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	onlineIPs := make(map[string]bool)
	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err == nil {
			onlineIPs[ip] = s.checkUserOnline(ip)
		}
	}

	c.JSON(http.StatusOK, onlineIPs)
}

func (s *Server) handleStats(c *gin.Context) {
	var pendingCount, approvedCount, onlineCount, todayCount int
	var autoApprovedCount, adminApprovedCount int

	s.db.QueryRow("SELECT COUNT(*) FROM users WHERE status = 'pending'").Scan(&pendingCount)
	s.db.QueryRow("SELECT COUNT(*) FROM users WHERE status = 'approved' AND (expire_time IS NULL OR expire_time > datetime('now'))").Scan(&approvedCount)
	s.db.QueryRow("SELECT COUNT(*) FROM users WHERE status = 'approved' AND auto_approved = 1 AND (expire_time IS NULL OR expire_time > datetime('now'))").Scan(&autoApprovedCount)
	s.db.QueryRow("SELECT COUNT(*) FROM users WHERE status = 'approved' AND auto_approved = 0 AND (expire_time IS NULL OR expire_time > datetime('now'))").Scan(&adminApprovedCount)
	s.db.QueryRow("SELECT COUNT(DISTINCT ip) FROM users WHERE date(created_at) = date('now')").Scan(&todayCount)

	rows, err := s.db.Query("SELECT ip FROM users WHERE status = 'approved' AND (expire_time IS NULL OR expire_time > datetime('now'))")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ip string
			if err := rows.Scan(&ip); err == nil && s.checkUserOnline(ip) {
				onlineCount++
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"pending_count":       pendingCount,
		"approved_count":      approvedCount,
		"auto_approved":       autoApprovedCount,
		"admin_approved":      adminApprovedCount,
		"today_count":         todayCount,
		"online_count":        onlineCount,
		"admin_ip":           s.config.AdminWhitelist,
	})
}

func (s *Server) handleBashHistory(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	rows, err := s.db.Query(
		"SELECT id, username, ip, command, execute_time FROM bash_history WHERE session_id = ? ORDER BY execute_time ASC",
		sessionID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type BashRecord struct {
		ID         int    `json:"id"`
		Username   string `json:"username"`
		IP         string `json:"ip"`
		Command    string `json:"command"`
		ExecuteTime string `json:"execute_time"`
	}

	var records []BashRecord
	for rows.Next() {
		var record BashRecord
		var execTime sql.NullTime
		if err := rows.Scan(&record.ID, &record.Username, &record.IP, &record.Command, &execTime); err == nil {
			if execTime.Valid {
				record.ExecuteTime = execTime.Time.Format("2006-01-02 15:04:05")
			}
			records = append(records, record)
		}
	}

	c.JSON(http.StatusOK, gin.H{"records": records})
}

func (s *Server) handleRecordCommand(c *gin.Context) {
	var req struct {
		Username  string `json:"username"`
		IP        string `json:"ip"`
		SessionID string `json:"session_id"`
		Command   string `json:"command"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if req.Username == "" || req.SessionID == "" || req.Command == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		return
	}

	_, err := s.db.Exec(
		"INSERT INTO bash_history (username, ip, session_id, command, execute_time) VALUES (?, ?, ?, ?, datetime('now'))",
		req.Username, req.IP, req.SessionID, req.Command,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "recorded"})
}

func (s *Server) handleApprove(c *gin.Context) {
	id := c.Param("id")

	s.pendingMu.Lock()
	if timer, exists := s.pendingTimer[parseInt(id)]; exists {
		timer.Stop()
		delete(s.pendingTimer, parseInt(id))
	}
	s.pendingMu.Unlock()

	var ip string
	var duration int
	err := s.db.QueryRow("SELECT ip, duration FROM users WHERE id = ?", id).Scan(&ip, &duration)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "申请不存在"})
		return
	}

	expireTime := time.Now().Add(time.Duration(duration) * time.Hour)
	adminActionTime := time.Now()

	_, err = s.db.Exec(
		"UPDATE users SET status = 'approved', approved_by = '管理员', auto_approved = 0, admin_action_time = ?, expire_time = ? WHERE id = ?",
		adminActionTime, expireTime, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	s.broadcastToClients(map[string]interface{}{
		"type":    "approved",
		"id":      parseInt(id),
		"ip":      ip,
		"message": "申请已通过，请重新连接SSH",
	})

	c.JSON(http.StatusOK, gin.H{"status": "approved", "expire_time": expireTime})
}

func (s *Server) handleReject(c *gin.Context) {
	id := c.Param("id")

	s.pendingMu.Lock()
	if timer, exists := s.pendingTimer[parseInt(id)]; exists {
		timer.Stop()
		delete(s.pendingTimer, parseInt(id))
	}
	s.pendingMu.Unlock()

	adminActionTime := time.Now()

	_, err := s.db.Exec("UPDATE users SET status = 'rejected', rejected_by = '管理员', admin_action_time = ? WHERE id = ?", adminActionTime, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	s.broadcastToClients(map[string]interface{}{
		"type":    "rejected",
		"id":      parseInt(id),
		"message": "申请已被管理员拒绝",
	})

	c.JSON(http.StatusOK, gin.H{"status": "rejected"})
}

func (s *Server) handleLogs(c *gin.Context) {
	rows, err := s.db.Query(
		"SELECT id, username, ip, login_time, logout_time, session_id, action FROM ssh_logs ORDER BY login_time DESC LIMIT 100",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var logs []SSHLog
	for rows.Next() {
		var l SSHLog
		if err := rows.Scan(&l.ID, &l.Username, &l.IP, &l.LoginTime, &l.LogoutTime, &l.SessionID, &l.Action); err != nil {
			continue
		}
		logs = append(logs, l)
	}

	c.JSON(http.StatusOK, logs)
}

func (s *Server) autoApprove(id int) {
	var ip string
	var duration int
	err := s.db.QueryRow("SELECT ip, duration FROM users WHERE id = ? AND status = 'pending'", id).Scan(&ip, &duration)
	if err != nil {
		return
	}

	expireTime := time.Now().Add(time.Duration(duration) * time.Hour)
	adminActionTime := time.Now()

	_, err = s.db.Exec(
		"UPDATE users SET status = 'approved', approved_by = '系统', auto_approved = 1, admin_action_time = ?, expire_time = ? WHERE id = ?",
		adminActionTime, expireTime, id,
	)
	if err != nil {
		log.Printf("Auto approve failed: %v", err)
		return
	}

	s.broadcastToClients(map[string]interface{}{
		"type":    "approved",
		"id":      id,
		"ip":      ip,
		"message": "申请已自动通过，请重新连接SSH",
	})

	log.Printf("Auto approved IP: %s", ip)
}

func (s *Server) startAutoApproval() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		rows, err := s.db.Query(
			"SELECT id FROM users WHERE status = 'pending' AND datetime(created_at, '+' || ? || ' seconds') < datetime('now')",
			s.config.AutoApproveDelay,
		)
		if err != nil {
			continue
		}

		var ids []int
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err == nil {
				ids = append(ids, id)
			}
		}
		rows.Close()

		for _, id := range ids {
			s.autoApprove(id)
		}
	}
}

func (s *Server) checkExpiredUsers() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		rows, err := s.db.Query(
			"SELECT id, ip FROM users WHERE status = 'approved' AND expire_time < datetime('now')",
		)
		if err != nil {
			continue
		}

		var expiredUsers []struct {
			id int
			ip string
		}
		for rows.Next() {
			var id int
			var ip string
			if err := rows.Scan(&id, &ip); err == nil {
				expiredUsers = append(expiredUsers, struct {
					id int
					ip string
				}{id, ip})
			}
		}
		rows.Close()

		for _, u := range expiredUsers {
			cmd := exec.Command("sh", "-c",
				"ps aux | grep 'sshd.*"+u.ip+"' | grep -v grep | awk '{print $2}' | xargs -r kill -9")
			cmd.Run()

			s.db.Exec("UPDATE users SET status = 'expired', logout_time = ? WHERE id = ?", time.Now(), u.id)

			log.Printf("User %d (IP: %s) expired and kicked", u.id, u.ip)

			s.broadcastToClients(map[string]interface{}{
				"type":    "expired",
				"id":      u.id,
				"ip":      u.ip,
				"message": "授权已过期",
			})
		}
	}
}

func (s *Server) cleanOldLogs() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.cleanExpiredUsers()
		}
	}
}

func (s *Server) cleanExpiredUsers() {
	result, err := s.db.Exec(
		"DELETE FROM users WHERE status = 'approved' AND expire_time < datetime('now', '-1 day')",
	)
	if err != nil {
		log.Printf("Failed to clean expired users: %v", err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		log.Printf("Cleaned %d expired users (expired over 1 day ago)", rowsAffected)
	}

	_, err = s.db.Exec(
		"DELETE FROM users WHERE status = 'rejected' AND created_at < datetime('now', '-90 days')",
	)
	if err != nil {
		log.Printf("Failed to clean rejected users: %v", err)
	} else {
		log.Println("Rejected users (90+ days) cleaned successfully")
	}

	_, err = s.db.Exec(
		"DELETE FROM ssh_logs WHERE login_time < datetime('now', '-90 days')",
	)
	if err != nil {
		log.Printf("Failed to clean old logs: %v", err)
	} else {
		log.Println("Old logs (90+ days) cleaned successfully")
	}

	_, err = s.db.Exec(
		"DELETE FROM bash_history WHERE execute_time < datetime('now', '-90 days')",
	)
	if err != nil {
		log.Printf("Failed to clean old bash history: %v", err)
	} else {
		log.Println("Old bash history (90+ days) cleaned successfully")
	}
}

func (s *Server) broadcastToClients(msg map[string]interface{}) {
	s.wsClientsMu.RLock()
	defer s.wsClientsMu.RUnlock()

	data, _ := json.Marshal(msg)
	for conn := range s.wsClients {
		conn.WriteMessage(websocket.TextMessage, data)
	}
}

func parseInt(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}
