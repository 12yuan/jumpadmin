<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'

const lang = ref('zh')
const pending = ref([])
const approved = ref([])
const rejected = ref([])
const isAdmin = ref(false)
const stats = ref({
  pending: 0,
  approved: 0,
  autoApproved: 0,
  adminApproved: 0,
  online: 0,
  today: 0
})
const activeTab = ref('approved')
const ws = ref(null)
const notifications = ref([])
const userCountdowns = ref({})
let refreshInterval = null

const t = computed(() => ({
  title: lang.value === 'zh' ? 'ADMIN PORTAL' : 'ADMIN PORTAL',
  pendingLabel: lang.value === 'zh' ? '待审批' : 'PENDING',
  approvedLabel: lang.value === 'zh' ? '已授权' : 'APPROVED',
  rejectedLabel: lang.value === 'zh' ? '已拒绝' : 'REJECTED',
  refreshBtn: lang.value === 'zh' ? '刷新' : 'REFRESH',
  noData: lang.value === 'zh' ? '暂无数据' : 'No data',
  username: lang.value === 'zh' ? '用户名' : 'Username',
  ip: 'IP',
  duration: lang.value === 'zh' ? '授权时长' : 'Duration',
  countdown: lang.value === 'zh' ? '倒计时' : 'Countdown',
  loginTime: lang.value === 'zh' ? '登录时间' : 'Login Time',
  expireTime: lang.value === 'zh' ? '过期时间' : 'Expire Time',
  status: lang.value === 'zh' ? '在线状态' : 'Status',
  action: lang.value === 'zh' ? '操作' : 'Actions',
  approve: lang.value === 'zh' ? '通过' : 'Approve',
  reject: lang.value === 'zh' ? '拒绝' : 'Reject',
  log: lang.value === 'zh' ? '日志' : 'Log',
  disconnect: lang.value === 'zh' ? '断开' : 'Disconnect',
  backHome: lang.value === 'zh' ? '返回首页' : 'Back to Home'
}))

const auth = btoa('admin:admin')

async function checkAdmin() {
  try {
    const res = await fetch('/api/myip')
    const data = await res.json()
    isAdmin.value = data.isAdmin === true
  } catch (e) {
    console.error('Check admin failed:', e)
  }
}

async function fetchAPI(url, options = {}) {
  try {
    const res = await fetch(url, {
      ...options,
      headers: {
        'Authorization': `Basic ${auth}`,
        ...options.headers
      }
    })
    if (!res.ok) {
      console.error('API error:', res.status, url)
      return []
    }
    return await res.json() || []
  } catch (e) {
    console.error('Fetch error:', url, e)
    return []
  }
}

async function loadStats() {
  try {
    const data = await fetchAPI('/admin/api/stats')
    if (data) {
      stats.value = data
    }
  } catch (e) {
    console.error('Load stats failed:', e)
  }
}

async function loadPending() {
  try {
    const data = await fetchAPI('/admin/api/pending')
    pending.value = data || []
    stats.value.pending = pending.value.length
  } catch (e) {
    console.error('Load pending failed:', e)
    pending.value = []
  }
}

async function loadApproved() {
  try {
    const data = await fetchAPI('/admin/api/approved')
    approved.value = data || []
    let online = 0
    let autoApproved = 0
    let adminApproved = 0
    approved.value.forEach(u => { 
      if (u.is_online) online++
      if (u.auto_approved === 1) autoApproved++
      else adminApproved++
    })
    stats.value.approved = approved.value.length
    stats.value.online = online
    stats.value.autoApproved = autoApproved
    stats.value.adminApproved = adminApproved
  } catch (e) {
    console.error('Load approved failed:', e)
    approved.value = []
  }
}

async function loadRejected() {
  try {
    const data = await fetchAPI('/admin/api/rejected')
    rejected.value = data || []
  } catch (e) {
    console.error('Load rejected failed:', e)
    rejected.value = []
  }
}

async function approveUser(id) {
  try {
    await fetchAPI(`/admin/api/approve/${id}`, { method: 'POST' })
    loadPending()
    loadApproved()
    loadStats()
  } catch (e) {
    console.error('Approve failed:', e)
  }
}

async function rejectUser(id) {
  try {
    await fetchAPI(`/admin/api/reject/${id}`, { method: 'POST' })
    loadPending()
    loadRejected()
    loadStats()
  } catch (e) {
    console.error('Reject failed:', e)
  }
}

async function kickUser(id) {
  try {
    await fetchAPI(`/admin/api/kick/${id}`, { method: 'POST' })
    loadApproved()
  } catch (e) {
    console.error('Kick failed:', e)
  }
}

function setLang(l) {
  lang.value = l
}

function showTab(tab) {
  activeTab.value = tab
}

function goHome() {
  window.location.href = '/index.html'
}

function connectWebSocket() {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  ws.value = new WebSocket(`${protocol}//${window.location.host}/admin/ws`)
  
  ws.value.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data)
      if (data.type === 'new_application' || data.type === 'approved' || data.type === 'rejected') {
        loadPending()
        loadApproved()
        loadStats()
      }
    } catch (e) {
      console.error('WebSocket message error:', e)
    }
  }
  
  ws.value.onclose = () => {
    setTimeout(connectWebSocket, 3000)
  }
}

function formatDuration(minutes) {
  if (!minutes) return '-'
  if (minutes < 60) return `${minutes}分钟`
  if (minutes < 1440) return `${Math.floor(minutes/60)}小时`
  return `${Math.floor(minutes/1440)}天`
}

function formatTime(timeStr) {
  if (!timeStr) return '-'
  return new Date(timeStr).toLocaleString('zh-CN', { 
    year: 'numeric', 
    month: '2-digit', 
    day: '2-digit', 
    hour: '2-digit', 
    minute: '2-digit', 
    second: '2-digit' 
  })
}

function getCountdown(expireTime) {
  if (!expireTime) return '-'
  const expire = new Date(expireTime).getTime()
  const now = Date.now()
  const remaining = Math.max(0, Math.floor((expire - now) / 1000))
  
  if (remaining <= 0) return '已过期'
  
  const hours = Math.floor(remaining / 3600)
  const minutes = Math.floor((remaining % 3600) / 60)
  const seconds = remaining % 60
  
  if (hours > 0) return `${hours}小时${minutes}分`
  if (minutes > 0) return `${minutes}分${seconds}秒`
  return `${seconds}秒`
}

function startCountdowns() {
  Object.values(userCountdowns.value).forEach(clearInterval)
  userCountdowns.value = {}
  
  approved.value.forEach(u => {
    if (u.expire_time && u.expire_time.Time) {
      userCountdowns.value[u.id] = setInterval(() => {
        const idx = approved.value.findIndex(x => x.id === u.id)
        if (idx !== -1) {
          approved.value[idx].remaining = getCountdown(u.expire_time.Time)
        }
      }, 1000)
    }
  })
}

onMounted(() => {
  checkAdmin()
  loadStats()
  loadPending()
  loadApproved()
  loadRejected()
  connectWebSocket()
  
  refreshInterval = setInterval(() => {
    loadStats()
    loadApproved()
  }, 5000)
})

onUnmounted(() => {
  if (ws.value) ws.value.close()
  if (refreshInterval) clearInterval(refreshInterval)
  Object.values(userCountdowns.value).forEach(clearInterval)
})
</script>

<template>
  <div class="cyber-container">
    <div class="scanlines"></div>
    <div class="glow-orb orb-1"></div>
    <div class="glow-orb orb-2"></div>
    <div class="grid-bg"></div>
    
    <div class="container">
      <div class="header">
        <h1>🎛️ {{ t.title }}</h1>
        <div class="header-right">
          <div class="bell-container" @click="notifications = []">
            <span class="bell">🔔</span>
            <span class="bell-badge" v-if="pending.length">{{ pending.length }}</span>
          </div>
          <div class="lang-switch">
            <button :class="{ active: lang === 'zh' }" @click="setLang('zh')">中文</button>
            <button :class="{ active: lang === 'en' }" @click="setLang('en')">EN</button>
          </div>
        </div>
      </div>

      <div class="stats">
        <div class="stat-card">
          <div class="stat-icon">⏳</div>
          <div class="stat-value">{{ stats.pending }}</div>
          <div class="stat-label">{{ t.pendingLabel }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-icon">✓</div>
          <div class="stat-value">{{ stats.approved }}</div>
          <div class="stat-label">{{ t.approvedLabel }}</div>
        </div>
        <div class="stat-card stat-blue">
          <div class="stat-icon">🤖</div>
          <div class="stat-value">{{ stats.autoApproved }}</div>
          <div class="stat-label">AUTO</div>
        </div>
        <div class="stat-card stat-magenta">
          <div class="stat-icon">👤</div>
          <div class="stat-value">{{ stats.adminApproved }}</div>
          <div class="stat-label">ADMIN</div>
        </div>
        <div class="stat-card stat-green">
          <div class="stat-icon">📱</div>
          <div class="stat-value">{{ stats.online }}</div>
          <div class="stat-label">ONLINE</div>
        </div>
        <div class="stat-card stat-yellow">
          <div class="stat-icon">📊</div>
          <div class="stat-value">{{ stats.today }}</div>
          <div class="stat-label">TODAY</div>
        </div>
      </div>

      <div class="tabs">
        <button :class="['tab', { active: activeTab === 'approved' }]" @click="showTab('approved'); loadApproved();">
          {{ t.approvedLabel }}
        </button>
        <button :class="['tab', { active: activeTab === 'pending' }]" @click="showTab('pending'); loadPending();">
          {{ t.pendingLabel }}
        </button>
        <button :class="['tab', { active: activeTab === 'rejected' }]" @click="showTab('rejected'); loadRejected();">
          {{ t.rejectedLabel }}
        </button>
      </div>

      <div class="card" v-show="activeTab === 'approved'">
        <div class="card-header">
          <span>{{ t.approvedLabel }}</span>
          <button class="refresh-btn" @click="loadApproved(); loadStats();">{{ t.refreshBtn }}</button>
        </div>
        <div v-if="approved.length === 0" class="empty-state">{{ t.noData }}</div>
        <table v-else>
          <thead>
            <tr>
              <th>{{ t.ip }}</th>
              <th>{{ t.username }}</th>
              <th>{{ t.duration }}</th>
              <th>{{ t.countdown }}</th>
              <th>{{ t.loginTime }}</th>
              <th>{{ t.expireTime }}</th>
              <th>{{ t.status }}</th>
              <th>{{ t.action }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="isAdmin" class="admin-row">
              <td><code>{{ stats.adminIp || '主设备' }}</code></td>
              <td>管理员</td>
              <td>永久</td>
              <td class="countdown">永久在线</td>
              <td>--</td>
              <td>--</td>
              <td>
                <span class="status-dot online"></span>
                在线
              </td>
              <td>--</td>
            </tr>
            <tr v-for="u in approved" :key="u.id" :class="{ offline: !u.is_online }">
              <td><code>{{ u.ip }}</code></td>
              <td>{{ u.username }}</td>
              <td>{{ formatDuration(u.duration) }}</td>
              <td class="countdown">{{ u.remaining || getCountdown(u.expire_time?.Time) }}</td>
              <td>{{ formatTime(u.created_at) }}</td>
              <td>{{ formatTime(u.expire_time?.Time) }}</td>
              <td>
                <span class="status-dot" :class="u.is_online ? 'online' : 'offline'"></span>
                {{ u.is_online ? '在线' : '离线' }}
              </td>
              <td>
                <button class="btn btn-log" @click="window.open('/admin/api/history/' + u.id, '_blank')">{{ t.log }}</button>
                <button class="btn btn-disconnect" v-if="u.is_online" @click="kickUser(u.id)">{{ t.disconnect }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="card" v-show="activeTab === 'pending'">
        <div class="card-header">
          <span>{{ t.pendingLabel }}</span>
          <button class="refresh-btn" @click="loadPending()">{{ t.refreshBtn }}</button>
        </div>
        <div v-if="pending.length === 0" class="empty-state">{{ t.noData }}</div>
        <table v-else>
          <thead>
            <tr>
              <th>{{ t.username }}</th>
              <th>IP</th>
              <th>{{ t.duration }}</th>
              <th>{{ t.purpose }}</th>
              <th>{{ t.loginTime }}</th>
              <th>{{ t.action }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in pending" :key="u.id">
              <td>{{ u.username }}</td>
              <td><code>{{ u.ip }}</code></td>
              <td>{{ formatDuration(u.duration) }}</td>
              <td>{{ u.purpose }}</td>
              <td>{{ formatTime(u.created_at) }}</td>
              <td>
                <button class="btn btn-approve" @click="approveUser(u.id)">{{ t.approve }}</button>
                <button class="btn btn-reject" @click="rejectUser(u.id)">{{ t.reject }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="card" v-show="activeTab === 'rejected'">
        <div class="card-header">
          <span>{{ t.rejectedLabel }}</span>
          <button class="refresh-btn" @click="loadRejected()">{{ t.refreshBtn }}</button>
        </div>
        <div v-if="rejected.length === 0" class="empty-state">{{ t.noData }}</div>
        <table v-else>
          <thead>
            <tr>
              <th>{{ t.username }}</th>
              <th>IP</th>
              <th>{{ t.duration }}</th>
              <th>{{ t.loginTime }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in rejected" :key="u.id">
              <td>{{ u.username }}</td>
              <td><code>{{ u.ip }}</code></td>
              <td>{{ formatDuration(u.duration) }}</td>
              <td>{{ formatTime(u.created_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="footer-link">
        <a href="javascript:void(0)" @click="goHome">{{ t.backHome }}</a>
      </div>
    </div>
  </div>
</template>

<style>
@import url('https://fonts.googleapis.com/css2?family=Orbitron:wght@400;700;900&family=Share+Tech+Mono&display=swap');

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Share Tech Mono', monospace;
  background: #0a0a0f;
  color: #e0e0e0;
  min-height: 100vh;
}

.cyber-container {
  position: relative;
  min-height: 100vh;
  background: 
    radial-gradient(ellipse at 20% 20%, rgba(0, 255, 255, 0.08) 0%, transparent 50%),
    radial-gradient(ellipse at 80% 80%, rgba(255, 0, 255, 0.08) 0%, transparent 50%),
    linear-gradient(180deg, #0a0a0f 0%, #0f0f1a 100%);
}

.scanlines {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  background: repeating-linear-gradient(0deg, transparent, transparent 2px, rgba(0, 0, 0, 0.1) 2px, rgba(0, 0, 0, 0.1) 4px);
  z-index: 1000;
  animation: scanline-move 8s linear infinite;
}

@keyframes scanline-move {
  0% { transform: translateY(0); }
  100% { transform: translateY(4px); }
}

.glow-orb {
  position: fixed;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.4;
  pointer-events: none;
  z-index: -1;
}

.orb-1 {
  width: 400px;
  height: 400px;
  background: radial-gradient(circle, rgba(0, 255, 255, 0.3) 0%, transparent 70%);
  top: -100px;
  left: -100px;
  animation: float 6s ease-in-out infinite;
}

.orb-2 {
  width: 300px;
  height: 300px;
  background: radial-gradient(circle, rgba(255, 0, 255, 0.3) 0%, transparent 70%);
  bottom: -50px;
  right: -50px;
  animation: float 8s ease-in-out infinite reverse;
}

@keyframes float {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(30px, 30px); }
}

.grid-bg {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-image: 
    linear-gradient(rgba(0, 255, 255, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 255, 255, 0.03) 1px, transparent 1px);
  background-size: 50px 50px;
  pointer-events: none;
  z-index: 0;
}

.container {
  max-width: 1400px;
  margin: 0 auto;
  padding: 30px 20px;
  position: relative;
  z-index: 1;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
}

.header h1 {
  font-family: 'Orbitron', sans-serif;
  font-size: 2rem;
  background: linear-gradient(90deg, #00ffff, #ff00ff);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 20px;
}

.bell-container {
  position: relative;
  cursor: pointer;
  font-size: 1.5rem;
}

.bell-badge {
  position: absolute;
  top: -5px;
  right: -5px;
  background: #ff3864;
  color: #fff;
  font-size: 0.7rem;
  padding: 2px 6px;
  border-radius: 10px;
}

.lang-switch button {
  background: transparent;
  border: 1px solid #333;
  color: #666;
  padding: 8px 16px;
  cursor: pointer;
  margin-left: 5px;
  border-radius: 4px;
  font-family: 'Share Tech Mono', monospace;
  transition: all 0.3s;
}

.lang-switch button.active {
  background: linear-gradient(90deg, #00ffff, #ff00ff);
  border-color: transparent;
  color: #000;
  font-weight: bold;
}

.stats {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 15px;
  margin-bottom: 30px;
}

.stat-card {
  background: rgba(20, 20, 30, 0.8);
  border-radius: 4px;
  padding: 20px;
  text-align: center;
  border: 1px solid #222;
}

.stat-icon {
  font-size: 1.5rem;
  margin-bottom: 10px;
}

.stat-value {
  font-family: 'Orbitron', sans-serif;
  font-size: 2rem;
  font-weight: bold;
  color: #00ffff;
}

.stat-label {
  font-size: 0.8rem;
  color: #666;
  margin-top: 5px;
}

.stat-card.stat-blue .stat-value { color: #00aaff; }
.stat-card.stat-magenta .stat-value { color: #ff00ff; }
.stat-card.stat-green .stat-value { color: #39ff14; }
.stat-card.stat-yellow .stat-value { color: #ffaa00; }

.tabs {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
}

.tab {
  padding: 12px 24px;
  background: rgba(0, 0, 0, 0.3);
  border: 1px solid #333;
  border-radius: 4px;
  color: #666;
  cursor: pointer;
  transition: all 0.3s;
  font-family: 'Share Tech Mono', monospace;
}

.tab:hover {
  border-color: #00ffff;
  color: #00ffff;
}

.tab.active {
  background: linear-gradient(90deg, #00ffff, #ff00ff);
  border-color: transparent;
  color: #000;
}

.card {
  background: rgba(20, 20, 30, 0.8);
  border-radius: 4px;
  padding: 20px;
  border: 1px solid #222;
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  font-size: 1.2rem;
  font-weight: bold;
}

.refresh-btn {
  padding: 8px 16px;
  background: transparent;
  border: 1px solid #333;
  color: #00ffff;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s;
}

.refresh-btn:hover {
  background: #00ffff;
  color: #000;
}

.empty-state {
  text-align: center;
  color: #444;
  padding: 40px;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th, td {
  padding: 12px 8px;
  text-align: left;
  border-bottom: 1px solid #222;
}

th {
  color: #666;
  font-weight: 500;
  font-size: 0.85rem;
  white-space: nowrap;
}

td {
  font-size: 0.9rem;
}

tr.offline {
  opacity: 0.5;
}

.countdown {
  color: #ffaa00;
  font-family: 'Orbitron', sans-serif;
}

code {
  color: #00ffff;
  background: rgba(0, 255, 255, 0.1);
  padding: 2px 8px;
  border-radius: 3px;
}

.btn {
  padding: 6px 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  margin-right: 5px;
  font-size: 0.8rem;
}

.btn-approve {
  background: #39ff14;
  color: #000;
}

.btn-reject {
  background: #ff3864;
  color: #fff;
}

.btn-log {
  background: #00aaff;
  color: #fff;
}

.btn-disconnect {
  background: #ff6600;
  color: #fff;
}

.status-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-right: 5px;
}

.status-dot.online { background: #39ff14; box-shadow: 0 0 5px #39ff14; }
.status-dot.offline { background: #666; }

.footer-link {
  text-align: center;
  margin-top: 30px;
}

.footer-link a {
  color: #00ffff;
  text-decoration: none;
  border: 1px solid #00ffff;
  padding: 10px 20px;
  border-radius: 4px;
  transition: all 0.3s;
}

.footer-link a:hover {
  background: rgba(0, 255, 255, 0.1);
}

@media (max-width: 768px) {
  .stats {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .header {
    flex-direction: column;
    gap: 15px;
  }
  
  table {
    font-size: 0.8rem;
  }
  
  th, td {
    padding: 8px 4px;
  }
}
</style>
