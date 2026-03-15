<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'

const username = ref('')
const duration = ref(5)
const purpose = ref('')
const status = ref('')
const ip = ref('')
const isApproved = ref(false)
const countdown = ref(0)
const ws = ref(null)
const gameVisible = ref(false)
const ballPos = ref({ x: 50, y: 50 })
const ballVel = ref({ x: 2, y: 2 })
const paddlePos = ref(50)
const score = ref(0)
const lang = ref('zh')

const t = computed(() => ({
  title: lang.value === 'zh' ? 'SSH访问申请' : 'SSH Access Application',
  subtitle: lang.value === 'zh' ? '跳板机授权系统' : 'JumpServer Auth System',
  usernameLabel: lang.value === 'zh' ? '用户名' : 'Username',
  usernamePlaceholder: lang.value === 'zh' ? '请输入用户名' : 'Enter username',
  durationLabel: lang.value === 'zh' ? '授权时长' : 'Duration',
  purposeLabel: lang.value === 'zh' ? '用途说明' : 'Purpose',
  purposePlaceholder: lang.value === 'zh' ? '请简述访问目的' : 'Briefly describe your purpose',
  submitBtn: lang.value === 'zh' ? '提交申请' : 'Submit Application',
  approved: lang.value === 'zh' ? '已授权' : 'Approved',
  pending: lang.value === 'zh' ? '待审批' : 'Pending',
  applyHint: lang.value === 'zh' ? '申请已提交，请等待审批...' : 'Application submitted, waiting for approval...',
  successMsg: lang.value === 'zh' ? '您已获得授权，请重新登录SSH' : 'You are authorized, please reconnect SSH',
  adminLink: lang.value === 'zh' ? '管理员入口' : 'Admin Portal'
}))

let countdownInterval = null
let gameInterval = null

const durations = [
  { value: 5, label: '5分钟' },
  { value: 30, label: '30分钟' },
  { value: 60, label: '1小时' },
  { value: 120, label: '2小时' },
  { value: 360, label: '6小时' },
  { value: 720, label: '12小时' },
  { value: 1440, label: '24小时' }
]

async function checkStatus() {
  try {
    const res = await fetch(`/api/myip`)
    const data = await res.json()
    ip.value = data.ip
    isApproved.value = data.isApproved
    status.value = data.status
    
    if (data.isAdmin === true) {
      window.location.href = '/eve.html'
      return
    }
    
    if (data.expireTime) {
      const expire = new Date(data.expireTime).getTime()
      const now = Date.now()
      countdown.value = Math.max(0, Math.floor((expire - now) / 1000))
      if (countdown.value > 0 && !countdownInterval) {
        countdownInterval = setInterval(() => {
          countdown.value--
          if (countdown.value <= 0) {
            clearInterval(countdownInterval)
            checkStatus()
          }
        }, 1000)
      }
    }
  } catch (e) {
    console.error('Status check failed:', e)
  }
}

function connectWebSocket() {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  ws.value = new WebSocket(`${protocol}//${window.location.host}/api/ws`)
  
  ws.value.onmessage = (event) => {
    const data = JSON.parse(event.data)
    if (data.type === 'approved') {
      isApproved.value = true
      status.value = 'approved'
      checkStatus()
    }
  }
  
  ws.value.onclose = () => {
    setTimeout(connectWebSocket, 3000)
  }
}

async function submitApplication() {
  if (!username.value.trim()) return
  
  gameVisible.value = true
  startGame()
  
  try {
    await fetch('/api/apply', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        username: username.value,
        duration: duration.value,
        purpose: purpose.value
      })
    })
    
    status.value = 'pending'
    
    setTimeout(() => {
      checkStatus()
    }, 3000)
  } catch (e) {
    console.error('Apply failed:', e)
  }
}

function startGame() {
  gameInterval = setInterval(() => {
    ballPos.value.x += ballVel.value.x
    ballPos.value.y += ballVel.value.y
    
    if (ballPos.value.x <= 0 || ballPos.value.x >= 100) {
      ballVel.value.x *= -1
    }
    if (ballPos.value.y <= 0) {
      ballVel.value.y *= -1
    }
    if (ballPos.value.y >= 95 && 
        ballPos.value.x >= paddlePos.value - 10 && 
        ballPos.value.x <= paddlePos.value + 10) {
      ballVel.value.y *= -1
      score.value++
    }
  }, 50)
}

function stopGame() {
  clearInterval(gameInterval)
  gameInterval = null
}

function setLang(l) {
  lang.value = l
}

onMounted(() => {
  checkStatus()
  connectWebSocket()
})

onUnmounted(() => {
  if (ws.value) ws.value.close()
  if (countdownInterval) clearInterval(countdownInterval)
  if (gameInterval) clearInterval(gameInterval)
})
</script>

<template>
  <div class="cyber-container">
    <div class="scanlines"></div>
    <div class="glow-orb orb-1"></div>
    <div class="glow-orb orb-2"></div>
    
    <div class="container">
      <div class="header">
        <div class="glitch-title" data-text="SSH ACCESS">SSH ACCESS</div>
        <p class="subtitle">{{ t.subtitle }}</p>
        <div class="lang-switch">
          <button :class="{ active: lang === 'zh' }" @click="setLang('zh')">中文</button>
          <button :class="{ active: lang === 'en' }" @click="setLang('en')">EN</button>
        </div>
      </div>

      <div v-if="isApproved && countdown > 0" class="status-card approved">
        <div class="status-icon">✓</div>
        <h2>{{ t.approved }}</h2>
        <p>{{ t.successMsg }}</p>
        <p class="countdown">页面将在 {{ countdown }} 秒后自动关闭</p>
        <a href="/admin.html" class="admin-link">{{ t.adminLink }}</a>
      </div>

      <div v-else-if="status === 'pending'" class="status-card pending">
        <div class="status-icon">⏳</div>
        <h2>{{ t.pending }}</h2>
        <p>{{ t.applyHint }}</p>
        <div v-if="gameVisible" class="game-area">
          <div class="game-ball" :style="{ left: ballPos.x + '%', top: ballPos.y + '%' }"></div>
          <div class="game-paddle" :style="{ left: paddlePos + '%' }"></div>
          <div class="game-score">{{ score }}</div>
        </div>
      </div>

      <div v-else class="apply-card">
        <form @submit.prevent="submitApplication">
          <div class="form-group">
            <label>{{ t.usernameLabel }}</label>
            <input v-model="username" :placeholder="t.usernamePlaceholder" required />
            <div class="input-line"></div>
          </div>
          
          <div class="form-group">
            <label>{{ t.durationLabel }}</label>
            <select v-model="duration">
              <option v-for="d in durations" :key="d.value" :value="d.value">
                {{ d.label }}
              </option>
            </select>
          </div>
          
          <div class="form-group">
            <label>{{ t.purposeLabel }}</label>
            <textarea v-model="purpose" :placeholder="t.purposePlaceholder" rows="3"></textarea>
          </div>
          
          <button type="submit" class="submit-btn">
            <span class="btn-text">{{ t.submitBtn }}</span>
            <span class="btn-glitch"></span>
          </button>
        </form>
        
        <div class="info">
          <p>IP: <code>{{ ip }}</code></p>
          <p v-if="countdown > 0">剩余时间: {{ countdown }}秒</p>
        </div>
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
  overflow-x: hidden;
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
  background: repeating-linear-gradient(
    0deg,
    transparent,
    transparent 2px,
    rgba(0, 0, 0, 0.1) 2px,
    rgba(0, 0, 0, 0.1) 4px
  );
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

.container {
  max-width: 600px;
  margin: 0 auto;
  padding: 60px 20px;
  position: relative;
  z-index: 1;
}

.header {
  text-align: center;
  margin-bottom: 50px;
}

.glitch-title {
  font-family: 'Orbitron', sans-serif;
  font-size: 3rem;
  font-weight: 900;
  letter-spacing: 8px;
  background: linear-gradient(90deg, #00ffff, #ff00ff, #00ffff);
  background-size: 200% auto;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: gradient-shift 3s linear infinite;
  position: relative;
  text-shadow: 0 0 30px rgba(0, 255, 255, 0.5);
}

@keyframes gradient-shift {
  0% { background-position: 0% center; }
  100% { background-position: 200% center; }
}

.subtitle {
  color: #666;
  font-size: 1rem;
  letter-spacing: 4px;
  margin-top: 10px;
}

.lang-switch {
  margin-top: 30px;
}

.lang-switch button {
  background: transparent;
  border: 1px solid #333;
  color: #666;
  padding: 10px 20px;
  cursor: pointer;
  margin: 0 5px;
  border-radius: 4px;
  font-family: 'Share Tech Mono', monospace;
  transition: all 0.3s;
  position: relative;
  overflow: hidden;
}

.lang-switch button::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(0, 255, 255, 0.2), transparent);
  transition: left 0.5s;
}

.lang-switch button:hover::before {
  left: 100%;
}

.lang-switch button.active {
  background: linear-gradient(90deg, #00ffff, #ff00ff);
  border-color: transparent;
  color: #000;
  font-weight: bold;
  box-shadow: 0 0 20px rgba(0, 255, 255, 0.4);
}

.status-card {
  background: rgba(20, 20, 30, 0.8);
  border-radius: 4px;
  padding: 50px;
  text-align: center;
  border: 1px solid #333;
  position: relative;
  overflow: hidden;
}

.status-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 2px;
}

.status-card.approved {
  border-color: rgba(57, 255, 20, 0.5);
}

.status-card.approved::before {
  background: linear-gradient(90deg, transparent, #39ff14, transparent);
  animation: scan 2s linear infinite;
}

.status-card.pending {
  border-color: rgba(255, 170, 0, 0.5);
}

.status-card.pending::before {
  background: linear-gradient(90deg, transparent, #ffaa00, transparent);
  animation: scan 2s linear infinite;
}

@keyframes scan {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}

.status-icon {
  font-size: 4rem;
  margin-bottom: 20px;
  animation: pulse 2s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.8; transform: scale(1.05); }
}

.status-card h2 {
  font-family: 'Orbitron', sans-serif;
  font-size: 2rem;
  margin-bottom: 15px;
  letter-spacing: 4px;
}

.status-card.approved h2 {
  color: #39ff14;
  text-shadow: 0 0 20px rgba(57, 255, 20, 0.5);
}

.status-card.pending h2 {
  color: #ffaa00;
  text-shadow: 0 0 20px rgba(255, 170, 0, 0.5);
}

.countdown {
  color: #666;
  margin-top: 30px;
  font-size: 0.9rem;
}

.admin-link {
  display: inline-block;
  margin-top: 40px;
  color: #00ffff;
  text-decoration: none;
  border: 1px solid #00ffff;
  padding: 12px 30px;
  border-radius: 4px;
  transition: all 0.3s;
  font-family: 'Share Tech Mono', monospace;
}

.admin-link:hover {
  background: rgba(0, 255, 255, 0.1);
  box-shadow: 0 0 20px rgba(0, 255, 255, 0.3);
}

.apply-card {
  background: rgba(20, 20, 30, 0.8);
  border-radius: 4px;
  padding: 40px;
  border: 1px solid #222;
}

.form-group {
  margin-bottom: 30px;
  position: relative;
}

.form-group label {
  display: block;
  margin-bottom: 12px;
  color: #00ffff;
  font-size: 0.9rem;
  letter-spacing: 2px;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 16px 20px;
  background: rgba(10, 10, 15, 0.8);
  border: 1px solid #333;
  border-radius: 4px;
  color: #e0e0e0;
  font-size: 1rem;
  font-family: 'Share Tech Mono', monospace;
  transition: all 0.3s;
}

.form-group input:focus,
.form-group select:focus,
.form-group textarea:focus {
  outline: none;
  border-color: #00ffff;
  box-shadow: 0 0 15px rgba(0, 255, 255, 0.2), inset 0 0 10px rgba(0, 255, 255, 0.05);
}

.form-group select {
  cursor: pointer;
  appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' fill='%2300ffff'%3E%3Cpath d='M6 8L1 3h10z'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 15px center;
}

.input-line {
  position: absolute;
  bottom: 0;
  left: 0;
  width: 0;
  height: 2px;
  background: linear-gradient(90deg, #00ffff, #ff00ff);
  transition: width 0.3s;
}

.form-group input:focus + .input-line {
  width: 100%;
}

.submit-btn {
  width: 100%;
  padding: 18px;
  background: linear-gradient(90deg, rgba(0, 255, 255, 0.1), rgba(255, 0, 255, 0.1));
  border: 2px solid #00ffff;
  border-radius: 4px;
  color: #00ffff;
  font-size: 1.1rem;
  font-family: 'Orbitron', sans-serif;
  font-weight: 700;
  letter-spacing: 3px;
  cursor: pointer;
  transition: all 0.3s;
  position: relative;
  overflow: hidden;
}

.submit-btn:hover {
  background: linear-gradient(90deg, rgba(0, 255, 255, 0.2), rgba(255, 0, 255, 0.2));
  box-shadow: 0 0 30px rgba(0, 255, 255, 0.4), 0 0 60px rgba(0, 255, 255, 0.2);
  transform: translateY(-2px);
}

.submit-btn:active {
  transform: translateY(0);
}

.info {
  margin-top: 30px;
  text-align: center;
  color: #444;
  font-size: 0.85rem;
}

.info code {
  color: #00ffff;
  background: rgba(0, 255, 255, 0.1);
  padding: 4px 10px;
  border-radius: 3px;
  border: 1px solid rgba(0, 255, 255, 0.2);
}

.game-area {
  position: relative;
  width: 250px;
  height: 180px;
  margin: 30px auto;
  background: rgba(0, 0, 0, 0.5);
  border: 1px solid #333;
  border-radius: 4px;
  overflow: hidden;
}

.game-ball {
  position: absolute;
  width: 12px;
  height: 12px;
  background: #ff00ff;
  border-radius: 50%;
  transform: translate(-50%, -50%);
  box-shadow: 0 0 15px #ff00ff;
}

.game-paddle {
  position: absolute;
  bottom: 10px;
  width: 50px;
  height: 6px;
  background: #00ffff;
  border-radius: 3px;
  transform: translateX(-50%);
  box-shadow: 0 0 10px #00ffff;
}

.game-score {
  position: absolute;
  top: 15px;
  right: 15px;
  color: #444;
  font-size: 1.5rem;
  font-family: 'Orbitron', sans-serif;
}

@media (max-width: 480px) {
  .glitch-title {
    font-size: 1.8rem;
    letter-spacing: 4px;
  }
  
  .apply-card {
    padding: 25px;
  }
  
  .status-card {
    padding: 30px;
  }
}
</style>
