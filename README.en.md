<div align="center">
  <img src="build/appicon.png" alt="ServiceDeck icon" width="112" height="112" />
  <h1>ServiceDeck</h1>
<p>A lightweight local service manager for Windows, macOS and Linux.<br />Databases, middleware, Docker containers, system services and local apps, managed from one window.</p>

  [![Latest release](https://img.shields.io/github/v/release/TysonCTao/servicedeck?display_name=tag&sort=semver)](https://github.com/TysonCTao/servicedeck/releases)
  [![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-0078D6?logo=linux&logoColor=white)](#requirements)
  [![License](https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-blue)](LICENSE)
  ![LINUX DO](https://ld.xh.do/ld-badge.svg)

  [简体中文](README.md) | English
</div>

## Overview

ServiceDeck is a lightweight cross-platform desktop tool for the services running on your machine. It brings local databases, middleware, Docker containers, system services and plain programs into a single window: check status, start and stop them, watch resource usage, read logs and manage templates.

No account and no cloud dependency — configuration and service data stay on your machine.

The project participates in and supports the [LINUX DO community](https://linux.do).

## Screenshots

<table>
  <tr>
    <td colspan="2" align="center"><a href="screenshots/en/services.webp"><img src="screenshots/en/services.webp" alt="Service overview" width="100%"></a><br><sub>Services · status, resource usage and quick actions</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><a href="screenshots/en/ollama-service.webp"><img src="screenshots/en/ollama-service.webp" alt="Ollama service detail" width="100%"></a><br><sub>Ollama · local service with installed-model notes</sub></td>
    <td width="50%" align="center"><a href="screenshots/en/servers.webp"><img src="screenshots/en/servers.webp" alt="Server management" width="100%"></a><br><sub>Servers · local virtual machines and cloud servers together</sub></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><a href="screenshots/en/agents.webp"><img src="screenshots/en/agents.webp" alt="Agent environments" width="100%"></a><br><sub>Agent environments · versions and icons for Claude Code, Codex, Hermes Agent, Qoder CN, Cursor and Antigravity</sub></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><a href="screenshots/en/environments.webp"><img src="screenshots/en/environments.webp" alt="Development environments" width="100%"></a><br><sub>Environments · detected toolchains such as Git, Node.js, Python and AI agents, with manual entries</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><a href="screenshots/en/logs.webp"><img src="screenshots/en/logs.webp" alt="Execution log" width="100%"></a><br><sub>Execution log · local and remote operations</sub></td>
    <td width="50%" align="center"><a href="screenshots/en/theme-settings.webp"><img src="screenshots/en/theme-settings.webp" alt="Theme settings" width="100%"></a><br><sub>Themes · colour presets, glass effect and live preview</sub></td>
  </tr>
</table>

<p align="center">
  <a href="screenshots/en/compact-overlay.webp"><img src="screenshots/en/compact-overlay.webp" alt="Compact overlay" width="300"></a><br>
  <sub>Compact overlay · a small always-available panel for the desktop, switching between this machine and a server</sub>
</p>

## Features

- **Unified management**: local programs, Windows services / systemd units / launchd agents, Docker containers and Ollama, plus 45 common templates.
- **Status and control**: start, stop and refresh a service; a failed probe shows “Needs review” instead of a false “stopped”.
- **Resource usage**: uptime, CPU share and memory usage.
- **Logs**: execution logs with auto refresh and export.
- **Development environments**: detects Git, NVM, Node.js (including versions managed by nvm-windows), AI agents (Claude Code, Codex, Hermes Agent, Qoder, Cursor, Antigravity and more, each with its own icon), Python, Java, Go, Rust, .NET and other common toolchains; shows every detected version and supports manual entries.
- **Service discovery**: scan and import local system services (Windows services, systemd units, launchd agents) and Docker containers, or add a service from scratch.
- **Ollama**: discovered and managed at startup, or imported from the add menu; start, stop and refresh, with notes that list installed models and update on refresh.
- **Two windows**: the main window for full management; a compact overlay that stays on the desktop, supports dragging, edge snapping, position locking and always-on-top, and remembers its position and width.
- **Themes**: 13 colour presets plus custom accent, page background and icon colours; the glass effect is an independent switch that pairs with any preset. Tray and taskbar icons follow the accent colour.
- **Multi-language**: Simplified Chinese and English, switchable in Settings › Basic › Language, following the system language by default.
- **Updates**: the About page shows the current version and checks GitHub Releases; a new release can be downloaded, installed and restarted in one step, with a progress bar, downloaded size and current stage. Errors stay visible on the About page, and an automatic check can run at startup and daily.
- **Mail feedback**: the About page has an Email feedback button that opens the default mail client with the recipient, version and subject prefilled.
- **Service versions**: recorded when creating or editing a service and in templates; inferred for Windows services, Docker containers and Ollama, and shown on cards, list rows and the detail drawer.
- **Servers**: a dedicated Servers tab split into local virtual machines and cloud servers. Local virtual machines can be scanned from Hyper-V, VirtualBox, VMware Workstation and WSL and started, stopped, restarted or opened in their console; cloud servers can be added with SSH / WinRM credentials to view a system overview and to scan and manage systemd services, Windows services, Docker containers and development environments over the remote connection. Remote log files and remote file browsing are not read yet.

## Download

Get the latest version from [Releases](https://github.com/TysonCTao/servicedeck/releases):

- **Windows**: `ServiceDeck-vX.Y.Z-windows-amd64.zip` (recommended, extract and run `servicedeck.exe`) or the single-file `.exe`
- **macOS**: `ServiceDeck-vX.Y.Z-macos-arm64.zip`; extract and move `ServiceDeck.app` into Applications
- **Linux**: `ServiceDeck-linux-x64.tar.gz`; extract and run `servicedeck`

## Requirements

**Windows**

- Windows 10 / 11 x64
- Microsoft Edge WebView2 Runtime (included with Windows 11; on Windows 10 it usually ships with Edge)
- Administrator rights on first launch, needed to manage Windows services and system-level processes

**macOS**

- macOS 12 or later (Apple Silicon or Intel)
- The current build is unsigned: move `ServiceDeck.app` into Applications first, then allow it from System Settings › Privacy & Security › “Open Anyway”; launching it from Downloads runs it read-only, which prevents self-updates from replacing the app

**Linux**

- A distribution with systemd (service scanning and control depend on it)
- GTK3 and WebKitGTK 4.1 runtime libraries (Ubuntu 24.04+, Fedora 39+ and newer ship them)
- User services need no root; system services are authorised by polkit

Running the app needs no Go, Node.js or database installation.

## Getting started

1. Download and extract the archive (or open the single-file build).
2. Allow the administrator request on first launch.
3. On the Services page, use the add button in the top right and choose “New service”, “Scan system services”, “Docker containers” or “Ollama”.
4. Start or stop a service from its card, or open the detail drawer for logs, the install directory and more.
5. The Environments page detects local toolchains automatically; Settings holds the theme and basic preferences.

## Using the app

### Main window

- A frameless window with minimise, maximise/restore, switch to the compact overlay and close to tray.
- Services can be shown as cards or as a list, filtered by status, searched and pinned to the top.
- Clicking a service card opens a detail drawer with status, resource usage, ports, install directory, logs and recent events.

### Servers

- The Servers tab sits beside Services and Environments; local services and servers are managed separately.
- Local virtual machines can be scanned from Hyper-V, VirtualBox, VMware Workstation and WSL, then started, stopped, restarted, refreshed and opened in their console.
- Cloud servers are added manually with SSH / WinRM credentials; any host reachable over SSH / WinRM, and any virtualisation platform not listed here, can be added as a cloud / remote server.
- A server detail view has three tabs — Overview, Services and Environments. The overview shows the system, resources, IP addresses and uptime; services and environments are scanned and maintained over SSH / WinRM.
- SSH / WinRM credentials are stored per server, with the password or key passphrase encrypted through Windows DPAPI in the local state file. The first version does not read remote log files or browse remote directories.

### Compact overlay

- Shows running services and development environments in a compact form and switches back to the main window.
- Drag its left or right edge to resize between 360 and 720px; width and position are remembered.
- Supports dragging, edge snapping and locking (while locked, the other header buttons are hidden, edge resizing is blocked, but the window and the multi-version buttons can still be used); the height follows the content and is capped to the available screen area.
- The pin button in the header keeps the overlay always on top; click it again to release.
- Right-clicking the overlay opens a themed menu for copying selected text, opening the main window or settings, toggling always-on-top or locking, minimizing to tray or quitting ServiceDeck.
- Bring it back from the tray icon, or quit the app completely from the tray.

### Themes

- The default theme is “Olive” — 13 presets are included.
- Accent, page background and icon colours are customisable and shared live between the main window and the overlay.
- The glass effect can be toggled separately; on Windows it uses the native Windows 11 Acrylic blur and translucent layers. macOS and Linux have no native blurred backdrop yet, so the window stays opaque there.
- Tray and taskbar icons are recoloured to match the current accent colour.

## Data and privacy

- Configuration and service data live in the per-user data directory: `servicedeck/service-state.json` next to the executable on Windows (falling back to `%LOCALAPPDATA%\ServiceDeck` when that directory is read-only), `~/Library/Application Support/ServiceDeck/servicedeck` on macOS, and `$XDG_DATA_HOME/ServiceDeck/servicedeck` (default `~/.local/share`) on Linux.
- Service data stays on the machine and is never uploaded. Update checks call the public GitHub API and downloads come from GitHub Releases; those requests only happen when you check manually, install an update, or enable automatic checks.
- The remote features of the Servers tab connect only to the SSH / WinRM hosts you configured. Passwords and key passphrases are encrypted before they reach the local data file: DPAPI on Windows, the login keychain on macOS, and on Linux the desktop keyring through secret-tool with a per-user key file as fallback. SSH private keys stay at the path you specified and are never copied.
- To remove the app completely, quit it from the tray menu first, then delete the program files and the `servicedeck` data directory beside them.

## Feedback

Found a problem or have a suggestion? Open an [issue](https://github.com/TysonCTao/servicedeck/issues).

## License

Copyright (c) 2026 soyocan

The source is public under the [PolyForm Noncommercial License 1.0.0](LICENSE):

- personal, research, educational and non-profit use, modification and distribution are allowed;
- commercial use or monetisation of any kind (product integration, paid service, paid distribution and so on) is not allowed without a separate licence;
- distributed or modified copies must keep this licence and the copyright notice.

See [LICENSE](LICENSE) for the full terms, and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for third-party icons and dependencies.
