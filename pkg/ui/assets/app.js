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
    act_rejected: "Action rejected",
    ux_arcade: "🎮 Arcade",
    ux_pro: "⚡ Pro",
    btn_help: "?",
    welcome_title: "Ghost Ready!",
    welcome_desc: "Your machine just got superpowers. Pick a mission card below, record your own moves, or let AI find the click for you. No terminal, no JSON, no guesswork.",
    welcome_tour: "Take the 30-second tour",
    welcome_explore: "Let me explore",
    tour_skip: "Skip",
    tour_next: "Next",
    tour1_text: "🎮 You are in Arcade Mode — everything is one click away. Switch to ⚡ Pro anytime for the full dev console.",
    tour2_text: "✨ Magic Mission Cards: keep your PC awake, connect Claude or Cursor with one click, point & shoot on your screen, and check your AI brain.",
    tour3_text: "🔴 Magic Action Recorder: press Record, do your moves, press ESC — then replay your clicks anytime at 🐢 Chill, 🐇 Normal or ⚡ Turbo speed.",
    tour4_text: "That's it! You never need a terminal. Ready when you are — pick a mission card to begin.",
    arcade_hero_title: "Ghost Ready!",
    arcade_hero_sub: "Pick a mission below or record your own moves.",
    btn_switch_pro: "⚡ Switch to Pro / Dev Console",
    btn_switch_arcade: "🎮 Back to Arcade Mode",
    card_awake_title: "Stay Awake Mode",
    card_awake_sub: "Keep-Alive Ghost",
    card_awake_desc: "Gently glides your cursor in an invisible organic arc every 90 seconds, so Slack / Teams / your PC never fall asleep.",
    card_awake_session: "session",
    card_awake_next: "next wiggle",
    ka_on: "ON",
    ka_off: "OFF",
    card_mcp_title: "Connect to Claude / Cursor",
    card_mcp_sub: "1-Click Auto-Installer",
    card_mcp_desc: "Detects your Claude Desktop or Cursor config, backs it up and adds GhostOperator automatically. No manual JSON editing.",
    card_mcp_btn: "Connect Now",
    card_mcp_working: "Installing...",
    mcp_connected: "✅ Connected to Claude / Cursor! Restart the app to use your new eyes.",
    mcp_created: "✅ Fresh MCP config created! Restart Cursor to use your new eyes.",
    mcp_notfound: "👁️ No Claude Desktop or Cursor config found yet. Use: claude mcp add ghostoperator ghost.exe --mcp",
    mcp_failed: "⚠️ Installation failed",
    card_play_title: "Visual Click Playground",
    card_play_sub: "Point & Shoot",
    card_play_desc: "Click anywhere on your live screen preview to place the target, then watch the cursor glide there smoothly.",
    card_play_pick: "Click on the preview to place your target",
    card_play_launch: "Launch Ghost",
    card_play_flying: "🎯 Ghost gliding to your target...",
    card_play_done: "✅ Ghost arrived at your target!",
    card_play_need: "Place a target on the preview first.",
    card_brain_title: "AI Brain Check",
    card_brain_sub: "Ollama Status",
    brain_checking: "Checking your local AI brain...",
    brain_online: "✅ AI Brain Online",
    brain_online_desc: "Your local vision model is ready for natural-language missions. Zero-AI quick actions also keep working.",
    brain_offline_title: "🧠 No AI Brain — all good!",
    brain_offline_desc: "Zero-AI Mode already works at 100% speed: every card on this page works without any AI. Want natural-language missions too? Ollama installs in one minute, 100% locally.",
    brain_setup_btn: "🧿 Setup Ollama (1-Click Guide)",
    rec_title: "Magic Action Recorder",
    rec_sub: "Record clicks, replay them as missions",
    rec_start: "🔴 Record My Moves",
    rec_stop: "⏹️ Stop Recording",
    rec_recording: "🔴 Recording... {steps} clicks captured — press ESC or stop anytime",
    rec_hint: "Click Record, do your moves, press ESC or Stop — then play it back anytime.",
    rec_empty: "ℹ️ No clicks captured. On a real desktop, perform at least one click while recording.",
    rec_saved: "✅ Mission saved: {name} ({steps} clicks)",
    missions_empty: "No missions yet. Record your first one above!",
    play_btn: "▶️ Play",
    delete_btn: "🗑️",
    speed_chill: "🐢 Chill",
    speed_normal: "🐇 Normal",
    speed_turbo: "⚡ Turbo",
    playing: "▶️ Playing {name}...",
    play_done: "✅ {name}: {ok}/{total} clicks in {ms}ms",
    play_failed: "⚠️ Playback stopped: {msg}",
    confirm_delete: "Delete this mission?"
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
    act_rejected: "Accion rechazada",
    ux_arcade: "🎮 Arcade",
    ux_pro: "⚡ Pro",
    btn_help: "?",
    welcome_title: "¡Ghost Listo!",
    welcome_desc: "Tu máquina acaba de conseguir superpoderes. Elige una tarjeta de misión, graba tus propios movimientos o deja que la IA encuentre el clic por ti. Sin terminal, sin JSON, sin complicaciones.",
    welcome_tour: "Haz el tour de 30 segundos",
    welcome_explore: "Déjame explorar",
    tour_skip: "Saltar",
    tour_next: "Siguiente",
    tour1_text: "🎮 Estás en Modo Arcade — todo está a un clic. Cambia a ⚡ Pro cuando quieras la consola completa de desarrollador.",
    tour2_text: "✨ Tarjetas de Misión Mágicas: mantén tu PC despierto, conecta Claude o Cursor con un clic, apunta y dispara en tu pantalla y revisa tu cerebro IA.",
    tour3_text: "🔴 Grabadora Mágica: pulsa Grabar, haz tus movimientos, pulsa ESC — y reprodúceles cuando quieras a velocidad 🐢 Tranquilo, 🐇 Normal o ⚡ Turbo.",
    tour4_text: "¡Eso es todo! Nunca necesitas una terminal. Elige una tarjeta de misión para empezar.",
    arcade_hero_title: "¡Ghost Listo!",
    arcade_hero_sub: "Elige una misión abajo o graba tus propios movimientos.",
    btn_switch_pro: "⚡ Cambiar a Modo Pro / Desarrollador",
    btn_switch_arcade: "🎮 Volver al Modo Arcade",
    card_awake_title: "Modo No Dormir",
    card_awake_sub: "Ghost de Supervivencia",
    card_awake_desc: "Mueve tu cursor suavemente en un arco invisible cada 90 segundos, para que Slack / Teams / tu PC nunca se duerman.",
    card_awake_session: "sesión",
    card_awake_next: "próximo movimiento",
    ka_on: "ON",
    ka_off: "OFF",
    card_mcp_title: "Conectar Claude / Cursor",
    card_mcp_sub: "Auto-Instalador de 1 Clic",
    card_mcp_desc: "Detecta tu config de Claude Desktop o Cursor, la respalda y añade GhostOperator automáticamente. Sin editar JSON a mano.",
    card_mcp_btn: "Conectar Ahora",
    card_mcp_working: "Instalando...",
    mcp_connected: "✅ ¡Conectado a Claude / Cursor! Reinicia la app para usar tus nuevos ojos.",
    mcp_created: "✅ ¡Config MCP creado! Reinicia Cursor para usar tus nuevos ojos.",
    mcp_notfound: "👁️ No se encontró config de Claude Desktop ni Cursor. Usa: claude mcp add ghostoperator ghost.exe --mcp",
    mcp_failed: "⚠️ Falló la instalación",
    card_play_title: "Playground de Clic Visual",
    card_play_sub: "Apuntar y Disparar",
    card_play_desc: "Haz clic en la vista previa de tu pantalla para colocar el objetivo y mira el cursor deslizarse suavemente.",
    card_play_pick: "Haz clic en la vista previa para colocar tu objetivo",
    card_play_launch: "Lanzar Ghost",
    card_play_flying: "🎯 Ghost deslizándose a tu objetivo...",
    card_play_done: "✅ ¡Ghost llegó a tu objetivo!",
    card_play_need: "Primero coloca un objetivo en la vista previa.",
    card_brain_title: "Chequeo del Cerebro IA",
    card_brain_sub: "Estado de Ollama",
    brain_checking: "Verificando tu cerebro IA local...",
    brain_online: "✅ Cerebro IA En Línea",
    brain_online_desc: "Tu modelo de visión local está listo para misiones en lenguaje natural. Las acciones rápidas Zero-AI también siguen funcionando.",
    brain_offline_title: "🧠 Sin Cerebro IA — ¡todo bien!",
    brain_offline_desc: "El Modo Zero-AI ya funciona al 100% de velocidad: todas las tarjetas funcionan sin IA. ¿Quieres misiones en lenguaje natural? Ollama se instala en un minuto, 100% local.",
    brain_setup_btn: "🧿 Instalar Ollama (Guía de 1 Clic)",
    rec_title: "Grabadora de Acciones Mágicas",
    rec_sub: "Graba clics, reprodúzcelos como misiones",
    rec_start: "🔴 Grabar Mis Movimientos",
    rec_stop: "⏹️ Detener Grabación",
    rec_recording: "🔴 Grabando... {steps} clics capturados — pulsa ESC o detén cuando quieras",
    rec_hint: "Pulsa Grabar, haz tus movimientos, pulsa ESC o Detener — y reprodúcelos cuando quieras.",
    rec_empty: "ℹ️ No se capturaron clics. En un escritorio real, haz al menos un clic durante la grabación.",
    rec_saved: "✅ Misión guardada: {name} ({steps} clics)",
    missions_empty: "Aún no hay misiones. ¡Graba la primera arriba!",
    play_btn: "▶️ Jugar",
    delete_btn: "🗑️",
    speed_chill: "🐢 Tranquilo",
    speed_normal: "🐇 Normal",
    speed_turbo: "⚡ Turbo",
    playing: "▶️ Reproduciendo {name}...",
    play_done: "✅ {name}: {ok}/{total} clics en {ms}ms",
    play_failed: "⚠️ Reproducción detenida: {msg}",
    confirm_delete: "¿Eliminar esta misión?"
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
    act_rejected: "Action rejetee",
    ux_arcade: "🎮 Arcade",
    ux_pro: "⚡ Pro",
    btn_help: "?",
    welcome_title: "Ghost Prêt !",
    welcome_desc: "Votre machine vient d'obtenir des super-pouvoirs. Choisissez une carte de mission, enregistrez vos propres mouvements, ou laissez l'IA trouver le clic pour vous. Sans terminal, sans JSON, sans casse-tête.",
    welcome_tour: "Faire le tour de 30 secondes",
    welcome_explore: "Laissez-moi explorer",
    tour_skip: "Passer",
    tour_next: "Suivant",
    tour1_text: "🎮 Vous êtes en Mode Arcade — tout est à un clic. Passez en ⚡ Pro à tout moment pour la console complète.",
    tour2_text: "✨ Cartes de Mission Magiques : gardez votre PC éveillé, connectez Claude ou Cursor en un clic, pointez et tirez sur votre écran, et vérifiez votre cerveau IA.",
    tour3_text: "🔴 Enregistreur Magique : appuyez sur Enregistrer, faites vos mouvements, appuyez sur ÉCHAP — puis rejouez-les à vitesse 🐢 Tranquille, 🐇 Normale ou ⚡ Turbo.",
    tour4_text: "C'est tout ! Vous n'avez jamais besoin d'un terminal. Choisissez une carte de mission pour commencer.",
    arcade_hero_title: "Ghost Prêt !",
    arcade_hero_sub: "Choisissez une mission ci-dessous ou enregistrez vos propres mouvements.",
    btn_switch_pro: "⚡ Passer au Mode Pro / Développeur",
    btn_switch_arcade: "🎮 Retour au Mode Arcade",
    card_awake_title: "Mode Anti-Sommeil",
    card_awake_sub: "Ghost de Présence",
    card_awake_desc: "Fait glisser votre curseur en un arc organique invisible toutes les 90 secondes, pour que Slack / Teams / votre PC ne s'endorment jamais.",
    card_awake_session: "session",
    card_awake_next: "prochain mouvement",
    ka_on: "ON",
    ka_off: "OFF",
    card_mcp_title: "Connecter Claude / Cursor",
    card_mcp_sub: "Auto-Installateur en 1 Clic",
    card_mcp_desc: "Détecte votre config Claude Desktop ou Cursor, la sauvegarde et ajoute GhostOperator automatiquement. Sans éditer de JSON.",
    card_mcp_btn: "Connecter Maintenant",
    card_mcp_working: "Installation...",
    mcp_connected: "✅ Connecté à Claude / Cursor ! Redémarrez l'application pour utiliser vos nouveaux yeux.",
    mcp_created: "✅ Nouvelle config MCP créée ! Redémarrez Cursor pour utiliser vos nouveaux yeux.",
    mcp_notfound: "👁️ Aucune config Claude Desktop ni Cursor trouvée. Utilisez : claude mcp add ghostoperator ghost.exe --mcp",
    mcp_failed: "⚠️ Échec de l'installation",
    card_play_title: "Aire de Jeu Visuelle",
    card_play_sub: "Viser & Tirer",
    card_play_desc: "Cliquez n'importe où sur l'aperçu de votre écran pour placer la cible, puis regardez le curseur glisser en douceur.",
    card_play_pick: "Cliquez sur l'aperçu pour placer votre cible",
    card_play_launch: "Lancer Ghost",
    card_play_flying: "🎯 Ghost glisse vers votre cible...",
    card_play_done: "✅ Ghost est arrivé à votre cible !",
    card_play_need: "Placez d'abord une cible sur l'aperçu.",
    card_brain_title: "Check du Cerveau IA",
    card_brain_sub: "Statut Ollama",
    brain_checking: "Vérification de votre cerveau IA local...",
    brain_online: "✅ Cerveau IA En Ligne",
    brain_online_desc: "Votre modèle de vision local est prêt pour les missions en langage naturel. Les actions rapides Zero-AI continuent aussi de fonctionner.",
    brain_offline_title: "🧠 Pas de Cerveau IA — tout va bien !",
    brain_offline_desc: "Le Mode Zero-AI fonctionne déjà à 100% : toutes les cartes de cette page marchent sans IA. Vous voulez aussi des missions en langage naturel ? Ollama s'installe en une minute, 100% local.",
    brain_setup_btn: "🧿 Installer Ollama (Guide 1-Clic)",
    rec_title: "Enregistreur d'Actions Magiques",
    rec_sub: "Enregistrez des clics, rejouez-les en missions",
    rec_start: "🔴 Enregistrer Mes Mouvements",
    rec_stop: "⏹️ Arrêter l'Enregistrement",
    rec_recording: "🔴 Enregistrement... {steps} clics capturés — ÉCHAP ou arrêter quand vous voulez",
    rec_hint: "Cliquez sur Enregistrer, faites vos mouvements, ÉCHAP ou Arrêter — puis rejouez-les à tout moment.",
    rec_empty: "ℹ️ Aucun clic capturé. Sur un vrai bureau, effectuez au moins un clic pendant l'enregistrement.",
    rec_saved: "✅ Mission enregistrée : {name} ({steps} clics)",
    missions_empty: "Pas encore de missions. Enregistrez la première ci-dessus !",
    play_btn: "▶️ Jouer",
    delete_btn: "🗑️",
    speed_chill: "🐢 Tranquille",
    speed_normal: "🐇 Normale",
    speed_turbo: "⚡ Turbo",
    playing: "▶️ Lecture de {name}...",
    play_done: "✅ {name} : {ok}/{total} clics en {ms}ms",
    play_failed: "⚠️ Lecture arrêtée : {msg}",
    confirm_delete: "Supprimer cette mission ?"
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
    act_rejected: "动作被拒绝",
    ux_arcade: "🎮 街机",
    ux_pro: "⚡ 专业",
    btn_help: "?",
    welcome_title: "小鬼就绪！",
    welcome_desc: "你的电脑刚刚获得超能力。选择下方任务卡、录制你自己的操作，或让 AI 替你找到点击位置。无需终端、无需 JSON、零猜测。",
    welcome_tour: "来一场 30 秒导览",
    welcome_explore: "我自己逛逛",
    tour_skip: "跳过",
    tour_next: "下一个",
    tour1_text: "🎮 你正处于街机模式 — 一切触手可及。随时可切换到 ⚡ 专业模式使用完整开发者控制台。",
    tour2_text: "✨ 魔法任务卡：让电脑保持清醒、一键连接 Claude 或 Cursor、屏幕指哪打哪、检查 AI 大脑状态。",
    tour3_text: "🔴 魔法动作录制器：点录制、做你的操作、按 ESC — 之后随时以 🐢 悠闲、🐇 正常或 ⚡ 极速回放你的点击。",
    tour4_text: "就是这样！你永远不需要终端。选一张任务卡开始吧。",
    arcade_hero_title: "小鬼就绪！",
    arcade_hero_sub: "在下方选择任务，或录制你自己的操作。",
    btn_switch_pro: "⚡ 切换到专业 / 开发者控制台",
    btn_switch_arcade: "🎮 返回街机模式",
    card_awake_title: "保持清醒模式",
    card_awake_sub: "在线小鬼",
    card_awake_desc: "每 90 秒让光标沿隐形有机弧线轻轻滑动，Slack / Teams / 电脑永远不会休眠。",
    card_awake_session: "会话",
    card_awake_next: "下次晃动",
    ka_on: "开",
    ka_off: "关",
    card_mcp_title: "连接 Claude / Cursor",
    card_mcp_sub: "一键自动安装",
    card_mcp_desc: "自动检测你的 Claude Desktop 或 Cursor 配置，先备份再注入 GhostOperator。完全无需手动编辑 JSON。",
    card_mcp_btn: "立即连接",
    card_mcp_working: "安装中...",
    mcp_connected: "✅ 已连接到 Claude / Cursor！重启应用即可使用你的新眼睛。",
    mcp_created: "✅ 已创建全新 MCP 配置！重启 Cursor 即可使用你的新眼睛。",
    mcp_notfound: "👁️ 尚未找到 Claude Desktop 或 Cursor 配置。请使用：claude mcp add ghostoperator ghost.exe --mcp",
    mcp_failed: "⚠️ 安装失败",
    card_play_title: "可视化点击游乐场",
    card_play_sub: "指哪打哪",
    card_play_desc: "在实时屏幕预览上点击任意位置放置目标，然后欣赏光标平滑滑过去。",
    card_play_pick: "点击预览画面放置你的目标",
    card_play_launch: "发射小鬼",
    card_play_flying: "🎯 小鬼正在滑向你的目标...",
    card_play_done: "✅ 小鬼已到达目标！",
    card_play_need: "请先在预览上放置目标。",
    card_brain_title: "AI 大脑检查",
    card_brain_sub: "Ollama 状态",
    brain_checking: "正在检查你的本地 AI 大脑...",
    brain_online: "✅ AI 大脑在线",
    brain_online_desc: "本地视觉模型已就绪，可执行自然语言任务。Zero-AI 快速动作同样不受影响。",
    brain_offline_title: "🧠 暂无 AI 大脑 — 完全没问题！",
    brain_offline_desc: "Zero-AI 模式已以 100% 速度工作：本页所有卡片无需任何 AI。也想要自然语言任务？Ollama 一分钟装好，100% 本地运行。",
    brain_setup_btn: "🧿 安装 Ollama（一键引导）",
    rec_title: "魔法动作录制器",
    rec_sub: "录制点击，回放任务",
    rec_start: "🔴 录制我的操作",
    rec_stop: "⏹️ 停止录制",
    rec_recording: "🔴 录制中... 已捕获 {steps} 次点击 — 随时按 ESC 或停止",
    rec_hint: "点击录制、做你的操作、按 ESC 或停止 — 之后随时回放。",
    rec_empty: "ℹ️ 未捕获任何点击。在真实桌面上，录制期间请至少点击一次。",
    rec_saved: "✅ 任务已保存：{name}（{steps} 次点击）",
    missions_empty: "还没有任务。在上面录制第一个吧！",
    play_btn: "▶️ 播放",
    delete_btn: "🗑️",
    speed_chill: "🐢 悠闲",
    speed_normal: "🐇 正常",
    speed_turbo: "⚡ 极速",
    playing: "▶️ 正在播放 {name}...",
    play_done: "✅ {name}：{ms}ms 内完成 {ok}/{total} 次点击",
    play_failed: "⚠️ 播放中止：{msg}",
    confirm_delete: "删除这个任务？"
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
  // Drive the Arcade "AI Brain Check" card.
  renderBrainCard(d);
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

/* ══════════════════════════════════════
   v1.6.0 ARCADE MODE — game-like UX
   ══════════════════════════════════════ */

/* ── Arcade / Pro mode switch (default: Arcade) ── */
let uxMode = localStorage.getItem('ghost_mode') || 'arcade';

function applyUxMode() {
  const arcade = document.getElementById('arcade-view');
  const pro = document.getElementById('pro-view');
  const icon = document.getElementById('ux-mode-icon');
  const label = document.getElementById('ux-mode-text');
  if (!arcade || !pro) return;
  const isArcade = uxMode !== 'pro';
  arcade.style.display = isArcade ? 'flex' : 'none';
  pro.style.display = isArcade ? 'none' : 'flex';
  if (icon) icon.textContent = isArcade ? '\ud83c\udfae' : '\u26a1';
  if (label) label.textContent = isArcade ? t('ux_arcade') : t('ux_pro');
  if (isArcade) {
    loadMissions();
    if (!document.getElementById('play-img').src) loadPlaygroundPreview();
  }
}

function toggleUxMode() {
  uxMode = (uxMode === 'pro') ? 'arcade' : 'pro';
  localStorage.setItem('ghost_mode', uxMode);
  applyUxMode();
}

/* ── Welcome splash + guided tour ── */
function closeSplash() {
  document.getElementById('welcome-splash').classList.remove('open');
  localStorage.setItem('ghost_welcome_done', '1');
}

let tourSteps = [];
let tourIdx = 0;

function tourTargets() {
  return [
    {sel: '#ux-mode-toggle', key: 'tour1_text'},
    {sel: '#tour-cards-anchor', key: 'tour2_text'},
    {sel: '#recorder-section', key: 'tour3_text'},
    {sel: '.arcade-footer', key: 'tour4_text'}
  ];
}

function showTourStep() {
  const overlay = document.getElementById('tour-overlay');
  const bubble = document.getElementById('tour-bubble');
  const textEl = document.getElementById('tour-text');
  const step = tourSteps[tourIdx];
  if (!step) { endTour(); return; }
  textEl.textContent = t(step.key);
  overlay.classList.add('open');
  const el = document.querySelector(step.sel);
  if (el) {
    const r = el.getBoundingClientRect();
    let top = r.bottom + 12;
    let left = Math.max(12, Math.min(window.innerWidth - 340, r.left));
    if (top + 170 > window.innerHeight) top = Math.max(12, r.top - 180);
    bubble.style.top = top + 'px';
    bubble.style.left = left + 'px';
  } else {
    bubble.style.top = '80px';
    bubble.style.left = '50%';
    bubble.style.transform = 'translateX(-50%)';
  }
}

function nextTourStep() {
  tourIdx++;
  if (tourIdx >= tourSteps.length) { endTour(); return; }
  showTourStep();
}

function endTour() {
  document.getElementById('tour-overlay').classList.remove('open');
  localStorage.setItem('ghost_tour_done_v16', '1');
}

function startTour(fromHelp) {
  tourSteps = tourTargets();
  tourIdx = 0;
  closeSplash();
  showTourStep();
}

function maybeShowWelcome() {
  if (localStorage.getItem('ghost_welcome_done')) return;
  document.getElementById('welcome-splash').classList.add('open');
}

/* ── ☕ Stay Awake (Keep-Alive Ghost) ── */
let kaTimer = null;

function renderKeepAlive(d) {
  const btn = document.getElementById('ka-toggle');
  const label = document.getElementById('ka-toggle-text');
  const timer = document.getElementById('ka-timer');
  if (!btn) return;
  btn.classList.toggle('on', !!d.enabled);
  label.textContent = d.enabled ? t('ka_on') : t('ka_off');
  timer.style.display = d.enabled ? 'block' : 'none';
  if (d.enabled) {
    const s = Math.floor((d.elapsed_s || 0));
    document.getElementById('ka-elapsed').textContent = Math.floor(s / 60) + ':' + String(s % 60).padStart(2, '0');
    const interval = d.interval_s || 90;
    document.getElementById('ka-next').textContent = (interval - (s % interval)) + 's';
    if (!kaTimer) kaTimer = setInterval(pollKeepAlive, 2000);
  } else if (kaTimer) {
    clearInterval(kaTimer);
    kaTimer = null;
  }
}

function pollKeepAlive() {
  fetch('/api/keepalive/status').then(r => r.json()).then(renderKeepAlive).catch(() => {});
}

function toggleKeepAlive() {
  const d = document.getElementById('ka-toggle').classList.contains('on');
  fetch('/api/keepalive', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: JSON.stringify({enabled: !d})
  }).then(r => r.json()).then(renderKeepAlive).catch(() => {});
}

/* ── 🔌 1-Click MCP Auto-Installer ── */
function installMCP(btn) {
  const result = document.getElementById('mcp-result');
  btn.disabled = true;
  result.classList.remove('magic-error');
  result.textContent = t('card_mcp_working');
  fetch('/api/mcp/install', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: '{}'
  }).then(r => r.text().then(txt => {
    let d;
    try { d = JSON.parse(txt); } catch (e) { d = {status: 'error', hint: txt}; }
    return d;
  })).then(d => {
    btn.disabled = false;
    const okApps = (d.targets || []).filter(tg => tg.action === 'updated' || tg.action === 'created');
    if (d.status === 'installed') {
      result.textContent = (okApps.some(tg => tg.action === 'created') ? t('mcp_created') : t('mcp_connected')) + (d.hint ? ' ' + d.hint : '');
      flashZeroAiMode();
    } else if (d.status === 'not_found') {
      result.classList.add('magic-error');
      result.textContent = t('mcp_notfound');
    } else {
      result.classList.add('magic-error');
      result.textContent = t('mcp_failed') + (d.hint ? ': ' + d.hint : '');
    }
  }).catch(e => {
    btn.disabled = false;
    result.classList.add('magic-error');
    result.textContent = t('mcp_failed') + ': ' + e.message;
  });
}

/* ── 🎯 Visual Click Playground ── */
let playTarget = null; // {xPct, yPct, width, height}

function loadPlaygroundPreview() {
  const img = document.getElementById('play-img');
  const hint = document.getElementById('play-hint');
  fetch('/api/grid-preview').then(r => r.json()).then(d => {
    if (d.error) { hint.textContent = d.error; return; }
    img.src = d.image;
    hint.textContent = t('card_play_pick');
    playTarget = null;
    document.getElementById('play-reticle').style.display = 'none';
    document.getElementById('play-launch').disabled = true;
  }).catch(e => { hint.textContent = 'ERR: ' + e.message; });
}

function initPlayground() {
  const img = document.getElementById('play-img');
  const reticle = document.getElementById('play-reticle');
  if (!img) return;
  img.addEventListener('click', function(e) {
    const rect = img.getBoundingClientRect();
    const xPct = (e.clientX - rect.left) / rect.width;
    const yPct = (e.clientY - rect.top) / rect.height;
    if (!img.naturalWidth) return;
    playTarget = {xPct: xPct, yPct: yPct, width: img.naturalWidth, height: img.naturalHeight};
    reticle.style.left = (xPct * 100) + '%';
    reticle.style.top = (yPct * 100) + '%';
    reticle.style.display = 'block';
    document.getElementById('play-hint').style.display = 'none';
    document.getElementById('play-launch').disabled = false;
  });
}

function launchPlayground() {
  if (!playTarget) { return; }
  const btn = document.getElementById('play-launch');
  const result = document.getElementById('play-hint');
  const x = Math.round(playTarget.xPct * playTarget.width);
  const y = Math.round(playTarget.yPct * playTarget.height);
  btn.disabled = true;
  result.style.display = 'block';
  result.textContent = t('card_play_flying');
  fetch('/api/act', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: JSON.stringify({x: x, y: y, action: 'click', profile: 'normal'})
  }).then(r => r.text().then(txt => {
    let d;
    try { d = JSON.parse(txt); } catch (e) { d = {status: 'error', message: txt}; }
    return d;
  })).then(d => {
    btn.disabled = false;
    if (d.status === 'success') {
      flashZeroAiMode();
      result.textContent = t('card_play_done') + ' (' + d.x + ',' + d.y + ' \u00b7 ' + d.steps + ' CORDIC \u00b7 ' + d.duration_ms + 'ms)';
      setTimeout(() => { result.textContent = t('card_play_pick'); }, 4000);
    } else {
      result.textContent = '\u26a0 ' + (d.message || 'error');
    }
  }).catch(e => {
    btn.disabled = false;
    result.textContent = 'ERR: ' + e.message;
  });
}

/* ── 🧠 AI Brain Check card ── */
function renderBrainCard(d) {
  const body = document.getElementById('brain-body');
  if (!body) return;
  const ok = d && d.status === 'ok';
  if (ok) {
    body.innerHTML = '<div class="magic-title">' + escapeHtml(t('brain_online')) + '</div>' +
      '<p class="magic-desc">' + escapeHtml(t('brain_online_desc')) + '</p>';
  } else {
    body.innerHTML = '<div class="magic-title">' + escapeHtml(t('brain_offline_title')) + '</div>' +
      '<p class="magic-desc">' + escapeHtml(t('brain_offline_desc')) + '</p>' +
      '<div class="magic-actions"><button class="magic-btn magic-btn-cyan" onclick="openSetupModal(); copyText(\'ollama pull moondream\')">' + escapeHtml(t('brain_setup_btn')) + '</button></div>';
  }
}

function escapeHtml(s) {
  const div = document.createElement('div');
  div.textContent = String(s);
  return div.innerHTML;
}

/* ── 🔴 Magic Action Recorder ── */
let recPoll = null;

function setRecBtn(recording) {
  const btn = document.getElementById('rec-btn');
  const label = document.getElementById('rec-btn-text');
  const dot = document.getElementById('rec-dot');
  btn.classList.toggle('recording', recording);
  label.textContent = recording ? t('rec_stop') : t('rec_start');
  dot.style.background = recording ? '#ef4444' : 'var(--text-dim)';
}

function renderRecStatus(d) {
  const el = document.getElementById('rec-status');
  if (d.recording) {
    el.classList.add('recording');
    el.textContent = t('rec_recording').replace('{steps}', d.steps);
    setRecBtn(true);
    if (!recPoll) recPoll = setInterval(pollRecStatus, 700);
  } else {
    el.classList.remove('recording');
    setRecBtn(false);
    if (recPoll) { clearInterval(recPoll); recPoll = null; }
    if (!el.textContent) el.textContent = t('rec_hint');
  }
}

function pollRecStatus() {
  fetch('/api/record/status').then(r => r.json()).then(renderRecStatus).catch(() => {});
}

function toggleRecording() {
  const recording = document.getElementById('rec-btn').classList.contains('recording');
  if (recording) { stopRecording(); return; }
  fetch('/api/record/start', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: '{}'
  }).then(r => r.json()).then(d => {
    if (d.status === 'recording') {
      setRecBtn(true);
      pollRecStatus();
    } else {
      document.getElementById('rec-status').textContent = d.message || 'error';
    }
  }).catch(e => { document.getElementById('rec-status').textContent = 'ERR: ' + e.message; });
}

function stopRecording() {
  fetch('/api/record/stop', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: '{}'
  }).then(r => r.json()).then(d => {
    renderRecStatus({recording: false});
    const el = document.getElementById('rec-status');
    if (d.status === 'saved') {
      el.textContent = t('rec_saved').replace('{name}', d.mission).replace('{steps}', d.steps);
      loadMissions();
    } else if (d.status === 'empty') {
      el.textContent = t('rec_empty');
    } else {
      el.textContent = d.message || 'error';
    }
  }).catch(e => { document.getElementById('rec-status').textContent = 'ERR: ' + e.message; });
}

function loadMissions() {
  const grid = document.getElementById('missions-grid');
  if (!grid) return;
  fetch('/api/record/list').then(r => r.json()).then(d => {
    grid.innerHTML = '';
    const missions = d.missions || [];
    if (!missions.length) {
      const empty = document.createElement('div');
      empty.className = 'rec-status';
      empty.textContent = t('missions_empty');
      grid.appendChild(empty);
      return;
    }
    missions.forEach(m => {
      const card = document.createElement('div');
      card.className = 'mission-card';

      const name = document.createElement('div');
      name.className = 'mission-name';
      name.textContent = '\ud83c\udfc1 ' + m.name;
      card.appendChild(name);

      const meta = document.createElement('div');
      meta.className = 'mission-meta';
      meta.textContent = m.steps + ' clicks \u00b7 ' + (m.duration_ms / 1000).toFixed(1) + 's \u00b7 ' + new Date(m.created_at).toLocaleString();
      card.appendChild(meta);

      const actions = document.createElement('div');
      actions.className = 'mission-actions';

      const play = document.createElement('button');
      play.className = 'play-mini';
      play.textContent = t('play_btn');
      play.onclick = () => playMission(m.name, play);
      actions.appendChild(play);

      const speed = document.createElement('select');
      speed.className = 'mission-speed';
      [['chill', 'speed_chill'], ['normal', 'speed_normal'], ['turbo', 'speed_turbo']].forEach(([v, key]) => {
        const opt = document.createElement('option');
        opt.value = v;
        opt.textContent = t(key);
        if (v === 'normal') opt.selected = true;
        speed.appendChild(opt);
      });
      actions.appendChild(speed);

      const del = document.createElement('button');
      del.className = 'mission-del';
      del.textContent = t('delete_btn');
      del.title = t('confirm_delete');
      del.onclick = () => deleteMission(m.name);
      actions.appendChild(del);

      card.appendChild(actions);
      grid.appendChild(card);
    });
  }).catch(() => {});
}

function playMission(name, btn) {
  const speed = btn.parentElement.querySelector('.mission-speed').value;
  const status = document.getElementById('rec-status');
  btn.disabled = true;
  status.classList.remove('recording');
  status.textContent = t('playing').replace('{name}', name);
  fetch('/api/record/play', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: JSON.stringify({name: name, speed: speed})
  }).then(r => r.json()).then(d => {
    btn.disabled = false;
    if (d.status === 'success' || d.status === 'partial') {
      const s = d.summary || {};
      status.textContent = t('play_done').replace('{name}', name).replace('{ok}', s.ok || 0).replace('{total}', s.total || 0).replace('{ms}', s.duration_ms || 0);
    } else {
      status.textContent = t('play_failed').replace('{msg}', d.message || 'error');
    }
  }).catch(e => {
    btn.disabled = false;
    status.textContent = 'ERR: ' + e.message;
  });
}

function deleteMission(name) {
  if (!confirm(t('confirm_delete'))) return;
  fetch('/api/record/delete', {
    method: 'POST',
    headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken},
    body: JSON.stringify({name: name})
  }).then(r => r.json()).then(d => { loadMissions(); }).catch(() => {});
}

/* ── Arcade boot ── */
(function initArcade() {
  applyUxMode();
  initPlayground();
  pollKeepAlive();
  pollRecStatus();
  loadMissions();
  // ESC stops a running recording session (mirrors the backend watcher).
  document.addEventListener('keydown', function(e) {
    if (e.key === 'Escape' && document.getElementById('rec-btn').classList.contains('recording')) {
      stopRecording();
    }
  });
  maybeShowWelcome();
})();
