# WireGuide Plus

**A multi-tunnel WireGuard client with network-aware automation.**

WireGuide Plus is a deeply **fixed and enhanced** fork of the open-source project
[`korjwl1/wireguide`](https://github.com/korjwl1/wireguide). Its two core capabilities:

- **Multi-tunnel concurrency** — multiple WireGuard tunnels establish at the same time
  and run independently without interfering with each other;
- **Conditional auto-connect** — rules based on Wi-Fi SSID, time of day, system startup,
  etc. automatically connect the right tunnel (for example, tunnel A on the office
  Wi-Fi, tunnel B at home).

**English** | [简体中文](README.zh.md) | [繁體中文](README.zh-TW.md) | [한국어](README.ko.md) | [日本語](README.ja.md)

> **Fully supported on Windows 10 / 11 (x64, x86 32-bit and ARM64) and macOS
> (Apple Silicon / arm64)** — macOS has been thoroughly verified on real Apple
> Silicon hardware. Linux (x64, arm64) builds are available as **experimental
> previews** — CI-built but not yet tested on real hardware (see
> [Platform support](#platform-support)). **Android / iOS are not supported.**

## Features

- **Multi-tunnel concurrency** — unlike upstream, which allows only one tunnel at a time,
  this edition runs multiple tunnels in parallel — ideal for reaching an intranet and an
  exit network simultaneously.
- **Conditional auto-connect** — triggers on Wi-Fi SSID / time of day / system startup
  connect or disconnect a tunnel automatically; rules support priority and mutual
  exclusion.
- **Auto-reconnect** — tunnels recover automatically after unexpected drops, with the
  connection state visible in real time.
- **Keep connection while the screen is off, locked, or asleep** — a setting (on by
  default, overridable per tunnel) that keeps a tunnel alive through display-off,
  screen-saver and lock, and reconnects automatically after the machine wakes from sleep.
- **Start on login** — a setting that launches WireGuide Plus after login and connects
  according to your rules (combined with "Start minimized" the window starts tucked away).
- **Start minimized** — a setting that starts the app minimized to the **taskbar** on
  Windows (the taskbar button stays visible, so the main window can always be reopened) or
  to the system tray on macOS/Linux.
- **Tray connection notifications** — 15 seconds after startup (once the elevation prompt
  is settled) an overview bubble lists every tunnel with its live state and auto/manual
  mode, then auto-closes after a configurable dwell time (default 10 s, adjustable in
  Settings). Later, network changes (Wi-Fi switch, cable unplug, network loss, ...) that
  alter tunnel state raise a per-tunnel status bubble — one line per tunnel
  ("🟢 Connected: name" in green, "🔴 Disconnected: name" in red, 🟡 amber while
  connecting) — that floats above your other apps without stealing focus and **stays
  until you act**: dismiss it, open the main window, disconnect, or let a newer event
  replace it. It parks in a corner of the screen's work area — never over your window's
  content — and can be dragged anywhere. All three platforms behave the same (macOS/Linux previously had none).
- **Unified tray behaviour** — a single click (left or right) opens the tray menu; a
  double left-click opens the main window, on every platform. Tray menu entries carry
  🟢 / 🔴 status glyphs on macOS & Linux (the Windows menu is GDI-drawn and can't render
  colour emoji, so it uses ✔ / ✗).
- **Tunnel management** — import / export `.conf`, connection history, quick toggles.
- **AmneziaWG (AWG) tunnels** — import and connect AmneziaWG (obfuscated WireGuard) configs. AWG is auto-detected from the Jc/Jmin/Jmax/S1-S4/H1-H4 obfuscation parameters in the config and each such tunnel shows an "AmneziaWG" badge; support can be switched off under Settings → Advanced.
- **Tunnel editor: field view & script hooks** — alongside the raw conf text, a per-field form (interface / peer groups) edits the config, and the PreUp / PostUp / PreDown / PostDown script hooks can be managed (pick a file, create a blank, edit code, clear). Editing works while the tunnel is connected too: saving disconnects it, applies the change, and reconnects automatically.
- **Per-tunnel physical egress binding** — with Pin Interface enabled, each tunnel's encrypted traffic can be pinned to a specific physical NIC (Windows / Linux / macOS); if the bound NIC disappears, a dialog offers wait / auto-switch / manual pick.
- **Settings export & import** — bundles tunnels together with each tunnel's policy sidecar, scripts and `config.json` (logs excluded) into a single archive for migrating to another machine.
- **Tools tab** — a built-in **DNS Leak Test** checks whether your traffic actually exits through the configured DNS servers, and **Route Visualization** shows the active routing table with per-route VPN / Direct badges, a LAN on-link filter, and Cellular interface labelling.
- **Tunnel policies** — per-tunnel DNS resolution paths, force specific domains through the tunnel, traffic protection, default DNS, and deterministic conflict resolution.
- **Latency probe** — per-tunnel latency probing with multiple targets in parallel; each candidate (public resolvers 8.8.8.8 / 223.5.5.5, the tunnel endpoint, and any custom address or domain) is probed simultaneously and shown with its resolved IP, kind and round-trip time. On split tunnels, custom targets are validated against the tunnel's AllowedIPs coverage before they are saved. Targets are re-probed immediately after saving, and a domain endpoint shows the address it currently resolves to in the tunnel header.

- **Endpoint failover (multi-endpoint)** — a tunnel with several endpoint candidates automatically switches to the fastest reachable one and fails over instantly when the current endpoint goes unreachable. A global master switch (Settings → Advanced) gates it, and each tunnel picks its own switching mode: **off**, **switch on reconnect** (candidates are re-ranked whenever the tunnel connects or disconnects, for any reason) or **dynamic** (the background keeps measuring candidates and moves the tunnel to a materially faster endpoint after a sustained confirmation window). Threshold, margin, sustain window and cooldown are all tunable in Settings → Advanced.
- **Proxy mirrors & public-IP display** — configure GitHub accelerator mirrors for update and metadata fetches, and see your current public IP and geolocation at a glance (Settings → Proxy).

- **Global hotkey** — bind a system-wide shortcut (off by default) that shows, hides or focuses the main window from anywhere; press the combination you want to capture it (Settings → Global Hotkey). macOS and Windows only.
- **GUI module visibility** — under Settings → Interface pick **All visible** (default), **Mini** (a compact window without optional hints and secondary panels; the tunnel management buttons stay) or **Custom** (choose exactly which sidebar, tunnel, automation and proxy panels to show); the controls that drive a tunnel always stay visible.

## Fixes & enhancements over upstream wireguide

### Fixes

1. **Wi-Fi fully supported as the network egress (the most critical fix)** — upstream
   only sends traffic out of the **wired** interface on Windows, so the egress was
   unusable on Wi-Fi. This edition fixes the default-egress-interface selection: on
   Wi-Fi, traffic correctly leaves through the wireless adapter.
2. **GUI theme bug** — fixed broken rendering when switching between dark / light themes.
3. **Standardized Windows version resources** — fixed the blank version info in the exe
   properties page (now generated with `goversioninfo`).
4. **Stability fixes** — deduplicated update-check scheduling, more accurate physical
   adapter detection, and more (see [CHANGELOG](CHANGELOG.md)).

### Enhancements

1. **SSID dropdown** — auto-connect rules can pick from **every Wi-Fi SSID the system has
   saved** via a dropdown instead of typing, avoiding typos.
2. **Update checks through a proxy** — configure an HTTP(S) proxy before checking for
   updates, solving update failures caused by GitHub being unreachable / rate-limited.
3. **Multi-language UI** — 简体中文 / English / 日本語 / 한국어 / 繁體中文.
4. **System integration** — start on login, start minimized (taskbar on Windows / tray on
   macOS & Linux), tray connection notifications (startup overview after 15 s with an
   adjustable dwell time; status-change bubbles stay until handled).
5. **Window title & interaction polish** and more.
6. **AmneziaWG (AWG) protocol support** — a new protocol backend (amneziawg-go) for AmneziaWG tunnels, the obfuscated WireGuard fork that resists DPI. Configs are auto-detected, tunnels are badged in the UI, and an opt-out switch lives in Settings → Advanced.
7. **Rename a connected tunnel** — the edit button next to a connected tunnel's name opens a dialog offering to disconnect the tunnel and rename it in one step.

## Automation rules

Automation is configured **per tunnel** (open any tunnel's `…` menu → `Automation…`). Every tunnel has its own independent set of rules, so "connect A on the office Wi-Fi, disconnect B at the office, connect B at home" all coexist without conflict.

The editor's live network panel describes the **currently selected tunnel's** environment,
one row per category: all detected physical hardware interfaces (with `in use` / `not in use`),
Wi-Fi SSID, gateway MAC, gateway IP, and subnet. It also reports which conditions in this
tunnel match those values. Virtual adapters are excluded. When Wi-Fi is not connected, the
SSID row says `Wi-Fi not connected`. The panel and rule guidance can be collapsed, and the
whole editor scrolls so large rule sets remain usable.

`Pin Interface` is now supported on all desktop platforms: Windows binds the tunnel's UDP
sockets to the chosen NIC via `IP_UNICAST_IF`, Linux installs `ip route … dev <iface>`
bypass routes, and macOS scopes bypass routes with `-ifscope`. Choosing a physical egress
is an operating-system routing policy (not a WireGuard protocol setting), and when the
bound NIC disappears a dialog lets you keep the binding and wait, switch automatically, or
pick the NIC manually.

### Rule logic

- **Rules inside one tunnel form ONE ordered list**, evaluated top-to-bottom —
  **rule position is priority**. Connect and disconnect rules can be freely
  interleaved and drag-reordered across the whole list.
- **First match wins (AND inside a rule)**: every condition on a single rule
  must hold for the rule to fire, and only the **first matching rule** in the
  list executes its action. Rules ranked behind a matched rule are
  "deprioritised" and do not execute, so you never both "disconnect on X SSID"
  AND "connect on X SSID" for the same tunnel.
- **Default State fallback**: when **no rule matches** the current network, the
  tunnel converges to its **Default State** (connected or disconnected — chosen
  at the top of the Automation editor). A tunnel with neither rules nor a
  Default State is never touched by automation; setting only a Default State
  (zero rules) makes the tunnel always converge to it.
- **Unreadable SSID fails closed, then retries**: if a Wi-Fi uplink is up but
  the current SSID cannot be read (data missing — not "SSID does not match"),
  any tunnel whose rules depend on the SSID is held for the round. The Default
  State never overrides a condition the context cannot judge, so a
  `default = connect` tunnel is not brought up on a network the rules meant to
  keep it down. The app notifies you which tunnels are paused and immediately
  re-probes the SSID; evaluation resumes automatically as soon as a fresh
  value arrives. On a **wired-only** machine (no active Wi-Fi interface) an
  empty SSID is a normal fact — SSID conditions simply do not match and the
  Default State applies, with no hold and no notification.
- Rule editing shows **live match indicators**: while the Automation editor is
  open, every condition shows whether it currently matches the live network, the
  first effective rule is highlighted as "in use", and a top bar shows the
  resulting decision for the tunnel. Indicator changes are refreshed immediately
  on every edit (≈ 250 ms debounced IPC to the evaluation engine that actually
  enforces the rules in the background helper, so UI and real behaviour are
  always identical). The same engine is reachable from the command line via
  `wireguideplus automation` — useful for headless checks.

### Manual override

The **Connect** / **Disconnect** buttons in a tunnel's detail view are manual controls. A
manual connect **forces a connect and ignores every automation rule**; a manual disconnect
**forces a disconnect and ignores every automation rule** — until the next automation
decision re-evaluates the network. A latch indicator in the UI shows whether the current
tunnel action came from a manual override or from automation, so you always know what is
really driving the connection.

### Excluding a tunnel from automation

A manual override only lasts until the app restarts. For a tunnel that automation must
**never** drive — typically one that another WireGuard client also controls — turn
**Automation** off in the tunnel's Automation editor. The tunnel keeps its rules and
default state, but the engine will neither connect nor disconnect it.

The same switch is also a one-click **Stop automation** toggle at the top of the tunnel detail view, so you can suppress automation right where you are looking at the tunnel. The global **Prevent system sleep** setting (off by default) keeps the machine awake **while a tunnel is connected** — on Windows, macOS and Linux alike — and releases the override the moment the last tunnel disconnects, so an idle or sleep power policy can't silently drop a tunnel. When another client has already taken a tunnel's address, WireGuide Plus shows a persistent dialog naming the conflicting software and the tunnel's automation status, with exactly two choices — stop that tunnel's automation, or keep trying — and holds that tunnel's auto-connect until you decide. Unresolved conflicts are re-presented at startup and after a helper restart; you decide, it never force-stops the other client.

### One tunnel, one client

Two WireGuard clients cannot run the same tunnel at the same time: the tunnel's `Address`
is claimed by whichever adapter gets there first, and the second client's connect fails at
the assign-address step (Windows reports `The object already exists.` / 对象已存在). If you
also run the official WireGuard client, stop its tunnel service before connecting the same
tunnel here (e.g. `Stop-Service 'WireGuardTunnel$<tunnel-name>'`), or exclude the tunnel
from automation (above). WireGuide Plus detects this, names the conflicting
adapter — in the persistent conflict dialog (above) as well as the helper log —
and retries failed automation connects with a back-off
(30 s → 1 m → 2 m → 5 m) instead of hammering the adapter every poll.

### Condition types

| Condition | What it matches | Use case |
| --- | --- | --- |
| **SSID** | Case-sensitive, byte-exact full match against the Wi-Fi network's SSID name (spaces and special characters all count — per the 802.11 definition). | "On `Office 5 GHz` connect Work-VPN." |
| **Subnet** | Whether the current local IP falls inside a given CIDR (e.g. `192.168.178.0/24`). | Home routers that use a predictable LAN range, not tied to SSID. |
| **Gateway MAC** | The MAC address of the current default gateway (router) — identifies a specific network even when SSIDs or subnets are generic. | "Never auto-connect on the café router." |
| **Gateway IP** | The default gateway IP address of the current physical network. | Detect a specific home / office router when SSIDs are too generic. |
| **Interface** | The name of the network adapter the system is routing through. The dropdown lists **every** network adapter on the machine — Wi-Fi and wired, including currently-disconnected ones — so you can pre-write rules for a laptop dock / USB dongle / Wi-Fi card that isn't active yet. | "Only connect the work VPN when I'm on the docked Ethernet adapter." |
| **Time window** | A day-of-week set + a start/end time range (local clock). | "From Monday to Friday 09:00–18:00 the office tunnel stays up." |

A single rule can combine any of the above: e.g. **SSID = Office AND Time = Mo–Fr 09–18** is one rule with two AND conditions. Each tunnel supports any number of AND rules under both the disconnect and connect groups.

## Platform support

| Platform | Status |
| --- | --- |
| Windows 10 / 11 (x64, x86 32-bit, ARM64) | ✅ Fully supported (multi-tunnel concurrency + SSID auto-connect, incl. AmneziaWG) |
| macOS (Apple Silicon / arm64) | ✅ Fully supported — thoroughly verified on real Apple Silicon hardware |
| Linux (x64, arm64) | 🚧 Experimental — CI-built but not yet tested on real hardware |
| Android / iOS | ❌ **Not supported** (cannot run tunnels concurrently, nor auto-connect different tunnels by Wi-Fi SSID) |

### Why no mobile edition?

The project's core capabilities are **multi-tunnel concurrency** and **rule-based
auto-connect (e.g. by Wi-Fi SSID)**. On Android / iOS the system kernel and permissions
prevent WireGuard implementations from **running multiple tunnels at once** or
**switching tunnels automatically by Wi-Fi SSID** — neither core goal is achievable on
mobile. This project therefore **explicitly does not target mobile devices**; mobile
users should use the official WireGuard app with its On-Demand capability for
single-tunnel needs.

## Download & Install

Every release publishes an **installer** (recommended) and a **portable build** for each
platform — pick your OS below. macOS ships a `.dmg` / `.zip`, Linux a `.deb` / `.tar.gz`,
and Windows the installer / portable described here. All releases also attach an Ed25519-
signed `SHA256SUMS` (with `SHA256SUMS.sig`) that the in-app updater verifies before
applying any update.

### Windows

**Installers (recommended)**

- Windows x64 installer: `wireguideplus-<version>-amd64-installer.exe`
- Windows x86 (32-bit) installer: `wireguideplus-<version>-x86-installer.exe`
- Windows ARM64 installer: `wireguideplus-<version>-arm64-installer.exe`

Installer names embed the release version and the architecture (`wireguideplus-<version>-<arch>-installer.exe`, where `<version>` is the release version, e.g. `2.3.1`, and arch ∈
`x86` / `amd64` / `arm64`), and the executable installed inside carries it too
(`wireguideplus-<arch>.exe` — also visible in the file's Properties → Details). The
64-bit installer installs to `C:\Program Files\WireGuide Plus` by default; the 32-bit
installer to `C:\Program Files (x86)\WireGuide Plus` (`C:\Program Files\WireGuide Plus`
on 32-bit systems). The install directory can be changed during installation. A Start
Menu shortcut (including an "Uninstall WireGuide Plus" entry, default on, optional) and a
desktop shortcut (always created) are registered. Installers bundle everything needed —
no extra files to download.

**Portable build (no installation)**

- `wireguideplus-<version>-amd64-portable.zip` (or `-x86-` / `-arm64-`) — one zip per
  architecture, each already containing the exe **and** the matching driver DLL.
  Download one zip, extract it into a single folder, then run the exe.

The portable binary is **not standalone**: it needs the matching-architecture driver
DLL next to it (used to create WireGuard tunnels), which is why the zip ships the two
files together. The exe loads the DLL by its arch-qualified name
(`wintun-amd64.dll` / `wintun-x86.dll` / `wintun-arm64.dll`) — no rename is ever needed:

| exe inside the zip | matching driver DLL |
| --- | --- |
| `wireguideplus-amd64.exe` (64-bit) | `wintun-amd64.dll` |
| `wireguideplus-x86.exe` (32-bit) | `wintun-x86.dll` |
| `wireguideplus-arm64.exe` (ARM64) | `wintun-arm64.dll` |

The driver DLLs come from `wintun-0.14.1.zip` (see
[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md#42-wintun-driver-dll)). A release attaches neither a
bare exe nor a bare DLL, so there is no pairing to do by hand — the portable zip above,
or the installer, is how you get both files. Without the matching driver DLL, tunnels
cannot be created.



### macOS (Apple Silicon)

Two artifacts per release:

- `WireGuidePlus-<version>-darwin-arm64.dmg` — drag-to-Applications installer.
- `WireGuidePlus-<version>-darwin-arm64.zip` — portable `.app` bundle.

Open the `.dmg`, drag **WireGuide Plus** to `Applications`, then launch it from
Spotlight or Launchpad. The portable `.zip` extracts straight to `wireguideplus.app`
— run it directly.

Notes:

- **Apple Silicon only.** CI builds a single `arm64` artifact; Intel Macs must
  build from source (see [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)).
- **Ad-hoc signed, not notarized.** macOS Gatekeeper flags the `.app` on first launch.
  Right-click → **Open**, or clear the quarantine attribute once:
  ```sh
  xattr -dr com.apple.quarantine /Applications/wireguideplus.app
  ```
- A Homebrew cask ships the arm64 build too — `brew install --cask wireguideplus` pulls
  the same `WireGuidePlus-<version>-darwin-arm64.zip`.
- **Location Services permission (for per-SSID automation).** Per-SSID auto-connect reads the
  current Wi-Fi SSID, which on macOS requires **Location Services** access. Grant it in
  **System Settings → Privacy & Security → Location Services** (enable it, then allow
  WireGuide Plus); without it the SSID condition can't evaluate and SSID-based rules won't fire.

### Linux (experimental)

Two artifacts per architecture (`amd64`, `arm64`):

- `WireGuidePlus-<version>-linux-<arch>.deb` — Debian / Ubuntu installer.
- `WireGuidePlus-<version>-linux-<arch>-portable.tar.gz` — portable binary.

Install the `.deb` with your package manager, e.g.
`sudo apt install ./WireGuidePlus-<version>-linux-amd64.deb`, or extract the portable tarball and
run `./wireguideplus`. The portable build needs the GTK3 / WebKitGTK runtime, which the
`.deb` installs automatically; on a bare system install them first:

```sh
sudo apt-get install -y libgtk-3-0 libwebkit2gtk-4.1-0 libayatana-appindicator3-1
```

> Linux builds are **experimental** — CI-built but not yet tested on real hardware, and
> they require a desktop session (no headless server support).

## Code Signing

Code signing differs by platform. On **Windows**, every published **installer** is
Authenticode-signed (when SignPath signing is enabled), which lets you verify **integrity**
— the binary has not been modified since it was signed, and triggers fewer SmartScreen
warnings on first run. On **macOS**, the `.app` is **ad-hoc signed** (no Apple Developer
signature), so Gatekeeper warns on first launch (see the macOS install notes). On **Linux**,
the `.deb` and portable build are **unsigned**.

A signature proves *who signed the file*, not on its own *how it was built*.
Provenance (which pipeline produced the installer, approval workflow, account
security and reproducibility) is documented separately in
[SIGNING-POLICY.md](SIGNING-POLICY.md), together with the SHA-256 checksums that
ship with every release.

Note: across all platforms, only the Windows installers carry a code-signature; the
macOS `.app` is ad-hoc signed and the Linux artifacts are unsigned, so the Ed25519-signed
`SHA256SUMS` (attached to every release) is the universal integrity check.

> Free code signing provided by [SignPath.io](https://signpath.io), certificate by
> [SignPath Foundation](https://signpath.org).

## Build & Development

Build environment requirements, dev / release build commands (including the x86 +
amd64 + arm64 multi-architecture build), NSIS installer notes, version resources and
the release workflow are documented in [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md). Publishing is as
simple as pushing a version tag — the GitHub Actions pipeline builds, signs and publishes
the release automatically (see [docs/release.md](docs/release.md)).

## Data & Logs

| Platform | Item | Location |
| --- | --- | --- |
| Windows | Settings / history | `%APPDATA%\wireguideplus\` (`config.json`, `history.json`) |
| Windows | Tunnel configs | `%APPDATA%\wireguideplus\tunnels\*.conf` |
| Windows | Tunnel scripts | `%APPDATA%\wireguideplus\scripts\` |
| Windows | Logs | `%APPDATA%\wireguideplus\logs\` |
| macOS | Settings / history | `~/Library/Application Support/wireguideplus/` |
| macOS | Tunnel configs | `~/Library/Application Support/wireguideplus/tunnels/*.conf` |
| macOS | Tunnel scripts | `~/Library/Application Support/wireguideplus/scripts/` |
| macOS | Logs | `~/Library/Logs/wireguideplus/` |
| Linux | Settings / history | `~/.config/wireguideplus/` (`$XDG_CONFIG_HOME/wireguideplus/`) |
| Linux | Tunnel configs | `~/.config/wireguideplus/tunnels/*.conf` |
| Linux | Tunnel scripts | `~/.config/wireguideplus/scripts/` |
| Linux | Logs | `~/.local/share/wireguideplus/` (`$XDG_DATA_HOME/wireguideplus/`) |

The log viewer toolbar and the settings log section both carry an **Open log folder** button that reveals this directory in the system file manager.

## Uninstall

- **Windows** — via **Control Panel → Programs and Features → WireGuide Plus**, or run the
  uninstaller in the install directory.
- **macOS** — drag **WireGuide Plus** from `Applications` to Trash; optionally remove
  `~/Library/Application Support/wireguideplus` and
  `~/Library/Preferences/com.imonior.wireguide-plus.plist`.
- **Linux** — `sudo apt remove wireguideplus` (`.deb`), or delete the portable binary and
  `~/.config/wireguideplus`.

## License

WireGuide Plus is distributed under the **MIT License**. It is a fork of
[`korjwl1/wireguide`](https://github.com/korjwl1/wireguide); that project's original
MIT License declaration is retained in this repository's [`LICENSE`](LICENSE) file, so
the only condition of the MIT License (keep the copyright notice) is satisfied. The
full license text, including both copyright lines, lives in that file at the
repository root — and is also shipped alongside every binary release.

The bundled **Wintun** driver (`wintun-*.dll`) is a prebuilt, signed binary provided
by the Wintun project under its separate **Prebuilt Binaries License**, not under the
MIT License. That license text ships in every binary release as `wintun-LICENSE.txt`
and is also available at
[`third_party/wintun/LICENSE-prebuilt-dll.txt`](third_party/wintun/LICENSE-prebuilt-dll.txt).

## Acknowledgements

- [korjwl1/wireguide](https://github.com/korjwl1/wireguide) — upstream open-source project
- [WireGuard](https://www.wireguard.com/) / [wireguard-go](https://git.zx2c4.com/wireguard-go)
- [Wails](https://wails.io)
