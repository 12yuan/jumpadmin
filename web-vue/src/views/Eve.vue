<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const countdown = ref(5)
const progress = ref(0)
const currentMessage = ref('')
const showTunnel = ref(false)

const messages = [
  { zh: '正在识别管理员权限...', en: 'Identifying admin privileges...' },
  { zh: '权限验证通过', en: 'Access granted' },
  { zh: '正在启动EVE导航系统', en: 'Starting EVE navigation system' },
  { zh: '建立时空隧道连接', en: 'Establishing wormhole connection' },
  { zh: '准备进入管理后台', en: 'Preparing to enter admin portal' }
]

let countdownInterval = null
let progressInterval = null

function updateMessage() {
  const msgIndex = Math.min(Math.floor((5 - countdown.value) / 1.2), messages.length - 1)
  currentMessage.value = messages[msgIndex]?.zh || messages[messages.length - 1].zh
}

onMounted(() => {
  setTimeout(() => {
    showTunnel.value = true
  }, 500)
  
  countdownInterval = setInterval(() => {
    countdown.value--
    updateMessage()
    if (countdown.value <= 0) {
      clearInterval(countdownInterval)
      window.location.href = '/admin.html'
    }
  }, 1000)
  
  progressInterval = setInterval(() => {
    if (progress.value < 100) {
      progress.value += 2
    }
  }, 100)
})

onUnmounted(() => {
  if (countdownInterval) clearInterval(countdownInterval)
  if (progressInterval) clearInterval(progressInterval)
})
</script>

<template>
  <div class="eve-container">
    <div class="scanlines"></div>
    <div class="glow-orb orb-1"></div>
    <div class="glow-orb orb-2"></div>
    
    <div class="content">
      <div class="eve-avatar">
        <div class="eve-circle"></div>
        <div class="eve-ring ring-1"></div>
        <div class="eve-ring ring-2"></div>
        <div class="eve-ring ring-3"></div>
        <div class="eve-core"></div>
      </div>
      
      <h1 class="title">EVE SYSTEM</h1>
      
      <div class="message" v-if="currentMessage">{{ currentMessage }}</div>
      
      <div class="countdown">
        <span class="count">{{ countdown }}</span>
        <span class="label">秒后进入后台</span>
      </div>
      
      <div class="progress-bar">
        <div class="progress" :style="{ width: progress + '%' }"></div>
      </div>
      
      <div class="skip-hint" @click="window.location.href = '/admin.html'">
        点击跳过 >>>
      </div>
    </div>
    
    <div class="tunnel" v-if="showTunnel">
      <div class="tunnel-ring" v-for="i in 20" :key="i"></div>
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
  overflow: hidden;
}

.eve-container {
  position: relative;
  min-height: 100vh;
  background: 
    radial-gradient(ellipse at 50% 50%, rgba(0, 255, 255, 0.15) 0%, transparent 60%),
    radial-gradient(ellipse at 20% 80%, rgba(255, 0, 255, 0.1) 0%, transparent 50%),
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
  opacity: 0.5;
  pointer-events: none;
}

.orb-1 {
  width: 500px;
  height: 500px;
  background: radial-gradient(circle, rgba(0, 255, 255, 0.4) 0%, transparent 70%);
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  animation: pulse-glow 3s ease-in-out infinite;
}

.orb-2 {
  width: 300px;
  height: 300px;
  background: radial-gradient(circle, rgba(255, 0, 255, 0.3) 0%, transparent 70%);
  bottom: -50px;
  right: -50px;
  animation: float 8s ease-in-out infinite reverse;
}

@keyframes pulse-glow {
  0%, 100% { opacity: 0.5; transform: translate(-50%, -50%) scale(1); }
  50% { opacity: 0.7; transform: translate(-50%, -50%) scale(1.1); }
}

@keyframes float {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(30px, 30px); }
}

.content {
  position: relative;
  z-index: 10;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 20px;
}

.eve-avatar {
  position: relative;
  width: 150px;
  height: 150px;
  margin-bottom: 40px;
}

.eve-circle {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 80px;
  height: 80px;
  background: radial-gradient(circle, #00ffff 0%, #0088aa 50%, transparent 70%);
  border-radius: 50%;
  transform: translate(-50%, -50%);
  box-shadow: 0 0 30px rgba(0, 255, 255, 0.5);
  animation: eve-pulse 2s ease-in-out infinite;
}

@keyframes eve-pulse {
  0%, 100% { box-shadow: 0 0 30px rgba(0, 255, 255, 0.5); }
  50% { box-shadow: 0 0 50px rgba(0, 255, 255, 0.8), 0 0 80px rgba(0, 255, 255, 0.4); }
}

.eve-ring {
  position: absolute;
  top: 50%;
  left: 50%;
  border: 1px solid rgba(0, 255, 255, 0.3);
  border-radius: 50%;
  transform: translate(-50%, -50%);
}

.ring-1 {
  width: 100px;
  height: 100px;
  animation: rotate 10s linear infinite;
}

.ring-2 {
  width: 120px;
  height: 120px;
  border-color: rgba(255, 0, 255, 0.3);
  animation: rotate 15s linear infinite reverse;
}

.ring-3 {
  width: 150px;
  height: 150px;
  border-color: rgba(0, 255, 255, 0.2);
  animation: rotate 20s linear infinite;
}

@keyframes rotate {
  from { transform: translate(-50%, -50%) rotate(0deg); }
  to { transform: translate(-50%, -50%) rotate(360deg); }
}

.eve-core {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 20px;
  height: 20px;
  background: #fff;
  border-radius: 50%;
  transform: translate(-50%, -50%);
  box-shadow: 0 0 20px #00ffff, 0 0 40px #00ffff;
}

.title {
  font-family: 'Orbitron', sans-serif;
  font-size: 2.5rem;
  font-weight: 900;
  letter-spacing: 8px;
  background: linear-gradient(90deg, #00ffff, #ff00ff, #00ffff);
  background-size: 200% auto;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: gradient-shift 3s linear infinite;
  margin-bottom: 30px;
}

@keyframes gradient-shift {
  0% { background-position: 0% center; }
  100% { background-position: 200% center; }
}

.message {
  font-size: 1.2rem;
  color: #00ffff;
  margin-bottom: 30px;
  text-align: center;
  min-height: 30px;
  animation: blink 1s ease-in-out infinite;
}

@keyframes blink {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.countdown {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 30px;
}

.count {
  font-family: 'Orbitron', sans-serif;
  font-size: 4rem;
  font-weight: 700;
  color: #ff00ff;
  text-shadow: 0 0 20px rgba(255, 0, 255, 0.5);
}

.label {
  font-size: 1rem;
  color: #666;
}

.progress-bar {
  width: 300px;
  height: 4px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 2px;
  overflow: hidden;
  margin-bottom: 30px;
}

.progress {
  height: 100%;
  background: linear-gradient(90deg, #00ffff, #ff00ff);
  transition: width 0.1s linear;
}

.skip-hint {
  color: #444;
  font-size: 0.9rem;
  cursor: pointer;
  transition: color 0.3s;
}

.skip-hint:hover {
  color: #00ffff;
}

.tunnel {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  perspective: 1000px;
  z-index: 5;
  overflow: hidden;
}

.tunnel-ring {
  position: absolute;
  top: 50%;
  left: 50%;
  border: 1px solid rgba(0, 255, 255, 0.1);
  border-radius: 50%;
  transform: translate(-50%, -50%);
  animation: tunnel-move 3s ease-in-out infinite;
}

.tunnel-ring:nth-child(1) { width: 10px; height: 10px; animation-delay: 0s; }
.tunnel-ring:nth-child(2) { width: 30px; height: 30px; animation-delay: 0.2s; }
.tunnel-ring:nth-child(3) { width: 50px; height: 50px; animation-delay: 0.4s; }
.tunnel-ring:nth-child(4) { width: 70px; height: 70px; animation-delay: 0.6s; }
.tunnel-ring:nth-child(5) { width: 90px; height: 90px; animation-delay: 0.8s; }
.tunnel-ring:nth-child(6) { width: 110px; height: 110px; animation-delay: 1s; }
.tunnel-ring:nth-child(7) { width: 130px; height: 130px; animation-delay: 1.2s; }
.tunnel-ring:nth-child(8) { width: 150px; height: 150px; animation-delay: 1.4s; }
.tunnel-ring:nth-child(9) { width: 170px; height: 170px; animation-delay: 1.6s; }
.tunnel-ring:nth-child(10) { width: 190px; height: 190px; animation-delay: 1.8s; }
.tunnel-ring:nth-child(11) { width: 210px; height: 210px; animation-delay: 2s; }
.tunnel-ring:nth-child(12) { width: 230px; height: 230px; animation-delay: 2.2s; }
.tunnel-ring:nth-child(13) { width: 250px; height: 250px; animation-delay: 2.4s; }
.tunnel-ring:nth-child(14) { width: 270px; height: 270px; animation-delay: 2.6s; }
.tunnel-ring:nth-child(15) { width: 290px; height: 290px; animation-delay: 2.8s; }
.tunnel-ring:nth-child(16) { width: 310px; height: 310px; animation-delay: 3s; }
.tunnel-ring:nth-child(17) { width: 330px; height: 330px; animation-delay: 3.2s; }
.tunnel-ring:nth-child(18) { width: 350px; height: 350px; animation-delay: 3.4s; }
.tunnel-ring:nth-child(19) { width: 370px; height: 370px; animation-delay: 3.6s; }
.tunnel-ring:nth-child(20) { width: 390px; height: 390px; animation-delay: 3.8s; }

@keyframes tunnel-move {
  0% { 
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.1);
  }
  50% {
    opacity: 1;
  }
  100% { 
    opacity: 0;
    transform: translate(-50%, -50%) scale(3);
  }
}
</style>
