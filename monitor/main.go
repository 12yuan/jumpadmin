package main

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"gopkg.in/ini.v1"
)

type Config struct {
	WatchNetwork    string
	AdminWhitelist  string
	AuthLog         string
	MatchConfig     string
	DenyScript      string
	AutoApproveDelay int
	DefaultDuration  int
}

type Monitor struct {
	config       *Config
	approvedIPs  map[string]time.Time
	pendingIPs   map[string]bool
	mu           sync.RWMutex
	dbPath       string
}

var (
	sshConnectRegex = regexp.MustCompile(`Accepted (\S+) for (\S+) from (\d+\.\d+\.\d+\.\d+)(?: port \d+)?`)
	sshDisconnectRegex = regexp.MustCompile(`Disconnected from (\S+) .*? from (\d+\.\d+\.\d+\.\d+)(?: port \d+)?`)
)

func main() {
	cfg, err := loadConfig("config/monitor.conf")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	monitor := &Monitor{
		config:      cfg,
		approvedIPs: make(map[string]time.Time),
		pendingIPs:  make(map[string]bool),
		dbPath:      "data/jumpadmin.db",
	}

	monitor.loadApprovedFromDB()

	if err := monitor.ensureDenyScript(); err != nil {
		log.Fatalf("Failed to create deny script: %v", err)
	}

	if err := monitor.ensureMatchConfig(); err != nil {
		log.Fatalf("Failed to create match config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go monitor.watchAuthLog(ctx)
	go monitor.cleanupExpired(ctx)
	go monitor.syncFromDB(ctx)

	log.Println("Monitor started successfully")

	select {}
}

func loadConfig(path string) (*Config, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, err
	}

	return &Config{
		WatchNetwork:     cfg.Section("monitor").Key("watch_network").String(),
		AdminWhitelist:   cfg.Section("monitor").Key("admin_whitelist").String(),
		AuthLog:          cfg.Section("monitor").Key("auth_log").MustString("/var/log/auth.log"),
		MatchConfig:      cfg.Section("monitor").Key("match_config").String(),
		DenyScript:       cfg.Section("monitor").Key("deny_script").String(),
		AutoApproveDelay: cfg.Section("ssh").Key("auto_approve_delay").MustInt(30),
		DefaultDuration:  cfg.Section("ssh").Key("default_duration").MustInt(2),
	}, nil
}

func (m *Monitor) watchAuthLog(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			if err := m.tailAuthLog(ctx); err != nil {
				log.Printf("Error reading auth log: %v, retrying in 5s...", err)
				time.Sleep(5 * time.Second)
			}
		}
	}
}

func (m *Monitor) tailAuthLog(ctx context.Context) error {
	file, err := os.Open(m.config.AuthLog)
	if err != nil {
		return fmt.Errorf("cannot open auth log: %w", err)
	}
	defer file.Close()

	file.Seek(0, 2)

	reader := bufio.NewReader(file)
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			m.processLogLine(strings.TrimSpace(line))
		}
	}
}

func (m *Monitor) processLogLine(line string) {
	if matches := sshConnectRegex.FindStringSubmatch(line); matches != nil {
		authMethod := matches[1]
		username := matches[2]
		ip := matches[3]
		log.Printf("SSH login detected: method=%s user=%s ip=%s", authMethod, username, ip)
		m.handleNewConnection(username, ip, authMethod)
	}

	if matches := sshDisconnectRegex.FindStringSubmatch(line); matches != nil {
		username := matches[1]
		ip := matches[2]
		log.Printf("SSH disconnect detected: user=%s ip=%s", username, ip)
		m.handleDisconnect(username, ip)
	}
}

func (m *Monitor) handleNewConnection(username, ip, authMethod string) {
	if !m.isInWatchNetwork(ip) {
		log.Printf("IP %s not in watch network, ignoring", ip)
		return
	}

	if ip == m.config.AdminWhitelist {
		log.Printf("Admin IP %s, allowing", ip)
		m.recordAction(username, ip, "admin_login")
		return
	}

	if authMethod == "publickey" {
		log.Printf("Publickey authentication from %s, allowing without approval", ip)
		m.recordAction(username, ip, "publickey_login")
		
		if m.config.AdminWhitelist == "" || ip != m.config.AdminWhitelist {
			m.updateAdminWhitelist(ip)
		}
		return
	}

	m.mu.RLock()
	_, approved := m.approvedIPs[ip]
	m.mu.RUnlock()

	if approved {
		log.Printf("IP %s already approved, allowing", ip)
		m.recordAction(username, ip, "approved_login")
		return
	}

	log.Printf("Unauthorized password access from %s, killing session", ip)
	m.recordAction(username, ip, "unauthorized_denied")
	m.killSession(username, ip)
}

func (m *Monitor) handleDisconnect(username, ip string) {
	log.Printf("Session ended: %s from %s", username, ip)
	m.recordAction(username, ip, "logout")
}

func (m *Monitor) updateAdminWhitelist(newIP string) {
	configPath := "config/monitor.conf"
	
	content, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("Failed to read config: %v", err)
		return
	}
	
	re := regexp.MustCompile(`(?m)^admin_whitelist\s*=\s*.*$`)
	newContent := re.ReplaceAllString(string(content), "admin_whitelist = "+newIP)
	
	err = os.WriteFile(configPath, []byte(newContent), 0644)
	if err != nil {
		log.Printf("Failed to write config: %v", err)
		return
	}
	
	m.config.AdminWhitelist = newIP
	log.Printf("Updated admin_whitelist to %s", newIP)
}

func (m *Monitor) recordAction(username, ip, action string) {
	db, err := sql.Open("sqlite3", m.dbPath)
	if err != nil {
		return
	}
	defer db.Close()

	sessionID := fmt.Sprintf("%s_%s_%d", username, ip, time.Now().Unix())
	db.Exec("INSERT INTO ssh_logs (username, ip, session_id, action, login_time) VALUES (?, ?, ?, ?, datetime('now'))",
		username, ip, sessionID, action)
}

func (m *Monitor) isInWatchNetwork(ip string) bool {
	_, ipNet, err := net.ParseCIDR(m.config.WatchNetwork)
	if err != nil {
		log.Printf("Invalid watch network config: %v", err)
		return false
	}
	return ipNet.Contains(net.ParseIP(ip))
}

func (m *Monitor) killSession(username, ip string) {
	message := "\n===========================================\n" +
		"  ⚠️ 访问被拒绝 - 需要申请授权\n" +
		"===========================================\n\n" +
		"您的IP地址未被授权访问此跳板机\n\n" +
		"请在浏览器中访问以下地址申请授权:\n" +
		"  http://192.168.168.129:8080\n\n" +
		"申请提交后，系统将在30秒内自动审批\n" +
		"审批通过后，请重新连接SSH\n\n" +
		"===========================================\n"

	cmd := exec.Command("sh", "-c",
		"sleep 0.2; echo '"+message+"' | wall 2>/dev/null")
	cmd.Run()

	cmd = exec.Command("sh", "-c",
		"lsof -i :22 -i TCP -n | grep '"+ip+"' | awk '{print $2}' | sort -u | xargs -r kill -9")
	output, err := cmd.CombinedOutput()
	log.Printf("Kill command output for %s: %s", ip, string(output))
	if err != nil {
		log.Printf("Error killing session: %v", err)
	} else {
		log.Printf("Session killed for %s from %s", username, ip)
	}
}

func (m *Monitor) ensureDenyScript() error {
	script := m.config.DenyScript
	if err := os.MkdirAll(filepath.Dir(script), 0755); err != nil {
		return err
	}

	content := `#!/bin/bash
echo "=========================================="
echo "  SSH访问被拒绝 - 需要申请授权"
echo "=========================================="
echo ""
echo "您的IP地址未被授权访问此跳板机"
echo ""
echo "请在浏览器中访问以下地址申请授权:"
echo "  http://192.168.168.129:8080"
echo ""
echo "申请提交后，系统将在30秒内自动审批"
echo "审批通过后，请重新连接SSH"
echo "=========================================="
sleep 5
exit 1
`

	return os.WriteFile(script, []byte(content), 0755)
}

func (m *Monitor) ensureMatchConfig() error {
	configPath := m.config.MatchConfig
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		return err
	}

	return m.updateMatchConfig()
}

func (m *Monitor) updateMatchConfig() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.writeMatchConfig()
}

func (m *Monitor) writeMatchConfig() error {
	var builder strings.Builder

	builder.WriteString("# Dynamic SSH Match Configuration\n")
	builder.WriteString("# Auto-generated by jumpadmin monitor\n")
	builder.WriteString("# WARNING: Do not edit manually\n\n")

	builder.WriteString("# All other IPs - check approval via ForceCommand\n")
	builder.WriteString("Match Address *\n")
	builder.WriteString(fmt.Sprintf("    ForceCommand /home/gyuan/jumpadmin/scripts/record_cmd.sh\n\n"))

	builder.WriteString("# Admin whitelist - always allow (no command logging)\n")
	builder.WriteString(fmt.Sprintf("Match Address %s\n", m.config.AdminWhitelist))
	builder.WriteString("    PermitTTY yes\n")

	content := builder.String()
	if err := os.WriteFile(m.config.MatchConfig, []byte(content), 0644); err != nil {
		return err
	}

	cmd := exec.Command("sudo", "systemctl", "reload", "sshd")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reload sshd: %w", err)
	}

	log.Println("Match configuration updated and sshd reloaded")
	return nil
}

func (m *Monitor) AddApprovedIP(ip string, duration int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	durationHours := duration
	if durationHours <= 0 {
		durationHours = m.config.DefaultDuration
	}
	m.approvedIPs[ip] = time.Now().Add(time.Duration(durationHours) * time.Hour)

	if err := m.updateMatchConfigLocked(); err != nil {
		return err
	}

	log.Printf("IP %s approved for %d hours", ip, durationHours)
	return nil
}

func (m *Monitor) RemoveApprovedIP(ip string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.approvedIPs, ip)

	if err := m.updateMatchConfigLocked(); err != nil {
		return err
	}

	log.Printf("IP %s removed from approved list", ip)
	return nil
}

func (m *Monitor) updateMatchConfigLocked() error {
	return m.writeMatchConfig()
}

func (m *Monitor) cleanupExpired(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.mu.Lock()
			now := time.Now()
			for ip, expireTime := range m.approvedIPs {
				if now.After(expireTime) {
					delete(m.approvedIPs, ip)
					log.Printf("IP %s expired and removed", ip)
				}
			}
			m.updateMatchConfigLocked()
			m.mu.Unlock()
		}
	}
}

func (m *Monitor) loadApprovedFromDB() {
	db, err := sql.Open("sqlite3", m.dbPath)
	if err != nil {
		log.Printf("Failed to open database: %v", err)
		return
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Printf("Failed to ping database: %v", err)
		return
	}

	rows, err := db.Query(
		"SELECT ip, expire_time FROM users WHERE status = 'approved'",
	)
	if err != nil {
		log.Printf("Failed to query approved IPs: %v", err)
		return
	}
	defer rows.Close()

	m.mu.Lock()
	defer m.mu.Unlock()

	newIPs := make(map[string]time.Time)
	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	for rows.Next() {
		var ip string
		var expireTimeStr string
		if err := rows.Scan(&ip, &expireTimeStr); err != nil {
			log.Printf("Failed to scan row: %v", err)
			continue
		}

		// 解析时间字符串，支持多种格式
		expireTime, err := time.Parse("2006-01-02T15:04:05.999999999+08:00", expireTimeStr)
		if err != nil {
			expireTime, err = time.Parse("2006-01-02 15:04:05.999999999+08:00", expireTimeStr)
			if err != nil {
				expireTime, err = time.Parse("2006-01-02 15:04:05", expireTimeStr)
				if err != nil {
					log.Printf("Failed to parse expire time %s: %v", expireTimeStr, err)
					continue
				}
			}
		}

		// 确保时间带时区信息
		if expireTime.Location().String() == "UTC" {
			expireTime = expireTime.In(loc)
		}

		// 只添加未过期的IP
		if now.Before(expireTime) {
			newIPs[ip] = expireTime
			log.Printf("Added approved IP: %s (expire: %s, now: %s)", ip, expireTime.String(), now.String())
		} else {
			log.Printf("IP %s already expired (expire: %s, now: %s)", ip, expireTime.String(), now.String())
		}
	}

	if len(newIPs) > 0 || len(m.approvedIPs) > 0 {
		log.Printf("Synced %d approved IPs from database (previous: %d)", len(newIPs), len(m.approvedIPs))
	}

	m.approvedIPs = newIPs
}

func (m *Monitor) syncFromDB(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.loadApprovedFromDB()
		}
	}
}
