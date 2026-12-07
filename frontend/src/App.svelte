<script>
  import { onMount, onDestroy } from 'svelte';
  import { Events } from '@wailsio/runtime';
  import TunnelList from './lib/TunnelList.svelte';
  import TunnelDetail from './lib/TunnelDetail.svelte';
  import ConflictWarning from './lib/ConflictWarning.svelte';
  import AddressConflictDialog from './lib/AddressConflictDialog.svelte';
  import KeepaliveZeroDialog from './lib/KeepaliveZeroDialog.svelte';
  import KeySaveDialog from './lib/KeySaveDialog.svelte';
  import ConfigEditor from './lib/ConfigEditor.svelte';
  import ScriptEditor from './lib/ScriptEditor.svelte';
  import FieldsEditor from './lib/FieldsEditor.svelte';
  import EgressBinding from './lib/EgressBinding.svelte';
  import TunnelPolicies from './lib/TunnelPolicies.svelte';
  import { appSettings, refreshAppSettings } from './stores/settings.js';
  import Settings from './lib/Settings.svelte';
  import LogViewer from './lib/LogViewer.svelte';
  import History from './lib/History.svelte';
  import DNSLeakTest from './lib/DNSLeakTest.svelte';
  import RouteVisualization from './lib/RouteVisualization.svelte';
  import UpdateNotice from './lib/UpdateNotice.svelte';
  import LegacyMigration from './lib/LegacyMigration.svelte';
  import EgressLostDialog from './lib/EgressLostDialog.svelte';
  import { modalDrag } from './lib/actions/modal-drag.js';
  import { tunnels, selectedTunnel, refreshTunnels, refreshStatus, subscribeToEvents, unsubscribe, initialLoad, connectionStatus } from './stores/tunnels.js';
  import { applyTheme, initThemeWatcher } from './stores/theme.js';
  import { startLogListener, stopLogListener } from './stores/logs.js';
  import { compactList, uiMode, moduleVis, moduleFlags, listSort, listActiveOnTop, listPaneWidth, effectiveListPaneWidth, saveListPrefs, LIST_PANE_MIN, LIST_PANE_DEFAULT, paneMaxForMode, paneDefaultForMode } from './stores/ui.js';
  import { errText, localizeValidation } from './lib/errors.js';
  import { sanitizeTunnelName, validateTunnelName } from './lib/tunnel-name.js';
  import { parseInterfacePrivateKey } from './lib/wireguard-key.js';
  import { t, setLanguage, detectLanguage } from './i18n/index.js';
  import { TunnelService } from '../bindings/github.com/imonior/wireguide-plus/internal/app';
  import Icon from './lib/Icon.svelte';
  import StatusPopup from './lib/StatusPopup.svelte';

  // View state
  let currentView = 'tunnels'; // 'tunnels' | 'history' | 'dnsleak' | 'routes' | 'logs'

  // If the active view's sidebar module is hidden (mini mode or a custom
  // visibility toggle), fall back to the tunnel list so a hidden page does
  // not stay on screen with no way to navigate to it.
  $: if ($moduleFlags.__mode) {
    if ((currentView === 'history' && !$moduleFlags.nav_history) ||
        (currentView === 'dnsleak' && !$moduleFlags.nav_dns_leak) ||
        (currentView === 'routes' && !$moduleFlags.nav_route) ||
        (currentView === 'logs' && !$moduleFlags.nav_log)) {
      currentView = 'tunnels';
    }
  }

  // Popup window mode: when the app is loaded in the secondary status-bubble
  // window (URL carries ?popup=1) we render only <StatusPopup/> and skip the
  // full app shell. macOS/Linux use this; Windows keeps its native Win32
  // bubble and never opens this window.
  const isPopup = new URLSearchParams(window.location.search).has('popup');


  // Modal state
  let showEditor = false;
  let showSettings = false;
  let showConflictWarning = false;
  let showKeepaliveDialog = false;
  // Save-time private-key gate result: raised once after the key is checked,
  // not on every keystroke. '' = hidden, 'invalid' = key unusable (not saved),
  // 'saved' = key valid and config written.
  // 保存时私钥校验结果：校验后弹一次，而非逐字符弹。'' 隐藏，'invalid' 密钥不可用
  // （未保存），'saved' 密钥合法且配置已写入。
  let keyDialogMode = '';
  // Original [Interface] PrivateKey captured when the editor opened. Compared
  // against the key at Save time so the peer-reminder pops ONLY when the key
  // actually changed — otherwise every Endpoint-only edit would cry wolf.
  // Empty for a NEW tunnel (its template key is generated inside ConfigEditor);
  // a new tunnel always gets the reminder because its whole identity is new.
  // 打开编辑器时记下的原始 [Interface] PrivateKey，保存时对比：只有密钥真变了
  // 才弹对端提醒，避免只改 Endpoint 也误报。新建隧道模板密钥在 ConfigEditor 内
  // 生成，此处为空；新隧道整条身份都是新的，一律弹提醒。
  let editorOriginalKey = '';
  // Set at Save time, read after the (possibly async keepalive/AWG) save path:
  // whether the just-saved config needs the "update the peer's public key"
  // dialog. A plain variable, not reactive state — it is a one-shot handoff
  // between doSave and persistEditorSave, never rendered in the template.
  // 保存时置位、在（可能异步的 keepalive/AWG）保存路径末端读取：本次保存是否
  // 需要弹"更新对端公钥"提醒。普通变量、非响应式状态，只在 doSave 与
  // persistEditorSave 间一次性传递，不参与模板渲染。
  let keyNeedsPeerReminder = false;
  let keepaliveSaveName = '';
  let keepaliveContent = '';
  let keepaliveOriginalName = '';
  let keepaliveWasNew = false;
  let showZipResult = false;
  let zipResults = [];
  let conflictList = [];
  // The policy report the conflict dialog renders when the user is asked
  // to override it: handleConnect parks the connect here, ConflictWarning
  // reads it, and answering clears it.
  let policyConflictReport = null;
  // A connect parked by the helper because another connected tunnel already
  // owns the system's DNS resolve path. The helper holds the connect until
  // the user answers here (principle 33).
  let dnsPathConflict = null; // { tunnel, blockers }
  // Address conflicts pause the affected tunnel's auto-connect in the
  // helper until the user answers the dialog, so every occurrence demands
  // an answer — the dialog has no "later". More than one tunnel can be
  // paused (two clients running several shared tunnels), and the user might
  // dismiss the window before answering, so unresolved conflicts queue up:
  // live events enqueue here, the dialog shows the head, answering pops the
  // next, and a GUI launch re-pulls whatever the helper still holds.
  let addressConflictQueue = []; // queued { tunnel, address, adapter, software, state }
  let addressConflict = null; // the one currently on screen
  let pendingConnectName = '';
  let editName = '';
  let editorContent = '';
  let editorOriginalName = ''; // preserved across bind updates for rename detection
  let editorErrors = [];
  // Pending egress binding for a NEW tunnel: EgressBinding defers the
  // persistence (no meta sidecar exists before the first save), hands the
  // choice here, and persistEditorSave applies it with the final name.
  let pendingBinding = null;
  // Private policies (Traffic Protect / domains / default DNS) staged for a
  // NEW tunnel — persisted right after the config itself is saved, because
  // the meta sidecar only exists once the tunnel does.
  let pendingPolicies = null;
  // 'conf' = raw conf text editor, 'fields' = per-field form editor.
  let editorTab = 'conf';
  // Bumped every time the fields tab becomes visible: FieldsEditor reparses
  // the CURRENT conf text on change, so edits made in the conf view (or by
  // the script panel) are picked up instead of showing a stale model.
  let fieldsReloadKey = 0;
  function switchEditorTab(tab) {
    if (tab === editorTab) return;
    if (tab === 'fields') fieldsReloadKey++;
    editorTab = tab;
  }
  let toast = '';
  let toastTimer = null;
  let updateInfo = null;
  // updateState mirrors GetUpdateState() — brew detection + persisted
  // last-checked timestamp. Loaded once at startup; refreshed by the
  // Settings → About "Check now" flow.
  let updateState = null;
  // App version, shown under the brand tagline (best-effort — the label
  // simply stays hidden if the version can't be fetched).
  let appVersion = '';
  // Legacy ("wireguide") data migration prompt. Set from the startup scan in
  // onMount; see LegacyMigration.svelte.
  let legacyReport = null;
  let showLegacyMigration = false;
  let filesDroppedUnsub = null;
  let helperUnsub = null;
  let egressLostUnsub = null;
  // Pinned-egress-lost dialog state (payload from event.egress_interface_lost)
  let showEgressLost = false;
  let egressLostInfo = null;
  let helperResetUnsub = null;
  let wifiSsidUnsub = null;
  let autoConnectedUnsub = null;
  let criticalErrorUnsub = null;
  let updateUnsub = null;
  let configChangedUnsub = null;
  let tunnelsChangedUnsub = null;
  let policyBlockedUnsub = null;
  let ssidUnavailableUnsub = null;
  let dnsPathConflictUnsub = null;
  let addressConflictUnsub = null;
  let criticalErrors = []; // array of { where, detail, at } — shown as a persistent banner

  // App-level ESC handler: close the editor modal. ConfigEditor wraps
  // a CodeMirror instance whose own keymaps may handle ESC for things
  // like closing autocomplete dropdowns; we register in CAPTURE phase
  // so we close the modal as soon as the editor isn't doing something
  // else with ESC. stopPropagation prevents CodeMirror from also
  // running its handler when we've decided to close.
  function appEscHandler(e) {
    if (e.key !== 'Escape') return;
    if (showEditor) {
      showEditor = false;
      e.preventDefault();
      e.stopPropagation();
    } else if (showZipResult) {
      showZipResult = false;
      e.preventDefault();
      e.stopPropagation();
    } else if (showLegacyMigration) {
      // ESC on the migration modal is the same as "Later".
      showLegacyMigration = false;
      e.preventDefault();
      e.stopPropagation();
    }
  }
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', appEscHandler, { capture: true });
    onDestroy(() => window.removeEventListener('keydown', appEscHandler, { capture: true }));
  }

  // Apply the settings-derived global UI state (theme, language, and the
  // list view stores). Reused on launch and whenever config.json changes
  // externally (the CLI) — every set is idempotent, so re-applying our own
  // writes is harmless.
  async function applySettingsToUI() {
    const s = await TunnelService.GetSettings();
    applyTheme(s?.theme || 'system');
    compactList.set(s?.compact_list ?? false);
    listSort.set(s?.list_sort || 'name_asc');
    listActiveOnTop.set(s?.list_active_on_top ?? true);
    listPaneWidth.set(s?.list_pane_width || LIST_PANE_DEFAULT);
    // Module-visibility preset: legacy "normal" and unknown values collapse
    // to "all"; only "mini" / "custom" are distinct. Seed the per-module map
    // too so every surface reacts immediately on startup.
    const mode = (s?.ui_mode === 'mini' || s?.ui_mode === 'custom') ? s.ui_mode : 'all';
    uiMode.set(mode);
    const vis = s?.ui_visibility || {};
    moduleVis.set({
      nav_history: vis.nav_history !== false,
      nav_dns_leak: vis.nav_dns_leak !== false,
      nav_route: vis.nav_route !== false,
      nav_log: vis.nav_log !== false,
      automation_extra: vis.automation_extra !== false,
      automation_live: vis.automation_live !== false,
      tunnel_latency: vis.tunnel_latency !== false,
      tunnel_traffic: vis.tunnel_traffic !== false,
      tunnel_notes: vis.tunnel_notes !== false,
      tunnel_endpoint: vis.tunnel_endpoint !== false,
      tunnel_hero_meta: vis.tunnel_hero_meta !== false,
      tunnel_hero_note: vis.tunnel_hero_note !== false,
      tunnel_endpoint_hints: vis.tunnel_endpoint_hints !== false,
      tunnel_actions: vis.tunnel_actions !== false,
      create_hints: vis.create_hints !== false,
      settings_hints: vis.settings_hints !== false,
      settings_proxy: vis.settings_proxy !== false,
    });
    // Apply persisted language. 'auto' means "follow OS locale" — we
    // resolve that via detectLanguage(). Without this, launching the
    // app always showed the detected language even if the user had
    // explicitly picked Korean before.
    const lang = s?.language || 'auto';
    setLanguage(lang === 'auto' ? detectLanguage() : lang);
  }

  onMount(async () => {
    // Global webview fault capture: any unhandled promise rejection or
    // uncaught error used to vanish (console-only), which is exactly how a
    // save could die between steps with "no reaction, no prompt, no log".
    // Route both into the shared Go log via a breadcrumb.
    window.addEventListener('unhandledrejection', (e) => {
      const r = e?.reason;
      logStep('unhandled rejection: ' + (r?.message || String(r)));
    });
    window.addEventListener('error', (e) => {
      logStep('window error: ' + (e?.message || String(e)));
    });

    // Popup window: only resolve theme + language so the bubble matches the
    // app's appearance. Skip the full data load (tunnels/status/logs/events) —
    // the popup is a tiny self-contained view that carries its own data.
    if (isPopup) {
      try {
        await applySettingsToUI();
      } catch (_) {
        applyTheme('system');
      }
      return;
    }
    // Load and apply saved theme before loading other data.
    // applyTheme sets the data-theme attribute AND the resolvedTheme store
    // that CodeMirror subscribes to for its own light/dark swap.
    try {
      await applySettingsToUI();
    } catch (e) {
      applyTheme('system');
    }
    initThemeWatcher();

    // Start piping backend log events into the LogViewer store BEFORE
    // initialLoad so the first slog records (tunnel list scan, etc.) are
    // captured. Idempotent.
    startLogListener();

    await initialLoad(TunnelService);
    // Publish the persisted feature gates (AWG support, WireGuard scripts,
    // interface binding) into the shared store BEFORE anything renders.
    // Without this the AmneziaWG badge and the editor's field gating used
    // the store's hard-coded defaults until the user happened to open the
    // Settings dialog — which is the only other place that refreshes it.
    await refreshAppSettings(TunnelService);
    subscribeToEvents();
    // Re-surface address conflicts the helper is still holding paused.
    // A conflict pauses auto-connect until answered, and answering only
    // happens in this window — if the user quit (or closed) the GUI with
    // the dialog up, the pause survived in the helper and the question
    // must be asked again, not silently dropped on restart.
    await pullPendingAddressConflicts();
    // Scan for data left behind by pre-rename ("wireguide") installs; the
    // modal only appears while legacy data exists and hasn't been migrated
    // or dismissed by the user.
    await checkLegacyMigration();
    // Refresh status once on launch — the helper's eventLoop only
    // BROADCASTS on diff, so a fresh GUI subscriber connecting to a
    // long-running helper would otherwise see no status events
    // until the next state change. Without this, the tray and detail
    // pane lie about connection state for an unbounded window.
    try {
      await refreshStatus(TunnelService);
    } catch (_) {
      /* helper may be mid-restart; status will arrive via events */
    }

    // Update notifications now come from the Go-side scheduler via the
    // 'update-available' Wails event (see internal/update/scheduler.go).
    // The scheduler handles cadence (24h ±10%), jitter, ETag caching,
    // and dev-build skip — none of which the launch-only check we used
    // to do here could provide. See research-update-patterns for the
    // rationale (wireguard-windows, VS Code, Obsidian cadences).
    updateUnsub = Events.On('update-available', (event) => {
      const info = event.data || {};
      if (!info?.available) return;
      // Backend already filters out dismissed + already-notified versions
      // (see scheduler.maybeNotify), so every emit here is a fresh
      // banner the user should see.
      updateInfo = info;
    });
    try {
      updateState = await TunnelService.GetUpdateState();
    } catch (_) { /* GetUpdateState is best-effort UI hint */ }
    try {
      appVersion = await TunnelService.GetVersion();
    } catch (_) { /* version label is best-effort */ }

    // Automation refused to connect a tunnel because its policies conflict
    // with another tunnel. Passive notification only — automation runs
    // unattended and must never open a modal and wait (principle 25).
    policyBlockedUnsub = Events.On('policy_blocked', (event) => {
      const p = event.data || {};
      showToast($t('policy.blocked_toast', { tunnel: p.tunnel || '', reason: p.reason || '' }));
    });

    // Automation held SSID-conditioned tunnels because a Wi-Fi uplink is up
    // but no SSID could be read (data missing, not "SSID mismatch"). Passive
    // toast: the helper fails closed and the GUI is already re-probing the
    // SSID, so there is nothing for the user to answer here.
    ssidUnavailableUnsub = Events.On('ssid_unavailable', (event) => {
      const p = event.data || {};
      const tunnels = (p.tunnels || []).join(', ');
      showToast($t('automation.ssid_unavailable_toast', { tunnels }));
    });

    // A MANUAL connect is parked because another connected tunnel already
    // carries the system's DNS resolve path. The helper is waiting for an
    // answer — it neither connects nor fails until we reply.
    dnsPathConflictUnsub = Events.On('dns_path_conflict', (event) => {
      const d = event?.data || {};
      if (!d?.tunnel) return;
      dnsPathConflict = { tunnel: d.tunnel, blockers: d.blockers || [] };
    });

    // Another client already holds one of our tunnel addresses on a
    // different adapter ("two WireGuard clients, same tunnel"). Interactive
    // dialog — the user decides whether to stop automation. De-duplicated
    // server-side so it surfaces once, not in a loop.
    addressConflictUnsub = Events.On('address_conflict', (event) => {
      const d = event?.data || {};
      if (!d?.tunnel) return;
      enqueueAddressConflict({
        tunnel: d.tunnel,
        address: d.address || '',
        adapter: d.adapter || '',
        software: d.software || 'unknown',
        state: d.state || 'unknown',
      });
    });

    // Wails v3 native file drop — HTML5 dragdrop doesn't work in WebKit.
    // Event payload: { files: string[], details: {...} }
    filesDroppedUnsub = Events.On('files-dropped', async (event) => {
      const payload = event.data || {};
      const paths = payload.files || [];
      for (const path of paths) {
        const lower = path.toLowerCase();
        if (lower.endsWith('.conf')) {
          await importFromPath(path);
        } else if (lower.endsWith('.zip')) {
          await importZipFromPath(path);
        } else if (/\.(png|jpe?g|webp)$/.test(lower)) {
          await importQRFromPath(path);
        } else {
          showToast($t('app.unsupported_drop'));
        }
      }
    });

    // Helper health events (crash detection)
    helperUnsub = Events.On('helper', (event) => {
      const { alive, message } = event.data || {};
      if (!alive) {
        showToast($t('app.helper_disconnected') + (message ? ' — ' + message : ''));
      } else {
        showToast($t('app.helper_reconnected'));
      }
    });

    // Pinned-egress interface lost — the tunnel stays pinned (no silent
    // failover); raise the resolution dialog (wait / auto / re-pick).
    egressLostUnsub = Events.On('egress_interface_lost', (event) => {
      const d = event?.data || event || {};
      if (!d?.tunnel) return;
      egressLostInfo = d;
      showEgressLost = true;
    });

    // Helper reset — the GUI's IPC client was swapped after a helper
    // restart. Local caches may be stale; re-fetch everything AND
    // close any in-flight modals whose state references something
    // the new helper may not have. ConflictWarning's pendingConnectName
    // for instance can point at a tunnel the helper just lost.
    helperResetUnsub = Events.On('helper_reset', async () => {
      showConflictWarning = false;
      conflictList = [];
      pendingConnectName = '';
      // Critical errors from the OLD helper are no longer relevant —
      // the new helper started clean. Clearing here prevents stale
      // banners from staying visible after a recovery.
      criticalErrors = [];
      await initialLoad(TunnelService);
      await refreshStatus(TunnelService);
      // The conflict set above may reference the OLD helper; rebuild the
      // queue from what the new helper actually holds.
      addressConflict = null;
      addressConflictQueue = [];
      await pullPendingAddressConflicts();
    });

    // Wi-Fi SSID change events are still broadcast by the helper for
    // observability, but rule evaluation now lives in the helper
    // itself (internal/helper/automation_rules.go). That keeps
    // auto-connect / auto-disconnect working when the GUI is fully
    // quit — the helper has KeepAlive=true and runs the rules
    // independently. We just show a brief toast here so the user
    // sees what happened.
    wifiSsidUnsub = Events.On('wifi_ssid', (event) => {
      const { new_ssid } = event.data || {};
      if (new_ssid) {
        showToast($t('app.wifi_switched', { ssid: new_ssid }));
      }
    });

    // Helper auto-connected a tunnel via Wi-Fi rules.
    // EventStatus broadcast handles tunnel state/status update within 1s;
    // per-tunnel policies (DNS resolve path etc.) are enforced helper-side, so
    // nothing else is needed here.
    autoConnectedUnsub = Events.On('auto_connected', () => {});

    // External config.json / tunnel-file changes (the CLI) — reflect them
    // in the running GUI so it never sits on stale state.
    configChangedUnsub = Events.On('config_changed', () => {
      applySettingsToUI().catch(() => {});
    });
    tunnelsChangedUnsub = Events.On('tunnels_changed', () => {
      refreshTunnels(TunnelService).catch(() => {});
    });

    // Critical helper-side failures (background goroutine exceeded its
    // restart budget). Show as a persistent banner — these mean some
    // helper subsystem (status broadcast, latency probe, wifi rules)
    // is permanently dead and the user should restart the helper.
    criticalErrorUnsub = Events.On('critical_error', (event) => {
      const { where, detail } = event.data || {};
      const next = [...criticalErrors, {
        where: where || 'unknown',
        detail: detail || '',
        at: new Date().toLocaleTimeString(),
      }];
      // Cap at the 5 most recent entries. A storm of helper goSafe
      // give-ups (e.g. multiple loops failing on a shared dependency)
      // would otherwise fill the screen with banners and freeze the UI.
      criticalErrors = next.slice(-5);
    });
  });

  onDestroy(() => {
    unsubscribe();
    stopLogListener();
    if (filesDroppedUnsub) filesDroppedUnsub();
    if (helperUnsub) helperUnsub();
    if (egressLostUnsub) egressLostUnsub();
    if (helperResetUnsub) helperResetUnsub();
    if (wifiSsidUnsub) wifiSsidUnsub();
    if (autoConnectedUnsub) autoConnectedUnsub();
    if (criticalErrorUnsub) criticalErrorUnsub();
    if (ssidUnavailableUnsub) ssidUnavailableUnsub();
    if (updateUnsub) updateUnsub();
    if (configChangedUnsub) configChangedUnsub();
    if (tunnelsChangedUnsub) tunnelsChangedUnsub();
    if (dnsPathConflictUnsub) dnsPathConflictUnsub();
    if (addressConflictUnsub) addressConflictUnsub();
    if (toastTimer) clearTimeout(toastTimer);
  });

  // --- Pinned-egress-lost dialog handlers ----------------------------
  // "Keep waiting": nothing to change — the tunnel stays pinned; the
  // monitor re-pins automatically once the NIC comes back.
  function onEgressLostWait() { /* dialog already closed itself */ }

  // "Switch to auto": clear the saved binding. Takes effect on the next
  // connect — tell the user to reconnect if the tunnel is up.
  async function onEgressLostAuto() {
    const name = egressLostInfo?.tunnel;
    if (!name) return;
    try {
      await TunnelService.SetTunnelBinding(name, 0, '');
      showToast($t('egress_lost.switched', { tunnel: name }));
    } catch (e) {
      showToast($t('egress_lost.clear_failed', { err: errText(e) }));
    }
  }

  // "Pick manually": open the editor on this tunnel so the user can
  // choose a different interface in the fields tab.
  function onEgressLostManual() {
    const name = egressLostInfo?.tunnel;
    if (!name) return;
    handleEdit({ detail: name });
  }

  function dismissCriticalError(idx) {
    criticalErrors = criticalErrors.filter((_, i) => i !== idx);
  }

  function showToast(msg) {
    if (toastTimer) clearTimeout(toastTimer);
    toast = msg;
    toastTimer = setTimeout(() => { toast = ''; toastTimer = null; }, 3000);
  }

  // Fire-and-forget breadcrumb into the Go log (frontend + backend share one
  // file). Every step of the edit-save chain logs here, so a save that goes
  // silent can be reconstructed: the LAST breadcrumb shows exactly where the
  // chain died. Must never throw and never await.
  function logStep(msg) {
    try {
      const p = TunnelService.LogFrontend(msg);
      if (p && typeof p.catch === 'function') p.catch(() => {});
    } catch (_) { /* breadcrumb must never break the flow it traces */ }
  }

  // Bounded RPC: races `p` against a timer so a wedged backend call can no
  // longer hang the save chain into a silent "button does nothing" — the
  // timeout rejects with a LOCALISED message (built here, where $t is in
  // scope) that the surrounding catch shows like any other failure.
  const SAVE_STEP_TIMEOUT_MS = 20000;
  function withTimeout(p, ms = SAVE_STEP_TIMEOUT_MS) {
    let timer;
    const timeout = new Promise((_, reject) => {
      timer = setTimeout(() => {
        logStep('rpc timeout fired after ' + ms + 'ms');
        reject(new Error($t('editor.op_timeout')));
      }, ms);
    });
    // Cancel the watchdog once the call settles, otherwise the timer keeps
    // running and fires 20s later as a false "timeout" against an RPC that
    // already succeeded (four phantom timeouts logged after every save).
    return Promise.race([p, timeout]).finally(() => clearTimeout(timer));
  }

  // Toast text for a finished import. When sanitisation would have changed
  // the name (phone screenshots and shared QR images are often called
  // things like "WG · backup.png"), say so — otherwise the user is looking
  // at a tunnel they never typed with no idea where the name came from.
  function importToast(baseName, name) {
    const cleaned = sanitizeTunnelName(baseName).name;
    const adjusted = cleaned && cleaned !== (baseName ?? '').trim();
    return adjusted
      ? $t('import.name_adjusted', { name })
      : $t('import.imported', { name });
  }

  // Generate a unique tunnel name by appending -1, -2, etc. if needed.
  // The base is sanitised first (same rules as a hand-typed name) so
  // callers can pass a raw filename stem.
  async function uniqueName(baseName) {
    const cleaned = sanitizeTunnelName(baseName).name || 'tunnel';
    if (!(await TunnelService.TunnelExists(cleaned))) return cleaned;
    for (let i = 1; i < 1000; i++) {
      const candidate = `${cleaned}-${i}`;
      if (!(await TunnelService.TunnelExists(candidate))) return candidate;
    }
    return cleaned + '-' + Date.now();
  }

  // Show zip import result modal.
  function showZipResults(results) {
    zipResults = results;
    showZipResult = true;
    if (results.some(r => !r.error)) {
      refreshTunnels(TunnelService);
    }
  }

  // Import a .zip from a filesystem path (used by native file drop).
  async function importZipFromPath(path) {
    try {
      const results = await TunnelService.ImportZip(path);
      showZipResults(results);
    } catch (e) {
      showToast($t('import.failed', { err: errText(e) }));
    }
  }

  // Import a .zip from a browser File object (used by file picker).
  // Wails serialises []byte as a base64 JSON string, so we must encode manually.
  // btoa(String.fromCharCode(...bytes)) blows the call stack on large files, so
  // we process in 8 KB chunks.
  async function importZipFromFile(file) {
    if (!file) return;
    try {
      const buf = await file.arrayBuffer();
      const bytes = new Uint8Array(buf);
      let binary = '';
      const CHUNK = 8192;
      for (let i = 0; i < bytes.length; i += CHUNK) {
        binary += String.fromCharCode(...bytes.subarray(i, i + CHUNK));
      }
      const results = await TunnelService.ImportZipData(btoa(binary));
      showZipResults(results);
    } catch (e) {
      showToast($t('import.failed', { err: errText(e) }));
    }
  }

  // Import from a file path (used by native file drop).
  async function importFromPath(path) {
    try {
      const content = await TunnelService.ReadFile(path);
      const errors = await withTimeout(TunnelService.ValidateConfig(content));
      if (errors && errors.length > 0) {
        showToast($t('import.invalid', { err: localizeValidation(errors, $t)[0] }));
        return;
      }
      const baseName = await TunnelService.BaseName(path);
      const name = await uniqueName(baseName);
      gateAWGReminder(content, async () => {
        try {
          await TunnelService.ImportConfig(name, content);
          showToast(importToast(baseName, name));
          await refreshTunnels(TunnelService);
        } catch (e) {
          showToast($t('import.failed', { err: errText(e) }));
        }
      });
    } catch (e) {
      showToast($t('import.failed', { err: errText(e) }));
    }
  }

  // Import a QR-coded WireGuard config from an image at a filesystem path
  // (native file drop). Backend reads the file directly so we don't have to
  // shuttle the bytes through JS for the common drop path.
  async function importQRFromPath(path) {
    try {
      const baseName = await TunnelService.BaseName(path);
      const name = await uniqueName(baseName || 'tunnel');
      await TunnelService.ImportQRFromPath(path, name);
      showToast(importToast(baseName, name));
      await refreshTunnels(TunnelService);
    } catch (e) {
      showToast($t('import.qr_failed', { err: errText(e) }));
    }
  }

  // Import from a browser File object representing an image with a QR code.
  // Encodes the bytes as base64 (Wails serialises []byte that way) using the
  // same chunked approach as importZipFromFile to avoid call-stack blowups.
  async function importQRFromFile(file) {
    if (!file) return;
    try {
      const buf = await file.arrayBuffer();
      const bytes = new Uint8Array(buf);
      let binary = '';
      const CHUNK = 8192;
      for (let i = 0; i < bytes.length; i += CHUNK) {
        binary += String.fromCharCode(...bytes.subarray(i, i + CHUNK));
      }
      const baseName = file.name.replace(/\.[^.]+$/, '') || 'tunnel';
      const name = await uniqueName(baseName);
      await TunnelService.ImportQRFromBytes(btoa(binary), name);
      showToast(importToast(baseName, name));
      await refreshTunnels(TunnelService);
    } catch (e) {
      showToast($t('import.qr_failed', { err: errText(e) }));
    }
  }

  // Import from a browser File object (used by file picker button).
  async function importFile(file) {
    if (!file) return;
    const baseName = file.name.replace(/\.conf$/i, '');
    const content = await file.text();
    try {
      const errors = await withTimeout(TunnelService.ValidateConfig(content));
      if (errors && errors.length > 0) {
        showToast($t('import.invalid', { err: localizeValidation(errors, $t)[0] }));
        return;
      }
      const name = await uniqueName(baseName);
      gateAWGReminder(content, async () => {
        try {
          await TunnelService.ImportConfig(name, content);
          showToast(importToast(baseName, name));
          await refreshTunnels(TunnelService);
        } catch (e) {
          showToast($t('import.failed', { err: errText(e) }));
        }
      });
    } catch (e) {
      showToast($t('import.failed', { err: errText(e) }));
    }
  }

  // Drag-resize of the tunnel-list column. Listeners are attached to
  // window only for the duration of a drag (added on mousedown, removed
  // on mouseup) so no window listener leaks across renders.
  let resizing = false;
  let resizeStartX = 0;
  let resizeStartW = 0;
  function onResizeMove(e) {
    if (!resizing) return;
    const max = paneMaxForMode($uiMode);
    const w = Math.min(max, Math.max(LIST_PANE_MIN, resizeStartW + (e.clientX - resizeStartX)));
    listPaneWidth.set(w);
  }
  function onResizeEnd() {
    if (!resizing) return;
    resizing = false;
    document.body.style.cursor = '';
    document.body.style.userSelect = '';
    window.removeEventListener('mousemove', onResizeMove);
    window.removeEventListener('mouseup', onResizeEnd);
    saveListPrefs();
  }
  function onResizeStart(e) {
    e.preventDefault();
    resizing = true;
    resizeStartX = e.clientX;
    // Start from what is actually rendered (the mini clamp applies), so the
    // first drag pixel moves the divider even when the pane is clamped.
    // 从实际渲染的宽度起算（mini 下存在钳制），这样即使面板被钳制，拖拽第一
    // 像素分隔条就会移动。
    resizeStartW = $effectiveListPaneWidth;
    document.body.style.cursor = 'col-resize';
    document.body.style.userSelect = 'none';
    window.addEventListener('mousemove', onResizeMove);
    window.addEventListener('mouseup', onResizeEnd);
  }
  function onResizeReset() {
    // Double-click the handle to reset to the active preset's default width
    // (mini resets narrower than all/custom).
    // 双击分隔条重置为当前预设的默认宽度（mini 的重置值比全部/自定义更窄）。
    listPaneWidth.set(paneDefaultForMode($uiMode));
    saveListPrefs();
  }
  function onResizeKeydown(e) {
    // Keyboard support for the separator so it works without a mouse.
    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      listPaneWidth.set(Math.max(LIST_PANE_MIN, $listPaneWidth - 24));
      saveListPrefs();
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      listPaneWidth.set(Math.min(paneMaxForMode($uiMode), $listPaneWidth + 24));
      saveListPrefs();
    } else if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      onResizeReset();
    }
  }
  onDestroy(onResizeEnd);

  async function handleImportOpen() {
    // Directly open the native file picker — no modal needed.
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.conf,.zip,.png,.jpg,.jpeg,.webp';
    input.onchange = async (e) => {
      const file = e.target.files[0];
      if (!file) return;
      const lower = file.name.toLowerCase();
      if (lower.endsWith('.zip')) {
        await importZipFromFile(file);
      } else if (/\.(png|jpe?g|webp)$/.test(lower)) {
        await importQRFromFile(file);
      } else {
        await importFile(file);
      }
    };
    input.click();
  }

  let editorIsNew = false;
  // Script panel visibility — read fresh every time the editor opens so a
  // settings change (Settings → WireGuard scripts) takes effect without
  // an app restart.
  let scriptsEnabled = false;
  async function refreshScriptsEnabled() {
    try {
      const s = await TunnelService.GetSettings();
      scriptsEnabled = s?.enable_wg_scripts ?? false;
    } catch {
      scriptsEnabled = false;
    }
  }

  async function handleNewTunnelOpen() {
    editName = '';
    editorContent = ''; // ConfigEditor will generate template when isNew + empty
    editorErrors = [];
    editorIsNew = true;
    // A new tunnel's identity is generated inside ConfigEditor, so there is no
    // "old" key here. Save always treats a new tunnel as a key change.
    // 新隧道的密钥在 ConfigEditor 内生成，此处没有"旧"密钥；保存时一律视作变更。
    editorOriginalKey = '';
    editorTab = 'conf';
    pendingBinding = null;
    pendingPolicies = null;
    showEditor = true;
    refreshScriptsEnabled();
  }

  // editGen serializes rapid Edit clicks: a slow GetConfigText for
  // tunnel A that resolves AFTER the user has clicked Edit on tunnel
  // B would otherwise overwrite editorContent with A's content while
  // editorOriginalName already points at B — leading to RenameTunnel
  // being called against the wrong tunnel on save.
  let editGen = 0;
  async function handleEdit(e) {
    const myGen = ++editGen;
    const name = e.detail;
    try {
      const content = await TunnelService.GetConfigText(name);
      // If a newer Edit click arrived while we were awaiting, drop
      // this stale resolution.
      if (myGen !== editGen) return;
      editName = name;
      editorOriginalName = name;
      editorContent = content;
      // Snapshot the key as opened, so Save can tell a real key change from an
      // unrelated edit and only then raise the peer-reminder dialog.
      // 记录打开时的密钥，保存时据此区分"真换了密钥"与无关改动，只对前者弹对端提醒。
      editorOriginalKey = parseInterfacePrivateKey(content);
      editorErrors = [];
      editorIsNew = false;
      editorTab = 'conf';
      pendingBinding = null;
      showEditor = true;
      refreshScriptsEnabled();
    } catch (err) {
      if (myGen !== editGen) return;
      // Surface the failure as a toast so the user knows why the
      // editor didn't open. Silently console.error'ing left them
      // clicking Edit repeatedly with no feedback.
      showToast($t('editor.open_failed', { err: errText(err) }));
    }
  }

  // AmneziaWG detection for the save/import reminder: any AWG obfuscation
  // key present in the config text (same keys the Go parser keys on).
  function contentIsAWG(content) {
    return /^\s*(Jc|Jmin|Jmax|S[1-4]|H[1-4])\s*=/im.test(content);
  }

  // One-time reminder gate: AWG tunnels only connect when the server runs
  // AmneziaWG AND Settings → AWG support is enabled. Deferred runs after
  // the user confirms; dismissed runs execute immediately.
  let showAwgReminder = false;
  let awgRemindDismiss = false;
  let awgPendingRun = null;

  function gateAWGReminder(content, run) {
    // The gate sits OUTSIDE doSave's try/catch, so anything it throws would
    // vanish into an unobserved async rejection — the save would die right
    // after validation with zero feedback (a real "no reaction at all").
    // Degrade to running the save instead.
    let isAWG = false;
    let dismissed = false;
    try {
      isAWG = contentIsAWG(content);
      dismissed = !!localStorage.getItem('awg_reminder_dismissed');
    } catch (err) {
      logStep('awg gate threw, running save anyway: ' + (err?.message || err));
    }
    logStep('awg gate isAWG=' + isAWG + ' dismissed=' + dismissed);
    if (!isAWG || dismissed) {
      run();
      return;
    }
    awgPendingRun = run;
    showAwgReminder = true;
  }

  async function onAwgReminderConfirm() {
    if (awgRemindDismiss) localStorage.setItem('awg_reminder_dismissed', '1');
    showAwgReminder = false;
    const run = awgPendingRun;
    awgPendingRun = null;
    if (run) await run();
  }

  function onAwgReminderCancel() {
    showAwgReminder = false;
    awgPendingRun = null;
  }

  // --- Keepalive save guard -------------------------------------------------
  // True when any [Peer] block lacks a POSITIVE PersistentKeepalive (absent
  // line, or an explicit 0 / negative value). Such a peer sends no keepalive
  // packets; behind a NAT/firewall the mapping times out and the tunnel
  // silently stalls. The save-time dialog turns that into an informed choice.
  function hasZeroOrUnsetKeepalive(content) {
    const idx = content.indexOf('[Peer]');
    if (idx < 0) return false;
    const peerBlocks = content.slice(idx).split(/(?=\[Peer\])/);
    for (const block of peerBlocks) {
      if (!block.startsWith('[Peer]')) continue;
      const m = block.match(/PersistentKeepalive\s*=\s*(-?\d+)/i);
      if (!m) return true;
      if (parseInt(m[1], 10) <= 0) return true;
    }
    return false;
  }

  // For every peer lacking a positive keepalive, replace (or add) the
  // PersistentKeepalive line with the given value. Peers that already have a
  // positive value are left untouched.
  function ensurePeerKeepalive(content, value) {
    const idx = content.indexOf('[Peer]');
    if (idx < 0) return content;
    const head = content.slice(0, idx);
    const peerBlocks = content.slice(idx).split(/(?=\[Peer\])/);
    let rebuilt = head;
    for (const block of peerBlocks) {
      if (!block.startsWith('[Peer]')) {
        rebuilt += block;
        continue;
      }
      const m = block.match(/PersistentKeepalive\s*=\s*(-?\d+)/i);
      if (m && parseInt(m[1], 10) > 0) {
        rebuilt += block; // already positive — keep as-is
        continue;
      }
      // Drop any zero/negative keepalive line, then append the chosen value.
      let body = block.replace(/^\s*PersistentKeepalive\s*=\s*-?\d+\s*$/im, '');
      body = body.replace(/\s+$/, '');
      if (body.length && !body.endsWith('\n')) body += '\n';
      body += 'PersistentKeepalive = ' + value + '\n';
      rebuilt += body;
    }
    return rebuilt;
  }

  function onKeepaliveResolved(e) {
    showKeepaliveDialog = false;
    const action = e && e.detail && e.detail.action;
    if (action === 'cancel') return; // back to the editor, nothing saved
    let content = keepaliveContent;
    if (action === 'use25') content = ensurePeerKeepalive(keepaliveContent, 25);
    else if (action === 'keep0') content = ensurePeerKeepalive(keepaliveContent, 0);
    // Re-run the normal save path (re-validates the rewritten content and
    // chains through the AWG reminder gate). A disconnected tunnel is NOT
    // auto-connected here — persistEditorSave only reconnects one it had to
    // stop first; an unconnected tunnel simply gets its file updated.
    gateAWGReminder(content, () => persistEditorSave(keepaliveSaveName, content, keepaliveOriginalName, keepaliveWasNew));
  }

  async function doSave(e) {
    const { name: rawName, content: saveContent } = e.detail;
    logStep('editor save event name="' + rawName + '" bytes=' + (saveContent || '').length);
    // Capture the original name into a local at the top of doSave —
    // editorOriginalName is reset by handleEdit on every Edit click,
    // and an Edit on a *different* tunnel arriving while UpdateConfig
    // is in flight would otherwise make the rollback rename to the
    // wrong target.
    const originalName = editorOriginalName;
    const wasNew = editorIsNew;
    editorErrors = [];

    if (!rawName || !rawName.trim()) {
      editorErrors = [$t('editor.name_required')];
      return;
    }

    // A hand-typed name gets the same treatment as an imported file name:
    // unsupported characters are replaced instead of the save being
    // rejected with a raw English error from Go. Anything left that the
    // backend would still refuse (a reserved device name) is reported via
    // a localised message.
    const fix = sanitizeTunnelName(rawName);
    if (!fix.name) {
      editorErrors = [$t('name.empty')];
      return;
    }
    const invalid = validateTunnelName(fix.name);
    if (invalid) {
      editorErrors = [$t(invalid.key, invalid.params)];
      return;
    }
    const saveName = fix.name;
    if (fix.changed) {
      // Reflect what will actually be saved back into the editor's name
      // field, and tell the user why the name is not what they typed.
      editName = fix.name;
      showToast($t('name.auto_fixed', { from: fix.original, to: fix.name }));
    }

    // Private-key gate at SAVE time — the single authoritative moment. The
    // read-only bar derives for display on every keystroke but never blocks;
    // only here do we decide whether a NON-EMPTY key is usable. Deriving the
    // public key is exactly the backend's validity test (a bad key throws).
    // An EMPTY key is deliberately NOT blocked here: ValidateConfig already
    // reports that required field with a localised message, and a user may
    // legitimately save a skeleton config before filling the key in.
    // 保存时私钥门禁——唯一权威时刻。只读公钥条逐字符派生仅供展示、从不拦截；
    // 只有这里判定「非空」密钥是否可用。派生公钥正是后端的合法性检验。
    // 「空」私钥故意不在此拦截：ValidateConfig 已用本地化文案报告该必填项，
    // 且用户可能合法地先保存骨架配置、之后再填密钥。
    try {
      const privateKey = parseInterfacePrivateKey(saveContent);
      if (privateKey) {
        await withTimeout(TunnelService.DerivePublicKey(privateKey));
        logStep('private key gate ok');
      } else {
        logStep('private key gate: empty, deferred to ValidateConfig');
      }
    } catch (err) {
      logStep('private key gate invalid: ' + errText(err));
      keyDialogMode = 'invalid';
      return;
    }

    // Peer-reminder is raised only when this save actually introduces a new
    // identity: a new tunnel, or a key differing from the one opened with.
    // 仅当这次保存确实引入了新身份时才弹对端提醒：新建隧道，或密钥与打开时不同。
    const savedKey = parseInterfacePrivateKey(saveContent);
    keyNeedsPeerReminder = wasNew || (savedKey !== '' && savedKey !== editorOriginalKey);
    logStep('key changed=' + keyNeedsPeerReminder + ' originalLen=' + editorOriginalKey.length + ' savedLen=' + savedKey.length);

    // Nothing below may fail silently: an unexpected throw used to leave the
    // modal open with no message at all.
    try {
      const errors = await withTimeout(TunnelService.ValidateConfig(saveContent));
      logStep('validate done errors=' + (errors ? errors.length : 0));
      if (errors && errors.length > 0) {
        editorErrors = localizeValidation(errors, $t);
        showToast($t('editor.invalid_config'));
        return;
      }
    } catch (err) {
      console.error('validate config failed:', err);
      logStep('validate rpc failed: ' + errText(err));
      editorErrors = [errText(err)];
      // Inline bar AND toast: the bar can sit out of view in a scrolled
      // editor, and an invisible failure is indistinguishable from a dead
      // button — the exact "no reaction at all" report.
      showToast($t('editor.save_failed_detail', { err: errText(err) }));
      return;
    }
    if (hasZeroOrUnsetKeepalive(saveContent)) {
      // Surface the choice before saving: keep 0 (server/non-NAT), switch to
      // the recommended 25s (NAT'd client), or return to edit. The file is
      // never rewritten until the user decides.
      showKeepaliveDialog = true;
      keepaliveSaveName = saveName;
      keepaliveContent = saveContent;
      keepaliveOriginalName = originalName;
      keepaliveWasNew = wasNew;
    } else {
      gateAWGReminder(saveContent, () => persistEditorSave(saveName, saveContent, originalName, wasNew));
    }
  }

  // Is this tunnel currently up? Checked against both lists on purpose:
  // active_tunnels also holds tunnels that are still dialling.
  function isTunnelLive(name) {
    if (!name) return false;
    const s = $connectionStatus;
    if (!s) return false;
    return (s.active_tunnels || []).includes(name)
      || (s.established_tunnels || []).includes(name);
  }

  async function persistEditorSave(saveName, saveContent, originalName, wasNew) {
    editorErrors = [];
    // Editing a LIVE tunnel is allowed — this is what made Save look broken.
    // A running instance keeps serving the config it was handed when it
    // connected, so simply writing the file would leave the two out of sync;
    // we therefore stop the tunnel, save, then bring it back up. All three
    // steps report failures in the user's language rather than letting the
    // backend's English error (or silence) stand in for feedback.
    const liveName = wasNew ? '' : originalName;
    const wasLive = isTunnelLive(liveName);
    logStep('persist save name="' + saveName + '" wasNew=' + wasNew + ' wasLive=' + wasLive);
    let stopped = false;
    if (wasLive) {
      try {
        await withTimeout(TunnelService.DisconnectTunnel(liveName));
        logStep('disconnect before save done');
        stopped = true;
      } catch (err) {
        console.error('stop before save failed:', err);
        logStep('disconnect before save failed: ' + errText(err));
        editorErrors = [$t('editor.stop_failed', { err: errText(err) })];
        showToast($t('editor.save_failed_detail', { err: errText(err) }));
        return;
      }
    }

    try {
      if (wasNew) {
        logStep('calling ImportConfig');
        await withTimeout(TunnelService.ImportConfig(saveName, saveContent));
        logStep('ImportConfig done');
        // A NEW tunnel's egress binding was only staged in the editor
        // (no meta sidecar existed before the save). Apply it now with
        // the final tunnel name. Best-effort: the tunnel itself saved.
        if (pendingBinding && pendingBinding.index > 0) {
          try {
            await TunnelService.SetTunnelBinding(saveName, pendingBinding.index, pendingBinding.ifName);
          } catch (bindErr) {
            showToast($t('editor.egress_binding_failed', { err: errText(bindErr) }));
          }
        }
        pendingBinding = null;
        if (pendingPolicies) {
          try {
            await TunnelService.SetTunnelPolicies(saveName, pendingPolicies);
          } catch (polErr) {
            showToast($t('editor.policy_failed', { err: errText(polErr) }));
          }
        }
        pendingPolicies = null;
      } else {
        const renamed = saveName !== originalName;
        if (renamed) {
          logStep('calling RenameTunnel');
          await withTimeout(TunnelService.RenameTunnel(originalName, saveName));
          logStep('RenameTunnel done');
        }
        try {
          logStep('calling UpdateConfig');
          await withTimeout(TunnelService.UpdateConfig(saveName, saveContent));
          logStep('UpdateConfig done');
        } catch (err) {
          // UpdateConfig failed AFTER the rename succeeded. Roll
          // the rename back so the file system matches the user's
          // mental model. If rollback itself fails (e.g. the
          // original name now collides with another freshly-imported
          // tunnel), surface BOTH errors so the user understands the
          // genuinely-broken state.
          if (renamed) {
            try {
              await TunnelService.RenameTunnel(saveName, originalName);
            } catch (rollbackErr) {
              showToast($t('editor.rename_rollback_failed', { err: errText(rollbackErr) }));
            }
          }
          throw err;
        }
        if (renamed) {
          selectedTunnel.update(sel => sel ? { ...sel, name: saveName } : sel);
        }
      }
      showEditor = false;
      // Only interrupt with the peer-reminder when this save introduced a new
      // key. An Endpoint-only edit still gets the normal saved toast below —
      // a reminder on every save trains the user to dismiss it unread.
      // 只有本次保存换了密钥才弹对端提醒。仅改 Endpoint 等编辑照常走下方 saved
      // toast——每次保存都弹提醒，只会让用户养成不看就关掉的习惯。
      if (keyNeedsPeerReminder) {
        keyDialogMode = 'saved';
      }
      await refreshTunnels(TunnelService);
      if (stopped) {
        // Restart what we stopped. Straight Connect, not doConnect: the edit
        // was already validated and the user asked for it, so re-running the
        // conflict/policy dialogs here would stall an automatic reconnect
        // behind a modal they did not expect.
        try {
          await withTimeout(TunnelService.Connect(saveName));
          await refreshTunnels(TunnelService);
          await refreshStatus(TunnelService);
          showToast($t('editor.saved_reconnected'));
        } catch (connErr) {
          // The edit is on disk; only the reconnect failed. Say which —
          // "saved but not reconnected" and "not saved" are different
          // problems and need different user action.
          console.error('reconnect after save failed:', connErr);
          await refreshStatus(TunnelService);
          showToast($t('editor.reconnect_failed', { err: errText(connErr) }));
        }
      } else {
        // Say it out loud. The modal closing on its own is the same visual as
        // "nothing happened" when the user was expecting their edit to stick —
        // without this line there is no way to tell a saved change from a lost
        // one until reopening the editor.
        showToast($t('editor.saved'));
      }
    } catch (err) {
      console.error('persist editor save failed:', err);
      logStep('persist save failed: ' + errText(err));
      editorErrors = [errText(err)];
      // Inline bar AND toast — a failure the user cannot see is the exact
      // "Save does nothing" bug report, so make it impossible to miss.
      showToast($t('editor.save_failed_detail', { err: errText(err) }));
      // We already took the tunnel down. Leaving it there would turn a failed
      // edit into a silent outage, so put back whatever still exists on disk.
      if (stopped) {
        const back = [originalName, saveName];
        for (const n of back) {
          if (!n) continue;
          try {
            await withTimeout(TunnelService.Connect(n));
            await refreshTunnels(TunnelService);
            await refreshStatus(TunnelService);
            showToast($t('editor.save_stopped_no_change'));
            break;
          } catch (restoreErr) {
            console.error('restore connect after failed save failed:', restoreErr);
          }
        }
      }
    }
  }

  async function handleRefresh() {
    await refreshTunnels(TunnelService);
  }

  async function handleExport(e) {
    const name = e.detail;
    try {
      const path = await TunnelService.ExportTunnel(name);
      if (path) {
        showToast($t('app.export_done', { path }));
      }
    } catch (err) {
      showToast($t('app.export_failed', { err: errText(err) }));
    }
  }

  // Actually perform the connect RPC (after all warnings have been resolved).
  async function doConnectFinal(name) {
    try {
      await TunnelService.Connect(name);
      await refreshTunnels(TunnelService);
      await refreshStatus(TunnelService);
    } catch (e) {
      showToast($t('app.connect_failed', { err: errText(e) }));
    }
  }

  // Check for conflicts before connecting, then show one dialog that covers
  // BOTH kinds:
  //   - system interface overlaps (Tailscale, another WireGuard instance)
  //   - policy conflicts between this app's own tunnels (routing / DNS /
  //     traffic protection) from the pure analyzers
  //
  // Conflict Policy (manual connect): a blocking policy conflict — a true
  // tie such as two tunnels claiming the same prefix — stops the connect by
  // default; "Connect Anyway" is the explicit override. Informational
  // conflicts (containment resolved by longest-prefix match) never block.
  async function doConnect(name) {
    let policyReport = null;
    try {
      const report = await TunnelService.PolicyReport(name);
      if (report && (report.routes?.length || report.dns?.length || report.protection?.length)) {
        policyReport = report;
      }
    } catch (e) {
      // Non-fatal — the analyzers are advisory; a failure must not stop a
      // manual connect the user explicitly asked for.
      console.warn('policy check failed:', e);
    }

    let conflicts = [];
    try {
      conflicts = await TunnelService.CheckConflicts(name);
    } catch (e) {
      console.warn('conflict check failed:', e);
    }

    const policyBlocking =
      policyReport &&
      [...(policyReport.routes || []), ...(policyReport.dns || []), ...(policyReport.protection || [])]
        .some((c) => c.severity === 'blocking');

    if (policyBlocking || (conflicts && conflicts.length > 0)) {
      conflictList = conflicts || [];
      policyConflictReport = policyReport;
      pendingConnectName = name;
      showConflictWarning = true;
      return;
    }
    await doConnectFinal(name);
  }

  async function handleConflictProceed() {
    showConflictWarning = false;
    await doConnectFinal(pendingConnectName);
  }

  function handleConflictCancel() {
    showConflictWarning = false;
    conflictList = [];
    policyConflictReport = null;
  }

  // "Edit Tunnel" from the conflict dialog: open the editor on the tunnel so
  // the user can fix the overlap instead of overriding it (principle 26 —
  // the app never rewrites AllowedIPs on the user's behalf).
  async function handleConflictEdit() {
    const name = pendingConnectName;
    showConflictWarning = false;
    conflictList = [];
    policyConflictReport = null;
    if (name) await handleEdit({ detail: name });
  }

  // --- Parked connect: DNS resolve path already taken ------------------
  // "Turn it off and connect": drop THIS tunnel's claim, then let the
  // parked connect through. The helper keeps the original connect RPC; we
  // only answer it.
  async function onDNSPathTurnOff() {
    const name = dnsPathConflict?.tunnel;
    dnsPathConflict = null;
    if (!name) return;
    try {
      const p = (await TunnelService.GetTunnelPolicies(name)) || {};
      await TunnelService.SetTunnelPolicies(name, { ...p, dns_resolve_path: false });
    } catch (e) {
      console.warn('failed to clear the DNS resolve path policy:', e);
    }
    try {
      await TunnelService.ResolveDNSPathConflict(name, 'disable');
    } catch (e) {
      showToast($t('conflict.dns_path_resolve_failed', { err: errText(e) }));
    }
  }

  // "Stop connecting": the helper abandons the parked connect.
  async function onDNSPathCancel() {
    const name = dnsPathConflict?.tunnel;
    dnsPathConflict = null;
    if (!name) return;
    try {
      await TunnelService.ResolveDNSPathConflict(name, 'cancel');
      showToast($t('conflict.dns_path_cancelled', { tunnel: name }));
    } catch (e) {
      showToast($t('conflict.dns_path_cancel_failed', { err: errText(e) }));
    }
  }

  // Address-conflict queue. enqueue shows the conflict immediately when
  // nothing is on screen, otherwise parks it behind the current one. One
  // entry per tunnel: the helper's pause is idempotent, and re-broadcasts
  // for a tunnel the user hasn't answered yet would otherwise stack
  // identical dialogs.
  function enqueueAddressConflict(c) {
    if (addressConflict?.tunnel === c.tunnel) return;
    if (addressConflictQueue.some((q) => q.tunnel === c.tunnel)) return;
    if (!addressConflict) {
      addressConflict = c;
      return;
    }
    addressConflictQueue = [...addressConflictQueue, c];
  }

  // Pull the helper's still-unanswered conflicts into the queue. Shared by
  // launch and helper_reset: after a helper restart the conflict set is
  // rebuilt by the startup check, and the events may have fired while this
  // window had no subscription — the pull is the reliable channel.
  async function pullPendingAddressConflicts() {
    try {
      const conflicts = await TunnelService.PendingAddressConflicts();
      for (const c of conflicts || []) {
        if (!c?.tunnel) continue;
        enqueueAddressConflict({
          tunnel: c.tunnel,
          address: c.address || '',
          adapter: c.adapter || '',
          software: c.software || 'unknown',
          state: c.state || 'unknown',
        });
      }
    } catch (_) {
      /* helper may be mid-restart; the next launch or event still surfaces it */
    }
  }

  // Answered ("stop automation" or "keep trying"): the helper has been
  // told either way, so drop the head and show the next unresolved one.
  // A failed call still closes the dialog — the conflict stays paused in
  // the helper and the next GUI launch re-pulls it, so nothing is lost.
  function onAddressConflictResolved() {
    addressConflict = null;
    if (addressConflictQueue.length) {
      const [next, ...rest] = addressConflictQueue;
      addressConflictQueue = rest;
      addressConflict = next;
    }
  }

  // Legacy migration finished — reload tunnels/settings so the migrated data
  // shows up immediately.
  function handleLegacyMigrated() {
    showLegacyMigration = false;
    legacyReport = null;
    applySettingsToUI().catch(() => {});
    refreshTunnels(TunnelService).catch(() => {});
    refreshStatus(TunnelService).catch(() => {});
  }

  // Scan for data left behind by pre-rename ("wireguide") installs. When
  // found (and the user hasn't already migrated or dismissed it), show the
  // migration modal. Best-effort: a scan failure must not block startup.
  async function checkLegacyMigration() {
    try {
      const legacy = await TunnelService.CheckLegacyData();
      if (legacy?.found && !legacy.migrated && !legacy.dismissed) {
        legacyReport = legacy;
        showLegacyMigration = true;
      }
    } catch (_) { /* legacy scan is best-effort */ }
  }

  async function handleConnect(e) {
    const { name } = e.detail;
    await doConnect(name);
  }

  async function handleUpdate() {
    try {
      await TunnelService.RunUpdate(updateInfo);
    } catch (e) {
      showToast($t('update.failed', { err: (e?.message || e) }));
      // Rethrow: modal-context callers (Settings → About, the banner)
      // render the failure inline — a toast alone can sit underneath an
      // open modal where it is never seen.
      throw e;
    }
  }

  async function handleOpenRelease() {
    try {
      await TunnelService.OpenReleasePage();
    } catch (e) {
      showToast($t('update.open_release_failed', { err: (e?.message || e) }));
    }
  }

  async function handleDismissUpdate(version) {
    try {
      await TunnelService.DismissUpdate(version);
    } catch (_) { /* dismissal is best-effort */ }
    updateInfo = null;
  }
</script>

<!-- The `$: $locale` subscription in the script block lets every `$t(...)`
     call inside this template re-evaluate on language change. Modals are
     separate components mounted conditionally below; they pick up the new
     language on their next open (deliberate — otherwise changing language
     mid-interaction would destroy the modal). -->
{#if isPopup}
  <StatusPopup />
{:else}
<div class="app" class:mini={$moduleFlags.__mode === 'mini'} class:modal-open={showSettings || showEditor || showConflictWarning || showZipResult || showLegacyMigration || showKeepaliveDialog || !!keyDialogMode} data-file-drop-target={!(showSettings || showEditor || showConflictWarning || showZipResult || showLegacyMigration || showKeepaliveDialog || keyDialogMode) && currentView === 'tunnels' ? true : undefined}>
  <!-- Wails adds .file-drop-target-active class to .app when dragging files.
       We only render the overlay when drop-target is actually active — i.e.
       on the tunnels view with no modal open — so it can never steal clicks
       from modals. The data-file-drop-target attribute above also removes
       the drop affordance entirely in those states so Wails doesn't even
       detect the drag. -->
  {#if currentView === 'tunnels' && !(showSettings || showEditor || showConflictWarning || showZipResult || showLegacyMigration || showKeepaliveDialog)}
    <div class="drop-overlay">
      <div class="drop-overlay-content">
        <div class="drop-icon">
          <Icon name="download" size={40} strokeWidth={1.5} />
        </div>
        <div class="drop-text">{$t('tunnel.drop_overlay')}</div>
      </div>
    </div>
  {/if}

  {#if toast}
    <div class="toast">{toast}</div>
  {/if}

  {#if criticalErrors.length > 0}
    <div class="critical-banner" role="alert">
      <div class="critical-banner-title">⚠ Helper subsystem failure</div>
      {#each criticalErrors as e, i}
        <div class="critical-banner-row">
          <span class="critical-banner-where">{e.where}</span>
          <span class="critical-banner-detail">{e.detail}</span>
          <span class="critical-banner-time">{e.at}</span>
          <button class="critical-banner-close" on:click={() => dismissCriticalError(i)} aria-label="Dismiss">×</button>
        </div>
      {/each}
      <div class="critical-banner-hint">Restart the app to recover the affected subsystem.</div>
    </div>
  {/if}

  <div class="layout">
    <nav class="sidebar">
      <div class="brand-area">
        <img class="brand-mark" src="/appicon.png" alt="WireGuide Plus" width="38" height="38" />
        <div class="brand-text">
          <span class="brand-name">WireGuide Plus</span>
          <span class="brand-tagline">WireGuard VPN</span>
          {#if appVersion}
            <span class="brand-version">v{appVersion}</span>
          {/if}
        </div>
      </div>

      <div class="nav-group">
        <button class="nav-item" class:active={currentView === 'tunnels'} on:click={() => currentView = 'tunnels'}>
          <span class="nav-icon-box">
            <Icon name="shield" size={15} strokeWidth={2} />
          </span>
          <span class="nav-label">{$t('nav.tunnels')}</span>
          {#if ($connectionStatus?.active_tunnels || []).length > 0}
            <span class="nav-badge">{($connectionStatus.active_tunnels).length}</span>
          {/if}
        </button>
        {#if $moduleFlags.nav_history}
        <button class="nav-item" class:active={currentView === 'history'} on:click={() => currentView = 'history'}>
          <span class="nav-icon-box">
            <Icon name="clock" size={15} strokeWidth={2} />
          </span>
          <span class="nav-label">{$t('nav.history')}</span>
        </button>
        {/if}
      </div>

      <div class="nav-group">
        {#if $moduleFlags.nav_dns_leak || $moduleFlags.nav_route || $moduleFlags.nav_log}
        <span class="nav-group-label">{$t('nav.tools')}</span>
        {/if}
        {#if $moduleFlags.nav_dns_leak}
        <button class="nav-item" class:active={currentView === 'dnsleak'} on:click={() => currentView = 'dnsleak'}>
          <span class="nav-icon-box">
            <Icon name="activity" size={15} strokeWidth={2} />
          </span>
          <span class="nav-label">{$t('tools.tab_dns_leak')}</span>
        </button>
        {/if}
        {#if $moduleFlags.nav_route}
        <button class="nav-item" class:active={currentView === 'routes'} on:click={() => currentView = 'routes'}>
          <span class="nav-icon-box">
            <Icon name="network" size={15} strokeWidth={2} />
          </span>
          <span class="nav-label">{$t('tools.tab_routes')}</span>
        </button>
        {/if}
        {#if $moduleFlags.nav_log}
        <button class="nav-item" class:active={currentView === 'logs'} on:click={() => currentView = 'logs'}>
          <span class="nav-icon-box">
            <Icon name="terminal" size={15} strokeWidth={2} />
          </span>
          <span class="nav-label">{$t('nav.logs')}</span>
        </button>
        {/if}
      </div>

      <div class="nav-spacer"></div>

      <div class="nav-footer">
        <button class="nav-item" on:click={() => showSettings = true}>
          <span class="nav-icon-box">
            <Icon name="settings" size={15} strokeWidth={2} />
          </span>
          <span class="nav-label">{$t('nav.settings')}</span>
        </button>
      </div>
    </nav>

    <!-- Main content -->
    <div class="main-content">
      <UpdateNotice
        {updateInfo}
        onInstall={handleUpdate}
        onOpenRelease={handleOpenRelease}
        onDismiss={handleDismissUpdate} />

      {#if currentView === 'tunnels'}
        <div class="tunnels-view">
          <div class="tunnel-list-pane" style="width: {$effectiveListPaneWidth}px;">
            <TunnelList {TunnelService} on:import={handleImportOpen} on:new={handleNewTunnelOpen} />
          </div>
          <div class="pane-resizer" class:resizing
            on:mousedown={onResizeStart} on:dblclick={onResizeReset} on:keydown={onResizeKeydown}
            role="separator" aria-orientation="vertical" tabindex="0" title="Drag to resize · double-click to reset"></div>
          <div class="tunnel-detail-pane">
            {#if $selectedTunnel}
              <TunnelDetail {TunnelService}
                on:edit={handleEdit}
                on:export={handleExport}
                on:connect={handleConnect}
                on:refresh={handleRefresh}
                on:notify={(e) => showToast(e.detail)} />
              <!-- Throughput graph now lives inline in the tunnel detail's
                   stats row (compact), so the detail pane reads as one
                   block instead of two stacked sections. -->
            {:else}
              <div class="empty-detail">
                <div class="empty-icon-wrap">
                  <Icon name="shield" size={48} strokeWidth={1.25} className="empty-shield" />
                </div>
                <p class="empty-title">{#if $tunnels.length === 0}{$t('tunnel.no_tunnels')}{:else}{$t('tunnel.no_selection')}{/if}</p>
                <div class="empty-actions">
                  <button class="btn-primary" on:click={handleNewTunnelOpen}>
                    <Icon name="plus" size={13} strokeWidth={2} />
                    {$t('tunnel.new_tunnel')}
                  </button>
                  <button class="btn-secondary" on:click={handleImportOpen} title={$t('tunnel.import_hint')}>
                    <Icon name="download" size={13} strokeWidth={2} />
                    {$t('tunnel.import')}
                  </button>
                </div>
                <div class="empty-drop-hint">
                  <Icon name="download" size={12} strokeWidth={1.75} />
                  <span>{$t('tunnel.drop_hint')}</span>
                </div>
              </div>
            {/if}
          </div>
        </div>
      {:else if currentView === 'dnsleak'}
        <div class="tool-view">
          <DNSLeakTest />
        </div>
      {:else if currentView === 'routes'}
        <div class="tool-view">
          <RouteVisualization />
        </div>
      {:else if currentView === 'logs'}
        <div class="logs-view">
          <LogViewer />
        </div>
      {:else if currentView === 'history'}
        <div class="logs-view">
          <History {TunnelService} />
        </div>
      {/if}
    </div>
  </div>

  <!-- Modals -->
  {#if showEditor}
    <div class="modal-backdrop" on:click={() => showEditor = false}>
      <div class="modal modal-editor" use:modalDrag={'.editor-tabs'} on:click|stopPropagation
        role="dialog" aria-modal="true" tabindex="-1"
        aria-label={editorIsNew ? $t('tunnel.new_tunnel') : $t('tunnel.edit')}>
        <!-- Explicit close affordance: the backdrop click exists but is
             invisible, so an X in the corner makes "dismiss without saving"
             discoverable. -->
        <button class="editor-close" aria-label={$t('editor.close')}
          title={$t('editor.close')} on:click={() => showEditor = false}>✕</button>
        <div class="editor-stack">
          <div class="editor-tabs" role="tablist">
            <button
              class="editor-tab"
              class:active={editorTab === 'conf'}
              role="tab"
              aria-selected={editorTab === 'conf'}
              on:click={() => switchEditorTab('conf')}>{$t('editor.tab_conf')}</button>
            <button
              class="editor-tab"
              class:active={editorTab === 'fields'}
              role="tab"
              aria-selected={editorTab === 'fields'}
              on:click={() => switchEditorTab('fields')}>{$t('editor.tab_fields')}</button>
          </div>
          {#if editorTab === 'conf'}
            <ConfigEditor
              bind:content={editorContent}
              bind:name={editName}
              errors={editorErrors}
              isNew={editorIsNew}
              nameEditable={true}
              {TunnelService}
              on:save={doSave}
              on:cancel={() => showEditor = false} />
          {:else}
            <FieldsEditor
              bind:content={editorContent}
              bind:name={editName}
              errors={editorErrors}
              isNew={editorIsNew}
              nameEditable={true}
              {TunnelService}
              reloadKey={fieldsReloadKey}
              on:save={doSave}
              on:cancel={() => showEditor = false} />
          {/if}
          <!-- Binding is a TOP-LEVEL tunnel property: rendered outside the
               conf/fields tabs so it is visible (and editable) from either
               one. Keyed by the SAVED name — the meta sidecar key — so a
               rename-in-progress cannot orphan the binding. -->
          <EgressBinding name={editorOriginalName || editName} isNew={editorIsNew}
            hideHints={!$moduleFlags.create_hints}
            on:bindchange={(e) => { pendingBinding = e.detail; }} />
          <!-- WireGuide Plus private policies. Deliberately NOT part of the
               .conf: they live in the meta sidecar so the config stays
               portable (policy principle 1/2). -->
          <TunnelPolicies name={editorOriginalName || editName} isNew={editorIsNew}
            hideHints={!$moduleFlags.create_hints}
            on:policychange={(e) => { pendingPolicies = e.detail; }} />
          <ScriptEditor bind:content={editorContent} name={editName} enabled={scriptsEnabled} hideHints={!$moduleFlags.create_hints} />
        </div>
      </div>
    </div>
  {/if}

  {#if showSettings}
    <Settings {TunnelService} onClose={() => { showSettings = false; refreshAppSettings(TunnelService); }} {updateInfo} onInstall={handleUpdate} onOpenRelease={handleOpenRelease} {showToast} />
  {/if}

  {#if showConflictWarning}
    <ConflictWarning
      conflicts={conflictList}
      on:proceed={handleConflictProceed}
      policyReport={policyConflictReport}
      on:edit={handleConflictEdit}
      on:cancel={handleConflictCancel} />
  {/if}

  {#if dnsPathConflict}
    <div class="modal-backdrop">
      <div class="modal modal-dns-path" on:click|stopPropagation
        role="alertdialog" aria-modal="true" tabindex="-1"
        aria-label={$t('conflict.dns_path_title')}>
        <h4 class="dns-path-title">{$t('conflict.dns_path_title')}</h4>
        <p class="dns-path-text">
          {$t('conflict.dns_path_message', {
            tunnel: dnsPathConflict.tunnel,
            blockers: dnsPathConflict.blockers.join(', '),
          })}
        </p>
        <div class="dns-path-actions">
          <button class="btn" on:click={onDNSPathCancel}>
            {$t('conflict.dns_path_cancel')}
          </button>
          <button class="btn btn-primary" on:click={onDNSPathTurnOff}>
            {$t('conflict.dns_path_disable')}
          </button>
        </div>
      </div>
    </div>
  {/if}

  {#if addressConflict}
    <AddressConflictDialog conflict={addressConflict} on:resolved={onAddressConflictResolved} />
  {/if}

  {#if showKeepaliveDialog}
    <KeepaliveZeroDialog on:resolved={onKeepaliveResolved} />
  {/if}

  {#if keyDialogMode}
    <KeySaveDialog mode={keyDialogMode} on:resolved={() => { keyDialogMode = ''; }} />
  {/if}

  <EgressLostDialog
    open={showEgressLost}
    info={egressLostInfo}
    on:wait={onEgressLostWait}
    on:auto={onEgressLostAuto}
    on:manual={onEgressLostManual} />

  {#if showAwgReminder}
    <div class="modal-backdrop" on:click={onAwgReminderCancel}>
      <div class="modal modal-awg-reminder" on:click|stopPropagation
        role="alertdialog" aria-modal="true" tabindex="-1"
        aria-label={$t('awg_reminder.title')}>
        <h4 class="awg-reminder-title">{$t('awg_reminder.title')}</h4>
        <p class="awg-reminder-text">{$t('awg_reminder.body')}</p>
        <p class="awg-reminder-text" class:awg-reminder-bad={!$appSettings.enable_awg}>
          {$appSettings.enable_awg ? $t('awg_reminder.state_on') : $t('awg_reminder.state_off')}
        </p>
        <label class="awg-reminder-dismiss">
          <input type="checkbox" bind:checked={awgRemindDismiss} />
          <span>{$t('awg_reminder.dismiss')}</span>
        </label>
        <div class="awg-reminder-actions">
          <button class="btn" on:click={onAwgReminderCancel}>{$t('awg_reminder.cancel')}</button>
          <button class="btn btn--primary" on:click={onAwgReminderConfirm}>{$t('awg_reminder.confirm')}</button>
        </div>
      </div>
    </div>
  {/if}

  {#if showLegacyMigration && legacyReport}
    <LegacyMigration
      report={legacyReport}
      onClose={() => { showLegacyMigration = false; legacyReport = null; }}
      onMigrated={handleLegacyMigrated} />
  {/if}

  {#if showZipResult}
    <div class="modal-backdrop" on:click={() => showZipResult = false}>
      <div class="modal modal-zip-result" on:click|stopPropagation
        role="dialog" aria-modal="true" tabindex="-1" aria-labelledby="zip-result-title">
        <h3 id="zip-result-title">{$t('import.zip_result_title')}</h3>
        <div class="zip-result-list">
          {#each zipResults as r}
            <div class="zip-result-row">
              <span class="zip-result-icon" class:zip-ok={!r.error} class:zip-err={!!r.error}>{r.error ? '✕' : '✓'}</span>
              <span class="zip-result-name" class:zip-err={!!r.error}>{r.name}</span>
              {#if r.error}<span class="zip-result-msg">{r.error}</span>{/if}
            </div>
          {/each}
        </div>
        <div class="zip-result-footer">
          <span class="zip-result-summary">
            {#if zipResults.some(r => !!r.error)}
              {$t('import.zip_summary', { ok: zipResults.filter(r => !r.error).length, fail: zipResults.filter(r => !!r.error).length })}
            {:else}
              {$t('import.zip_summary_ok', { ok: zipResults.length })}
            {/if}
          </span>
          <button class="btn-primary" on:click={() => showZipResult = false}>{$t('import.zip_ok')}</button>
        </div>
      </div>
    </div>
  {/if}
</div>
{/if}

<style>
  :global(body) {
    margin: 0;
    background: var(--bg-primary);
    color: var(--text-primary);
    font-family: var(--font-sans);
    font-size: 13px;
    line-height: 1.38;
    overflow: hidden;
  }
  .app {
    width: 100vw;
    height: 100vh;
    position: relative;
  }

  /* ---------- Drop overlay ----------
   * IMPORTANT: this sits at z-index 1000 and covers the full viewport.
   * `pointer-events: none` is NOT enough on WebKit — a compositing layer
   * created by `backdrop-filter` on a full-viewport element intercepts
   * custom <button> clicks (form controls like <select>/<input> use a
   * separate native event path and still work, which is why the bug
   * looked inconsistent: modal selects worked, modal close buttons
   * didn't). We use `visibility: hidden` by default so the element is
   * completely removed from hit-testing until a drag is actually in
   * progress. `visibility` still transitions with opacity because we
   * only toggle it on the active class.
   */
  .drop-overlay {
    position: fixed;
    inset: 0;
    background: var(--drop-overlay-bg);
    display: flex;
    align-items: center;
    justify-content: center;
    pointer-events: none;
    z-index: 1000;
    opacity: 0;
    visibility: hidden;
  }
  @media (prefers-reduced-motion: no-preference) {
    .drop-overlay { transition: opacity var(--dur-base) var(--ease-out); }
  }
  /* Descendant (not child >) combinator: Svelte 5 prunes child-combinator
   * rules whose parent class it can't statically prove, and Wails adds
   * .file-drop-target-active at runtime — a `>` here ships commented-out. */
  :global(.file-drop-target-active) .drop-overlay {
    opacity: 1;
    visibility: visible;
    backdrop-filter: blur(10px) saturate(180%);
    -webkit-backdrop-filter: blur(10px) saturate(180%);
  }
  .drop-overlay-content {
    padding: var(--space-10) var(--space-12);
    background: var(--bg-primary);
    border: 2px dashed var(--accent);
    border-radius: var(--radius-lg);
    text-align: center;
    box-shadow: var(--shadow-lg);
  }
  .drop-icon {
    color: var(--accent);
    margin-bottom: var(--space-2);
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .drop-text {
    font: var(--text-title-3);
    color: var(--text-primary);
  }

  /* ---------- Layout ---------- */
  .layout {
    display: flex;
    height: 100%;
  }

  /* ========== SIDEBAR — Material Design Navigation Drawer + Apple Settings hybrid ========== */
  /* Subtle tonal shift from list pane: blends 7% of text color into the base.
   * In dark mode this lifts the sidebar slightly (macOS translucent sidebar
   * feel); in light mode it darkens slightly (Mac Finder sidebar feel). No
   * hard divider line needed — the bg difference IS the hierarchy cue. */
  .sidebar {
    width: 200px;
    background: color-mix(in srgb, var(--bg-secondary) 93%, var(--text-primary));
    display: flex;
    flex-direction: column;
    padding-top: 52px;
    flex-shrink: 0;
  }

  /* ===== Brand area: gradient icon tile + name + tagline ===== */
  .brand-area {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 16px 18px 16px;
  }
  /* Actual WireGuide Plus logo bitmap. drop-shadow follows the squircle alpha
   * shape (unlike box-shadow which would draw a rectangle). */
  .brand-mark {
    width: 38px;
    height: 38px;
    flex-shrink: 0;
    object-fit: contain;
    filter: drop-shadow(0 6px 14px color-mix(in srgb, var(--accent) 35%, transparent));
    image-rendering: -webkit-optimize-contrast;
  }
  .brand-text {
    display: flex;
    flex-direction: column;
    min-width: 0;
    gap: 1px;
  }
  .brand-name {
    font: 700 14px/18px var(--font-sans);
    color: var(--text-primary);
    letter-spacing: -0.01em;
  }
  .brand-tagline {
    font: 500 10px/13px var(--font-sans);
    color: var(--text-muted);
    letter-spacing: 0.02em;
    text-transform: uppercase;
  }
  .brand-version {
    font: 400 10px/13px var(--font-mono);
    color: var(--text-muted);
    opacity: 0.8;
  }

  /* ===== Nav groups =====
   * No hard dividers — the all-caps section label + spacing carry the
   * hierarchy (macOS Settings.app sidebar pattern). A 0.5px line stretching
   * from edge to edge of a 200px sidebar reads as heavier than intended
   * and competes with the tonal-shift on the sidebar itself. */
  .nav-group {
    padding: 0 8px;
  }
  .nav-group + .nav-group {
    margin-top: 14px;
  }
  .nav-group-label {
    display: block;
    padding: 6px 10px 4px;
    font: 600 10px/13px var(--font-sans);
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.1em;
    user-select: none;
  }

  /* ===== Nav items — bigger, with icon container boxes ===== */
  .nav-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    height: 42px;
    padding: 0 8px;
    margin-bottom: 1px;
    background: transparent;
    border: 0;
    border-radius: 10px;
    color: var(--text-secondary);
    font: 500 13px/18px var(--font-sans);
    cursor: pointer;
    text-align: left;
    position: relative;
  }
  @media (prefers-reduced-motion: no-preference) {
    .nav-item, .nav-icon-box {
      transition: background-color 140ms ease, color 140ms ease, box-shadow 200ms ease, transform 140ms ease;
    }
  }
  .nav-item:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .nav-item:hover .nav-icon-box {
    background: color-mix(in srgb, var(--text-muted) 18%, transparent);
    color: var(--text-primary);
  }
  .nav-item:active:not(.active) {
    background: var(--bg-active);
  }

  /* Icon container: 28×28 rounded tile — Apple Music / Settings style */
  .nav-icon-box {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border-radius: 8px;
    background: color-mix(in srgb, var(--text-muted) 12%, transparent);
    color: var(--text-secondary);
    flex-shrink: 0;
  }

  .nav-label {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    letter-spacing: -0.005em;
  }

  /* Connection count badge on Tunnels row */
  .nav-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 20px;
    height: 18px;
    padding: 0 6px;
    border-radius: 9px;
    background: var(--green);
    color: #fff;
    font: 700 10px/1 var(--font-sans);
    box-shadow: 0 0 8px color-mix(in srgb, var(--green) 50%, transparent);
    flex-shrink: 0;
  }

  /* Active state: tonal pill (MD3 secondary container) + filled icon tile */
  .nav-item.active {
    background: color-mix(in srgb, var(--accent) 14%, var(--bg-secondary));
    color: var(--accent);
    font-weight: 700;
  }
  .nav-item.active .nav-icon-box {
    background: var(--accent);
    color: #fff;
    box-shadow: 0 2px 6px color-mix(in srgb, var(--accent) 32%, transparent);
  }

  .nav-spacer { flex: 1; }

  /* Footer — natural padding, no hard divider (whitespace separates) */
  .nav-footer {
    padding: 4px 8px 10px;
  }

  /* ---------- Main content ---------- */
  .main-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
  .tunnels-view {
    display: flex;
    flex: 1;
    overflow: hidden;
  }
  .tunnel-list-pane {
    width: 240px;
    flex-shrink: 0;
    overflow-y: auto;
    background: var(--bg-secondary);
  }
  /* Thin draggable divider between the list and detail panes. The hit
     area is a few px wide; a hairline shows the border, and it tints on
     hover/drag so the resize affordance is discoverable. */
  .pane-resizer {
    flex-shrink: 0;
    width: 5px;
    margin: 0 -2px;
    cursor: col-resize;
    background: var(--border);
    background-clip: content-box;
    padding: 0 2px;
    z-index: 3;
  }
  @media (prefers-reduced-motion: no-preference) {
    .pane-resizer { transition: background-color 120ms ease; }
  }
  .pane-resizer:hover, .pane-resizer.resizing {
    background: var(--accent);
  }
  .tunnel-detail-pane {
    flex: 1;
    display: flex;
    flex-direction: column;
    /* Allow the pane to shrink below its content's natural width so the
       whole window can go down to minWindowWidth (720) without the detail
       content forcing a wider layout. */
    min-width: 0;
    overflow-y: auto;
    background: var(--bg-primary);
  }
  /* ---------- Empty state ---------- */
  .empty-detail {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    flex: 1;
    color: var(--text-secondary);
    gap: var(--space-3);
    font: var(--text-body);
    padding: var(--space-8);
  }
  .empty-icon-wrap {
    color: var(--text-muted);
    opacity: 0.5;
    margin-bottom: var(--space-1);
  }
  :global(.empty-shield) {
    display: block;
  }
  .empty-title {
    font: var(--text-callout);
    color: var(--text-secondary);
  }
  .empty-actions {
    display: flex;
    gap: var(--space-2);
    margin-top: var(--space-1);
  }
  /* Drop affordance: small dashed pill below the primary actions so users
   * see at idle that this region accepts dragged files. The full-viewport
   * .drop-overlay (above) only appears during an active drag — this hint
   * communicates the capability beforehand. */
  .empty-drop-hint {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-top: var(--space-3);
    padding: 6px 12px;
    border: 1px dashed color-mix(in srgb, var(--text-muted) 55%, transparent);
    border-radius: 999px;
    color: var(--text-muted);
    font: var(--text-footnote);
    line-height: 1;
  }
  @media (prefers-reduced-motion: no-preference) {
    .empty-drop-hint {
      transition: border-color var(--dur-base, 200ms) var(--ease-out, ease),
                  color var(--dur-base, 200ms) var(--ease-out, ease);
    }
  }
  :global(.file-drop-target-active) .empty-drop-hint {
    border-color: var(--accent);
    color: var(--accent);
  }
  .btn-primary {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 28px;
    padding: 0 var(--space-3);
    background: var(--accent);
    border: 0;
    border-radius: var(--radius-sm);
    color: var(--text-inverse);
    cursor: pointer;
    font: var(--text-headline);
  }
  .btn-primary:hover { filter: brightness(1.08); }
  .btn-primary:active { filter: brightness(0.94); }
  .btn-secondary {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 28px;
    padding: 0 var(--space-3);
    background: var(--bg-card);
    border: 0.5px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-primary);
    cursor: pointer;
    font: var(--text-headline);
  }
  .btn-secondary:hover { background: var(--bg-hover); }
  .btn-secondary:active { background: var(--bg-active); }
  @media (prefers-reduced-motion: no-preference) {
    .btn-primary, .btn-secondary {
      transition: background-color var(--dur-fast) var(--ease-out),
                  filter var(--dur-fast) var(--ease-out);
    }
  }

  /* ---------- Tool view (individual tool panel) ---------- */
  .tool-view {
    flex: 1;
    display: flex;
    flex-direction: column;
    padding-top: 52px;
    overflow: hidden;
  }

  .logs-view {
    flex: 1;
    min-height: 0;
    padding-top: 52px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  /* ---------- Critical helper-failure banner (top-centre, persistent) ---------- */
  .critical-banner {
    position: fixed;
    top: var(--space-3);
    left: 50%;
    transform: translateX(-50%);
    padding: var(--space-3) var(--space-4);
    background: rgba(220, 60, 60, 0.96);
    color: white;
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-md);
    z-index: 400;
    max-width: 640px;
    min-width: 320px;
    font: var(--text-body);
  }
  .critical-banner-title {
    font-weight: 600;
    margin-bottom: var(--space-2);
  }
  .critical-banner-row {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    padding: var(--space-1) 0;
    font-size: 0.875rem;
  }
  .critical-banner-where {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-weight: 600;
    flex: 0 0 auto;
  }
  .critical-banner-detail {
    flex: 1 1 auto;
    word-break: break-word;
    opacity: 0.9;
  }
  .critical-banner-time {
    flex: 0 0 auto;
    font-size: 0.75rem;
    opacity: 0.75;
  }
  .critical-banner-close {
    flex: 0 0 auto;
    background: none;
    border: none;
    color: white;
    font-size: 1.125rem;
    cursor: pointer;
    padding: 0 var(--space-2);
    line-height: 1;
  }
  .critical-banner-hint {
    margin-top: var(--space-2);
    font-size: 0.75rem;
    opacity: 0.85;
  }

  /* ---------- Toast (bottom-centre) ---------- */
  .toast {
    position: fixed;
    bottom: var(--space-6);
    left: 50%;
    transform: translateX(-50%);
    padding: var(--space-3) var(--space-4);
    background: var(--bg-card);
    border: 0.5px solid var(--border);
    border-radius: var(--radius-md);
    color: var(--text-primary);
    font: var(--text-body);
    box-shadow: var(--shadow-md);
    z-index: 300;
    max-width: 480px;
    white-space: normal;
    word-break: break-word;
  }

  /* ---------- Modal (shared) ---------- */
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: var(--overlay-bg);
    /* NOTE: no backdrop-filter here. WebKit has a known compositing bug
     * where a child element's box-shadow "bleeds" through the parent's
     * backdrop-filter pass, producing a grey halo around the modal's
     * rounded corners (especially visible at modal open/close transitions).
     * The opaque overlay is enough to separate the modal from the app
     * behind it — blur costs clarity for no visual gain here. */
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 200;
  }
  .modal {
    background: var(--bg-primary);
    border: 0.5px solid var(--border);
    border-radius: 14px;
    padding: 22px 24px 18px;
    width: 560px;
    max-height: 80vh;
    overflow-y: auto;
    box-shadow: var(--shadow-lg);
  }
  .modal-editor {
    position: relative;
    width: 900px;
    height: 920px;
    padding: 0;
    overflow: hidden;
    resize: both;
    min-width: 560px;
    min-height: 460px;
    max-width: calc(100vw - 40px);
    max-height: calc(100vh - 40px);
    border-radius: 14px;
  }
  /* Corner close button for the editor dialog. Positioned over the tab bar
     so the editor content keeps its full-width layout. */
  .editor-close {
    position: absolute;
    top: 8px;
    right: 10px;
    width: 26px;
    height: 26px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    border: 0.5px solid var(--border);
    border-radius: 7px;
    background: var(--bg-card);
    color: var(--text-secondary);
    font: 500 13px/13px var(--font-sans);
    cursor: pointer;
    z-index: 2;
  }
  @media (prefers-reduced-motion: no-preference) {
    .editor-close {
      transition: background 140ms ease, color 140ms ease, border-color 140ms ease;
    }
  }
  .editor-close:hover {
    background: var(--bg-hover);
    border-color: color-mix(in srgb, var(--red) 40%, var(--border));
    color: var(--red);
  }
  /* Top tab strip switching between raw conf text and field editing; it
     doubles as the dialog drag handle.
     顶部标签条：在原始 conf 文本与字段编辑之间切换，同时兼作对话框的拖拽手柄。 */
  .editor-tabs {
    display: flex;
    gap: 4px;
    padding: 8px 12px 0;
    flex-shrink: 0;
    cursor: move;
    user-select: none;
    touch-action: none;
  }
  .editor-tab {
    padding: 5px 14px;
    font-size: 13px;
    border: 1px solid var(--border, #ccc);
    border-bottom: none;
    border-radius: 8px 8px 0 0;
    background: transparent;
    color: inherit;
    opacity: 0.7;
    cursor: pointer;
  }
  .editor-tab.active {
    opacity: 1;
    font-weight: 600;
    background: var(--bg-secondary, rgba(127, 127, 127, 0.12));
  }
  .modal-awg-reminder {
    width: 420px;
    padding: 18px 20px;
  }
  .awg-reminder-title {
    margin: 0 0 10px;
    font-size: 15px;
  }
  .awg-reminder-text {
    margin: 0 0 8px;
    font-size: 13px;
    line-height: 1.5;
  }
  .awg-reminder-bad {
    color: #d33;
    font-weight: 600;
  }
  .awg-reminder-dismiss {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    margin: 10px 0;
    opacity: 0.85;
    cursor: pointer;
  }
  .awg-reminder-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 6px;
  }
  /* Parked connect: the DNS resolve path is already owned by another
     connected tunnel. Same footprint as the other alert dialogs. */
  .modal-dns-path {
    width: 440px;
    padding: 18px 20px;
  }
  .dns-path-title {
    margin: 0 0 10px;
    font-size: 15px;
  }
  .dns-path-text {
    margin: 0 0 8px;
    font-size: 13px;
    line-height: 1.5;
  }
  .dns-path-actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 12px;
  }
  /* Stacks the .conf editor and the (optional) script panel vertically
     inside the resizable modal. The stack itself scrolls: when the bottom
     sections (EgressBinding / TunnelPolicies / ScriptEditor) are taller
     than the modal, the WHOLE column scrolls instead of the editor being
     squeezed away — the conf/fields editor keeps a guaranteed floor. */
  .editor-stack {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow-y: auto;
  }
  .editor-stack :global(.editor-wrapper) {
    /* Fixed compact height for the .conf / fields editing area. flex-grow is
       OFF so it never expands to fill the modal; the binding / policy /
       script sections below flow beneath it and the whole stack scrolls. */
    flex: 0 0 auto;
    height: 280px;
    min-height: 280px;
  }
  .editor-stack :global(.fields-editor) {
    flex: 0 0 auto;
    height: 280px;
    min-height: 280px;
  }
  .modal-zip-result {
    max-width: 90vw;
    max-height: 70vh;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  /* Use .modal.modal-zip-result h3 (specificity 0,3,1) to beat
     .modal h3 (0,2,1 after Svelte scoping) which appears later. */
  .modal.modal-zip-result h3 {
    margin: 0;
    flex-shrink: 0;
  }
  .zip-result-list {
    /* flex: 1 + min-height: 0 is the correct pattern for a scrollable
       child inside a max-height flex container. Without min-height: 0
       the child refuses to shrink below its content size, causing the
       outer container to overflow and clip content instead of scroll. */
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .zip-result-footer {
    flex-shrink: 0;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: var(--space-3);
  }
  .zip-result-row {
    display: flex;
    align-items: baseline;
    gap: 8px;
    font-size: 13px;
    color: var(--text-primary);
  }
  .zip-result-icon {
    flex-shrink: 0;
    font-size: 11px;
  }
  .zip-ok { color: var(--green); }
  .zip-err { color: var(--red); }
  .zip-result-name {
    font-weight: 500;
    word-break: break-all;
  }
  .zip-result-msg {
    color: var(--text-secondary);
    font-size: 12px;
    word-break: break-word;
  }
  .zip-result-summary {
    font-size: 12px;
    color: var(--text-secondary);
  }

  .modal h3 {
    margin: 0 0 var(--space-4);
    color: var(--text-primary);
    font: var(--text-title-2);
  }

  /* ========== MINI MODE ==========
     Collapses the navigation drawer to an icon-only rail. Purely presentational:
     the same backend state is shown, just denser, and TunnelDetail hides its
     secondary (tunnel-management) actions so only the essential connect/
     disconnect + status surface remains. */
  .app.mini .sidebar {
    width: 60px;
    padding-top: 52px;
    align-items: center;
  }
  .app.mini .brand-area {
    padding: 8px 0 18px;
    justify-content: center;
  }
  .app.mini .brand-text { display: none; }
  .app.mini .nav-group { padding: 0 6px; }
  .app.mini .nav-group-label { display: none; }
  .app.mini .nav-item {
    justify-content: center;
    gap: 0;
    padding: 0;
  }
  .app.mini .nav-label { display: none; }
  .app.mini .nav-footer { padding: 4px 0 10px; }
  /* Keep the active-tunnel count as a small corner marker beside the icon. */
  .app.mini .nav-badge {
    position: absolute;
    top: 3px;
    right: 6px;
    min-width: 16px;
    height: 16px;
    padding: 0 4px;
    font-size: 9px;
  }
</style>
