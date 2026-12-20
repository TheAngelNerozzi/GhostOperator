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
    modal_upd_btn: "Install Update",
    sec_terminal: "Mission Terminal",
    btn_grid: "Screen Grid",
    btn_clear: "Clear Logs",
    btn_copy_mcp: "Copy MCP Config",
    copied: "Copied!",
    qa_cell: "Cell / X,Y",
    qa_action: "Action",
    qa_text: "Text",
    qa_profile: "Speed Profile",
    qa_exec: "Execute Ghost Glide",
    qa_hint: "\u26a1 Zero-AI deterministic CORDIC Bezier \u2014 no Ollama required. Tip: open Screen Grid and click a cell to fill the target.",
    grid_mode: "Mode",
    grid_density_lbl: "Grid",
    grid_hint: "Click anywhere on the frame to pick that Grid Vision cell (e.g. J14). The cell fills the quick action target automatically.",
    btn_refresh: "Refresh Screen Grid",
    grid_live: "Live",
    grid_diag: "Diagnostic",
    grid_loading: "Capturing...",
    setup_title: "Enable Full AI Vision",
    setup_desc: "GhostOperator is fully usable right now in Zero-AI mode. Attach a local Ollama vision model to unlock natural-language missions with PhantomPulse\u2122.",
    setup_step1: "Install Ollama (free, runs 100% locally): ",
    setup_step2: "Pull the vision model:",
    setup_step3: "Ollama is detected automatically within seconds \u2014 no restart needed.",
    btn_close: "Close",
    mode_vlm: "\ud83d\udfe2 VLM + CORDIC Mode",
    mode_zeroai: "\u26a1 Zero-AI Pure Math Mode",
    mode_sim: "\ud83d\udfe1 Simulation / Fallback Mode",
    log_act_exec: "Executing Zero-AI action",
    act_rejected: "Action rejected"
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
    modal_upd_btn: "Instalar Actualizacion",
    sec_terminal: "Terminal de Mision",
    btn_grid: "Cuadricula",
    btn_clear: "Limpiar Logs",
    btn_copy_mcp: "Copiar Config MCP",
    copied: "Copiado!",
    qa_cell: "Celda / X,Y",
    qa_action: "Accion",
    qa_text: "Texto",
    qa_profile: "Perfil de Velocidad",
    qa_exec: "Ejecutar Ghost Glide",
    qa_hint: "\u26a1 Bezier CORDIC determinista sin IA \u2014 no requiere Ollama. Tip: abre la Cuadricula y haz clic en una celda para elegir el objetivo.",
    grid_mode: "Modo",
    grid_density_lbl: "Cuadricula",
    grid_hint: "Haz clic en el frame para elegir esa celda de Grid Vision (ej. J14). La celda se copia al objetivo de accion rapida.",
    btn_refresh: "Refrescar Cuadricula",
    grid_live: "En vivo",
    grid_diag: "Diagnostico",
    grid_loading: "Capturando...",
    setup_title: "Activar Vision AI Completa",
    setup_desc: "GhostOperator ya es totalmente usable en modo Zero-AI. Conecta un modelo de vision local con Ollama para desbloquear misiones en lenguaje natural con PhantomPulse\u2122.",
    setup_step1: "Instala Ollama (gratis, 100% local): ",
    setup_step2: "Descarga el modelo de vision:",
    setup_step3: "Ollama se detecta automaticamente en segundos \u2014 sin reiniciar.",
    btn_close: "Cerrar",
    mode_vlm: "\ud83d\udfe2 Modo VLM + CORDIC",
    mode_zeroai: "\u26a1 Modo Zero-AI (Matematica Pura)",
    mode_sim: "\ud83d\udfe1 Modo Simulacion / Fallback",
    log_act_exec: "Ejecutando accion Zero-AI",
    act_rejected: "Accion rechazada"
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
    modal_upd_btn: "Installer",
    sec_terminal: "Terminal de Mission",
    btn_grid: "Grille Ecran",
    btn_clear: "Effacer Logs",
    btn_copy_mcp: "Copier Config MCP",
    copied: "Copie !",
    qa_cell: "Cellule / X,Y",
    qa_action: "Action",
    qa_text: "Texte",
    qa_profile: "Profil de Vitesse",
    qa_exec: "Executer Ghost Glide",
    qa_hint: "\u26a1 Bezier CORDIC deterministe sans IA \u2014 Ollama non requis. Astuce : ouvrez la Grille et cliquez une cellule pour viser.",
    grid_mode: "Mode",
    grid_density_lbl: "Grille",
    grid_hint: "Cliquez sur l'image pour choisir cette cellule Grid Vision (ex. J14). La cellule remplit la cible d'action rapide.",
    btn_refresh: "Rafraichir la Grille",
    grid_live: "Direct",
    grid_diag: "Diagnostic",
    grid_loading: "Capture...",
    setup_title: "Activer la Vision IA Complete",
    setup_desc: "GhostOperator est deja pleinement utilisable en mode Zero-AI. Connectez un modele de vision local avec Ollama pour debloquer les missions en langage naturel avec PhantomPulse\u2122.",
    setup_step1: "Installez Ollama (gratuit, 100% local) : ",
    setup_step2: "Telechargez le modele de vision :",
    setup_step3: "Ollama est detecte automatiquement en quelques secondes \u2014 sans redemarrage.",
    btn_close: "Fermer",
    mode_vlm: "\ud83d\udfe2 Mode VLM + CORDIC",
    mode_zeroai: "\u26a1 Mode Zero-AI (Maths Pures)",
    mode_sim: "\ud83d\udfe1 Mode Simulation / Repli",
    log_act_exec: "Execution de l'action Zero-AI",
    act_rejected: "Action rejetee"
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
    modal_upd_btn: "安装更新",
    sec_terminal: "任务终端",
    btn_grid: "屏幕网格",
    btn_clear: "清空日志",
    btn_copy_mcp: "复制 MCP 配置",
    copied: "已复制!",
    qa_cell: "单元格 / X,Y",
    qa_action: "动作",
    qa_text: "文本",
    qa_profile: "速度档位",
    qa_exec: "执行 Ghost Glide",
    qa_hint: "⚡ 零 AI 确定性 CORDIC 贝塞尔 — 无需 Ollama。提示：打开屏幕网格并点击单元格即可自动填入目标。",
    grid_mode: "模式",
    grid_density_lbl: "网格",
    grid_hint: "点击画面任意位置即可选中该 Grid Vision 单元格（如 J14），并自动填入快速动作目标。",
    btn_refresh: "刷新屏幕网格",
    grid_live: "实时",
    grid_diag: "诊断",
    grid_loading: "截屏中...",
    setup_title: "启用完整 AI 视觉",
    setup_desc: "GhostOperator 在 Zero-AI 模式下已完全可用。接入本地 Ollama 视觉模型即可解锁 PhantomPulse™ 自然语言任务。",
    setup_step1: "安装 Ollama（免费，100% 本地运行）：",
    setup_step2: "拉取视觉模型：",
    setup_step3: "Ollama 会在几秒内被自动检测到 — 无需重启。",
    btn_close: "关闭",
    mode_vlm: "🟢 VLM + CORDIC 模式",
    mode_zeroai: "⚡ Zero-AI 纯数学模式",
    mode_sim: "🟡 模拟 / 降级模式",
    log_act_exec: "正在执行 Zero-AI 动作",
    act_rejected: "动作被拒绝"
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

function appendLog(text, cls, opts) {
  opts = opts || {};
  const d = document.createElement('div');
  d.className = cls || '';

  // Color-coded timestamp (HH:MM:SS)
  const ts = document.createElement('span');
  ts.className = 'ts';
  const now = new Date();
  ts.textContent = '[' + now.toTimeString().slice(0, 8) + ']';
  d.appendChild(ts);

  const body = document.createElement('span');
  body.textContent = text;
  d.appendChild(body);

  // Latency badge (ms, or µs for sub-millisecond telemetry)
  if (typeof opts.ms === 'number' && opts.ms >= 0) {
    const lat = document.createElement('span');
    const us = opts.ms < 1;
    lat.className = 'lat ' + (us || opts.ms < 150 ? 'lat-fast' : opts.ms < 800 ? 'lat-ok' : 'lat-slow');
    lat.textContent = us ? Math.round(opts.ms * 1000) + '\u00b5s' : Math.round(opts.ms) + 'ms';
    d.appendChild(lat);
  }

  log.appendChild(d);
  log.scrollTop = log.scrollHeight;
}

function formatLatencyClass(ms) {
  return ms < 150 ? 'lat-fast' : ms < 800 ? 'lat-ok' : 'lat-slow';
}

/* ══════════════════════════════════════
   Mode Indicator Pill (header)
   🟢 VLM + CORDIC | ⚡ Zero-AI | 🟡 Simulation / Fallback
   ══════════════════════════════════════ */
let engineMode = 'checking';   // ai | simulation | checking
let zeroAiFlash = null;        // temporary Zero-AI indicator timeout

function updateModePill(d) {
  const pill = document.getElementById('mode-pill');
  const text = document.getElementById('mode-pill-text');
  if (!pill || !text) return;

  engineMode = (d && d.status === 'ok') ? 'ai' : 'simulation';
  if (zeroAiFlash) return; // a Zero-AI action is being highlighted right now

  if (engineMode === 'ai') {
    pill.className = 'mode-pill pill-vlm';
    text.textContent = t('mode_vlm');
    pill.title = t('mode_vlm');
  } else {
    pill.className = 'mode-pill pill-sim';
    text.textContent = t('mode_sim');
    pill.title = t('setup_title');
  }
}

function flashZeroAiMode() {
  const pill = document.getElementById('mode-pill');
  const text = document.getElementById('mode-pill-text');
  if (!pill || !text) return;
  pill.className = 'mode-pill pill-zeroai';
  text.textContent = t('mode_zeroai');
  pill.title = t('mode_zeroai');
  if (zeroAiFlash) clearTimeout(zeroAiFlash);
  zeroAiFlash = setTimeout(() => {
    zeroAiFlash = null;
    updateModePill({status: engineMode === 'ai' ? 'ok' : 'error'});
  }, 5000);
}

function onModePillClick() {
  // Simulation / Fallback Mode -> open the 1-click Ollama setup guide.
  if (engineMode !== 'ai') openSetupModal();
}

function openSetupModal() {
  document.getElementById('setup-modal').classList.add('open');
}
function closeSetupModal() {
  document.getElementById('setup-modal').classList.remove('open');
}

/* ══════════════════════════════════════
   Zero-AI Quick Deterministic Action Bar
   ══════════════════════════════════════ */
function onActActionChange() {
  const isType = document.getElementById('act-action').value === 'type';
  document.getElementById('qa-text-group').style.display = isType ? 'flex' : 'none';
}

function executeAct() {
  const raw = document.getElementById('act-cell').value.trim();
  const action = document.getElementById('act-action').value;
  const text = document.getElementById('act-text').value;
  const profile = document.getElementById('act-profile').value;
  const btn = document.getElementById('act-exec');

  if (!raw) { appendLog('>> ' + t('act_rejected') + ': ' + t('qa_cell'), 'err'); return; }
  if (action === 'type' && !text) { appendLog('>> ' + t('act_rejected') + ': ' + t('qa_text'), 'err'); return; }

  const payload = {action: action, text: text, profile: profile};
  const xy = raw.match(/^(\d+)\s*,\s*(\d+)$/);
  if (xy) {
    payload.x = parseInt(xy[1], 10);
    payload.y = parseInt(xy[2], 10);
  } else {
    payload.cell = raw.toUpperCase();
  }

  appendLog('>> ' + t('log_act_exec') + ': ' + (payload.cell ? '@' + payload.cell : '@(' + payload.x + ',' + payload.y + ')') + ' ' + action + ' [' + profile + ']', 'cmd');

  btn.disabled = true;
  const t0 = performance.now();
  fetch('/api/act', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: JSON.stringify(payload)
  })
    .then(r => r.text().then(txt => {
      let data;
      try { data = JSON.parse(txt); } catch (e) { data = {status: 'error', message: txt}; }
      return {ok: r.ok, status: r.status, data: data};
    }))
    .then(({ok, status, data}) => {
      btn.disabled = false;
      if (!ok) {
        appendLog('[' + status + '] ' + t('act_rejected') + ': ' + (data.message || data.error || 'unknown'), 'err', {ms: performance.now() - t0});
        return;
      }
      if (data.status === 'success') {
        flashZeroAiMode();
        const where = data.cell ? '@' + data.cell : '@(' + data.x + ',' + data.y + ')';
        appendLog('\u26a1 ' + data.action + ' ' + where + ' \u2192 ' + data.steps + ' CORDIC waypoints [' + data.profile + ']', 'res', {ms: data.duration_ms});
      } else if (data.status === 'busy') {
        appendLog('... ' + (data.message || 'busy'), 'err');
      } else {
        appendLog('\u26a0 ' + (data.status || 'error') + (data.message ? ': ' + data.message : ''), 'err', {ms: data.duration_ms});
      }
    })
    .catch(e => {
      btn.disabled = false;
      appendLog('[ERR] ' + e.message, 'err');
    });
}

/* ══════════════════════════════════════
   Live Screen Grid Overlay Viewer
   ══════════════════════════════════════ */
let gridMeta = {rows: 0, cols: 0};

function toggleGridPanel() {
  const panel = document.getElementById('grid-panel');
  const open = !panel.classList.contains('open');
  panel.classList.toggle('open', open);
  if (open) loadGridPreview();
}

function loadGridPreview() {
  const img = document.getElementById('grid-img');
  const modeEl = document.getElementById('grid-mode');
  const densEl = document.getElementById('grid-density-lbl');
  modeEl.textContent = t('grid_loading');
  fetch('/api/grid-preview')
    .then(r => r.json())
    .then(d => {
      if (d.error) { modeEl.textContent = d.error; return; }
      gridMeta = {rows: d.rows, cols: d.cols};
      img.src = d.image;
      modeEl.textContent = d.mode === 'live' ? t('grid_live') : t('grid_diag');
      densEl.textContent = d.grid + ' (' + (d.width || '?') + '\u00d7' + (d.height || '?') + ')';
    })
    .catch(e => { modeEl.textContent = 'ERR: ' + e.message; });
}

// Excel-style column label for 0-based index: A..Z, AA, AB, ...
function gridColumnLabel(col) {
  let label = '';
  col += 1;
  while (col > 0) {
    col -= 1;
    label = String.fromCharCode(65 + (col % 26)) + label;
    col = Math.floor(col / 26);
  }
  return label;
}

// Click on the grid frame -> pick the Grid Vision cell under the cursor.
(function initGridPicker() {
  const img = document.getElementById('grid-img');
  if (!img) return;
  img.addEventListener('click', function(e) {
    if (!gridMeta.cols || !gridMeta.rows || !img.naturalWidth) return;
    const rect = img.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;
    const col = Math.min(gridMeta.cols - 1, Math.max(0, Math.floor(x / rect.width * gridMeta.cols)));
    const row = Math.min(gridMeta.rows - 1, Math.max(0, Math.floor(y / rect.height * gridMeta.rows)));
    const cell = gridColumnLabel(col) + (row + 1);
    document.getElementById('act-cell').value = cell;
    document.getElementById('picked-cell').textContent = '\ud83c\udfaf ' + cell;
  });
})();

/* ══════════════════════════════════════
   Terminal utilities: clear logs + copy helpers
   ══════════════════════════════════════ */
function clearLogs() {
  log.innerHTML = '';
  appendLog('Ghost Operator v' + currentVersion, 'sys');
}

function copyText(text, feedbackEl) {
  const done = () => {
    if (feedbackEl) {
      const orig = feedbackEl.textContent;
      feedbackEl.textContent = '\u2713 ' + t('copied');
      setTimeout(() => { feedbackEl.textContent = orig; }, 1200);
    }
  };
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).then(done).catch(() => fallbackCopy(text, done));
  } else {
    fallbackCopy(text, done);
  }
}

function fallbackCopy(text, done) {
  const ta = document.createElement('textarea');
  ta.value = text;
  ta.style.position = 'fixed';
  ta.style.opacity = '0';
  document.body.appendChild(ta);
  ta.select();
  try { document.execCommand('copy'); done(); } catch (e) { /* clipboard unavailable */ }
  document.body.removeChild(ta);
}

function copyMCPConfig(btn) {
  copyText('claude mcp add ghostoperator ghost.exe --mcp', btn);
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

  // Drive the header mode indicator pill from the health payload.
  updateModePill(d);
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
