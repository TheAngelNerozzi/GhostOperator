/* ══════════════════════════════════════
   i18n — Internationalization System
   ══════════════════════════════════════ */
const i18n = {
  en: {
    ai_checking: "Checking AI...",
    ai_ready: "AI: Online",
    ai_offline: "AI: Offline",
    banner_title: "Simulation / Fallback Mode",
    banner_desc: "Ollama was not detected on 127.0.0.1:11434. The dashboard stays available: install Ollama and pull the model to enable full AI vision.",
    sec_engine: "Engine",
    sec_vision: "Vision System",
    sec_system: "System",
    lbl_density: "Density",
    lbl_grid: "Grid Overlay",
    lbl_active: "Active",
    lbl_platform: "Platform",
    lbl_hotkey: "Hotkey",
    msg_ready: "Ready. Awaiting instructions...",
    input_placeholder: "Enter a command...",
    btn_exec: "Run",
    modal_title: "INTERRUPTION DETECTED",
    modal_desc: "Mouse movement detected. Continue mission?",
    modal_btn: "Continue Mission",
    log_mission: "Mission:",
    log_resuming: "Resuming mission...",
    status_connected: "Connected",
    status_disconnected: "Disconnected",
    status_loaded: "Loaded",
    status_na: "N/A",
    sec_update: "Update",
    lbl_version: "Version",
    lbl_latest: "Latest",
    lbl_size: "Size",
    lbl_status: "Status",
    btn_update: "Update Now",
    upd_checking: "Checking...",
    upd_uptodate: "Up to date",
    upd_available: "Update available!",
    upd_downloading: "Downloading...",
    upd_installing: "Installing...",
    upd_restart: "Restarting...",
    upd_error: "Update error",
    upd_mandatory: "Mandatory update",
    modal_upd_title: "UPDATE AVAILABLE",
    modal_upd_desc: "A new version is available. Download and install?",
    modal_upd_btn: "Install Update"
  },
  es: {
    ai_checking: "Verificando IA...",
    ai_ready: "IA: En linea",
    ai_offline: "IA: Desconectada",
    banner_title: "Modo Simulacion / Fallback",
    banner_desc: "No se detecto Ollama en 127.0.0.1:11434. El dashboard sigue disponible: instala Ollama y descarga el modelo para activar la vision AI completa.",
    sec_engine: "Motor",
    sec_vision: "Sistema de Vision",
    sec_system: "Sistema",
    lbl_density: "Densidad",
    lbl_grid: "Cuadricula",
    lbl_active: "Activo",
    lbl_platform: "Plataforma",
    lbl_hotkey: "Atajo",
    msg_ready: "Listo. Esperando instrucciones...",
    input_placeholder: "Ingresa una orden...",
    btn_exec: "Ejecutar",
    modal_title: "INTERRUPCION DETECTADA",
    modal_desc: "Movimiento del raton detectado. Continuar mision?",
    modal_btn: "Continuar Mision",
    log_mission: "Mision:",
    log_resuming: "Reanudando mision...",
    status_connected: "Conectado",
    status_disconnected: "Desconectado",
    status_loaded: "Cargado",
    status_na: "N/A",
    sec_update: "Actualizacion",
    lbl_version: "Version",
    lbl_latest: "Ultima",
    lbl_size: "Tamano",
    lbl_status: "Estado",
    btn_update: "Actualizar Ahora",
    upd_checking: "Verificando...",
    upd_uptodate: "Actualizado",
    upd_available: "Actualizacion disponible!",
    upd_downloading: "Descargando...",
    upd_installing: "Instalando...",
    upd_restart: "Reiniciando...",
    upd_error: "Error de actualizacion",
    upd_mandatory: "Actualizacion obligatoria",
    modal_upd_title: "ACTUALIZACION DISPONIBLE",
    modal_upd_desc: "Una nueva version esta disponible. Descargar e instalar?",
    modal_upd_btn: "Instalar Actualizacion"
  },
  fr: {
    ai_checking: "Verification IA...",
    ai_ready: "IA: En ligne",
    ai_offline: "IA: Hors ligne",
    banner_title: "Mode Simulation / Repli",
    banner_desc: "Ollama n'a pas ete detecte sur 127.0.0.1:11434. Le tableau de bord reste disponible : installez Ollama et telechargez le modele pour activer la vision IA complete.",
    sec_engine: "Moteur",
    sec_vision: "Systeme de Vision",
    sec_system: "Systeme",
    lbl_density: "Densite",
    lbl_grid: "Grille",
    lbl_active: "Actif",
    lbl_platform: "Plateforme",
    lbl_hotkey: "Raccourci",
    msg_ready: "Pret. En attente d'instructions...",
    input_placeholder: "Entrez une commande...",
    btn_exec: "Executer",
    modal_title: "INTERRUPTION DETECTEE",
    modal_desc: "Mouvement de souris detecte. Continuer la mission?",
    modal_btn: "Continuer la Mission",
    log_mission: "Mission :",
    log_resuming: "Reprise de la mission...",
    status_connected: "Connecte",
    status_disconnected: "Deconnecte",
    status_loaded: "Charge",
    status_na: "N/A",
    sec_update: "Mise a jour",
    lbl_version: "Version",
    lbl_latest: "Derniere",
    lbl_size: "Taille",
    lbl_status: "Statut",
    btn_update: "Mettre a jour",
    upd_checking: "Verification...",
    upd_uptodate: "A jour",
    upd_available: "Mise a jour disponible!",
    upd_downloading: "Telechargement...",
    upd_installing: "Installation...",
    upd_restart: "Redemarrage...",
    upd_error: "Erreur de mise a jour",
    upd_mandatory: "Mise a jour obligatoire",
    modal_upd_title: "MISE A JOUR DISPONIBLE",
    modal_upd_desc: "Une nouvelle version est disponible. Telecharger et installer?",
    modal_upd_btn: "Installer"
  },
  zh: {
    ai_checking: "正在检查 AI...",
    ai_ready: "AI: 在线",
    ai_offline: "AI: 离线",
    banner_title: "模拟 / 降级模式",
    banner_desc: "未检测到 127.0.0.1:11434 上的 Ollama。仪表板仍然可用：安装 Ollama 并拉取模型以启用完整 AI 视觉。",
    sec_engine: "引擎",
    sec_vision: "视觉系统",
    sec_system: "系统",
    lbl_density: "密度",
    lbl_grid: "网格覆盖",
    lbl_active: "已激活",
    lbl_platform: "平台",
    lbl_hotkey: "快捷键",
    msg_ready: "就绪。等待指令...",
    input_placeholder: "输入指令...",
    btn_exec: "执行",
    modal_title: "检测到中断",
    modal_desc: "检测到鼠标移动。是否继续任务?",
    modal_btn: "继续任务",
    log_mission: "任务:",
    log_resuming: "正在恢复任务...",
    status_connected: "已连接",
    status_disconnected: "已断开",
    status_loaded: "已加载",
    status_na: "N/A",
    sec_update: "更新",
    lbl_version: "版本",
    lbl_latest: "最新",
    lbl_size: "大小",
    lbl_status: "状态",
    btn_update: "立即更新",
    upd_checking: "检查中...",
    upd_uptodate: "已是最新",
    upd_available: "有新版本可用!",
    upd_downloading: "下载中...",
    upd_installing: "安装中...",
    upd_restart: "重启中...",
    upd_error: "更新错误",
    upd_mandatory: "强制更新",
    modal_upd_title: "发现新版本",
    modal_upd_desc: "有新版本可用。是否下载安装?",
    modal_upd_btn: "安装更新"
  }
};

let currentLang = localStorage.getItem('ghost_lang') || 'en';

function t(key) {
  return (i18n[currentLang] && i18n[currentLang][key]) || i18n.en[key] || key;
}

function setLang(lang) {
  currentLang = lang;
  localStorage.setItem('ghost_lang', lang);
  applyTranslations();
}

function applyTranslations() {
  document.querySelectorAll('[data-i18n]').forEach(el => {
    el.textContent = t(el.getAttribute('data-i18n'));
  });
  document.querySelectorAll('[data-i18n-placeholder]').forEach(el => {
    el.placeholder = t(el.getAttribute('data-i18n-placeholder'));
  });
  document.documentElement.lang = currentLang;
}

/* ══════════════════════════════════════
   Core Logic
   ══════════════════════════════════════ */
const log = document.getElementById('log');
const input = document.getElementById('intent');
const modal = document.getElementById('modal');
const csrfToken = document.getElementById('csrf_token').value;

// Detect platform
(function detectPlatform(){
  const ua = navigator.userAgent.toLowerCase();
  let p = 'Unknown';
  if(ua.includes('win')) p = 'Windows';
  else if(ua.includes('mac')) p = 'macOS';
  else if(ua.includes('linux')) p = 'Linux';
  document.getElementById('sys-platform').textContent = p;
})();

// Init language
document.getElementById('lang').value = currentLang;
applyTranslations();

input.addEventListener('keydown', e => { if(e.key === 'Enter') ejecutar(); });

function appendLog(text, cls) {
  const d = document.createElement('div');
  d.className = cls || '';
  d.textContent = text;
  log.appendChild(d);
  log.scrollTop = log.scrollHeight;
}

function continuar() {
  fetch('/api/resume', {method:'POST',headers:{'X-CSRF-Token':csrfToken}})
    .then(() => {
      modal.style.display = 'none';
      appendLog('>> ' + t('log_resuming'), 'cmd');
    });
}

function ejecutar() {
  const v = input.value.trim();
  if(!v) return;
  appendLog('>> ' + t('log_mission') + ' ' + v, 'cmd');
  input.value = '';

  const body = new URLSearchParams({intent: v, csrf_token: csrfToken});
  fetch('/mission', {method:'POST',body:body,headers:{'X-CSRF-Token':csrfToken}})
    .then(r => {
      const reader = r.body.getReader();
      const dec = new TextDecoder();
      function read() {
        reader.read().then(({done,value}) => {
          if(done) return;
          dec.decode(value).split('\n').forEach(l => {
            if(!l.startsWith('data: ')) return;
            const msg = l.slice(6);
            if(msg.includes('USER_INTERRUPTED')) {
              modal.style.display = 'flex';
            }
            appendLog(msg, msg.includes('Error') ? 'err' : 'res');
          });
          read();
        });
      }
      read();
    });
}

/* ══════════════════════════════════════
   Health Polling
   ══════════════════════════════════════ */
function updateHealth(d) {
  const dot = document.getElementById('health-dot');
  const text = document.getElementById('health-text');
  const ollamaLabel = document.getElementById('ollama-label');
  const ollamaStatus = document.getElementById('ollama-status');
  const modelLabel = document.getElementById('model-label');
  const modelStatus = document.getElementById('model-status');
  const gridDensity = document.getElementById('grid-density');
  const banner = document.getElementById('setup-banner');

  if(d.status === 'ok') {
    dot.className = 'health-dot ok';
    text.textContent = t('ai_ready');
    ollamaStatus.textContent = t('status_connected');
    ollamaStatus.className = 'value ok';
    if(d.ollama_version) ollamaLabel.textContent = 'Ollama v' + d.ollama_version;
  } else {
    dot.className = 'health-dot err';
    text.textContent = t('ai_offline');
    ollamaStatus.textContent = t('status_disconnected');
    ollamaStatus.className = 'value err';
  }

  // Setup banner: shown while Ollama is unreachable (Simulation / Fallback Mode)
  if(banner) {
    const offline = d.ollama_connected === false || d.status !== 'ok';
    banner.style.display = offline ? 'flex' : 'none';
  }

  if(d.model) {
    modelLabel.textContent = d.model;
    modelStatus.textContent = d.status === 'ok' ? t('status_loaded') : t('status_na');
    modelStatus.className = 'value ' + (d.status === 'ok' ? 'ok' : 'err');
  }
  if(d.grid_density) gridDensity.textContent = d.grid_density;
}

setInterval(() => {
  fetch('/api/health').then(r=>r.json()).then(updateHealth).catch(()=>{});
}, 5000);
setTimeout(() => fetch('/api/health').then(r=>r.json()).then(updateHealth).catch(()=>{}), 800);

/* ══════════════════════════════════════
   Auto-Update System
   ══════════════════════════════════════ */
const currentVersion = 'v{{VERSION}}';
let updateAvailable = false;
let isUpdating = false;

function formatBytes(bytes) {
  if (!bytes || bytes <= 0) return 'N/A';
  if (bytes < 1024) return bytes + ' B';
  if (bytes < 1024*1024) return (bytes/1024).toFixed(1) + ' KB';
  return (bytes/(1024*1024)).toFixed(1) + ' MB';
}

function checkForUpdates() {
  fetch('/api/update/check')
    .then(r => r.json())
    .then(d => {
      const statusEl = document.getElementById('update-status-text');
      const updateSection = document.getElementById('update-section');
      const okSection = document.getElementById('update-ok-section');

      if (d.error) {
        statusEl.textContent = t('upd_error');
        statusEl.className = 'value err';
        return;
      }

      if (d.available) {
        updateAvailable = true;
        updateSection.style.display = 'flex';
        okSection.style.display = 'none';
        document.getElementById('latest-version').textContent = 'v' + d.latest_version;
        document.getElementById('update-size').textContent = formatBytes(d.download_size);

        if (d.mandatory) {
          document.getElementById('update-badge').textContent = t('upd_mandatory');
          document.getElementById('update-badge').style.background = '#71717a';
        }
      } else {
        updateAvailable = false;
        updateSection.style.display = 'none';
        okSection.style.display = 'flex';
        statusEl.textContent = t('upd_uptodate');
        statusEl.className = 'value ok';
      }
    })
    .catch(() => {
      document.getElementById('update-status-text').textContent = t('upd_error');
    });
}

function applyUpdate() {
  if (isUpdating) return;
  isUpdating = true;
  const btn = document.getElementById('update-btn');
  const originalText = btn.textContent;
  btn.textContent = t('upd_downloading');
  btn.disabled = true;

  fetch('/api/update/apply', {
    method: 'POST',
    headers: {'X-CSRF-Token': csrfToken}
  })
    .then(r => r.json())
    .then(d => {
      if (d.success) {
        btn.textContent = t('upd_restart');
        appendLog('[UPDATE] ' + t('upd_installing') + ' v' + d.version, 'res');
        setTimeout(() => { location.reload(); }, 3000);
      } else {
        btn.textContent = originalText;
        btn.disabled = false;
        isUpdating = false;
        appendLog('[UPDATE] ' + (d.error || 'Unknown error'), 'err');
      }
    })
    .catch(e => {
      btn.textContent = originalText;
      btn.disabled = false;
      isUpdating = false;
      appendLog('[UPDATE] ' + t('upd_error') + ': ' + e.message, 'err');
    });
}

// Check for updates on load, then every 5 minutes
setTimeout(checkForUpdates, 2000);
setInterval(checkForUpdates, 5 * 60 * 1000);
