# Changelog

All notable changes to WireGuide Plus will be documented in this file.

> 简体中文: [CHANGELOG.zh.md](CHANGELOG.zh.md) · 繁體中文: [CHANGELOG.zh-TW.md](CHANGELOG.zh-TW.md) · 日本語: [CHANGELOG.ja.md](CHANGELOG.ja.md) · 한국어: [CHANGELOG.ko.md](CHANGELOG.ko.md)

## [3.3.5] - 2026-12-07

### 🐛 Fixed

- **SSID-based automation no longer mistakes a gateway change for an unreadable network.** When a Wi-Fi network reconfigures in place (for example a router changes its LAN address), the gateway MAC changes but the SSID is still valid. The helper now trusts a GUI-reported SSID while the GUI is attached and only applies the gateway-stamp staleness check when running headless. A tunnel whose rules require that SSID keeps judging normally instead of being held as undecidable, so `default = connect` resumes as soon as no rule matches — the reported case of a tunnel staying down after such a reconfiguration is resolved. The wired-only case is unchanged: with no active Wi-Fi interface an empty SSID remains a normal fact.
- **A genuinely unreadable SSID now fails closed with a notification and keeps retrying until it recovers.** If Wi-Fi is up but the current SSID cannot be read (for example macOS Location Services permission has not been granted yet), tunnels whose rules depend on the SSID are held rather than letting the Default State connect them onto a network the rules meant to keep them off. The app raises a passive notification naming the held tunnels and starts re-reading the SSID. The re-probe now continues with backoff until a value is actually read, so granting permission later still releases the hold; previously a bounded retry burst could leave the tunnel held indefinitely. The helper notifies once per episode to avoid repeated toasts.

## [3.3.3] - 2026-11-19

### ✨ Added

- **A shared, read-only PublicKey bar is now visible in both editor tabs.** It sits directly under the configuration name and shows the public key derived from the `[Interface]` PrivateKey as you type, paste, or delete — in both the fields editor and the raw conf editor. The key is never written back into the conf (WireGuard derives it itself and rejects an explicit value), so import/export is unaffected. A copy button lets you paste it into the peer's config without exposing the private key.

### 🐛 Fixed

- **Private-key validation now happens at Save time, with clear feedback.** Saving validates the key: a valid key is saved and a dialog confirms that the public key is up to date, reminding you to update this tunnel's public key in the peer's configuration (`Peer.PublicKey`) so the peer stops trusting the old key. An invalid key is rejected with a dialog and nothing is written. The peer reminder appears only when the key actually changed (or for a new tunnel) — editing an Endpoint or any other field no longer triggers a false "update the peer" warning. An empty PrivateKey is left to the existing config validation instead of being blocked with a misleading key error, so a skeleton config can still be saved before the key is filled in.

## [3.3.2] - 2026-11-18

### 🐛 Fixed

- **Restored double-clicking the menu-bar icon to open the main window on macOS 27.** The double-click detector relied on AppKit's `clickCount >= 2`, but the macOS 27 menu-bar agent synthesizes each click separately and can report `clickCount = 1` even for the second physical click, so the window never opened (single-click and right-click menus still worked after v3.3.1). The detector now counts clicks itself within the same 450 ms window — a second left-click while the first is still held is the double-click — making it independent of what `clickCount` the system reports. Behaviour on older macOS is unchanged. A `[WGTrayClick]` log line records each click's `clickCount` and the decision for diagnosis.

## [3.3.1] - 2026-11-18

### 🐛 Fixed

- **Fixed the menu-bar icon not opening a menu on left click on macOS 27.** On macOS 27 the system's menu-bar agent sent the status item's action directly without synthesizing a mouse-down event, so neither a single nor a double left-click produced a menu (right-click was unaffected). The tray controller's `target`/`action` are now forwarded to the status item's button — the path that still generates real mouse events — while the item's `target` getter is bridged so Wails' own cleanup and menu-caching code keeps working. The fix is gated to macOS 27 and later; older systems, including the verified-good macOS 15 path, are untouched. A startup log line reports which path was taken (`targetActionFix=installed|not-needed|FAILED`) for diagnostics.

## [3.3.0] - 2026-11-18

### ✨ Added

- **The field editor now shows the interface's derived public key, read-only, with a Copy button.** Directly below the `PrivateKey` row, `PublicKey` is derived live from the private-key text via `TunnelService.DerivePublicKey` and shown as selectable monospace text; an invalid or empty private key shows a hint instead. The value is never stored in the model or written into `[Interface]` — WireGuard derives it itself — so it cannot affect config import or export. The Copy button puts it on the clipboard for pasting into the remote peer's config.

- **The field editor can regenerate the interface private key while editing.** A compact refresh button beside the `PrivateKey` input generates a fresh Curve25519-clamped key, writes it to the conf text immediately, and re-derives the read-only public key from the same new key in one step. The generator is shared with new-config creation, so both paths use identical logic. Remember to update the remote peer's `PublicKey` after rotating a key.

## [3.2.1] - 2026-10-31

### 🔧 Changed

- **The hero status line shows the local IP without the text label.** The entry now reads `🌐 10.30.35.2/32` instead of `🌐 Local IP: 10.30.35.2/32` — the globe icon and the monospace address remain, so the always-visible status line stays compact while carrying the same information.

## [3.2.0] - 2026-10-30

### ✨ Added

- **The tunnel hero now shows this machine's WireGuard IP inside the tunnel.** The hero status line — always visible while a tunnel is selected, not only when connected — now displays the interface `Address` (e.g. `10.0.0.2/24`), so you can see your in-tunnel IP at a glance without opening the editor or running `wg`.

- **The log viewer can now search the current view and open any daily log file on disk.** The category row grew a search box that filters the displayed records case-insensitively and highlights every match in yellow, plus a dropdown listing the log files in the log folder (`wireguideplus-YYYY-MM-DD.log` and `helper-YYYY-MM-DD.log`). Files larger than 2 MB show their newest 2 MB, and the view returns to the live session stream at any time.

### 🔧 Changed

- **The version string is now uniformly prefixed with "v".** The menu-bar icon's single-click menu used to show the bare number (e.g. `3.1.0`); it now reads `WireGuide Plus v3.2.0`, matching the brand line, the Settings badge and the update banner everywhere in the app.

### 🐛 Fixed

- **A tunnel whose `.conf` fails to parse is no longer silently dropped from the list.** Previously such a file was skipped with only a log warning, so a tunnel that was still `up` at the OS level — and therefore counted as active in the sidebar — could vanish from the centre list with no explanation: the exact "active count says 2 but the list is missing one" symptom. It now stays in the list marked red, opens a configuration-error banner in the detail view with an Edit shortcut, and its Connect button is disabled until the config is fixed.

- **Fixed tunnels disappearing from the list when the privileged helper rewrote their `.conf`.** Endpoint auto-switch persists the chosen endpoint, and because the save lands as a temp file plus atomic rename, the written file inherited the root helper's ownership — a root-owned `0600` file the unprivileged GUI can no longer read, so the tunnel vanished from the list while the sidebar still counted it as active (the `TS453Dmini` symptom: the file's owner had turned into `root` and its mtime matched the moment it disappeared). Saves now hand ownership back to the directory's owner, the helper repairs the tunnels directory at every startup and on request, and the GUI asks for that repair the moment it hits a permission error — which also self-heals files already damaged on disk.

- **The hero status card now follows endpoint switches immediately.** Switching a tunnel's endpoint (manually, or by the helper's auto-failover) rewrites the same `.conf` in place, and the GUI's change watcher only watched the set of file names — so the hero kept advertising the address the tunnel had already stopped dialling. The watcher now also fingerprints each file's size and mtime, and a manual switch re-reads the tunnel list right away, so the endpoint text and the parenthesised live IP move together.

## [3.1.0] - 2026-10-27

### ✨ Added

- **The automation module's visibility switch is now two switches.** Custom mode splits the old "Automation help & live matching" checkbox into "Automation help & hints" — the explanatory prose (the help details and the automation on/off hint) — and "Live matching info" — the data panel (current network facts, per-rule match counts, the live decision strip) — so the prose and the data can be shown independently. Both default to on, mini keeps hiding both, and existing settings carry over unchanged.

### 🔧 Changed

- **The endpoint candidate table squeezes its two identifier columns together.** The resolved-IP column is no longer a fixed 104 px: endpoint and resolved IP are both elastic now, so a narrow window compresses them together instead of starving the hostname column alone. The latency column shrank from 76 px to 58 px — exactly what its digits and widest header need — while the status badge, the switch button and the remove button keep their sizes at any width.

### 🐛 Fixed

- **macOS: a double-click on the menu-bar icon now brings the main window to the very front.** The window used to appear behind the frontmost window of the previously active app (a "second layer"): the double-click is consumed by our own event monitor, so the activation request did not ride on a user event the system itself dispatched, and recent macOS silently drops such requests. The window is now ordered to the front regardless of activation state before the app activates — the visual result is deterministic topmost, without a permanent float (working in another app simply brings that app forward, since the window's level never changes).

## [3.0.0] - 2026-10-26

### 💥 Changed (behaviour)

- **"Keep connection while idle" is gone — Health Check is now the single auto-repair switch.** The old design had two overlapping switches: Health Check monitored handshake age and reconnected stale tunnels, while a separate "keep connection while idle" master switch gated the session-resume self-heal, with a per-tunnel three-state override on top of that. The two are now one: with Health Check on, a tunnel that died while the screen was off or the session was locked is repaired as soon as you return; with it off, every reconnection is manual. The Advanced switch and the per-tunnel override are removed, and the old `keep_connection_on_idle` key in existing settings files is silently ignored.
- **PersistentKeepalive injection no longer depends on any switch.** A tunnel whose config leaves PersistentKeepalive unset now always gets a 25-second keepalive injected at connect time, so the handshake keeps flowing through a sleeping NIC; explicit values — including an explicit `0` — pass through untouched. The config file is never rewritten. If you previously turned "keep connection while idle" off, note that tunnels will self-heal on session resume again as long as Health Check stays on (the default).

### ✨ Added

- **Settings hints collapse into a compact "+" toggle.** The explanatory text under each Advanced setting can now be collapsed instead of hidden: with the new "hint & description text" switch off (Mini mode does this automatically), every hint shrinks to an 18 px "+" button that expands just that one explanation, so the panel stays compact until a single line is actually needed. Error and warning text is never collapsed.
- **Three new Custom-mode visibility switches for prose.** Custom mode can now hide explanatory text independently of the data it describes: "hint & description text" (Settings), "handshake-interval note" (the tunnel detail hero) and "endpoint hints & notes" (the explanatory text around the endpoint candidate table). The endpoint data table itself keeps its own existing switch.

## [2.9.1] - 2026-10-25

### 🔧 Changed

- **The UI mode picker now lives in its own "Interface" settings tab.** Interface density shapes the whole window — sidebar, tunnel list, detail and editor — so the mode selector was promoted out of General → Appearance into a top-level tab beside General and Advanced, with the visibility checkboxes moving along; Appearance now keeps only theme, language and compact list. Settings keys are unchanged, so nothing needs migrating.
- **The endpoint list gives the address column more room.** The resolved-IP column shrank from 132 px to 104 px and the endpoint hostname column takes the difference, so long DDNS hostnames get more space before they truncate (an IPv4 address still fits in full).
- **The tunnel list starts narrower in Mini mode.** While Mini is active the pane defaults to 200 px (capped at 220 px); the stored width is preserved and restored when you switch back to All visible or Custom, and dragging, arrow-key resizing and double-click-to-reset all respect the Mini bounds.
- **Tunnel management buttons stay visible in Mini mode.** The edit / export / automation / delete grid at the bottom of the tunnel detail is essential management, not verbose detail, so the Mini preset no longer hides it — only the Custom preset can switch it off (new checkbox).
- **The tunnel editor and the automation editor hide their setup hints in Mini mode.** Egress binding, tunnel policies and script hooks drop their explanatory text (error and conflict warnings still show), and the note beside the automation on/off switch now follows the same switch as the live-matching panel and the help text, leaving only the condition settings and the rule list. A new Custom checkbox ("setup hints in the tunnel editor") brings the tunnel-editor hints back.

## [2.9.0] - 2026-10-24

### ✨ Added

- **A global hotkey can show, hide and focus the main window.** A new **Global Hotkey** section in Settings (off by default) binds a system-wide shortcut that brings the window forward from anywhere, or tucks it back to the tray / taskbar. Press the combination you want to capture it — `Ctrl+Alt+Space` is pre-filled as a cross-platform default. Available on macOS and Windows; other platforms show a short note that global hotkeys are not supported.
- **Choose how much of the interface you see.** Settings → Appearance now offers three modes: **All visible** (the default — everything on), **Mini** (a compact window that drops optional hints and secondary panels) and **Custom** (tick exactly which sidebar, tunnel, automation and proxy panels to keep). The controls you need to drive a tunnel — the config editor, connect / disconnect, live tunnel status, the endpoint quick-switch and the automation condition set — stay visible in every mode.

## [2.8.5] - 2026-10-24

### 🔧 Changed

- **The automation editor no longer shows a tunnel-status line.** The on/off column already reports whether the tunnel is up and who is driving it (automation or a manual latch), so the separate status row was redundant; it is gone, and the panel is one row shorter.
- **The endpoint list gained a dedicated switch column.** The "Switch to" action that v2.8.4 added to each unused candidate now sits in its own fifth column instead of sharing the status column, and the address column is wider so long DDNS hostnames are no longer clipped. The original four-column layout is otherwise unchanged.
- **Truncated labels now reveal their full text on hover.** Ten panels that clip long names — tunnel names, endpoint hosts, script paths, policy text, the update path note and others — now carry a tooltip with the complete string, so nothing is lost behind an ellipsis.

### 🐛 Fixed

- **The live-matching summary row now reports the real match counts.** A Svelte 5 reactivity mistake left the summary reading its network facts from a computation that captured no reactive dependencies, so it froze on its initial "no rule matches" state even while the detail rows below correctly showed matches. The summary now derives its counts from the same snapshot the detail badges use, so the totals and the per-condition rows always agree.

## [2.8.4] - 2026-10-24

### ✨ Added

- **Endpoint candidates can now be switched to by hand.** Every candidate that is not already in use gained a "Switch to" button: it writes the chosen address into the tunnel's config file — the one source of truth for "which address dials" — and, when the tunnel is up, briefly reconnects so the new address takes effect immediately. Switching the address is not taking the tunnel over: it never sets the manual latch, so automation stays in control and no "Restore automation" notice appears for a switch.
- **The automation bar now says whether automation is doing anything.** With automation on, the detail page tags it "active" when the tunnel is up and the rules are holding it there, and "standby" when automation is armed but nothing is firing at the moment — so "automation is on" and "automation is keeping this tunnel up" are no longer the same sentence.

### 🔧 Changed

- **The tunnel status line moved next to the automation switch.** It used to sit on its own row below Default State, away from the control it describes; it now reads directly under the on/off column, with a coloured dot for the tunnel state and the control source beside it.

### 🐛 Fixed

- **Live matching no longer misses Wi-Fi and Ethernet rules stored in the older spelling.** A condition persisted as `wifi` or `ethernet` — the spelling kept verbatim on disk — was never counted against the editor's `ssid` / `interface` vocabulary, so a rule that was in fact matching left the live-matching row saying no rule matches. The stored type is now normalized before it is counted.

## [2.8.3] - 2026-10-23

### 🐛 Fixed

- **Restoring automation after a manual takeover now actually resumes the rules.** Clearing the latch used to be the whole action, but because the automation engine is event-driven and macOS has no periodic poll, the tunnel stayed suppressed until the next network change. A restore now requests an immediate re-evaluation, so a tunnel that qualifies reconnects right away. (Regression introduced in 2.8.0.)
- **"Restore automation" is now one button in the automation panel and stays in sync everywhere.** The detail page and the automation editor each used to show a separate restore notice that could disagree; the control now lives in the same on/off column as the automation switch (the panel switches to an amber "Manual control" banner with a "Restore automation" button while a tunnel is taken over by hand), and clearing the latch on any surface dismisses the notice on every surface at once.
- **The tunnel list names both manual-takeover directions.** The inline status strip now reads either "manually disconnected · rules paused" or "manually connected · rules paused", depending on whether you took the tunnel over by hand with a disconnect or a connect.
- **The drop popup's action button was mislabeled.** When a tunnel went down, the system-tray bubble offered a "Disconnect" button; it now reads "Connect" and actually reconnects the tunnel.

## [2.8.2] - 2026-10-23

### 🐛 Fixed

- **The endpoint candidates list no longer prints the same fact twice.** "Reachable" and the latency number came from one and the same probe, so the reachability column was removed: latency is now the third column, and usage status (in use / not in use) is a fourth column of its own, right-aligned. An endpoint that does not answer simply shows no latency number instead of a second column saying "unreachable".

## [2.8.1] - 2026-10-23

### 🐛 Fixed

- **A Windows proxy whose address carries its own scheme no longer reads as "no proxy".** When the registry's `ProxyServer` value lists per-protocol entries with the address already carrying a scheme (`https=https://proxy.corp:8080` — the shape some tools and hand-edited registries write) the address was prefixed a second time and then rejected as invalid. "Follow system" reported that no proxy was configured and every update left the machine directly, on a machine that was in fact proxied. Such a value is now kept as written, and the parser moved out of the Windows-only file so its entry-priority and scheme rules are unit-tested on every platform.
- **SOCKS4 addresses are no longer accepted as system proxies.** Go's HTTP transport dials http, https, socks5 and socks5h only; any other scheme is spoken to with CONNECT lines, so a `socks4://` address produced confusing proxy-side errors on every request instead of falling back to a direct connection. It is now reported as "no proxy", matching what the app can actually use.

## [2.8.0] - 2026-10-23

### ✨ Added

- **Settings → Proxy is now one "update path" list.** Every way an update request can leave the machine — Direct (GitHub), Follow system, a manual proxy address, and each accelerator mirror — is a single-select row, and the two dimensions no longer stack: choosing a mirror is a different way out, not a proxy with a prefix glued on. Each row is measured with the real request an update check would send, out through that row's own path, as soon as the page opens; "Test speed" repeats it on demand. Adding a proxy address or a mirror prefix also selects it, because an address that was added but never chosen is indistinguishable from one that does nothing.
- **"Follow system" names the address it will use.** The row shows what the OS currently reports for its proxy — or says there is none — so it never has to be taken on faith. On Windows a machine-wide proxy set through group policy is honoured as well; that configuration makes Windows ignore the per-user value entirely, so the row used to read "no proxy" on managed machines.
- **Manual takeover is stated where it happens.** Taking a tunnel over by hand (a manual connect or disconnect) suppresses its automation rules, and nothing on screen used to say so. The tunnel list and the detail page now both state which way the tunnel is latched, and carry a "Restore automation" button that hands that one tunnel back to its rules.

### 🔧 Changed

- **Endpoint candidates now show what the host resolves to.** Each candidate row gained a "resolves to" column — the public IP behind a DDNS name — beside endpoint, reachability and latency. The four columns are fixed-width with latency right-aligned, so drift is visible at a glance and the numbers can be compared by scanning straight down.
- **The public-IP readout goes out through the selected path.** It used to bypass the proxy configuration on purpose. It lives in the proxy panel and answers "where does traffic sent through this path appear to come from", so with a proxy selected the egress genuinely is the proxy's and reporting the bare machine IP there described a path the app was not using. Mirror mode still leaves directly: a mirror rewrites GitHub URLs, it is not an outbound route.

### 🐛 Fixed

- **A tunnel was announced "Connected" before it had ever handshook.** "Established" only says the interface came up; it stays true forever for a tunnel whose peer never answers — wrong public key, dead endpoint, upstream down — and the tray bubble, icon, tooltip and launch overview all read that as connected. Anything the user may read as "connected" now requires a completed handshake on top of it: a tunnel that is up but silent is announced as connecting until its first handshake lands, and the tray menu marks it with its own glyph. Freshness still only colours the indicator — a handshake that has gone stale never announces a disconnect, because staleness toggles with peer silence and would spray phantom "disconnected" bubbles at tunnels that had simply gone idle.
- **Double-clicking the menu-bar icon on macOS now opens the main window.** Wails gives a macOS status item either native menu tracking or a click callback, never both, and OnDoubleClick is wired up in the Windows backend only — so the gesture did nothing at all. A single click still opens the menu, natively.

## [2.7.3] - 2026-10-16

### ✨ Added

- **Live update progress in Settings → About.** The About tab now shows the same download/install progress bar and phase label as the main-window update banner, instead of a static "Updating..." label that looked like a hang. It mirrors the backend `update_progress` event through the same subscription the banner uses.

### 🐛 Fixed

- **Public-IP geolocation now matches the app language.** The readout used to show whichever provider answered first in the parallel race — ipip.net in Chinese, the Western providers in English — so it could be in the wrong language for the UI. The lookup now prefers a provider whose answer language matches the resolved UI language (Chinese for any `zh*` variant, English otherwise), keeping the readout consistent with the rest of the app; an off-language result is still accepted as a fallback when the matching provider is unreachable.

## [2.7.2] - 2026-10-16

### 🔧 Changed

- **Endpoint panel wording.** The per-tunnel switch control is now labelled "Switch timing" — it is a three-state selector (off / on reconnect / dynamic) describing *when* switching happens, not a binary auto-switch. Its hint and the candidate-list hint were reworded in all five languages.
- **English dynamic-mode hint de-lawyered** for plainer wording.
- **Every endpoint candidate now shows a state badge.** Previously only the active endpoint displayed a badge; inactive candidates now show a muted "not in use" badge, so the list reads consistently at a glance.

## [2.7.1] - 2026-10-15

### 🐛 Fixed

- **Endpoint candidate latency now renders in tunnel details.** Measurements were assigned correctly but never displayed: Svelte 5 tracks dependencies by syntactic reference, and the lookup helper ran inside an untracked callback, so re-assignment never triggered a re-render. Latency is now read from a reactive map the template consumes directly, updating immediately (and every 30 s while the detail view is open).
- **Public-IP geolocation on networks where the overseas providers are blocked.** On many mainland-China networks all four lookup providers are unreachable or hijacked, leaving geolocation permanently empty. A China-reachable provider is now tried first, requests carry an explicit User-Agent, and a failed lookup is retried once silently.
- **Three more panels that froze after mount** (same root cause as the latency bug): the probe-slot "currently resolves to" indicator, the script panel's per-hook status text, row styling and button states after picking, clearing or editing a script, and the update page's "last checked" label when the state arrives late.
- **The manual "measure" button silently swallowed failures.** A stray event argument disabled error reporting; failures now surface normally.

### 🔧 Changed

- **Proxy panel wording and layout.** "Look up public IP" is now "Fetch the public IP" (all languages follow); the bottom test button appears only for paths the mirror scan does not cover — a manual proxy or a custom mirror outside the list — and is labelled "Test this path", so it no longer contradicts the per-row scan results; an ICMP note under the candidate list explains that a ping-blocked server is not a dead tunnel.

## [2.7.0] - 2026-10-15

### ✨ Added

- **Per-tunnel endpoint switch modes.** The per-tunnel endpoint control is now a three-state selector: **off**; **switch on reconnect** — candidates are re-ranked whenever the tunnel connects or disconnects, for any reason; and **dynamic** — a background loop keeps measuring candidates and moves the tunnel to a materially faster endpoint after a sustained confirmation window. The UI now shows exactly what the system does, and users who prefer the previous behaviour can keep it.
- **Live candidate latency in tunnel details.** While a tunnel's detail view is open, each endpoint candidate is measured automatically every 30 seconds (and immediately when candidates are added, removed or selected), displayed as an independent module; the effective failover policy values are shown read-only next to it.
- **Rename a connected tunnel.** The edit button next to a connected tunnel's name opens a dialog offering to disconnect and rename in one step.

### 🔧 Changed

- **Proxy panel polish.** Public-IP lookup prefers geolocation-capable providers (with a short grace window so location data is not dropped when a faster non-geo provider answers first); mirrors can be re-tested on demand, rows are sorted by measured latency, and the last known public IP is retained (marked stale) while a fresh lookup runs.
- **Advanced settings reordered.** Options are regrouped by workflow: WireGuard scripts and AmneziaWG first, then connection and endpoint failover, DNS, logging and backup.

## [2.6.0] - 2026-10-15

### ✨ Added

- **Endpoint failover (multi-endpoint).** A tunnel with multiple endpoint candidates now automatically switches to the fastest reachable one and fails over instantly when the current endpoint becomes unreachable. Gating is two-tier: a global master switch (Settings → Advanced) and a per-tunnel toggle — new tunnels derive their per-tunnel state from the master switch. Threshold, margin, sustain window and cooldown are all tunable in Settings → Advanced.
- **Proxy mirrors & public-IP display.** Configure GitHub accelerator mirrors for update and metadata fetches (Settings → Proxy), and view your current public IP and geolocation at a glance (Settings → Proxy).

## [2.5.3] - 2026-10-15

### 🔧 Changed

- **Persistent keepalive is now honoured exactly as written and persisted to disk.** `PersistentKeepalive` is parsed as a true tri-state: unset (empty) injects the 25-second default at connect time, `0` is an explicit disable that is respected and written to `<name>.conf`, and any positive value is used as-is. Previously an empty or `0` value was ambiguous and could silently leave the tunnel without keepalive. The saved value now survives reconnects and edits.
- **The keepalive field and handshake behaviour are now explained in the UI.** The peer keepalive input shows its unit (seconds), and the tunnel detail view notes that WireGuard's ~120-second rekey interval is fixed and independent of keepalive — clarifying why a handshake can still occur around two minutes even with keepalive set.
- **Saving a tunnel with an empty or zero keepalive now prompts the user.** A three-option dialog offers keeping `0` (for server / non-NAT users who know the implication), switching to the recommended 25 seconds, or going back to edit — preventing an accidentally dead tunnel.
- **Release pages now show download counts.** GitHub does not display them, so a daily job reads each release asset's counter from the API and renders a "Download counts" table into the release body. Only that block is rewritten, and only when the numbers actually change.

### 🐛 Fixed

- **Auto-reconnect now actually triggers on a dead link.** The reconnect monitor records handshake age every cycle and treats a tunnel connected for more than 180 seconds without a handshake — including the zero-timestamp case where `LastHandshakeTime` is unset — as a dead link: it logs the condition and attempts a reconnect when policy allows. A companion bug that made the helper report success (`return nil`) when the reconnect policy blocked the attempt is also fixed, so a blocked reconnect is now reported honestly instead of being silently swallowed.
- **Health Check is enabled by default.** Fresh installs and setting resets now start with Health Check on, matching the configuration most users need for reliable reconnection.
- **Auto-reconnect on wake / network change now rebuilds every tunnel.** That path tore down only the first connected tunnel it found, so the following reconnect-all hit "is already connected" on the next one and aborted the whole attempt. In practice just one tunnel was ever rebuilt, and a tunnel stuck "connected but never handshaked" — the one that most needed rebuilding — was never touched. It now drains every connected tunnel first, so the reconnect starts from a clean slate.
- **The keepalive field accepts a value typed with its unit.** The field is labelled with its unit, so `10s` is a natural thing to type; it used to fail parsing and discard the whole edit with only a generic error. `10s`, `25 sec` and `45 seconds` now parse as the number. Genuinely invalid input is still rejected.

## [2.5.2] - 2026-10-07

### 🔧 Changed

- **The MIT license now ships with every binary artifact.** The app's own `LICENSE` used to live only in the source tree; it is now installed to the program directory by the Windows installer, copied into the macOS `.app` bundle's `Contents/Resources`, placed at `/usr/share/doc/wireguideplus/copyright` in the Linux deb (a Debian-policy requirement), and bundled into the Windows and Linux portable archives. The Wintun driver's Prebuilt Binaries License is likewise shipped next to `wintun-*.dll` on every channel.
- **The GitHub Sponsors link pointed at the upstream author.** `.github/FUNDING.yml` still directed sponsorship to `korjwl1` — a leftover from the fork. It now points to `imonior`.
- **Every README gained a License section.** All five languages now document the MIT license, the retained upstream declaration, and the separately-licensed Wintun driver.

### 🛠 Internal

- **Code comments are bilingual again** (English + Chinese) across the Windows tunnel, Wi-Fi profile and interface code and two Svelte components, per the project convention.

## [2.5.1] - 2026-10-05

### 🐛 Fixed

- **Windows: the underlay interface picker no longer skips past third-party VPN adapters.** It tested for IANA interface type 31 where a tunnel adapter is actually type **131** (`IF_TYPE_TUNNEL` in `ipifcons.h`), so the test never matched: a VPN adapter holding a default route could win the contest, and the tunnel's UDP socket was then bound to another VPN's adapter — which is exactly what the filter exists to prevent. The egress dropdown carried the same wrong constant and could offer a VPN adapter as an egress candidate. Both now use 131. A neighbouring constant named `ifTypeL2TP` was in fact the software-loopback type 24 (IANA defines no L2TP type) and is renamed to say what it is; its behaviour is unchanged.

- **"Automation is switched off for this tunnel" was shown as "no rule matches this network".** Turning a tunnel's automation off made the live decision strip fall back to the unmanaged label, which reads as advice to go and fix your rules. The disabled state now has its own label — the text existed in all five languages, only the mapping was missing.

- **Log records tagged `policy`, `lifecycle` or `gui` could not be filtered.** The log viewer only offers the categories the backend declares, and those three were never declared: every automation and DNS-path decision record (20+ per run) was unfilterable, while the `system` button stayed empty even though lifecycle records existed. `policy` is now a real category alongside `app`, `update`, `settings`, `tunnel`, `network` and `system`; the two one-off tags moved to `system` and `app`.

### 🛠 Internal

- **36 unused translation keys removed** (596 remain, all five languages in lockstep): leftovers of the pre-2.0.0 automation editor (`section_connect`, `label_active`, `tunnel_inactive`, `rule_or`, …), two DNS-list messages superseded by `dns_public_fetch_unavailable`, and field labels the editor never rendered. A test now fails the build when a `"category", "…"` literal in the Go sources is missing from the declared category list, so this kind of drift cannot creep back unnoticed.
- **The translation files are LF now.** They had drifted into a mix of `\r\r\n`, `\r\n` and bare `\n` — the reason a one-value edit used to show up as a whole-file diff. They match the repository's `.gitattributes` normalisation now.
- Comments in the Windows tunnel, Wi-Fi profile and interface code are in English again. One of them carried a note from an earlier coding session whose suggestion had been rejected but applied backwards — that note is why the tunnel interface type above was wrong.

## [2.5.0] - 2026-10-05

### 🔧 Changed

- **The automation decision is made in one place now.** The live engine, the reconnect monitor and the read-only preview each used to re-implement the same gates — network known, automation disabled, address-conflict pause, SSID-blind, policy block, DNS-path block, back-off and the manual latch. Three copies of one decision is exactly how they drifted apart: the preview could promise a connect the engine would refuse. All three now call a single pure function that applies every gate in one order; the engine still only acts and the preview only reports. Reconnect behaviour is unchanged — its historical truth table is preserved exactly.

- **The automation preview can no longer disagree with the engine.** It now reports the states the engine really enforces, each with its own label: `blocked` (a policy or DNS-path block is stopping the connect), `ssid-blind` and `network-unidentified` (the engine is holding because it cannot judge the network yet), and `backoff` (repeated connect failures have delayed the retry). All four used to display as “no rule matches this network”, which is why a tunnel could look idle in the editor while the engine was deliberately leaving it alone.

### 🗑 Removed

- **The pre-2.0.0 Wi-Fi rules migration is retired.** 2.0.0 replaced the old SSID-only auto-connect model with the Automation rule model and converted the old settings on first read. That one-shot migration — and the `wifi_rules` field behind it — is gone.

  **Who is affected.** Only a `config.json` written by a release **older than 2.0.0** and never opened by 2.0.0–2.4.4: a file that has a `wifi_rules` key and no `automation` key. If you have ever run 2.0.0 or later, your rules were already converted and stored under `automation`, and this release changes nothing for you. A leftover `wifi_rules` key is ignored on load from now on.

  **Old versus new (both live in the same file, `config.json`):**

  Old (retired):

  ```json
  "wifi_rules": {
    "trusted_ssids": ["HomeWiFi"],
    "per_tunnel": {
      "office": { "auto_connect_ssids": ["CafeWiFi"] }
    }
  }
  ```

  New:

  ```json
  "automation": {
    "default_state": { "office": "connect" },
    "per_tunnel_rules": {
      "office": [
        { "when": [{ "type": "ssid", "ssid": "CafeWiFi" }], "match": "all", "do": "connect" }
      ]
    }
  }
  ```

  | Old | New |
  | `wifi_rules.trusted_ssids` — suppress the tunnel on these networks | `{ "when": [{"type":"ssid","ssid":"HomeWiFi"}], "do": "disconnect" }`, placed **before** the connect rules of every tunnel it should protect |
  | `wifi_rules.per_tunnel.<name>.auto_connect_ssids` | one `{ "when": [{"type":"ssid","ssid":"…"}], "do": "connect" }` rule per SSID under `automation.per_tunnel_rules.<name>` |
  | *(no equivalent)* | `automation.default_state.<name>` — the state the tunnel converges to when **no** rule matches (`connect` / `disconnect`). Without it the engine leaves the tunnel alone. |

  **Where the file is:**

  | Platform | `config.json` | Tunnels / scripts |
  | --- | --- |
  | macOS | `~/Library/Application Support/wireguideplus/config.json` | `…/wireguideplus/tunnels`, `…/wireguideplus/scripts` |
  | Linux | `$XDG_CONFIG_HOME/wireguideplus/config.json` (or `~/.config/wireguideplus/config.json`) | `…/wireguideplus/tunnels`, `…/wireguideplus/scripts` |
  | Windows | `%APPDATA%\wireguideplus\config.json` | `…\wireguideplus\tunnels`, `…\wireguideplus\scripts` |

  **Migrating by hand:**

  1. Quit WireGuide Plus and copy `config.json` somewhere safe.
  2. Open `config.json` and read its `wifi_rules` block.
  3. For each tunnel under `per_tunnel`, create `automation.per_tunnel_rules.<name>` and turn every entry of `auto_connect_ssids` into one `{"when":[{"type":"ssid","ssid":"<name>"}],"match":"all","do":"connect"}` rule.
  4. For each entry of `trusted_ssids`, add a `{"when":[{"type":"ssid","ssid":"<name>"}],"match":"all","do":"disconnect"}` rule at the **top** of the arrays of every tunnel the trusted list should protect — trusted SSIDs used to outrank auto-connect, so they must stay first.
  5. Optionally set `automation.default_state.<name>` if the tunnel should converge to a known state when nothing matches.
  6. Save, restart, and check the result in the Automation editor (tunnel → **Automation**) or with `wireguideplus ctl automation`, which prints the current network context and every tunnel’s decision.
  7. Once you are satisfied, you may delete the now-unused `wifi_rules` key.

  **Notes and caveats:**

  - SSID matching stays **exact and case-sensitive** in both models (`MyWifi` ≠ `mywifi`). Copy the names byte for byte.
  - The old model implicitly disconnected an auto-managed tunnel when you left its Wi-Fi zone. The new engine does not infer that — it only does what your rules say. If you want “down whenever I am not on the office Wi-Fi”, set `default_state` to `disconnect` together with a connect rule for the office. A literal port would also fire on Ethernet and right after a manual connect, which is why the old migration never synthesised it.
  - Rules are evaluated top to bottom and the **first match wins**; only then does the Default State apply. Order still matters.
  - A tunnel with neither rules nor a Default State is left alone by the engine in both models — there is nothing to migrate.
  - If two tunnels in the old model claimed the same SSID, the lexicographically first one won. In the new model both rules fire, so give each tunnel its own rules if you want to keep the old single-winner behaviour.
  - Keep the backup from step 1 until the editor shows what you expect.

### 🛠 Internal

- `internal/helper/decision.go` now owns the decision: `EvaluateTunnelDecision` gathers the inputs, `evaluateTunnelDecision` is a pure function covered by unit tests, and `DecisionConnectAllowed` answers the reconnect monitor’s question from that same result. The engine, the preview and the reconnect monitor no longer carry their own copies of the gates, and the two helpers they used for it (`reconnectAllowed`, `decisionLabel`) are gone.

## [2.4.4] - 2026-10-04

### 🐛 Fixed

- **Settings export/import now carries each tunnel's policy.** The archive held only `*.conf`, so a migrated machine lost traffic protection, the DNS-routing choices, the per-tunnel automation switch, idle keep-connection, protected domains, notes and probe targets. The `.meta.json` sidecars travel with their tunnel now, are re-attached to the name the import actually landed on (including a de-duplicated `name-1`), and an unreadable or orphaned sidecar is skipped with a log line instead of failing the whole import. `config.json` is applied through the settings store's locked atomic write, and bytes that don't parse are rejected with the previous file left intact.
- **Saving settings no longer rolls back changes made elsewhere.** The Settings dialog wrote back the whole object it had read when it opened, so anything that landed in between — a `wireguideplus ctl …` call, a manual connect/disconnect latch, the DNS leak-test resolver lists — was silently reverted. Saves are read-modify-write under the file lock now, and backend-owned fields survive.
- **Windows: the helper refuses to run a control pipe it cannot scope to one user.** When the signed-in user's SID could not be resolved, the pipe fell back to granting *Interactive Users* — which let every logged-on account drive tunnels and firewall rules. It now fails closed: the helper does not start, and the GUI surfaces the failure through the normal retry prompt.
- **A root-owned log directory no longer costs you file logging (macOS/Linux).** If the privileged helper created the log directory first, the unprivileged GUI could neither write to it nor chown it. The GUI now starts anyway, asks the helper — which runs as root — to hand ownership of the directory *and every daily log file in it* back, and re-opens its own log; if no helper is available yet, the health monitor retries the repair once one shows up.
- **The helper no longer panics on shutdown while a tunnel is up.** The grace timer, `Helper.Shutdown` and `ctl stop` could each pass an "already closed?" check before any of them closed the channel, and the second close took the helper down with a live tunnel behind it. The close is exactly-once now.
- **Concurrent GUI log records no longer race the log-file rebind.** The handler read its file field without the lock the rebind takes, and the rebind dropped the handler it replaced — so a record written during a re-bind could reach a closed handler or leak the file it still had open.
- **The status bubble's window can no longer be freed mid-drag (macOS).** The drag slot kept a bare pointer to the window, and closing the bubble between the first dragged event and the one that clears the slot handed AppKit a freed window. The slot now owns a reference for the duration of the gesture; window creation is also serialized against its existence check, so two shows firing at once (the 15-second launch overview and a debounced transition) can no longer each create a window and leave the first undismissable, and a teardown no longer kills the bubble that just replaced it.
- **A stale or root-owned instance lock no longer bricks the app.** `gui-instance.lock` held by another user answered with a permission error that used to be read as "a second copy is running", so the app exited on every launch pointing at an instance that did not exist; it now warns and runs without the gate. The lock is also truncated before the wake listener starts, so a leftover byte can no longer permanently reject relaunch requests.
- **Helper auto-recovery stops prompting forever.** Recovery is capped at three consecutive failed attempts; after that the monitor probes silently instead of turning its 5-second tick into an endless admin/UAC prompt when the prompt keeps being cancelled or the install itself is broken.
- **Seven toasts printed the message id instead of the text.** They looked up ids that exist in no catalogue (`helper.disconnected`, `helper.reconnected`, `wifi.switched`, `egress.clear_failed`, `export.done`, `export.failed`, `connect.failed`), so the translated form was never found. Each now points at a real key, and `checkrelease` rejects any `$t('ns.key')` literal absent from the English catalogue.
- **The macOS helper install stages its LaunchDaemon plist in a private temp file** (`0600`, unpredictable name) instead of a fixed world-readable path under `/tmp`.
- **Two log lines that described behaviour that never happens.** The unprivileged GUI's expected "cannot create/chmod DataDir" warnings are debug-level now — they fired on every startup and trained everyone to ignore the log's real warnings — and a tunnel carrying Pre/PostUp scripts now logs whether those scripts will actually run instead of claiming the GUI ignores them.

### 🔧 Changed

- **Release gates can no longer disagree with the artifact they produced.** `ci.yml` runs `checkrelease` on every push (catalogue parity, every `$t()` id, CHANGELOG coverage for `VERSION`); the release workflow first checks that the tag, `VERSION` and the packaging metadata all name the same version, then asserts each artifact's *own* version — the macOS bundle via `plutil`, the Windows installer's version resource, the `.deb` `Version` field; `bump:version` exits non-zero rather than quietly doing nothing; and `fix-release-notes` fills the version placeholders it used to leave literal in the release body.
- **Docs and task files brought back in line with the tree.** The Windows download section describes the portable zip releases actually attach (exe plus the matching driver DLL inside) instead of telling you to pair a bare exe and DLL by hand; `releases/` explains that its four tracked binaries are deliberate `git add -f` rollback backups; the dead `build:server` / `run:server` / `build:docker` targets and a `.gitignore` entry for a file that does not exist were removed; and `systemDataDir()` takes the path from `storage.GetPaths` instead of keeping a second hardcoded copy that nothing kept in sync.

## [2.4.3] - 2026-09-26

### 🐛 Fixed

- **The macOS status bubble is now positioned by macOS itself.** Wails never reports a primary display on macOS, so the bubble silently fell back to the main-window anchor — computed in a mix of points and pixels — and landed near the middle of the screen; its rounded card also lived inside a square window, so the corners showed as a hard border. Size, position, rounded clipping, always-on-top level and Space/full-screen following are now done natively against `NSScreen.visibleFrame`.
- **Dragging the macOS bubble works again.** The Wails JS window-drag never engaged on macOS, so grabbing the bubble did nothing. It is now moved by native mouse-event monitors: the gesture stays focus-safe (it never activates the app or steals keyboard focus), and a press below the movement threshold still passes straight through to the buttons.
- **Launching a second copy no longer causes a disconnect/reconnect bubble storm.** Both GUI instances share one privileged helper, and the closing copy politely tore down the tunnel and shut the helper down that the surviving copy still depended on. The survivor's health monitor concluded the helper had crashed, reinstalled it behind an admin prompt, and automation reconnected the tunnel — so popups announced a "disconnect" while the main window still said connected. The GUI now holds an exclusive instance lock for its whole lifetime: a second launch asks the running instance to show its window and exits before it can touch any shared state.

### 🔧 Changed

- **The macOS/Linux status bubble now parks at the top-right of the work area**, just below the menu bar — the corner macOS itself uses for notifications — instead of the bottom-right introduced in 2.4.0, which covered the Dock. Windows keeps anchoring to its tray corner.

## [2.4.2] - 2026-09-26

### 🐛 Fixed

- **Status bubbles now speak the language you chose.** The Windows GDI bubble only understood explicit language codes, so "auto" fell through to its English fallback while the main window had long been localising itself from the system — on Chinese, Japanese and Korean systems the notifications came out in English. Bubbles now resolve "auto" by the same rule as the rest of the app: Windows reads the OS UI language (telling Simplified from Traditional Chinese via the language id's sublanguage), and the macOS/Linux bubble receives the resolved language in every event and applies it. Traditional Chinese finally gets real traditional text (已連線 / 開啟主視窗) and its correct font, so every surface matches the language in Settings.

## [2.4.1] - 2026-09-26

### 🐛 Fixed

- **Automation rules keep their grip through same-SSID network switches.** Reconfiguring a Wi-Fi network (e.g. static IP → DHCP) briefly drops the interface, and it can come back with a working address before the SSID is re-reported. In that window a disconnect rule conditioned on the SSID could not match the (temporarily blank) SSID, so the tunnel's Default State silently won and connected a tunnel its rules said to keep disconnected — and on macOS, with no periodic poll, the wrong connection could persist. Automation now fails closed on half a context: a tunnel whose rules depend on the SSID is skipped while its network's SSID is unknown, and the Default State never overrules a condition the engine cannot judge. Deciding resumes the moment the SSID is known again — a fresh SSID report now triggers it by itself, a one-shot settle recheck re-runs the evaluation seconds after any action or blind skip, and the reconnect monitor's policy gate refuses the same half context so a mid-flap restore can no longer act on a verdict the engine would not make.
- **The macOS icon chain now ships the new rounded artwork everywhere.** The menu-bar tray icon, the app-bundle icon (Dock / Launchpad) and the DMG package icon were still built from the old square art; all of them — like the Windows rounded `.ico` — now derive from the single updated `build/appicon.png` source.

## [2.4.0] - 2026-09-26

### ✨ Added

- **Status bubbles can be dragged out of the way with the mouse.** If a standing bubble happens to cover something you need, grab it anywhere outside its buttons and move it — the gesture is focus-safe: dragging never activates the app or steals keyboard focus, on any platform. The Windows bubble drags via native caption handling (a click on its body still opens the main window); the macOS/Linux bubble uses the Wails window-drag.

### 🔧 Changed

- **The macOS/Linux status bubble now anchors to the bottom-right corner of the screen's work area** — the same pocket of screen the Windows bubble occupies by its tray — instead of hugging the main window's bottom-right corner. A notification no longer sits on top of the very window whose state it reports; the main-window anchor survives only as a fallback when no display info is available.

## [2.3.11] - 2026-09-26

### ✨ Added

- **Log folder access from the log viewer** — its toolbar gained an **Open log folder** button that reveals the on-disk log directory in Finder / Explorer / the system file manager (the same action behind the settings log row).
- **Tray menu status glyphs** — connected tunnels carry 🟢 and disconnected ones 🔴 next to their names (macOS & Linux; the Windows tray menu is GDI-drawn and can't render colour emoji, so it uses monochrome ✔ / ✗).
- **Unified tray-click behaviour on all platforms** — a single click (left *or* right) opens the tray menu; a double left-click opens the main window.

### 🔧 Changed

- **Status notifications are now one line per tunnel, on every platform:** "🟢 Connected: name" / "🔴 Disconnected: name" / 🟡 while connecting, the whole line painted in the state's colour — replacing the old joined-names caption.
- **Status bubbles stand by until you act.** No auto-close timer any more: they are dismissed by your ✕, by opening the main window, by Disconnect, or by a newer event replacing them — previously a disconnect warning could evaporate ten seconds after you'd walked away from the app. The notify-duration setting now governs only the informational launch-overview bubble.
- **The macOS bubble floats without stealing focus** — it raises itself above other apps (even over a full-screen one, via all-spaces window behaviour) instead of activating the app, so it surfaces *on top of* what you were doing rather than *instead of* it.

### 🐛 Fixed

- **A brief network flap can no longer connect a tunnel that automation said to keep down.** When an interface bounced for a second (e.g. reconfiguring a static IP briefly drops it), the dead-connection monitor restored every cached tunnel blind, outrunning the per-tunnel automation rules. Both restore paths now consult the same policy first: tunnels whose rules say disconnect, tunnels on an unidentified network, and paused/exempted tunnels are left alone.

## [2.3.10] - 2026-09-24

### ✨ Added

- **Address conflicts now pause that tunnel's automation until you decide.** When an automated connect hits an address another client already holds, a persistent dialog names the conflicting software, shows the tunnel's automation status, and offers exactly two choices — stop this tunnel's automation, or keep trying. There is no "handle it later" way out: the helper withholds the tunnel's auto-connect until you answer, and any unresolved conflict is re-presented at GUI startup and after a helper restart.
- **Launch overview bubble.** 15 seconds after every GUI start, a popup now lists all tunnels with each one's live state and auto/manual mode, replacing the old 10-second startup status bubble.

### 🐛 Fixed

- **A failed connection attempt no longer produces a phantom "disconnected" bubble.** Only tunnels that were genuinely connected can now be announced as down; connecting-then-failing is no longer misread as a disconnect, while a real reconnect is still announced.

### 🔧 Changed

- **Status bubbles use one visual vocabulary on every platform:** green check + green text when connected, red cross + red text when disconnected, yellow dot while connecting — drawn as vectors in the native Windows bubble and mirrored in the macOS/Linux one, including the launch-overview rows.

## [2.3.9] - 2026-09-24

### 🐛 Fixed

- **macOS/Linux: app no longer refuses to open after a fresh install.** The privileged helper runs as root and creates the user's log directory when it is missing at startup — which happens on a fresh install (e.g. 2.3.8 via .dmg) when the old app and its data were deleted but the system service remained. The directory was left root-owned at mode 0700, and every later GUI launch then exited silently with "log directory exists but is not writable". The helper now hands the log directory over to the desktop user it serves, and an already-affected machine self-heals on the next helper start. If your installed 2.3.8 won't open, recover now with `sudo chown -R "$USER" ~/Library/Logs/wireguideplus` on macOS (or `sudo chown -R "$USER" ~/.local/share/wireguideplus` on Linux), or install 2.3.9 — the first launch repairs it.

## [2.3.8] - 2026-09-24

### ✨ Added

- Add `tools/checkrelease`: a read-only guard that verifies the five i18n locale JSONs expose identical key sets and that all five CHANGELOGs carry the released version's section. `bump:version` now runs it first, so a release can never ship with drifted translations or a missing changelog language.

### 🔧 Changed

- Add a unified local quality gate (`task check`: `go vet` + race tests over `./internal/...`) and run CI on direct pushes to `main`, closing the gap where a push to main was never tested.
- CI now regenerates the Wails bindings and fails on any drift from the committed `frontend/bindings`, preventing silent frontend/backend IPC mismatches.

## [2.3.7] - 2026-09-23

### 🐛 Fixed

- **Linux "Prevent system sleep" actually engages again**: a local edit had accidentally dropped the `systemd-inhibit` call, leaving only an idle shell that held no inhibitor lock — so the setting silently did nothing on Linux. Restored the `systemd-inhibit` wrapper around the self-watching shell so the override blocks suspend on Linux once more.
- **Proxy change (for update checks) now broadcasts live**: `proxy_mode` / `proxy_url` were never part of the `settings_changed` payload, so the Settings UI's proxy reflection code was dead and a proxy change made from another client or the CLI wasn't reflected. Both fields are now in the payload and emitted on change.
- **Settings save hardened against field resets**: the save path now reads the fresh settings object and overrides only the on-screen fields (spread), so a newly added setting can no longer be written back as its zero value by an older save path. This closes the mechanism behind the 2.3.6 "did not save" symptom.

### 🔧 Changed

- **gofmt formatting pass across the tree** (no behavior change).

## [2.3.6] - 2026-09-23

### 🐛 Fixed

- **"Keep running in background (block system sleep)" did not save**: the Settings screen left
  the field out of its save payload. Saving replaces the whole settings object, so the missing
  field was written back as `false` — the switch moved and the override applied for the session,
  but every later save, and the next launch, reset it to off. Affects all three platforms.

## [2.3.5] - 2026-09-23

### ✨ Added

- **"Prevent system sleep" now works on macOS and Linux**: it used to be a Windows-only setting (`SetThreadExecutionState`) and a no-op everywhere else. macOS now holds a `caffeinate` assertion and Linux holds a `systemd-inhibit` lock, so the network adapter keeps power and background tunnels survive on all three platforms.

### 🔧 Changed

- **The sleep override is held only while a tunnel is connected**: turning the setting on no longer pins the machine awake for the whole app lifetime. The helper — the privileged background daemon, which keeps running with the GUI closed — engages the override when the first tunnel reaches connected state and releases it as soon as the last one disconnects. The setting's description was updated in every language to match.
- **The per-tunnel automation switch moved into the Automation editor**: the "Exclude from automation" checkbox left the tunnel policy panel and now sits at the top of the Automation editor as an explicit "Automation on/off" switch, alongside the detail-view toggle. Both controls read and write the same flag through one shared read-modify-write helper, and the editor re-reads it when it closes, so the two can never show different states.

### 🐛 Fixed

- **"Prevent system sleep" did not survive a restart**: the settings page left the field out of its save payload, so the switch silently reverted to off and the override was never restored on the next launch.
- **Linux leaked a `sleep infinity` process every time the switch was turned off**: only `systemd-inhibit` was killed, not the command it holds the inhibitor lock for, orphaning a process on each toggle. The whole process group is now killed, and the child is reaped if the helper ever crashes.
- **A crashed sleep-prevention child left the app believing it was still guarded**: enabling the override is now preceded by a liveness probe, so a dead `caffeinate` or `systemd-inhibit` is respawned instead of silently leaving the machine unguarded.

## [2.3.3] - 2026-09-22

### ✨ Added

- **Per-tunnel "Stop automation" toggle in the tunnel detail view**: a prominent one-click switch that mirrors the settings-page "Exclude from automation" option — once on, the engine never connects or disconnects that tunnel until you turn it off.
- **Global "Prevent system sleep" (keep running in background)**: a new opt-in setting that keeps the machine awake while the app is running, so an idle/sleep power policy can’t silently kill a tunnel. Off by default — it does not override your system power policy unless you turn it on. On Windows it calls `SetThreadExecutionState`.
- **Interactive address-conflict dialog**: when another VPN client already holds one of your tunnel addresses, the app now names the conflicting software and adapter and offers to stop auto-connect for that tunnel. You decide — it never force-stops the other client.

### 🐛 Fixed

- **Status tray re-announcing a tunnel that was already connected**: the connection toast now reports only a tunnel whose state actually changed (connected/disconnected), so a tunnel that stays up is announced exactly once instead of popping "X connected" on every 30-second status poll. This was the root cause of the repeated "TS453Dmini connected" toasts — a different tunnel was the one churning, and the toast was naming whatever happened to still be up.
- **Manual "stop automation" now overrides every automated reconnect**: the dead-connection monitor also honors the per-tunnel opt-out, so disabling automation on a tunnel truly stops it from being auto-reconnected (previously the monitor could still re-connect it on a stale handshake).

### 🔧 Changed

- **Removed the old signature-based status-toast de-duplication**: it only hid the bubble, which masked real connection changes. Volume is now reduced at the source by reporting genuine per-tunnel transitions instead.

## [2.3.2] - 2026-09-21

### ✨ Added

- **Exclude a tunnel from automation**: a per-tunnel policy switch (Automation → Exclude from automation) stops the engine from ever connecting or disconnecting that tunnel, while keeping its rules and default state. Use it for a tunnel that another WireGuard client also drives, where a manual override would only last until the next restart.

### 🐛 Fixed

- **Automation hammered a tunnel every 30 seconds and spammed the status tray**: when a connect failed — most often because another WireGuard client already held the tunnel's `Address` (Windows reports `The object already exists`) — the reconciler retried on every poll with no back-off, tearing down and rebuilding the Wintun adapter and re-popping the connection toast each cycle. Failed automation connects now back off (30 s → 1 m → 2 m → 5 m, capped) and clear as soon as the tunnel goes active, a manual latch is set, or the network rule changes.
- **Repeated "connected" toasts for the same state**: the tray now de-duplicates status notifications by signature — a state that has already been announced (or just suppressed) is not re-shown, and the first suppression is logged as Info instead of re-toasting.
- **A connect failed cryptically at the assign-address step**: `AssignAddress` now treats "address already on this interface" as success (idempotent) and, when the address is genuinely taken, names the conflicting adapter in the error so you can tell which other client is running the same tunnel.
- **Startup now warns about the same tunnel running elsewhere**: on launch the helper checks every tunnel's `Address` against the machine's live interfaces (excluding its own adapters) and logs a named warning with the stop-service hint when another client already holds it.

### 📝 Docs

- The README documents the "one tunnel, one client" rule and the new per-tunnel "Exclude from automation" switch.
## [2.3.1] - 2026-09-21

### ✨ Added

- **Keep the tunnel alive while the screen is off, locked, or the machine sleeps**: a new *Keep connection while idle* setting (on by default, overridable per tunnel) forces a persistent keepalive when a tunnel connects, so it survives display-off, screen-saver and lock instead of dying quietly. After a suspend, the app re-probes on wake and reconnects automatically. Windows now watches display power and session lock/unlock in addition to system suspend, so a screen-saver or a locked screen no longer leaves a dead tunnel behind.

### 🐛 Fixed

- **The app claimed WebView2 was missing on machines where it was installed (Windows)**: the start-up check read only the 64-bit registry view, but the Evergreen runtime registers under the 32-bit view (`WOW6432Node`) — so a 64-bit build always concluded the runtime was absent and popped a bogus "download WebView2" prompt, and cancelling it exited the app. The probe now checks both registry views in both hives plus the on-disk install folder, with a post-launch fallback for the rare case where the runtime looks present but still fails to start.
- **A dead tunnel kept showing a growing connected time**: the duration counted wall-clock time from connect, so when the machine slept or the screen-saver stopped the handshake the timer kept climbing — a tunnel that had actually died overnight showed "22 hours". The duration now freezes while the peer stops answering and resumes when it recovers, and the detail view labels the frozen state.

### 🔧 Changed

- **Release artifacts now embed the version**: installers, portable archives and the `.deb` / `.dmg` carry the release version (e.g. `wireguideplus-2.3.1-amd64-installer.exe`), so a download is self-identifying and multiple versions no longer overwrite each other in the same folder. The update checker already matches by name tokens, so older builds keep updating normally.

### 🛠 Internal

- **Idle-session monitoring is a first-class, cross-platform seam**: a `SessionDetector` reports resume (display-on / unlock) on Windows and is a no-op elsewhere, feeding the existing reconnect monitor — which only reconnects dead or stale tunnels, so a healthy tunnel is never disturbed.

## [2.3.0] - 2026-09-20

### ✨ Added
- Windows: show a native dialog with the Microsoft WebView2 Runtime download link when the runtime is missing, instead of failing to start silently.

### 🔧 Changed
- Windows installer no longer bundles the Microsoft Edge WebView2 bootstrapper; the app loads the system-installed runtime.

### 🛠 Internal
- Release CI now rebases before pushing the Homebrew cask, so a concurrent bump from another project sharing `imonior/homebrew-tap` no longer fails the publish.

## [2.2.10] - 2026-09-20

### 🐛 Fixed

- **The system tray icon could silently disappear while the app kept running**: on Windows, Wails' tray replaces the icon handle and then re-applies it through the shell; a transient `Shell_NotifyIcon` failure there raises a panic that is swallowed, leaving a dead handle — the icon vanishes while the process stays alive. This is triggered by an automatic dark-mode switch, display sleep/wake, remote-desktop reconnect, or a fast user switch (`WM_TASKBARCREATED` only covers an Explorer restart). A 60-second heartbeat now re-applies the connection-state icon; all icon updates are serialized so the unsynchronised handle swap can't race, and a failed beat simply retries on the next cycle.

### 🛠 Internal

- **Tray icon updates are serialized and panic-guarded**: `safeSetIcon` recovers from a Win32 failure instead of deadlocking the caller, so a transient error can never freeze the save/status stream.

## [2.2.9] - 2026-09-19

### 🐛 Fixed

- **Saving an edited tunnel could abort silently before anything was written**: the save path referenced a helper that was never imported (`sanitizeTunnelName is not defined`), and the resulting error never reached the UI — no toast, no log, the button just did nothing. The import is fixed and any unexpected error in the save chain is now caught and shown instead of vanishing.
- **Save and import failures came back in English and left no trace in the log**: config-validation messages were raw Go strings; they are now code-keyed and localized in all five languages. Import (zip / QR / file), export and config-read failures now write to the log, so a rejected config can always be traced.
- **A wedged save now fails visibly instead of hanging forever**: every step of the edit-save chain (validate → disconnect → write → reconnect) is bounded by a 20-second watchdog; on timeout you get a localized message instead of a frozen button.
- **A failed status probe no longer blocks a save**: an unreachable connection-state probe during a save used to abort the whole operation with a raw English error.
- **Phantom "rpc timeout" entries after every save**: the 20-second watchdog timer kept running after a successful call and fired as a false timeout four times per save. The timer is now cancelled as soon as the call settles.

### 🛠 Internal

- **Every save-chain step leaves a breadcrumb in the log**: frontend steps are logged through a new `LogFrontend` binding, unhandled webview errors and promise rejections are captured into the same log, and the config-update entry point logs each call — a silent save can now be reconstructed from the last breadcrumb.

## [2.2.8] - 2026-09-19

### 🐛 Fixed

- **Editing a tunnel while it was connected silently did nothing (Windows and macOS)**: the backend rejected any config write on a connected tunnel and the failure was swallowed with no log and no toast, so a save looked like it worked while the old profile stayed in place. Editing is now allowed while connected: replacing the config disconnects the tunnel, writes the change, and reconnects automatically. Every outcome is surfaced — "saved and reconnected", "saved, but reconnect failed", or "save failed, restarted with the previous config" — instead of failing quietly.
- **Latency probe rows leaked between tunnels**: with a single tunnel online, selecting another tunnel showed the main tunnel's probe latencies and resolved IPs — the helper only fills per-tunnel stats when more than one tunnel is up, and the detail view fell back to the global status when the selected tunnel was missing. Probe rows are now matched strictly to the selected tunnel and nothing is shown when there is no match; only genuinely resolved IPs are displayed, never the raw target echoed back from another tunnel.
- **A dead upstream still looked connected with a healthy handshake**: when the Wi-Fi adapter or NIC stayed up but the router lost its uplink, the tunnel kept reporting "connected" with a normally-timed handshake. The status now carries a stale-handshake flag, set only when the tunnel has been connected past a threshold and no handshake has arrived within that window, so a briefly reconnecting tunnel is never mislabelled — the hero dot and handshake row turn amber and the list dot follows.
- **Probe columns drifted out of alignment in a narrow window**: the left "preset" column header pushed the right column's inputs one row down. The column headers were removed so both columns line up.

### 🛠 Internal

- **Release notes are generated from the curated CHANGELOG again**: the body is the latest `## [x.y.z]` section of the English-by-default `CHANGELOG.md`, with the download / checksum / Full Changelog / SignPath footer appended from `build/release-tail.md.tmpl` — restoring the exact page structure every release used before v2.2.7. git-cliff (and `cliff.toml`) is gone, so the body follows the changelog instead of commit messages.

### 📝 Docs

- **CHANGELOG is English by default**: `CHANGELOG.md` is now English (matching the `README.md` convention) and the Simplified Chinese edition moved to `CHANGELOG.zh.md`.

## [2.2.7] - 2026-09-18

### 🐛 Fixed

- **Domain endpoint hero did not show the live connected IP**: the backend passed the UAPI-resolved address in as a probe candidate, so the resolved IP was always empty and the hero only ever showed the domain. It now reads the UAPI handshake address (`status.endpoint`), and once a domain endpoint is up the hero shows `host:port (ip:port)` live, skipping the duplicate when the endpoint is already a literal IP.
- **Field editor (Fields) saved nothing on click**: the save button dispatched the stale content before the async `SetTunnelFields` call finished, and a reactive that overwrote the input kept re-firing `load()`, so it looked like nothing happened. `doSave` now awaits `apply()` and only dispatches on success, with a busy state and a "saving" label on the button.

### 🔧 Changed

- **Probe-target editor is now two columns**: on a full tunnel (`0.0.0.0/0`) the left "preset" column (built-in 8.8.8.8 / 223.5.5.5) and the right "custom" column each hold two rows; a split tunnel shows only the custom column, full width. A new AllowedIPs reference line sits at the top of the card so you can check which addresses are even routed through this tunnel while editing targets. The latency display card got slightly looser line spacing.
- **Detail page dropped the routing-irrelevant info card**: removed the allowed_ips / public key / DNS card that should not have been on the detail page (unrelated to the hero / routing) and deleted its now-dead CSS.
- **Responsive fallback to one column**: when the window or the whole page is zoomed so narrow that the probe card can't hold two columns, the probe editor collapses to one column automatically (a container query watches the card's own width, so whole-page zoom triggers it correctly too) instead of squeezing the inputs into ellipses.

## [2.2.6] - 2026-09-18

### ✨ Added

- **Re-probe immediately when latency targets change**: editing a target previously waited for the next 30 s cycle, which read as "nothing happened". A new `Tunnel.ProbeNow` IPC runs a probe cycle right after the targets are persisted, asynchronously (the RPC returns at once instead of blocking on a 15 s ICMP timeout) and pushes the result through the 1 Hz status broadcast. A guard drops the later request when a manual trigger overlaps the periodic tick, so no target is pinged twice; until the result lands, the row shows a "probing…" marker.
- **Pinned-egress loss is now reported on Linux / macOS**: "explicitly pinned egress interface → no auto-failover" previously notified the GUI at runtime only on Windows. All three platforms now behave the same: Linux / macOS check every 2 s whether the pinned interface still exists and is up, and on loss raise the same `EventEgressInterfaceLost` event (the tunnel stays pinned rather than silently moving). The Windows monitor now resolves the pinned interface by name via `net.InterfaceByName`, so a renamed NIC keeps being tracked, matching the other two platforms' signature.

### 🐛 Fixed

- **Tunnel create / edit saved nothing and said nothing**: the field editor (Fields tab) neither declared nor rendered `errors`, and the parent never passed it — so every validation or save failure was swallowed silently. It now shows the same error block as the config editor, at the top of the editor.
- **Split-tunnel latency targets wrongly rejected as "outside AllowedIPs"**: Wails serialises IPC fields as snake_case (`peers`, `allowed_ips`, `public_key`, `interface.dns`) while the frontend read them as camelCase, so the coverage check saw no allowed IP at all and rejected every address. Also fixes the peer public key and DNS rows rendering empty on the detail page.
- **Endpoint could not be selected and copied**: the hero endpoint went back to selectable text instead of a click-to-copy button — users usually want a piece of it (just the host, or just the live IP in parentheses), which a button can never give. Selection highlighting was also missing: the app disables selection globally, and the few regions that opted back in inherited the UA colour, nearly invisible over a dark card. One global rule now applies the theme accent everywhere, and form fields explicitly opt back in.

### 🔧 Changed

- **Tighter tunnel detail page**: dropped the standalone endpoint block that duplicated the hero. The latency card and the probe-target input now share one row. The long hint under the target input is collapsed behind a "details" toggle, leaving one line visible. Handshake / uptime / interface moved into the hero at a larger size. A domain endpoint now carries its live resolved address (`host:port (ip:port)`), taken from the probe stream rather than a second DNS lookup, and skipped when the endpoint is already a literal IP.

## [2.2.5] - 2026-09-17

### ✨ Added

- **macOS / Linux system status popup now matches Windows**: previously only Windows showed the system tray bubble; macOS / Linux `showStatusPopup` was an empty stub. The cross-platform popup logic is now extracted (`popup_wails.go` + `popup_state.go`), so macOS / Linux show the same bubble — current connection state 10 s after startup (once the elevation prompt settles), and a delayed bubble with the stable latest state after network changes alter tunnel state; the bubble has an action menu (open main window / disconnect), can be dismissed manually, and auto-closes after the configurable dwell time (default 10 s).
- **Multi-target latency probe in parallel**: the full tunnel now probes 8.8.8.8 + 223.5.5.5 + endpoint + custom values (de-duplicated) simultaneously instead of "first one that answers wins"; the split tunnel probes only endpoint + custom values. Each candidate is shown on its own row (status dot + name + resolved IP + kind tag + milliseconds, green ≤100 ms / yellow ≤300 ms / red or unreachable otherwise).
- **Latency probe target AllowedIPs coverage check**: on a split tunnel (AllowedIPs without 0.0.0.0/0), a custom IP outside the coverage is rejected at save with a red hint; the full tunnel does not check. Domains are resolved at save time and rejected if they cannot be resolved. Four slots store the targets (two public-coverage + two any-type), and coverage is recomputed from the current config every cycle, so a target that only becomes invalid after a save is still caught.
- **Disconnect-on-quit toggle**: Settings gains an explicit "Disconnect tunnels on quit" switch, on by default (preserving current behaviour); when off, quitting uses Shutdown to keep the tunnels up.

### 🐛 Fixed

- **Connection state misreported**: `StateConnecting` was previously counted as an active tunnel, making the tray / icon turn green early and leaving "connected then immediately disconnected" entries in history. A new "established tunnel" state (true only after the handshake completes) is used for the visual; a "connecting" intermediate state was added; history records a session only after the handshake succeeds and silently drops attempts that never handshake.
- **Startup connect failed when DNS not ready**: a new `resolveEndpointWithRetry` (15 s total budget / 5 s per attempt / 0.8 s doubling backoff) retries only transient DNS failures before the engine is built, avoiding startup failures when DNS is not yet ready.
- **IPv6 MTU warning noise**: a non-fatal missing IPv6 sub-interface ("element not found") is now logged at Debug; other errors stay at Warn.

### 🛠 Internal

- **Non-Windows build fix**: the `popup_state` type and constants were defined in a `//go:build windows` file, breaking macOS / Linux compilation; they are now in a build-tag-free `popup_state.go`.
- **`internal/diag` self-conflict live-repro test is now environment-aware**: it previously hard-coded `selfAddrs=10.30.35.2/32`, which disagreed with the machine's actual adapter address and falsely reported a self-conflict; it now scans the real interface for the address and skips when the system is not in that shape.
- **CI / build**: pinned action versions (checkout v5.1.0 / setup-go v6.5.0 / setup-node v5.0.0 / upload-artifact v7.0.1 / git-cliff v4.9.0), added dependabot; added a publish-hygiene pre-commit hook + CI scan for sensitive tokens in commit messages / release files; added `.gitattributes` for consistent line endings; CONTRIBUTING version matrix synced.

### 📝 Docs

- **README**: documented the multi-target latency probe, macOS / Linux status popup, and disconnect-on-quit (all 5 languages).

## [2.2.0] - 2026-09-16

### ✨ Added

- **Tunnel-name validation and sanitising (shared module)**: a new frontend module `tunnel-name.js` mirrors every rule of the backend `ValidateTunnelName()` (allowed characters `A-Za-z0-9-_ `, 64-char limit, no leading/trailing spaces, no Windows reserved device names) and is shared by all three entry points — **import**, the **config editor's name field** and **rename on the detail page** — so their behaviour is now identical.
- **Notice when a name is auto-corrected**: illegal characters (`.`, `()`, `·`, non-ASCII, etc.) are replaced with `-` and a toast reports "original → saved name", so the change can no longer look like a silent failure.

### 🔧 Changed

- **Manual rename now behaves like import**: renaming previously surfaced the backend's raw English error on an illegal character while import silently sanitised — the two disagreed. Now **illegal characters are always auto-replaced, with a notice**. Only two cases survive sanitising and raise an explicit error: a name made up entirely of illegal characters (empty afterwards) and a Windows reserved device name (`CON` / `NUL` / `COM1`, ...).
- **The editor's name field shows the name that will actually be saved**, so it can no longer read "A" while storing "B".
- **Localised prompts**: the import success toast was hardcoded English (`Imported "x"`); it now goes through i18n, and a dedicated message explains when the file name had to be adjusted (all 5 languages).

### 🛠 Internal

- **Reserved device names extended**: `reservedDeviceNames` gains `CONIN$` / `CONOUT$` (defensive entries — `$` is already outside the allowed character set) plus a new `TestReservedDeviceNamesCoverage` that pins the map itself, so a dropped entry can no longer go unnoticed.

## [2.1.2] - 2026-09-14

### 🐛 Fixed

- **macOS: paste / copy / cut broken in all text fields** — the custom menu bar (`installCustomMenuBar`) previously kept only the App and Help menus and dropped the Edit menu. On macOS, text editing inside the WebView (config, field and script editors, and every input) routes Cmd+X/C/V through the Edit menu's responder chain; without it, paste / copy / cut silently failed everywhere. `application.EditMenu` is now re-added, restoring paste in all text fields (macOS only; Windows / Linux unaffected).

## [2.1.1] - 2026-09-13

### 🐛 Fixed

- **Automation "on interface" dropdown was incomplete** — this condition previously reused the live network preview (`AutomationPreview`), which only returns interfaces currently UP with a routed address; on a Wi-Fi-only machine it listed just `en0` and pre-filled it by default. It now shares the same data source as the tunnel "Bind physical interface" field (`TunnelService.ListPhysicalInterfaces()`), listing **every physical adapter** (including disconnected Wi-Fi / Ethernet) with the same label format (friendly name · hardware model · index · down state).

### 📝 Docs

- **README install section structure** — added per-platform subsections (`### Windows` / `### macOS` / `### Linux`) under "Download & Install" so Windows no longer sits at the top level; all platforms are now siblings (fixed in all 5 language READMEs).

## [2.1.0] - 2026-09-13

### 🔧 Changed

- **Proxy mirror presets updated** — the GitHub acceleration mirror presets in Settings -> Update are now `ghfast.top` / `gh-proxy.com` / `ghproxy.net` / `mirror.ghproxy.com`; the existing "custom mirror" and "local proxy" input fields are unchanged.
- **Tunnel connect / disconnect button colors** — the Connect button is now green (go) and the Disconnect button is red (stop); both are solid-filled and distinguished purely by hue, so connect vs. disconnect is obvious at a glance.
- **Automation condition UI rework**:
  - The "on this network" condition is renamed to **"on gateway MAC"**, making clear it fingerprints the network by the gateway (router) MAC address and is far more recognizable; a "gateway MAC fingerprint" note is added.
  - Removed the **"Any Wi-Fi"** standalone option — the Wi-Fi SSID condition now requires a concrete SSID; the "any Wi-Fi" shortcut is gone.
  - Removed the **"On wired network (Ethernet)"** standalone condition — the interface (on interface) dropdown now lists **every network adapter** (including Wi-Fi cards); the real wired-network discriminators (gateway IP / gateway MAC / subnet) are already separate conditions.
  - Default-state semantics are unchanged: a rule with no conditions applies to all networks (this is exactly the "any" fallback).

### 🛠 Internal

- Legacy `ethernet` automation rules remain compatible with the backend engine (no data loss); new rules can no longer create that condition type.

## [2.0.0] - 2026-09-13

### ✨ Added

- **Manual connect / disconnect with override latch**: the primary action is now explicitly a manual action that force-connects / force-disconnects and ignores any automation rule; the tunnel detail shows a "control source" chip — Auto (rule / default fallback), Manual Disconnect (rules paused), Manual Connect (latched) — with a tooltip explaining the full semantics.
- **Default-fallback indicator**: when no rule matches and the tunnel converges to its default state, the default-state row's outer ring highlights like a matched rule and is labelled "In effect: default fallback executed".
- **Tunnel state terminology clarified**: distinguishes "Connected" (interface up + handshake complete, data flows), "Connecting" (interface up but handshake not yet done — half-open), "Disconnected" (no interface), with a detailed tooltip.
- **Route visualization enhancements**: new toggle to filter on-link LAN routes (gateway `-`); Cellular interface-type label; a help popover explaining `-`, automatic hiding of ARP/neighbor entries, and virtual/third-party adapters showing their creator app name.
- **DNS leak test resilience**: when the public DNS list source (public-dns.info) fails to fetch, automatically fall back to the built-in public DNS list — the test is unaffected — with a clear hint.
- **Automation "in-effect" criteria explained**: a tooltip detailing the 4 conditions a match must satisfy (conditions match current network, it is the first match, the engine actually executes the action, and the tunnel's real state matches the action), and clarifying that a correctly-executed disconnect leaves the tunnel down (which is "in effect") while a half-open state is not claimed as in-effect.

### 🔧 Changed

- **Tunnel detail primary action redesign**: the Connect button gains a brand crimson left bar (#A01D21, echoing the app icon); the CTA is enlarged with a heavier shadow; the Disconnect button keeps a persistent light-red outline; the primary action is sticky so it never scrolls out of view in long panels; the two-line subtitle moves into a tooltip.
- **Theme & contrast**: dark-mode `--text-muted` contrast raised to AA (~4.8:1); dark-mode `--green` aligned to the icon's medical green (#22c55e, AAA); removed redundant tokens (`--blue-tint`, `--accent-blue`) in favour of `--accent-tint`.
- **Docs**: README no longer recommends WireTunnels; removed the 2.0 "Windows system service" roadmap (that goal is no longer planned).

### 🛠 Internal

- **New tests**: manual override latch, interface ownership, DNS-leak public-list fetch; updated automation-evaluation tests for the new semantics and default fallback.
- **i18n files aligned to 515 keys** (zh / en / ja / ko / zh-TW).

## [1.8.5] - 2026-09-12

### ✨ Added

- **Policy layer**: pure-function analyzers over tunnel snapshots — prefix classification, route severity, DNS and protection checks.
- **Conflict policy**: allow + log on save; block + ConflictWarning on manual connect; block + notify on automation; never rewrites AllowedIPs.
- **Per-tunnel policies** (stored in the `.meta` sidecar): traffic_protect, domains, use_as_default_dns, dns_resolve_path, system_dns, with a new TunnelPolicies UI.
- **Routes data contract**: L3-next-hop-only Gateway (`—` for on-link; MAC and ARP/neighbor entries filtered), canonical Destination, unicast only.
- **Diagnostics**: interface-type label on the automation network board; richer connect/disconnect logs; compact tunnel editor layout.

### 🔧 Changed

- **Removed the global Kill Switch** from Settings / IPC / CLI / helper; related protection is now handled per-tunnel by the policy layer.

## [1.8.0] - 2026-09-09

### ✨ Added

- **Much richer runtime logs** — the GUI logs its version and platform at startup; tunnel connect/disconnect requests and outcomes (failures logged at WARN with the reason), config import (including per-zip success/failure counts), save, delete and rename all have entries; the automation engine logs a per-tunnel decision line (connect, disconnect, or skip with the reason), and the manual-off latch logs whenever it is set or cleared — troubleshooting "why didn't my rule connect" no longer means guessing.
- **On-link gateways in the route table** — link-layer gateways (`link#N`) now render as a localised "on-link" label instead of a kernel abbreviation (the raw value stays available via tooltip).

### 🔧 Changed

- **Automation policy applies immediately** — saving rules or a default state in the automation editor now triggers a re-evaluation right away instead of waiting for the next network event.
- **Category field in logs** — log entries now carry a `category` (tunnel / network / app) for easier filtering.

### 🐛 Fixed

- **AllowedIPs conflict false positives fully fixed** (completing the incomplete 1.7.9 fix):
  - The tunnel's own interface is now recognised **by address** (any scanned interface carrying the tunnel's own Address is skipped), removing the dependency on the helper's status round-trip — the CLI `connect` pre-check and any failed GUI status query no longer count the tunnel's own routes as conflicts.
  - A new CIDR lying **strictly inside an existing wider route** no longer warns: under longest-prefix match the more-specific route always wins, deterministically. Previously the near-default split of a Clash/Mihomo TUN (e.g. `8.0.0.0/5` covering all of `10.0.0.0/8`) flagged every private range as "conflicting". Equal prefixes (two tunnels claiming the same range) and new supersets (full-tunnel over an existing route) are still reported.
- **Tunnels with only a default state were never evaluated** — the engine only iterated tunnels that had rules, so 1.7.9's "default state alone takes effect" did not actually work: a default-connect tunnel without rules never auto-connected. Default states are now evaluated together with rules.
- **Route table display fixes** — macOS abbreviated destinations are expanded to full CIDRs (`2/7` → `2.0.0.0/7`); destination and gateway columns no longer overflow into each other or truncate (ellipsis + full value on hover instead).
- **Endpoint marked as required** — Endpoint now carries the red \* marker like the other required fields.

### 🛠 Internal

- Regression tests for conflict detection (subnet suppression / equal prefixes / new supersets / live-system verification), macOS route expansion tests and automation re-evaluation trigger tests; i18n files aligned at 456 keys.

## [1.7.9] - 2026-09-08

### ✨ New

- **Tray menu shows the version** — the first row of the menu bar menu now reads "WireGuide Plus" followed by the running version, so the active build is obvious at a glance.
- **Required-field markers in the field editor** — required keys such as PrivateKey, Address, PublicKey and AllowedIPs now carry a red \* marker with a localised tooltip on hover.

### 🔧 Changed

- **A Default State now works on its own** — a tunnel with only a Default State and zero rules now **always converges to that state** (previously such a configuration was ignored entirely); tunnels with neither rules nor a Default State are still never touched. Accordingly, `automation default` no longer requires existing rules, and removing the last rule keeps the Default State.
- **Editor layout improvements** — the config editor dialog is larger (860×620 → 900×760); the four script hooks in the scripts editor now sit in two columns (PreUp+PostUp on one row, PreDown+PostDown on another) inside a more compact panel; the field editor's label column is wider so PersistentKeepalive no longer overlaps the input.

### 🐛 Fixes

- **Fixed macOS launch-at-login not working** — launchd does not provide `HOME` in the LaunchAgent environment, so the app was killed moments after spawn because it could not locate its data directories (the plist did fire; the process just exited instantly). Path resolution now falls back to the system account database (getpwuid) instead of environment variables; the LaunchAgent also injects `HOME` explicitly, declares itself an Aqua-session interactive process, and removal now unregisters the job before deleting it.
- **Default-connect tunnels did not auto-connect after login** — a startup automation evaluation is now always posted; while the network is still unidentified (no SSID and no physical-interface addresses) it takes no action, and the decision completes with real conditions once the SSID report or a route event arrives. Autostart connecting still works, and every decision is condition-judged.
- **Fixed AllowedIPs conflict-detection false positives** — a connected tunnel no longer counts **its own interface** as a conflict source (previously every check flagged all of its CIDRs as overlapping themselves); overlap detection now requires strict intersection, so sibling prefixes (e.g. `10.30.30.0/24` and `10.30.35.0/24`) are no longer reported as containment conflicts, and address families (IPv4 vs IPv6) are never compared across.

### 🛠 Internal

- Test scripts and docs updated for the removed "otherwise" condition and the Default State semantics; new regression tests for CIDR overlap and engine-level default-only policies.

## [1.7.8] - 2026-09-08

### ✨ New

- **Automation is now "default state + ordered rules"** — each tunnel owns one priority-ordered rule list: rules are matched top-down and the **first match wins**, with multiple conditions inside a rule combined with AND; when nothing matches the tunnel converges on its **default state** (connect / disconnect). The "otherwise" branch is gone. The default state is picked at the top of the automation editor, rules can be drag-reordered, and the action badge on a rule toggles between connect and disconnect with one click.
- **Convergence on the desired state (Desired State → Reconcile)** — the engine now drives every tunnel toward the state it should be in: a "connect" match connects, a "disconnect" match disconnects, regardless of how the tunnel was brought up. A tunnel with no rules is still never touched.
- **New CLI commands `automation move` and `automation default`** — `wireguideplus ctl automation move <tunnel> <from> <to>` reorders rules, and `wireguideplus ctl automation default <tunnel> <connect|disconnect>` sets the default state.

### 🐛 Fixes

- **Network event storms no longer re-trigger automation repeatedly** — the burst of SSID / route events produced by joining a Wi-Fi network now collapses into a single evaluation: triggers only post into a one-slot mailbox, each evaluation re-samples the freshest network context when it starts, and events arriving during an evaluation leave at most one follow-up pass. Nothing queues up, and no decision is ever made from a stale context.
- **Shutdown race in the automation teardown** — an evaluation request still pending after the app begins shutting down no longer runs, so it can't fight the "disconnect all tunnels" cleanup over the same tunnel.
- **Legacy "otherwise" rules migrate automatically** — when an old config is read, its first valid `none_match` rule becomes the tunnel's default state and every rule after it (fully shadowed by it) is dropped; configs without any "otherwise" rule migrate to a default of disconnected. The migration is idempotent and preserves the previous behaviour.

### 🛠 Internal

- **Reconcile action extracted into a pure function with idempotency tests** — evaluating the same network context twice must not produce a second state-changing action, and a tunnel switched off manually is never auto-reconnected on any path.
- **Config-migration / CLI / GUI write-path consistency tests** — all three paths must land on the same normalised model: no `none_match` left on disk, a valid default state whenever rules exist, and no default state when there are none.
- **Docs updated** — the design document now covers the default state and ordered-rule semantics, event coalescing and lock ordering; the manual test checklist drops the obsolete "otherwise" case and adds event-storm and shutdown-timing checks.

## [1.7.6] - 2026-09-07

### 🐛 Fixes

- **Egress binding panel shows immediately for new tunnels** — with Pin Interface enabled, the binding option in the new-tunnel editor used to appear only after typing a tunnel name (the panel was wrongly gated on the name); it now shows as soon as the dialog opens, and the picked NIC is written after a successful save without affecting tunnel creation.

## [1.7.5] - 2026-09-07

### ✨ New

- **Tunnel script (PreUp / PostUp / PreDown / PostDown) editor** — the tunnel editor now has a script panel: pick an existing script file (any folder), create a blank script (placed in the scripts folder by default, renameable), edit the code in place, or clear a hook in one click; hooks are rewritten as plain text so comments and hand-ordered lines in the conf survive.
- **Dedicated scripts folder and settings export/import** — a new scripts data folder sits next to tunnels and logs; Settings gains "Export settings" (bundles tunnels + scripts + config.json, excluding logs) and "Import settings" for easy migration to a new machine.
- **Field editor view** — the tunnel editor now has conf / fields tabs: the fields tab renders one input per conf key (interface / peer groups), with the AmneziaWG obfuscation parameters shown only while the AmneziaWG switch is on; saving still writes back to the conf text, preserving comments and custom lines.
- **Per-tunnel physical egress binding (Windows / Linux / macOS)** — with Pin Interface enabled, each tunnel can pin its encrypted traffic to a specific physical NIC: socket-level IP_UNICAST_IF binding on Windows, `ip route … dev <iface>` bypass routes on Linux, and `-ifscope` scoped routes on macOS; a failed bind fails the connection instead of falling back to the default route, preventing traffic leaks.
- **NIC-loss handling dialog** — when the bound egress NIC disappears, the tunnel no longer silently falls back: a dialog offers keep the binding and wait, switch to the best available NIC, or open the tunnel editor to pick one manually, and each loss episode is reported only once.
- **AmneziaWG switch confirmation and unified badge** — enabling AmneziaWG support in Settings now requires the same highlight-and-confirm step as Pre/Post Scripts; the tunnel list and detail badges are unified as AmneziaWG ON (purple) / AmneziaWG OFF (red).

### 🐛 Fixes

- **NIC list now shows common names** — the Windows dropdown used to show hardware descriptions (e.g. Realtek…); it now prefers system common names (Ethernet, WLAN, …) with the hardware model as secondary info. Linux classifies devices as Wi-Fi / Ethernet / Cellular and no longer marks every NIC as carrying the default route; macOS reads port names from system network setup.
- **Fields editor failed to open** — the tab switcher referenced undefined variables and threw on click; the declarations are in place and switching now re-parses the current conf text.
- **AmneziaWG badge showed ON on first launch** — badges used to render from a default value before settings loaded; they now render only from loaded settings and are hidden while the switch state is unknown.
- **Pin Interface falsely reported "not supported on this platform"** — toggling the switch with an active tunnel was treated as unsupported and rolled back; active tunnels now keep their current binding (effective on reconnect) and the outcome is only logged.
- **Linux egress binding no longer falls back to the default route** — if the bypass route cannot be installed, the connection fails outright instead of leaking traffic through the default egress.

### 🛠 Internal

- **Dialogs are now draggable and resizable** — the Settings, Automation and tunnel editor dialogs can be moved by their title bar and resized from the corner; the editor dialog opens larger, gained a corner close button, its "conf text" tab was renamed "conf editor", and the fields tab buttons now match the conf tab styling.
- **Field editor groups span the full width** — interface / AmneziaWG / peer groups all fill the editor width so long values are no longer squeezed into half a column.
- **Icon and version resources for local builds** — local builds now generate the resource file the same way CI does, so test executables no longer lack the icon; official releases remain CI-built.

## [1.7.1] - 2026-09-06

### ✨ New

- **Reworked older-version data prompt** — when data left behind by a pre-rename ("wireguide") install is detected, the dialog now lets you open the old or the new config folder to inspect it, move everything into the new config folder, choose never to be reminded again, or dismiss for now and be reminded on the next launch.
- **Name-conflict handling when moving** — if the destination config folder already contains files with the same names, the dialog lists them and offers overwrite and move, open the new folder to inspect its contents, dismiss permanently, or dismiss until the next launch.

### 🐛 Fixes

- **Old data was destroyed when migration was skipped** — the legacy folder used to be cleaned up unconditionally on every migration call, so choosing "remind me later" or having files skipped because of name conflicts silently deleted data that had not been migrated yet, and it could never be detected again. The old folder is now removed only after every file has actually been moved (nothing skipped).

### 🛠 Internal

- **Removed the migration entry from Settings** — older-version files are now detected automatically on first launch only, so there is no need to re-check manually; the settings section, its backend reset call and the underlying state store have been removed.
- **Migration strings completed for all languages** — the new conflict prompt and action buttons are localized in all five languages.

## [1.7.0] - 2026-09-04

### ✨ New

- **Automation live network panel** — shows the current tunnel's hardware interfaces, Wi-Fi SSID, gateway MAC, gateway IP, and subnets, with rule-match counts; virtual adapters are excluded and hardware interfaces are marked in use or not in use.
- **Automation editor interaction improvements** — help and network panels can collapse independently, the whole editor scrolls, and condition drag sorting remains available.

### 🐛 Fixes

- **Unified Automation status semantics** — `match` means a condition matches, `in use` means the first matching rule was selected, and `active` means the tunnel is actually running; otherwise conditions still show as matched when shadowed.
- **Localized settings error feedback** — failures and unsupported-platform messages for Pin Interface, log level, Kill Switch, DNS Protection, and Health Check no longer contain hardcoded Chinese.

### 📝 Documentation

- **Synchronized all five README and CHANGELOG languages** with the live network panel, interface status, editor interaction, and Pin Interface platform support scope.

## [1.6.5] - 2026-09-02

### ✨ New

- **Automation editor: draft edits re-evaluate live, without waiting for the 3 s poll.** Any edit (new rule, reorder, condition switch, typing into a field, weekday toggle) triggers a ~250 ms debounced re-evaluation through the same backend engine the helper uses, so match / in-use badges and the top decision strip update immediately instead of stalling on a stale snapshot until the next 3-second poll cycle.
- **Tighter automation editor layout.** Rule-card padding, inter-rule gaps, condition-row padding, input controls and weekday pills are all reduced; the same visible area now fits roughly 20 % more rules.

### 🐛 Fixes

- **Advanced-setting toggles and log level share a single "IPC-then-persist" policy.** Kill Switch / DNS protection / Pin Interface / Health Check / log level previously used the "write settings optimistically, roll back on error" pattern, which left the wrong value on disk and never surfaced failure feedback. All five now call the helper's live-apply IPC first; only on success do they write the in-memory setting and persist it. Failures snap the control back to the previously persisted value and show a toast with the exact error. The log-level `<select>` follows exactly the same flow.
- **Wg Scripts confirmation dialog now only writes disk after Confirm / Cancel.** Until now, clicking the switch to enable scripts would *immediately* persist `enable_wg_scripts = true` before the user had answered the security prompt. Cancelling the dialog only flipped memory back to false, leaving settings.json with a stale `true` on disk — next launch the switch appeared "on" while no scripts were actually honoured. Persist now happens exclusively from the two dialog buttons.
- **Pin Interface toggle track was a dead click surface.** `.toggle input` used absolute positioning but had no `inset`, so its 0×0 hit surface drifted outside the track/slider visual bounds. When the user clicked the slider body instead of the outer `<label for="…">` text, the click missed, especially on the last setting card in the section. The input now fills the whole `.toggle` container.
- **Automation live-matching strip indicators flickered between opens.** With no session boundary the several refresh entry points (onMount, initial load, 3-second poll, close-paused timer) let stale in-flight responses overwrite the current tunnel's frame on reopen. A single unified refresh entry point now uses a `previewEpoch` session id + `AbortController` as an idempotency key, an `open && !previewTimer` reactive guard rebuilds the poll automatically on every reopen, and close/destroy tear down epoch/controller/timer together.
- **DNS leak test public-dns.info downloads kept timing out mid-body.** The 10-second HTTP client timeout was in the same order of magnitude as the UI-level ctx timeout; on congested links the 4–8 MB `nameservers.json` would very often trigger a transport-level cancel while `json.Decoder` was reading, which looked like a JSON parse failure ("parse JSON: context deadline exceeded"). Client timeout is relaxed to 30 s, the body `LimitReader` is tightened from 16 MB to 4 MB (only the first few hundred reliable entries matter — the rest are worse servers anyway), and the UI's 10 s ctx still aborts first if the user cancels.

### 📝 Docs

- **All five READMEs gain a dedicated "Automation rules" section.** Covers rule semantics (AND inside one rule, OR first-match across rules with disconnect rules evaluated before connect rules, otherwise fallback), all seven condition types with match definitions and real-world use cases, live match indicators, and the CLI `automation` command.

## [1.6.0] - 2026-09-02

### ✨ New

- **Four new automation condition types** — per-tunnel connect/disconnect rules now support: gateway IP (`gateway_ip`), network interface (`interface`, the suggestion list includes currently-disconnected physical adapters), wired network (`ethernet`), and time window (`time`, start/end plus weekdays). Conditions inside one rule are AND; rules are OR'd with first-match-wins priority, disconnect rules evaluated before connect rules — a matching connect rule behind a matched disconnect rule is deprioritized and never executed.
- **Live match indicators in the automation editor** — while editing, each condition shows whether it matches (match) and the currently effective rule is highlighted (in use); a decision strip at the top shows the action that would run. The indicators use the same engine the helper enforces, so the markers always agree with actual behavior.
- **New `automation` CLI command** — inspect per-rule live match details and the resulting decision from the terminal, with readable formatting for all new condition types.

### 🐛 Fixes

- **SSIDs now match exactly** (behavior change) — SSIDs are compared byte-for-byte as full names: case-sensitive, with middle spaces and special characters significant (per the 802.11 definition of an SSID). Previously matching was case-insensitive; the SSID in a rule must now equal the broadcast name exactly, and the editor's live indicators show any mismatch immediately.
- **"On wired network" condition was never saved** — ethernet conditions were silently dropped on save, and the live indicator mapping shifted as a result.
- **Multiple editor indicator fixes** — incomplete draft rules shifted the winning highlight onto the wrong card; a connect rule suppressed by the manual-off latch is no longer marked as "in use"; indicators refresh immediately when the editor opens instead of showing up to 3 seconds of stale data.
- **Windows routing-conflict detection fixed** — route-conflict warnings in the conflict diagnostics were always empty on Windows (`route print` parsing was unreliable), silently disabling overlap warnings in the full-tunnel (0.0.0.0/0) scenario where they matter most; detection now uses the iphlpapi `GetIpForwardTable2` table, consistent with the Diagnostics → Routes view.

### 🛠 Internal

- helper rule-evaluation files renamed to match their actual roles: `wifi_rules.go` → `automation_rules.go`, platform files `wifi_rules_{windows,darwin,linux}.go` → `userdir_{windows,darwin,linux}.go`; physical-interface enumeration split into per-platform `iface_*.go` files.

### 📝 Docs

- README (5 languages): macOS (Apple Silicon) support status upgraded from "experimental" to "fully supported".

## [1.5.3] - 2026-09-02

### 🐛 Fixes

- **Saved window position is now actually restored** — 1.5.2 already saved the window size and position, but the position always reset to screen-centered after a restart: Wails' window creation did not opt into explicit positioning, so every platform defaulted to centering and ignored the saved X/Y. Absolute positioning is now applied only when a real saved position exists, so Windows / macOS / Linux all restore the window exactly where it was.
- **Linux position restore offset** — Linux re-applied the saved coordinates as an offset relative to the current monitor's work area after showing the window, shifting it off its saved spot; the position is now re-applied once in absolute coordinates after the window is shown.

### 🎨 UI polish

- **Smaller window floor** — the minimum window size drops from 920×640 to 720×560 and the detail pane is allowed to shrink with the window (min-width: 0), so small screens / low resolutions can use a narrower window without the layout forcing it wider.

## [1.5.2] - 2026-09-02

### ✨ New

- **Main window position and size are remembered** — the window's geometry is saved when it is closed to the tray, minimised, or the app quits, and restored on the next launch (including a tray restore), so it reopens exactly where you left it.

### 🛠 Internal

- **GitHub Actions upgraded to latest majors** — checkout@v5, setup-go@v6, setup-node@v5, upload/download-artifact@v7, action-gh-release@v3.

## [1.5.1] - 2026-09-02

### 🐛 Fixes

- **Windows updates go back to silent installs** — the interactive wizard from 1.5.0 is gone: after the download you only confirm the one UAC prompt, the new version installs headlessly in place, and the app relaunches.
- **Updates always overwrite the original install location** — the current install directory is passed to the installer, so users who picked a custom folder no longer get a second copy in the default location (Program Files).
- **The "Install updates silently" setting (from 1.5.0) is removed** — update behavior is now consistent on all platforms: silent install + relaunch on Windows, relaunch after a package-manager install on Linux (only the system polkit prompt), and the in-place bundle swap on macOS (a system authorization prompt appears when writing to /Applications).

## [1.5.0] - 2026-09-02

### ✨ New

- **Windows updates switched to the interactive installation wizard** ("Update now" launches the same wizard as a manual install).
- **Added an "Install updates silently" setting.**

### 🐛 Fixes

- **Linux relaunches the app after an update** — deb/rpm package-manager updates now restart the app automatically so the new version loads.

> 1.5.0's interactive installer and silent-update setting were reverted in 1.5.1 in favor of silent updates on all platforms.

## [1.4.1] - 2026-09-02

### 🐛 Fixes

- **Windows relaunches the app after an in-app update** — The app now reopens automatically when the update finishes. Previously the silent installer skipped its finish page (the only place the "run now" checkbox lived), so an upgrade would complete with no window; the installer now detects the updater's `/AUTOSTART` flag and launches the new version with the user's token (not the UAC admin token).

## [1.4.0] - 2026-09-02

In-app updates on macOS (non-Homebrew) now behave exactly like Windows / Linux: the new version is downloaded and installed right inside the app — no browser detour.

### ✨ Features

- **macOS in-place updates** — Non-Homebrew macOS users who click "Update" get the installer (.dmg, with .zip as fallback) downloaded in-app via the mirror / proxy configured under Settings → Updates, verified against SHA256 and the Ed25519 signature, then code-signature-verified (`codesign --verify`) before the bundle is replaced and the app relaunches. The upgrade is applied in place wherever the app runs from — `/Applications`, `~/Applications`, or a scratch folder — preserving the Dock icon and Finder placement. System locations prompt for the macOS password dialog (the same UX as Windows UAC and Linux polkit), and the quarantine xattr is stripped so Gatekeeper doesn't block the fresh copy. Homebrew-installed macOS users still upgrade via `brew upgrade`.
- **Mirror / proxy now covers every platform** — macOS in-app update downloads go through the same mirror (GitHub acceleration) or local proxy configured under Settings → Updates as Windows / Linux. No browser involvement anywhere in the flow.

### 🐛 Bug Fixes

- **macOS menu bar cleanup** — Wails' default menu bar's Help → Learn More navigated the WebView itself to wails.io, leaving no way back to the GUI; it now opens the GitHub project page in the system default browser and the WebView is never touched. The useless File, Edit, View and Window menus are removed (zoom, fullscreen and minimise are already available in the app's UI and on the title bar) — only App and the custom Help remain. Windows / Linux don't show that menu bar and are unaffected.

### 🛠 Internal

- Added `internal/update/installer_darwin.go`: an in-place app-bundle installer for macOS (dmg mount / zip extract → code-signature verification → elevated script doing killall + swap + de-quarantine + relaunch), sharing the download, verification and progress pipeline with the Windows / Linux installers.

## [1.3.7] - 2026-09-01

### 🐛 Bug Fixes

- **Windows in-app updater installer launch failure** — Replaced PowerShell `Start-Process -Verb RunAs` with Windows ShellExecute `runas`, avoiding `exit status 1` caused by PowerShell execution policy/path issues. Also copies the downloaded installer to a persistent directory (`%LOCALAPPDATA%\wireguideplus\updates`) so the temporary file is not deleted before the UAC-confirmed installer starts.
- **Linux in-app updater robustness** — The update asset is also staged to a persistent directory (`$XDG_DATA_HOME/wireguideplus/updates`) before launching, removing the race between asynchronous AppImage startup and temp-file cleanup; extension matching is now case-insensitive and handles `.AppImage`; unknown formats like `.tar.gz` are no longer executed as programs but fail clearly and fall back to the download page; `pkexec` failures now keep their output so a missing polkit agent is easy to diagnose.

## [1.3.6] - 2026-09-01

This release turns migration of pre-rename ("wireguide") data into a **user-visible interactive flow**: on startup the app scans for legacy configs, tunnels and logs, lets you choose what to migrate and how to handle name conflicts, and lets you compare the old and new folders before committing — no more silent overwrites.

### ✨ New Features

- **Legacy data migration dialog** — on startup, automatically detects config.json, history.json, tunnels/*.conf and logs left in the pre-rename "wireguide" directories; the dialog shows counts and name conflicts by category and offers a one-click "Migrate all" that cleans up the old directory and records the state once done.
- **Compare old vs new folders** — open the legacy / current config and log directories directly from the dialog to verify contents before migrating.
- **Migration options** — tick "Overwrite existing files" for name conflicts; logs are not migrated by default and can be opted in.
- **Remind later & never ask again** — "Remind me next launch" just closes the dialog without persisting anything (the next launch re-detects the data); "Don't ask again" persists the choice so the dialog stays hidden, and Settings → Advanced → "legacy data" can re-trigger the scan anytime.

### 🎨 UI Polish

- **Themed scrollbars** — global scrollbars are painted with theme tokens (thin track, rounded thumb), so long lists (tunnels, logs, history) no longer fall back to the stock WebView chrome on Windows.
- **Dialog styles tokenized** — popups (e.g. update notice) use theme variables (`--overlay-bg`, `--bg-card`, `--shadow-md`) instead of hard-coded colors and the hand-written dark-mode media query; consistent across light/dark themes.
- **AWG badge theme consistency** — the AmneziaWG badge in the tunnel list and details uses the `var(--purple)` token instead of hard-coded colors, fitting both themes.

### 🛠 Internal

- Removed the old silent first-launch auto-migration (previously ran inside `GetPaths`), replaced by the explicit `DetectLegacyData` / `MigrateLegacyData` interactive flow; CLI commands no longer auto-migrate — the first GUI launch drives the prompt.

## [1.3.5] - 2026-09-01

This release adds **AmneziaWG (AWG) protocol support** — the obfuscated WireGuard fork that resists DPI. AWG configs are auto-detected from their obfuscation parameters (Jc/Jmin/Jmax/S1-S4/H1-H4), run on the amneziawg-go backend, and are marked with an "AmneziaWG" badge in the UI. Support can be disabled in Settings → Advanced on machines where the AWG backend misbehaves.

### ✨ New Features

- **AmneziaWG (AWG) protocol support** — import and connect AmneziaWG configs; auto-detected from the Jc/Jmin/Jmax/S1-S4/H1-H4 keys, tunnels show an "AmneziaWG" badge in the list and detail views, and status (handshake / traffic) works exactly like WireGuard tunnels.
- **Enable AmneziaWG setting** — Settings → Advanced gains an "Enable AmneziaWG support" switch (on by default); turning it off refuses AWG connects with a clear error instead of failing mid-connect.

### 🛠 Internal

- New amneziawg-go backend wired through the engine abstraction — both protocols share one connect pipeline; AWG status is always served in-process; Windows socket pinning works for both backends.

## [1.3.1] - 2026-09-01

This release fixes Windows in-app updates launching the installer without requesting UAC elevation, and formally records that macOS is verified on real Apple Silicon hardware.

### 🐛 Fixes

- **UAC elevation for the Windows installer** — in-app updates now request an elevated context before launching the installer, matching manual double-click behaviour.

### 🛠 Internal

- **macOS verified on real hardware** — platform support now states that macOS (Apple Silicon) has been verified on real machines.

## [1.3.0] - 2026-09-01

This release rebrands the application as **WireGuide Plus** end-to-end: window title, tray, autostart items, helper log, Homebrew cask, update temp files and nftables table names all use the plus naming, and upgrades now clean up the legacy items left behind by older installs (launch agents, daemon, firewall tables). It also improves the macOS menu-bar icon and route diagnostics.

### ✨ New Features

- **macOS menu-bar icon now uses the app icon** — the tray shows a red-tinted variant of the app icon that stays legible on both light and dark menu bars; it falls back to the monochrome W template when no icon was embedded.
- **Canonical macOS route display** — `netstat -rn` prints compressed network routes (127.0.0.0/8 as "127", 192.168.1.0/24 as "192.168.1"); the diagnostics page now expands them back to canonical dotted-quad + prefix form.

### 🛠 Internals

- **Rebrand to WireGuide Plus** — macOS autostart `com.wireguideplus.gui`, LaunchDaemon and helper log paths, pf anchor `com.apple/wireguideplus`, Linux desktop icon, Windows autostart registry value, wintun adapter name `WireGuidePlus-<hash>`, FWPM session / provider / sublayer names, nftables tables `wireguideplus` / `wireguideplus_dns`, Homebrew cask `wireguideplus` and Caskroom paths, update temp file and conflict-scan socket paths, release-machine key dir `~/.wireguideplus`, test env vars `WIREGUIDEPLUS_RESOURCE_*`, and the macOS authorization prompt all unified.
- **Upgrade cleanup** — upgrades/uninstalls remove the legacy `com.wireguide.gui` LaunchAgent, `com.wireguide.helper` LaunchDaemon and helper, old helper log, the old pf anchor `com.apple/wireguide`, `wireguide.desktop`, the old wintun adapter `WireGuide-<hash>`, old nft tables and the old FWPM provider.
- **Release asset renames** — macOS zip/dmg and Linux deb assets are now named `WireGuidePlus-*`; the NSIS PATH hint and MSIX template executable names follow.
- **Test script sync** — systemd units and test sockets use the `wireguideplus-*` prefix.

## [1.2.5] - 2026-09-01

This release rebuilds the DNS leak test around public-resolver cross-checking: alongside the resolvers from the host's own network configuration, the test now also probes well-known public DNS servers for cross-verification, tags every resolver by its source (Local / VPN / Public), and lets you refresh or customize the public list. A new "Browser test" button opens browserleaks.com for browser-level DNS and WebRTC leak checks. It also fixes Windows connection popups that could freeze, and ships a new app icon.

### ✨ New features

- **Public DNS cross-check** — the test now also probes well-known public resolvers (Google, Cloudflare, OpenDNS, Quad9, Alibaba, DNSPod, 114DNS, Baidu, AdGuard, NextDNS, Comodo, plus common IPv6 addresses) so answers can be cross-verified against traffic leaving the tunnel. A public resolver answering only means it is reachable — not a leak.
- **Refresh from the network** — "Fetch from network" pulls the currently most reliable resolvers from public-dns.info (up to 30, 10-second timeout) and caches the last successful fetch so the list stays usable offline.
- **Custom public resolver list** — add, edit or remove entries (IP or hostname) freely; the list is persisted in settings. Clearing it restores the built-in defaults — public probing always stays on.
- **Resolver source tags** — system resolvers are now tagged by the interface they come from: physical adapters (WLAN / Ethernet) are "Local", tunnel interfaces are "VPN", the rest are "Public". Local resolvers are listed first, with the source interface name (Windows enumerates per-adapter DNS, Linux parses resolvectl output).
- **Browser test** — a new "Browser test" button opens browserleaks.com in your default browser for browser-level DNS and WebRTC leak detection (probe data is sent to the third-party site).

### 🐛 Fixes

- **Windows connection popup freeze** — the popup's message loop was not pinned to the OS thread that created it; after the goroutine migrated threads, click / close / timer messages stopped arriving and the popup looked frozen. The thread is now locked for the popup's lifetime, so it can be dismissed and auto-closes normally.
- **Popup text drawing hardening** — text drawing now uses `UTF16FromString` with error handling, so an invalid UTF-16 string can no longer crash the popup.

### 🛠 Internal

- The CLI `dnsleak` command is enhanced in sync: each resolver row shows a `vpn / local / public` tag and its status, and the customized public list from settings is used.
- Leak detection corrected: only a physical (non-VPN) resolver answering is a leak; VPN resolvers are tagged as VPN; public resolvers answering show "OK" rather than a leak.
- New probe-plan and parsing tests for the DNS leak module; bindings regenerated.
- New app icon across platforms; build tasks simplified.

## [1.1.10] - 2026-08-31

This release fixes the three UI issues reported on 1.1.9 and improves the settings interaction: the DNS leak test page no longer constrains its width and marks the host's own DNS servers; log level filtering is now exact; notification duration and proxy selection save and display correctly again, and custom mirror / local proxy inputs remember the last saved address.

### 🐛 Fixes

- **DNS leak test width** — removed the 640px max-width so the page fills the window like the History and Routes pages.
- **Host DNS marker** — every probed resolver comes from the host's own DNS configuration (manual or DHCP); each row now shows a "System" chip so they are easy to tell apart from VPN-provided DNS.
- **Log level filtering** — clicking DEBUG / INFO / WARN / ERROR now shows only records of that level (previously "level and above", which looked like a no-op whenever a level had no records).
- **Notification duration** — the dropdown now uses the same dynamic option pattern as log retention / history retention / language, so changes persist and are shown when reopening settings.
- **Proxy mode display** — the proxy select no longer sticks on "Direct" after reopening settings (Svelte cannot track which fields a function body reads, so `value={fn()}` was only evaluated once). It now recomputes reactively and shows the saved mirror / manual mode.
- **Proxy address memory** — switching back to "custom mirror" or a local proxy restores the last saved address in the input (e.g. a previously saved mirror prefix); empty history shows a blank input with a hint.

## [1.1.9] - 2026-08-31

This release fixes in-app updates failing right after a successful download: the updater deleted the temp installer before launching it, so Windows reported the file as missing and fell back to the release page.

### 🐛 Fixes

- **In-app update could not install** — `runUpdateNative` removed the downloaded installer with `os.Remove(path)` *before* calling `Install`, while the Windows install path execs that very file (`fork/exec …wireguide-update-*.exe: The system cannot find the file specified`). A 100% download was therefore always followed by a launch failure. The temp file is now released only after the installer has been launched; on Windows the exe is usually locked while the installer runs, so removal may fail — harmless, since %TEMP% is cleaned up by the OS.
- **One manual upgrade required** — the updater on 1.1.7 / 1.1.8 has the same flaw, so upgrading in-app from those versions still hits it. Please install 1.1.9 manually once (Settings → Updates → open the release page); from then on in-app updates work normally.

## [1.1.8] - 2026-08-31

This release aligns the automation editor's guidance with the rule semantics and hardens old-format rule handling: rules run top to bottom with the first match winning, conditions of the same action are OR-ed, and "otherwise" acts as the fallback placed last, usually with the opposite action. Legacy rules that lack a condition type no longer trigger spurious reloads.

### ✨ Improvements

- **Automation semantics guidance** — the editor hint and the "otherwise" row description now spell out the model: "otherwise" fires when no rule above it matched, keep it last as the fallback, and its action is usually the opposite of the rules above (updated in all five languages). The evaluation logic itself is unchanged: ordered first-match, `none_match` matches unconditionally — exactly the behaviour you described.

### 🐛 Fixes

- **Old-format rules no longer trigger spurious reloads** — the disk-vs-local comparison now uses the same type inference as loading (a legacy rule missing `type`, e.g. an old "otherwise", no longer falls back to `network`), so a config change is no longer misread as an external edit forcing an extra reload.

### 🛠 Internal

- Regenerated bindings and verified they match the Go API exactly (no diff).
- Version bumped to **1.1.8**: `VERSION`, `build/config.yml`, `windows/info.json`, `windows/versioninfo.json`, NSIS, MSIX, Linux nfpm all in sync.

## [1.1.7] - 2026-08-31

This release fixes the issues reported on 1.1.6: automation rules no longer go missing, DNS leak detection now reports status and encryption, the route table marks VPN vs. direct routes, log filtering is fixed, and the notification-duration & proxy display issues are resolved. It also adds a connection-history retention setting and a "Run" option after installation.

### 🐛 Fixes

- **Automation rules no longer get lost (including "otherwise")** — the editor no longer misreads rules that lack a condition type as incomplete and drops them; on-disk rules the form can't represent are preserved verbatim, so rules can't vanish just by opening settings.
- **DNS leak detection completes its results** — each DNS server now correctly shows its probe status (VPN / Leak / OK / No reply) and latency, plus an "In use" marker identifying the current egress resolver.
- **DNS encryption fingerprint** — per-resolver transport detection: plaintext UDP/53, DoT (TCP/853 TLS), DoH (TCP/443 candidate); after the test, the UI explains the result and lists leak-prevention steps (use VPN DNS, encrypted DNS, full-tunnel mode, etc.).
- **Route table distinguishes VPN / Direct** — the backend authoritatively flags `is_vpn` by matching active tunnel interfaces, so rows show correct VPN / Direct badges instead of name guessing.
- **Log filtering fixed** — log events now carry the `category` field so category filters actually work; level/category buttons show per-bucket counts so the distribution is visible at a glance.
- **Notification duration setting** — fixed a dropdown that rendered blank under some Svelte versions, hiding the selected duration.
- **Proxy display consistency** — direct mode no longer leaves a stale proxy address behind; proxy mode changes made via CLI now sync into the settings UI live.

### ✨ Improvements

- **Connection-history retention** — Settings → Advanced now offers "Keep history for" (default 7 days, can be disabled); older sessions are pruned automatically (the 200-record hard cap still applies).
- **Run after install** — the Windows installer's finish page offers "Run WireGuide Plus" (checked by default).

### 🛠 Internal

- Version bumped to **1.1.7**: `VERSION`, `build/config.yml`, `windows/info.json`, `windows/versioninfo.json`, NSIS, MSIX, Linux nfpm all in sync.

## [1.1.6] - 2026-08-30

This release upgrades the update mechanism: Windows / Linux can now download and install updates in-app (no longer just jumping to the GitHub page), the update notice offers both "Update Now" and "Open Release Page" buttons with a live download progress bar, and mirror mode now also accelerates asset downloads.

### ✨ Features

- **In-app update (Windows / Linux)** — the update notice gained an "Update Now" button: after download completes, the SHA256 checksum (plus Ed25519 signature in release builds) is verified, then the installer runs and the app exits. Homebrew installs on macOS still go through `brew upgrade`.
- **"Open Release Page" fallback button** — one click opens the matching GitHub Release page in the browser when the download fails, verification fails, or you just want to read the release notes.
- **Live download progress** — the update flow shows downloaded / total bytes and a percentage (based on the asset size reported by the GitHub API, so it stays accurate even with chunked transfers).
- **Mirror mode covers asset downloads** — with a GitHub accelerator mirror configured, asset and checksum downloads are rewritten through the mirror prefix too (previously only the API check used the mirror while binaries still hit GitHub directly).

### 🛠 Internal

- Download/install failures are no longer silent: they are logged and fall back to opening the release page, so a working path to the new version always exists.
- Added unit tests for the progress callback, mirror download rewriting and the `RunUpdate` defensive branches.
- Version bumped to **1.1.6**: `VERSION`, `build/config.yml`, `windows/info.json`, `windows/versioninfo.json`, `windows/wails.exe.manifest`, NSIS, MSIX, Linux nfpm and macOS `Info.plist` all in sync.

## [1.1.5] - 2026-08-30

This release enriches the logging system (update checks, settings audits, categories, retention), fixes a few Settings issues, and brings back opt-in WireGuard scripts.

### ✨ Features

- **Full update-check logging** — manual and scheduled checks now log the endpoint actually queried, the local version, the latest version, `not_modified`, and error/retry details; failures (403, timeouts, …) are tagged with `category=update` so they show up and stay filterable in the Log viewer.
- **Settings-change audit log** — every save records which settings changed (proxy mode, kill switch, …) together with key values; proxy credentials are redacted (`http://***@host`).
- **Log categories & filtering** — `ipc.LogEntry` gained a `category` field (app / update / settings / tunnel / network / system); the Log viewer added a category filter row (All first, selected by default) and shows the category per line and when copying.
- **Log retention (default 7 days)** — logs rotate per day (`wireguideplus-YYYY-MM-DD.log`) and are pruned after a configurable retention period.
- **Opt-in WireGuard scripts (PreUp / PostUp / PreDown / PostDown)** — mirroring wg-quick (`sh -c` on Unix, `cmd.exe /C` on Windows), run inside the helper with a 30 s timeout and output capped at 1000 chars. Off by default (Settings → advanced); enabling shows a prominent security warning since the commands run with full system privileges. PostUp errors do not abort the connection.
- **DNS leak test enrichment** — each resolver now reports probe status (`vpn` / `ok` / `leak` / `timeout`) and latency; Windows DNS discovery now collects both IPv4 and IPv6 resolvers.
- **Open-folder shortcuts** — Settings now has clickable links that open the tunnel config folder and the log storage folder (cross-platform).

### 🐛 Bug Fixes

- **Notification duration could not be saved** — the value no longer resets after leaving and reopening Settings.
- **Settings log-level picker missed "All"** — the dropdown now offers `All` (matching the Log viewer's default) so no record is filtered at the sink level.

### 🛠 Internal

- **Log level "All" honored everywhere** — helper and GUI log handlers parse `all` (`slog.Level(-8)`) so no record is dropped.
- Version bumped to **1.1.5**: `VERSION`, `build/config.yml`, `windows/info.json`, `windows/versioninfo.json`, `windows/wails.exe.manifest`, NSIS, MSIX, Linux nfpm and macOS `Info.plist` all in sync.

## [1.1.3] - 2026-08-30

This release fixes broken Windows auto-update: since the v1.1.0 asset rename, Windows release assets (`wireguideplus-<arch>-installer.exe` / `wireguideplus-<arch>-portable.zip`) carry no OS token in their names, but the update checker required the asset name to carry both an OS token and the architecture. Windows could therefore never match its own assets, and installed clients only saw "update available but no matching asset" without being able to auto-update.

### 🐛 Bug Fixes

- **Fixed Windows auto-update asset matching** — `matchAsset` (`internal/update/checker.go`) now also accepts arch-anchored Windows-native extensions (`.exe` / `.msi` / `.zip`) on Windows without an OS token; macOS / Linux assets still require their own OS token (`darwin` / `linux`), so they can never match a tokenless Windows asset name. Regression tests cover all three Windows architectures matching correctly and the reverse assertions that Linux / macOS must reject tokenless Windows asset names.

### 🛠 Internal

- Version bumped to **1.1.3**: `VERSION`, `build/config.yml`, `windows/info.json`, `windows/versioninfo.json`, `windows/wails.exe.manifest`, NSIS, MSIX, Linux nfpm and macOS `Info.plist` all in sync.

## [1.1.2] - 2026-08-30

This release fixes a Windows file-version mismatch: in the published 1.1.1 installer, the running executable (`wireguideplus-<arch>.exe`) reported its "File version" as **1.1.0.1** instead of **1.1.1.0**.

### 🐛 Bug Fixes

- **Fixed the Windows executable file-version mismatch** — root cause: `goversioninfo v1.7` declares its `FixedFileInfo` struct as `Major/Minor/Patch/Build` (Patch and Build swapped vs. the standard Windows layout), so explicitly writing numeric versions into the JSON produced a swapped binary version (`1.1.1.0` became `1.1.0.1`). `build/windows/versioninfo.json` now pins the `FixedFileInfo` numbers to 0 and feeds only the four-part `StringFileInfo` strings as the single input; goversioninfo derives the binary version from them (layout-independent, always matching). `tools/genverinfo` renders string versions only and `tools/bumpversion` no longer touches the numeric fields. Verified: parsing the `1.1.2.0` strings makes goversioninfo emit `FixedFileInfo.FileVersion (1.1.2.0)`, and both Explorer's Properties page and `FileVersionInfo` show the correct value after install.

### 🛠 Internal

- Version bumped to **1.1.2**: `VERSION`, `build/config.yml`, `windows/info.json`, `windows/versioninfo.json`, `windows/wails.exe.manifest`, NSIS (`wails_tools.nsh` + `project.nsi`), MSIX, Linux nfpm and macOS `Info.plist` all in sync.
- Corrected the NSIS installer/uninstaller descriptions (`project.nsi`) so the installer and uninstaller version info matches the shipped executable.

## [1.1.1] - 2026-08-30

This release fixes an intermittent GUI freeze when clicking "Open Window" on the Windows tray notification bubble under high system load.

### 🐛 Bug Fixes

- **Notification bubble "Open Window" no longer freezes the GUI intermittently** — under heavy CPU contention (e.g. a Windows maintenance process pegging a core) or WebView2 latency, clicking "Open Window" on the tray notification bubble synchronously waited on the UI thread, making the whole GUI appear frozen (the VPN tunnel kept working). `showDock` (`internal/gui/dock_other.go`) now runs asynchronously via `application.InvokeAsync` on the Wails UI thread: the caller returns immediately, window show/focus execute inline on the UI thread, and no cross-thread wait remains; a recover guard also prevents an unexpected panic from breaking the main-thread callback chain.

### 🛠 Internal

- Version bumped to **1.1.1**: `internal/update/checker.go` main version, `build/config.yml`, `windows/info.json` (`1.1.1.0`), `windows/wails.exe.manifest`, NSIS (`wails_tools.nsh`), MSIX, Linux nfpm and `tools/genverinfo` all in sync.

## [1.1.0] - 2026-08-28

This release focuses on distinguishability, proxy robustness and startup automation rules: tray state uses high-contrast glyphs, the proxy has three clearly defined modes with a connectivity test, invalid proxy URLs no longer break update checks, and startup now evaluates automation rules before connecting.

### ✨ Features

- **Tray state glyphs** — connection state in the Windows tray menu now uses plain-text glyphs: `●` solid = connected, `○` hollow = disconnected (Windows tray popups are drawn by GDI and cannot render colored emoji — `🟢` degrades to a grey outline, making old/new states hard to tell apart); the macOS menu bar (native AppKit rendering) keeps colored emoji. Startup/transition states have their own markers.
- **Proxy modes & connectivity test** — Settings → Proxy now offers three unambiguous modes: **Direct** (ignore system/environment proxy entirely), **GitHub mirror** (`mirror`, e.g. `https://ghfast.top` acceleration prefix), **Manual proxy** (`manual`, full http/https/socks5 URL). New **"Test Connection"** button: a round-trip request to the GitHub Releases API before saving, reporting success and latency.
- **Proxy applies immediately** — after saving proxy settings, the next scheduled update check (and manual "Check Now") applies without restarting; on GUI startup the saved proxy is applied directly too, avoiding "one check with a broken config right at launch".

### 🐛 Bug Fixes

- **Invalid proxy URL no longer breaks update checks** — a broken manual proxy in `config.json` (e.g. `proxy_url = "https://"`) was previously consumed directly by `http.ProxyURL`, making every update check fail with `proxyconnect tcp: tls: either ServerName or InsecureSkipVerify must be specified in the tls.Config`. The URL is now validated at startup and on every use (`internal/update/proxy.go`); invalid values log `WARN update: ignoring invalid manual proxy URL` and fall back to a direct connection — checks no longer fail.
- **Fixed the "connect first, then rule-driven disconnect" startup feel** — startup rule evaluation moved to right after the helper starts (log `startup rule re-evaluation`), so each tunnel's target state is decided by the rules first; a `scheduleRuleCheck` fallback was added: within the first 60 s after startup, any RPC-driven manual connect (e.g. restoring the last session) is re-evaluated against the rules after 3 s and corrected, without waiting for the 30 s poll; the triggering source is logged for troubleshooting.
- **Invalid mirror prefixes no longer silently break checks** — the acceleration prefix in `mirror` mode is scheme/host validated too; illegal values fall back to the official API endpoint.

### 🛠 Internal

- Version bumped to **1.1.0**: `internal/update/checker.go` main version, `build/config.yml`, `windows/info.json` (`1.1.0.0`), `windows/wails.exe.manifest`, NSIS, MSIX and Linux nfpm all in sync.
- **Windows version resources standardized** — resources generated by `wails3 generate syso` had language `0x0000` and a zeroed `VS_FIXEDFILEINFO.ProductVersion`, so Windows Explorer / `FileVersionInfo` could not read them (blank version field in the properties page). Switched to `goversioninfo` (config: `build/windows/versioninfo.json`) producing standard `0409/04B0` resources; the `generate:syso` task was updated accordingly; the exe and installer properties now correctly show `1.1.0`.
- **New Windows x86 (32-bit) build** — `task windows:build ARCH=386` produces a 32-bit binary and the `wireguide-x86-installer.exe` installer (NSIS script supports x86, installs to Program Files, bundles the x86 `wintun.dll`).
- **Platform boundaries clarified** — iOS build task and config comments removed; Android / iOS are not supported (no concurrent multi-tunnel, no SSID-based auto-connect); the README explains this; macOS / Linux enhanced editions are pending.
- **System integration enhancements** — new **"Start minimized"** setting (launches directly into the system tray without the main window; Settings → Startup); new **tray connection notification**: the current connection state is shown 10 s after startup, and also 10 s after a network change (Wi-Fi switch, cable unplug, network loss, ...) alters tunnel connection state — the stable, latest state is shown. The bubble has an action menu (open main window / disconnect), can be dismissed manually, or auto-closes after the configured dwell time (default 10 s, adjustable in Settings → Startup → Notification dwell; `internal/gui/notify_windows.go`).
- **Dual-architecture releases** — every build produces both 32-bit (x86) and 64-bit (amd64) binaries and installers (`task windows:build:all`, with automatic wintun.dll architecture refresh); app/installer descriptions unified on "multi-tunnel + automation", cross-platform wording removed.
- **Install experience** — installers default to Program Files (the 32-bit installer auto-selects Program Files (x86)) and the directory can be changed during installation; a Start Menu shortcut (including the "Uninstall WireGuide Plus" entry, icon matching the running app) is created by default and can be unchecked on a "Shortcut options" page; a desktop shortcut is always created (`build/windows/nsis/project.nsi`).
- **Development & release docs** — build/packaging docs moved from the README to the standalone `docs/DEVELOPMENT.md`; the GitHub Release workflow now includes the 32-bit Windows artifact and the CI toolchain (`goversioninfo`); pushing a local `v*` tag builds (Windows x86+amd64, macOS arm64, Linux amd64+arm64), signs and publishes automatically (`docs/release.md`).
- Windows adapter-name matching adjusted (`internal/wifi/known_windows.go`, `detect_windows.go`) for more accurate physical-adapter detection.
- Window title unified to **WireGuide Plus**.
- Update checks deduplicated inside the scheduler to avoid multiple triggers in one round (only one failure logged, with a retry interval).

## [1.0.0] - 2026-08-28

Milestone release: A11y accessibility semantic refactor, Windows network-egress routing logic changes, Wails3 build/icon/permission cleanup, plus a Simplified Chinese UI and tray toggles.

### ✨ Features

- **Simplified Chinese UI (Chinese UI)** — full Simplified Chinese translations across the whole interface, covering all 199 strings: tunnel list, history, tools (DNS leak test / route table), logs, settings, updates, automation editor. The first launch auto-follows the system language (`zh-*` locales detected), or you can switch manually in Settings → General → Language (persisted).
- **Tray toggles** — every tunnel in the system tray is now an independent clickable toggle: check to connect, uncheck to disconnect; the connection emoji (🟢 connected / 🟡 connecting / ○ disconnected) stays next to the label. Manually disconnected tunnels remain exempt from automation rules (manual-off) until reconnected or WireGuide restarts.

#### Frontend A11y accessibility refactor

> Scope: all platforms (Windows/macOS/Linux) Svelte frontend, not just Windows.

- All modal overlays dropped the `role="button"` and `tabindex="0"` from the scrim, returning it to a pure mask so screen readers no longer treat the fullscreen background as an interactive button.
- All dialogs use `tabindex="-1"` and keep the standard `role="dialog" aria-modal="true"`, following WCAG dialog semantics.
- ESC close unified: dialogs that lacked it (import result, history, update notice, automation editor) now mount `<svelte:window on:keydown>` at the component top level (the handler checks dialog state; Svelte does not allow mounting inside `{#if}`); the rest reuse App.svelte's global capture handler — avoiding multi-dialog ESC conflicts without breaking CodeMirror's key capture.
- `Settings.svelte`: `<nav role="tablist">` replaced with a plain `<div>` to silence tab-semantics warnings; the `pane-resizer` splitter keeps `role="separator"` but gains `tabindex="0"` and real keyboard operation (arrow keys resize, Enter/Space reset).
- `frontend/vite.config.js`: the svelte plugin `onwarn` now filters static false positives (`a11y_click_events_have_key_events`, `a11y_no_static_element_interactions`, `a11y_no_noninteractive_tabindex`, `a11y_no_noninteractive_element_interactions`); production build warnings are zeroed, with no logic changes.
- Files touched: `src/App.svelte`, `src/lib/History.svelte`, `src/lib/ConflictWarning.svelte`, `src/lib/TunnelDetail.svelte`, `src/lib/UpdateNotice.svelte`, `src/lib/Settings.svelte`, `src/lib/AutomationEditor.svelte`

#### Windows background helper: network egress routing logic

> Scope: Windows-only Go helper code; other OSes are unaffected.

- At startup the helper captures the primary upstream physical adapter's LUID to record the system's initial default egress physical interface; this LUID is a boot-time snapshot and does not auto-refresh on runtime network switches.
- Fixed the network-interface filtering: TUN/tunnel/loopback virtual adapters are filtered out, only physical adapters are upstream candidates; TUN virtual adapters are no longer bound/locked as if they were physical.
- WireGuard UDP egress is fully delegated to the Windows routing table + per-adapter InterfaceMetric hop counts; the software no longer force-binds a fixed physical adapter.
- Split-tunnel (`full_tunnel=false`) constraint added: the Peer Endpoint IP must be explicitly included in `AllowedIPs`, preventing handshake UDP packets from being route-dropped (`no-handshake`).
- Logging: `network primary upstream interface initial luid` outputs the primary physical adapter LUID for troubleshooting; the log line `tunnel connected` only means the TUN adapter is ready, not that the remote peer handshake succeeded.
- Troubleshooting hints: on Windows prefer `Find-NetRoute -RemoteIPAddress <peer-ip>` to determine the actual egress adapter for a target IP; PowerShell's `Get-NetAdapter.Luid` is a struct and cannot be compared directly to Go's uint64 output.

### 🛠 Build & Project

Mostly Windows build behavior; cross-platform parts are marked.

1. **Wails3 Windows icon build behavior** (Windows only) — `task build` full builds automatically run `wails3 generate icons`, reading `build/appicon.png` and overwriting `windows/icon.ico`; manual edits to `windows/icon.ico` are overwritten by full builds. `windows/icon.ico` is the icon ultimately embedded in the exe; `build/appicon.png` is only the source asset; `task windows:build` debug builds skip icon generation and keep the existing `windows/icon.ico`. The exe / window title bar / taskbar icons reuse the ico resource inside the exe; the system tray icon needs a separate Go `embed` resource.
2. **Windows version info management** (Windows only) — exe file details come from `windows/info.json`; `FileVersion` must be 4-part numeric `major.minor.patch.build`. The UI-displayed version is maintained as a Go constant (`internal/update/checker.go`) and must be kept in sync with `info.json` manually; later, ldflags build-time injection could give a single version source.
3. **Windows UAC / admin privileges** (Windows only) — current architecture: the GUI launches a helper subprocess; the helper operates TUN adapters and modifies routes, which requires admin rights, and elevating the subprocess triggers the UAC prompt — Windows security cannot be fully bypassed silently. Short term: `windows/wails.exe.manifest` adds `requireAdministrator`, moving the UAC prompt to double-click exe launch (still requires user confirmation); long term: refactor the helper into a Windows System Service (LocalSystem, running in the background) with the GUI communicating over IPC as a normal user, eliminating the UAC prompt entirely.

### 🐛 Investigation

Investigation notes, no code changes, for developer reference.

- Symptom: helper logs `tunnel connected`, but the GUI shows `no handshake`.
  - Root-cause: a TUN device being created ≠ the WireGuard encrypted handshake with the remote peer having completed; read the wg kernel `latest handshake` state to judge real connectivity.
  - Split-tunnel pitfall: Peer IP not in `AllowedIPs` → handshake UDP packets route-dropped.
  - Other possibilities: Windows outbound firewall blocking WireGuard UDP, endpoint domain DNS resolution failure.
- A local proxy listening on `0.0.0.0`: proxy process traffic is independent and does not automatically flow into the WireGuard tunnel; traffic direction is decided jointly by the Windows routing table and the tunnel's `AllowedIPs`.

### 📝 Notes

1. **Scope of the changes**
   - Svelte frontend A11y code: **applies on all platforms (Windows / Linux / macOS)** — ESC handling and accessibility semantics affect every desktop platform.
   - Helper network egress routing: **Windows-only Go code changes**; other OSes are unaffected.
   - Build, manifest, ico, info.json, UAC: **Windows only**.
2. The frontend A11y changes are fully decoupled from the helper's background network logic; they do not affect tunnel creation, routing, or automation Wi-Fi rules.
3. The helper's recorded upstream LUID is only a boot-time snapshot; it does not auto-update when switching between Wi-Fi/wired networks.

## [0.5.1] - 2026-08-11

Patch release: the in-app "Update Now" button is now trustworthy on macOS. If you are on 0.5.0 via Homebrew, this is also the first update the button itself should complete cleanly end-to-end.

### Fixed
- **macOS "Update Now" (issue #38)** — the in-app update can no longer report success without actually installing: after `brew upgrade` exits, the installed bundle's version is verified against the release it claimed to install, progress phases ("refreshing" / "installing") are shown in the banner and About panel, and failures surface inline instead of vanishing behind a relaunch. Also survives Homebrew 6's tap-trust gate (`untrusted tap` errors trigger a `brew trust` + one retry) and skips the redundant `brew update` (`HOMEBREW_NO_AUTO_UPDATE=1` — the checker already knows the target version).
- The Homebrew cask itself dropped `auto_updates` (korjwl1/homebrew-tap), so bulk `brew upgrade` no longer skips WireGuide — the root cause of months of silent non-updates.

## [0.5.0] - 2026-08-10

Linux graduates to a supported platform, the CLI learns to start and stop the app, and the Windows helper's IPC surface is locked down to the launching user. Verified on all three OSes before release: a full runtime pass on Windows 11 against a real tunnel (helper IPC, multi-tunnel, kill-switch cycles, CLI lifecycle, tray), the Linux plan in `docs/linux-test-plan.md` on Debian 13 / Raspberry Pi OS ARM64, and the macOS DNS/lifecycle fixes below.

### Added
- **Linux support** — tested and hardened end-to-end on Debian 13 / Raspberry Pi OS ARM64 (Wayland and X11): window decorations restored after tray-restore, gateway/physical-interface detection fingerprints the right network (issue #22), routine RTNETLINK traffic no longer registers as a primary-network change (reconnect decisions compare real default-route snapshots), nftables kill-switch fixes, DEB packaging via nfpm.
- **`wireguide ctl start` / `ctl stop`** — explicit app lifecycle from the CLI. `start` launches the app detached and waits for the helper (long deadline: the macOS admin prompt has no timeout of its own; on macOS it launches its *own* bundle rather than whatever LaunchServices resolves); `stop` quits GUI and helper together and confirms they actually went away. Deliberately the only commands that start anything — `connect`/`status` still refuse rather than boot a VPN stack behind your back.
- **`--json`** on `ctl status` and `ctl list` for scripts and coding agents.
- **CI: 3-OS test matrix** (Linux/macOS/Windows) on every PR; release workflow untouched.

### Security
- **Windows helper pipe scoped to the spawning user (issue #20)** — the named pipe's ACL now grants access to the launching user's SID instead of every interactive user, and each connection's peer SID is verified against it (SYSTEM and a helper spawned without the SID keep working). Verified live on Windows 11 by reading back the pipe's security descriptor.

### Fixed
- **Windows multi-tunnel** — connecting a second tunnel no longer fails on the Wintun adapter name collision; each tunnel gets its own `WireGuide-<id>` adapter, and multi-tunnel status reports per-tunnel interface/duration/traffic instead of zeroed copies.
- **Helper lifetime** — the helper never runs at boot and its lifetime is tied to the GUI: a 60 s startup grace covers a helper whose GUI never attaches (login-autostart with an unanswered UAC prompt no longer leaves an invisible elevated process), and a teardown that leaves no tunnels and no GUI re-arms the shutdown grace window — closing the orphan-helper hole that transient CLI connections opened (a GUI-less `ctl disconnect` of the last tunnel previously left the elevated helper alive until reboot). CLI clients are excluded from connection-lifecycle tracking by design.
- **Kill switch** — rebuilt atomically around every connect/disconnect from actual manager state; a failed connect restores the blockade instead of leaving it half-applied.
- **macOS DNS teardown (issue #34)** — search domains, services added mid-session, and the failed-verify / ForceShutdown paths now all restore DNS.
- **macOS updates (issue #38)** — "Update Now" runs `brew upgrade --greedy` so cask-held updates can't silently no-op.
- **Diagnostics (issue #32)** — ping parsing is locale-agnostic (Korean Windows included), and unreachable hosts report as unreachable instead of a fabricated wall-clock-derived latency.
- **Automation** — rules are validated on save: a malformed CIDR or MAC is rejected with a clear error instead of being written and silently never matching.
- **Idle efficiency** — Wi-Fi polling backs off to 60 s while native change notifications are attached; config-file watching drops from 1 s to 3 s; endpoint-latency logging demoted to debug.

### Removed
- Key generator, CIDR calculator, speed test, mini mode, and the split-tunnel UI stub — dead or abandoned surfaces found in the audit sweep (#35); their bindings and i18n strings went with them.

## [0.4.2] - 2026-07-27

**Urgent fix release for Windows users.** 0.4.1 and earlier shipped with a tray that could permanently lose the main window and an installer that cannot upgrade in place while the app is running. Windows users should update; to get past the installer bug one last time, run `taskkill /F /IM wireguide.exe` from an elevated terminal before launching the 0.4.2 installer. macOS and Linux are unaffected by the tray-window bug (Linux picks up the same Show Window fix), and nothing else changed.

### Fixed
- **Windows tray, issue #30** — left-clicking the tray icon now shows the main window (the platform convention; previously a no-op), and the "Show Window" menu item actually works: it was wired to a macOS-only implementation, so on Windows **a window closed to the tray could never be reopened** — the only recovery was killing the process. The tray menu also showed stale connection state (○ while connected) because menu refills never reached the Win32 popup; the menu now rebuilds through `SetMenu` on every change. macOS behavior is unchanged; Linux gains the same Show Window fix.
- **Windows installer, issue #29** — upgrading by running the installer while WireGuide was running failed with "Error opening file for writing: wireguide.exe" (the GUI and the elevated helper are the same executable, and Windows locks running images; the helper deliberately outlives the GUI, so quitting the tray app wasn't enough). The installer and uninstaller now terminate running instances before touching files. **This fix takes effect when the 0.4.2 installer runs — upgrading *to* 0.4.2 still hits the old installer's bug**, hence the elevated `taskkill` workaround above.

## [0.4.1] - 2026-07-27

### Fixed
- **Automation (GUI), issue #27** — creating or editing rules in the Automation editor was effectively impossible in 0.4.0: the editor's own autosave re-fired the config watcher, and the resulting reload wiped the just-added row before it could be filled in (and could transiently delete a rule being edited). The editor now ignores its own writes (reloading only when the file genuinely changed externally), a blank draft row is no longer autosaved, and a rule that is momentarily incomplete mid-edit keeps its last saved value on disk instead of being deleted. External edits (`wireguide ctl`, another window) still appear live.
- **Automation (GUI)** — per-tunnel rule saves now go through the cross-process-locked settings update instead of a whole-settings overwrite, so a GUI rule edit can no longer clobber a concurrent `wireguide ctl` change to any other setting (and vice versa); condition labels survive the GUI round-trip; a dash- or bare-hex-formatted gateway MAC written by the CLI is no longer treated as a foreign change.
- **Windows (dev):** `go test ./internal/ipc` no longer fails/panics when run unelevated — the tests accept the test binary's own pipe (test builds only; the production SY/BA pipe-owner check is unchanged) (#24).

## [0.4.0] - 2026-07-15

### Added
- **Automation** (issue #12) — per-tunnel `condition → action` rules that connect or disconnect a tunnel based on the network you're on. Conditions: Wi-Fi SSID, subnet (CIDR), or the default-gateway MAC (a precise, medium-agnostic network fingerprint that tells apart networks sharing a subnet); action: connect/disconnect. Rules are ordered by priority (drag-to-reorder, first match wins) and evaluated entirely in the helper via a hybrid trigger (macOS route-monitor subscription; 30 s poll on Windows/Linux). Replaces the legacy per-tunnel Wi-Fi auto-connect / trusted-SSID UI (migrated automatically). Editable in the GUI or via the CLI.
- **Command-line interface** `wireguide ctl` (issue #10) — a third IPC client alongside the GUI (Tailscale-style): `status`, `list`, `connect`, `disconnect`, `import`, `rename`, `delete`, and `automation add/rm/rules` + a read-only decision preview. No per-command sudo, cross-platform, shares the GUI's tunnel store.
- Tunnel-list **sorting** (name / last used / date added, active-on-top) and **compact mode** (issue #16, #17); **drag-resizable** tunnel-list column.

### Fixed
- **update:** the Ed25519 signature is now bound to the hash actually installed (a repo-write attacker could previously pass both checks by swapping SHA256SUMS between check and download); `Install` also enforces `SignatureVerified` in signed-update builds.
- **Windows:** `findInterfaceMTU` buffer overflow + wrong `NlMtu` offset (undefined behaviour on every no-MTU connect; auto-MTU always fell back).
- **Linux:** split-tunnel routes were deleted from the wrong table on the default `Table=auto` path (route leak); DNS search-domain injection; nft kill-switch endpoint-port validation and `oifname` consistency.
- **macOS:** `route -n monitor` subprocess is now supervised (was a silent zombie + stuck monitor on unexpected exit); the tray menu-bar icon uses native click-to-open (fixed the "does nothing on macOS 26" report, issue #18) and follows the menu bar's actual appearance; the connect/Disconnect-race no longer holds `Manager.mu` across slow teardown.
- **storage:** reject case-collisions and Windows reserved names; fsync the parent directory after atomic writes; latency-probe target validation; meta-sidecar lost-update race.
- **Automation (code review, issue #12):** `else`/none_match now matches at its own position so drag-to-reorder priority is uniform (was always held to the end); malformed conditions and unknown actions now fail closed (rule skipped) instead of an unknown action defaulting to connect; a rule-driven connect now runs the same DNS-protection + kill-switch folding as a manual connect (headless automation could previously connect with no protection, or fail entirely under an already-on kill switch), and a rule-driven disconnect strips the tunnel from the kill-switch filter set; macOS no longer overwrites the GUI-reported SSID with an empty root-helper poll (which silently broke SSID rules); Windows gateway-MAC resolves the physical underlay gateway (excluding the WireGuard adapter) so a full tunnel no longer blanks the fingerprint and flaps `mac:` rules; tunnel rename/delete now carry/drop the tunnel's automation rules instead of orphaning them; the rule editor no longer races a debounced save against a tunnel switch. *(Windows gateway change compiles but is unverified on a Windows build.)*
- **config.json:** cross-process read-modify-write is now atomic (file lock) so a `wireguide ctl` edit and a GUI edit can't clobber each other.
- **CLI (issue #10):** `import`/automation edits work on a fresh install (dirs created); `set` exits nonzero when the helper is running but the live apply fails; `delete` refuses to remove a still-connected tunnel whose disconnect failed; `install-skills` writes agent files atomically. The NSIS installer PATH edit no longer interpolates the install path into a PowerShell command (injection), and the macOS cask + Windows installer put `wireguide` on `PATH`.
- **list:** date-added sort now uses a stamped creation time (survives edits) instead of the `.conf` mtime (issue #17).

### Changed
- Latency probe no longer fabricates a `x.x.x.1` gateway target (issue #15); per-tunnel latency target added.

## [0.3.1] - 2026-05-26

### Added
- **Full-tunnel routing-loop protection (Windows + macOS)** — multi-layer defense against the encrypted-UDP-loops-through-tunnel-adapter class of bug (issue #14).
  - Windows: WFP block at `ALE_AUTH_CONNECT_V{4,6}` + `OUTBOUND_TRANSPORT_V{4,6}` layers, iphlpapi-based `/32` bypass host route with `InitializeIpForwardEntry`, `IP_UNICAST_IF` UDP socket binding with `NotifyRouteChange2`-pushed re-pin monitor, runaway-TX watchdog with sustained-asymmetry trip.
  - macOS: `/32` bypass installed before `/1` split routes with fail-fast preflight on missing default gateway, 5 s underlay-detection retry, blackhole fallback on gateway loss inside `reapply` to keep the loop class contained when the upstream gateway briefly disappears, runaway-TX watchdog via `netstat -ibnI`.
- **SignPath Foundation code signing** — CI hooks for SignPath OSS signing of the Windows installer; gated on the foundation's onboarding approval. Releases ship unsigned until then.

### Fixed
- Helper now exits within ~20 s of the GUI dying (was ~70 s) — IPC read deadline trimmed to 10 s now that the GUI's 5 s health-monitor ping cadence is the canonical liveness signal.
- macOS: `RestoreDNS` no longer fires a noisy `netsh`-equivalent against an adapter that's already been detached from the IP stack during disconnect.
- macOS: `getDefaultInterface()` now parses the `netstat -nr` header dynamically; previously the "first lowercase field" heuristic could misidentify `awdl0` (AirDrop) as the default interface on some machines.
- Windows: UAPI listener "may not work" warning downgraded to DEBUG on Windows — the named-pipe bind is expected to fail because the helper runs as an elevated user rather than as `LocalSystem`; status queries route through the in-process `Engine.IpcGet` regardless.

### Changed
- CI release notes generated by `git-cliff` (fuller diffs than the previous auto-generated body).
- CI: explicit NSIS install on Windows runners (the default Windows-latest image no longer carries `makensis` on PATH).
- CI: `Get-FileHash` / `Expand-Archive` in the wintun vendoring step replaced with direct .NET APIs to avoid PowerShell version skew on the runner.
- README: `Install` section moved above `Features`, code-signing dev-process notes trimmed to user-facing status only.

## [0.3.0] - 2026-05-25

### Added
- **Windows kill switch via WFP** — Windows Filtering Platform-based kill switch that survives helper restarts; complements the existing macOS `pf` and Linux `nftables` implementations.
- **Periodic auto-update scheduler** — background check for new releases on a configurable cadence (default 24 h with focus-opportunistic refresh), separate from the existing manual "Check for updates" path.
- **CI release pipeline** — automated darwin (arm64) + Windows (amd64/arm64) builds on tag push, with SHA256SUMS, Ed25519 signature, and `homebrew-tap` cask auto-bump.

### Fixed
- macOS kill switch: `pf` anchor renamed from `com.apple.wireguide` (dot) to `com.apple/wireguide` (slash) so it actually matches the `anchor "com.apple/*"` wildcard in the system `/etc/pf.conf` — previously the rules loaded without ever being evaluated.
- macOS kill switch can now be toggled on without an active tunnel (base block-all set installs cleanly; per-tunnel permits are folded in on subsequent connects).
- Windows disconnect: lingering wintun adapter "defanged" (DNS cleared, metric bumped) before `engine.Close`, so the brief window where Windows still treats the dying adapter as a viable metric-1 path doesn't dump every DNS query onto its dead `8.8.8.8` binding.
- Windows disconnect: dead 12 s DNS-restore call removed; `netsh` output now decoded as the OEM code page so Korean / non-English Windows installs no longer mis-parse error messages.
- Windows: UAPI bypass (status queries served by in-process `Engine.IpcGet` rather than the named pipe that the elevated helper can't bind under the kernel's owner-SID requirement).
- Windows: suicide-reconnect / orphaned `conhost` / dangling route fixes from the WFP kill-switch rework.
- DNS protection regression introduced during the periodic-update-scheduler refactor.
- Numerous race conditions, leak fixes, and audit findings from the cross-platform hardening pass.

### Changed
- Tray and taskbar icons: rounded silhouette via custom genicon (matches the macOS dock icon's visual weight).
- Sidebar dividers, tool pages, and drop affordance polished.
- Settings: maintainer credit added in footer; helper SIGTRAP fix.
- Rebrand: WireGuide red accent + Material-style flat buttons.

## [0.2.0] - 2026-05-05

### Added
- **Wi-Fi auto-connect rules** — per-tunnel SSID-based auto-connect/disconnect; rules fire in the helper so they work even when the GUI is quit
- **Trusted SSID support** — designated SSIDs auto-disconnect all VPN tunnels (home/office network detection)
- **macOS 14+ Location Services integration** — CoreWLAN CGo replaces `networksetup` for SSID detection; app now appears in System Settings → Location Services
- **GUI→Helper SSID forwarding** — on macOS 14+ the helper (root LaunchDaemon) cannot read SSID itself; the GUI polls via CoreWLAN and forwards changes over IPC so auto-connect rules fire correctly
- **Ed25519 signature verification** — auto-update downloads verified against a Ed25519 signature over SHA256SUMS; embedded public key prevents tampered binaries from being installed

### Fixed
- Wi-Fi auto-connect status not updating in GUI/tray after rule fires (`ActiveTunnels` now populated in all status broadcasts)
- `autoConnectedBy` accessed under wrong mutex in `handleRename` (race condition; changed to `wifiMu`)
- Lock ordering violation between `handleRename` and `handleSSIDChange` that could cause deadlock
- Kill switch and DNS protection handlers using `Status().State` instead of `IsConnected()` (broke in multi-tunnel setups where the primary was not the connected tunnel)
- `handleReportSSID` panic on nil `wifiMon` (non-darwin builds and pre-init race)
- `sleep_darwin.go` unsafe.Pointer misuse flagged by `go vet`; replaced with `runtime/cgo.Handle`
- Duplicate SSID appearing in Wi-Fi rules dropdown when current SSID matched a saved rule

### Changed
- Auto-connect logic moved to helper process (was frontend-side) so rules fire independently of GUI lifecycle
- `postConnectRefresh` refactored: `refreshTunnels`+`refreshStatus` kept for manual connect UX; auto-connect path calls only `applyFirewallSettings` (event stream handles status update)
- Dead backward-compat fallback in `subscribeToEvents` removed (active_tunnels now always populated)

## [0.1.9] - 2026-05-05

### Changed
- Removed Wi-Fi rules master toggle; trusted SSIDs are always active when configured

### Fixed
- Various regressions, lifecycle, and performance issues from audit rounds (Round 2, Round 3)
- 30+ fixes from full-codebase review (null guards, lock safety, error propagation)

## [0.1.8] - 2026-04-13

### Changed
- Sidebar navigation: removed Tools tab bar, DNS Leak Test and Route Table are now direct sidebar sub-items
- Settings modal: fixed size regardless of active tab (no more resize when switching to Advanced)
- Settings sidebar active state: tint highlight instead of solid blue (macOS HIG)
- Dropdown controls: custom styled per macOS HIG (28px height, 6px radius, theme-aware chevron)

### Improved
- Route table: sticky column header, legend pinned to bottom, table fills remaining space with scroll
- DNS Leak Test and Route Table now call real backend (previously stub implementations)
- macOS HIG design tokens: added `--border-strong` for input control borders

### Removed
- Network Diagnostics (Ping) tool — not meaningfully useful as a standalone feature
- Unused i18n keys for removed Diagnostics feature

## [0.1.7] - 2026-04-09

### Added
- Multiple simultaneous tunnel support
- Per-tunnel NetworkManager (independent routes, DNS, route monitor per tunnel)
- Per-tunnel health check and reconnection
- Full-tunnel conflict detection (reject two 0.0.0.0/0 configs)
- DNS union across all active tunnels
- No-handshake warning: orange dot in tunnel list, ◐ in tray menu
- Tray menu shows per-tunnel connection + handshake status
- Architecture & design documentation (docs/DESIGN.md)

### Fixed
- Disconnect one tunnel no longer breaks other active tunnels
- Conflict detection: macOS netstat abbreviated CIDRs now parsed correctly
- GUI not reflecting connection state when tunnel connected via system tray
- Bypass route race conditions (lock safety, error propagation)
- Tray icon padding: trimmed transparent pixels for tighter menu bar fit
- Tunnel list unnecessary re-renders on every status tick
- README streamlined: removed defensive tone, screenshots moved to top

### Changed
- Pin Interface toggle added (Settings > Advanced) for dual-network stability
- Bypass routes pinned to upstream interface with -ifscope when enabled

## [0.1.6] - 2026-04-08

### Added
- Settings redesign: split layout with sidebar (General / Advanced / About)
- About tab: app icon, version, GitHub/Issues/License links, update status
- Update popup: modal with release notes ("What's New") and "Skip This Version"
- Helper auto-upgrade: detects version mismatch and reinstalls on app update
- Helper install retry dialog with Quit/Retry options on cancel
- OpenURL Wails binding (restricted to github.com)
- Tests for IsBrewInstall and OpenURL validation (7 new tests)

### Fixed
- Brew install detection: check Caskroom receipt instead of binary path
- Non-brew update: opens GitHub Releases page instead of broken auto-download
- Brew update: runs `brew update` before `brew upgrade` for third-party taps
- Helper Ping response: separate AppVersion field (fixes IPC protocol validation)
- Update popup double-click guard
- localStorage exception handling for skip version
- Detailed admin prompt explaining why password is needed

### Changed
- README/About description: "native macOS" → "cross-platform"

## [0.1.5] - 2026-04-07

### Added
- Health Check toggle in Settings (default: off, recommended with PersistentKeepalive)

### Changed
- Health Check default changed from on to off (consistent with other WG clients)
- README rewritten: removed aggressive tone, verified claims, acknowledged official app works for many users

## [0.1.4] - 2026-04-07

### Security
- Remove script execution (PreUp/PostUp/PreDown/PostDown) — eliminates local privilege escalation via ApproveScripts RPC
- Fix Windows IPC ACL: allow non-admin GUI to connect to helper pipe
- Harden update integrity: asset size validation + Content-Length check

### Fixed
- Kill switch pf rules: use anchor-only approach instead of modifying main ruleset (fixes Tahoe compatibility)
- Kill switch + DNS protection now toggleable while VPN is connected
- Kill switch reconnect deadlock: suspend/resume firewall rules during reconnect
- Log viewer scroll not working
- Tunnel list scroll overflow

### Added
- Handshake-based health check: detects dead tunnels and triggers reconnect after 180s
- Instant sleep/wake detection via NSWorkspace notification (polling fallback kept)
- Typed tunnel error enums (ErrAlreadyConnected, ErrNetwork, etc.)
- DNS post-write verification
- Crash recovery journal with pre-modification DNS snapshot
- Comprehensive unit tests (102 tests, race-clean)
- CHANGELOG.md
- Info-level logs for kill switch and DNS protection events

## [0.1.3] - 2026-04-07

### Fixed
- "Show Window" not working after closing the window (RegisterHook instead of OnWindowEvent)
- Dock icon hide/show when window is closed/reopened
- App icon showing Wails default (white W) instead of WireGuide red icon
- About/Settings dialog showing wrong version — now fetched dynamically from Go

### Added
- GitHub issue templates (bug report, feature request)
- CONTRIBUTING.md and PR template

## [0.1.2] - 2026-04-07

### Fixed
- Dock icon not hiding when window is closed
- Tunnel list not updating after rename

## [0.1.1] - 2026-04-06

### Fixed
- Daemon socket directory permissions (0700 → 0755)
- LaunchDaemon install flow rewrite (app first-launch, not cask postflight)

### Added
- Version display in Settings

## [0.1.0] - 2026-04-05

### Added
- Initial release
- WireGuard tunnel management (import, create, edit, export .conf files)
- Config editor with CodeMirror 6 syntax highlighting and autocompletion
- System tray with connection status badge
- Kill switch via macOS pf
- DNS protection (force DNS through VPN tunnel only)
- Auto-reconnect with exponential backoff
- Sleep/wake recovery
- Route monitor for gateway changes
- Conflict detection (Tailscale, other WG interfaces)
- Network diagnostics (ping, DNS leak test, route table)
- Auto-update (GitHub Releases + Homebrew)
- Real-time RX/TX speed graph
- i18n (English, Korean, Japanese)
- Dark / Light / System theme
