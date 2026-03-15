const VisualConfig = {
    matrixSpeed: 50,
    scanlineSpeed: 8,
    glowIntensity: 1,
    theme: 'neon',
    
    colors: {
        neon: {
            primary: '#00ffff',
            secondary: '#ff00ff',
            accent: '#ffff00',
            success: '#39ff14',
            warning: '#ffaa00',
            danger: '#ff3864',
            background: '#0a0a0a'
        },
        matrix: {
            primary: '#00ff00',
            secondary: '#00ff00',
            accent: '#00ff00',
            success: '#00ff00',
            warning: '#00ff00',
            danger: '#00ff00',
            background: '#000000'
        },
        amber: {
            primary: '#ffaa00',
            secondary: '#ff6600',
            accent: '#ffcc00',
            success: '#ffaa00',
            warning: '#ffcc00',
            danger: '#ff3300',
            background: '#1a1000'
        }
    },
    
    themes: ['neon', 'matrix', 'amber']
};

const VisualSystem = {
    initialized: false,
    
    init(options = {}) {
        if (this.initialized) return;
        
        this.config = { ...VisualConfig, ...options };
        this.addScanlines();
        this.addMovingBar();
        
        if (options.matrix !== false) {
            this.initMatrixRain();
        }
        
        this.initialized = true;
        console.log('[VisualSystem] Initialized');
    },
    
    addScanlines() {
        if (document.querySelector('.scanlines')) return;
        
        const scanlines = document.createElement('div');
        scanlines.className = 'scanlines';
        document.body.appendChild(scanlines);
    },
    
    addMovingBar() {
        if (document.querySelector('.scanlines-moving-bar')) return;
        
        const bar = document.createElement('div');
        bar.className = 'scanlines-moving-bar';
        document.body.appendChild(bar);
    },
    
    setTheme(themeName) {
        if (!this.config.themes.includes(themeName)) return;
        
        document.body.setAttribute('data-theme', themeName);
        this.config.theme = themeName;
        
        localStorage.setItem('visual-theme', themeName);
        console.log('[VisualSystem] Theme changed to:', themeName);
    },
    
    triggerSubmitEffect() {
        const bar = document.querySelector('.scanlines-moving-bar');
        if (bar) {
            bar.style.animationDuration = '0.5s';
            bar.style.opacity = '0.6';
            setTimeout(() => {
                bar.style.animationDuration = '4s';
                bar.style.opacity = '0.3';
            }, 1000);
        }
        
        document.body.classList.add('glitch-trigger');
        setTimeout(() => {
            document.body.classList.remove('glitch-trigger');
        }, 500);
    },
    
    triggerSuccessEffect() {
        const scanlines = document.querySelector('.scanlines');
        if (scanlines) {
            scanlines.classList.add('scanlines-active');
            setTimeout(() => {
                scanlines.classList.remove('scanlines-active');
            }, 2000);
        }
    },
    
    triggerAlertEffect() {
        const scanlines = document.querySelector('.scanlines');
        if (scanlines) {
            scanlines.classList.add('scanlines-alert');
            setTimeout(() => {
                scanlines.classList.remove('scanlines-alert');
            }, 3000);
        }
    },
    
    animateNumber(elementId, targetNumber) {
        const element = document.getElementById(elementId);
        if (!element) return;
        
        const current = parseInt(element.textContent) || 0;
        const diff = targetNumber - current;
        const duration = 500;
        const steps = 20;
        const stepDuration = duration / steps;
        const increment = diff / steps;
        
        let step = 0;
        const timer = setInterval(() => {
            step++;
            element.textContent = Math.round(current + increment * step);
            
            if (step >= steps) {
                element.textContent = targetNumber;
                clearInterval(timer);
            }
        }, stepDuration);
    },
    
    initMatrixRain() {
        const canvas = document.createElement('canvas');
        canvas.id = 'matrixCanvas';
        canvas.style.cssText = 'position:fixed;top:0;left:0;width:100%;height:100%;z-index:-1;opacity:0.3;';
        document.body.appendChild(canvas);
        
        const ctx = canvas.getContext('2d');
        canvas.width = window.innerWidth;
        canvas.height = window.innerHeight;
        
        const chars = 'アイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヲン0123456789ABCDEF';
        const fontSize = 16;
        const columns = canvas.width / fontSize;
        const drops = Array(Math.floor(columns)).fill(1);
        
        const draw = () => {
            ctx.fillStyle = 'rgba(10, 10, 10, 0.05)';
            ctx.fillRect(0, 0, canvas.width, canvas.height);
            
            ctx.fillStyle = '#0f0';
            ctx.font = fontSize + 'px monospace';
            
            for (let i = 0; i < drops.length; i++) {
                const char = chars[Math.floor(Math.random() * chars.length)];
                const x = i * fontSize;
                const y = drops[i] * fontSize;
                
                const brightness = Math.random();
                if (brightness > 0.9) {
                    ctx.fillStyle = '#fff';
                } else if (brightness > 0.7) {
                    ctx.fillStyle = '#0f0';
                } else {
                    ctx.fillStyle = '#006600';
                }
                
                ctx.fillText(char, x, y);
                
                if (y > canvas.height && Math.random() > 0.975) {
                    drops[i] = 0;
                }
                drops[i]++;
            }
        };
        
        setInterval(draw, 50);
        
        window.addEventListener('resize', () => {
            canvas.width = window.innerWidth;
            canvas.height = window.innerHeight;
        });
    }
};

if (typeof module !== 'undefined' && module.exports) {
    module.exports = { VisualSystem, VisualConfig };
}
