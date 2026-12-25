<div align="center">
  <img src="build/appicon.png" alt="ServiceDeck 图标" width="112" height="112" />
  <h1>ServiceDeck（服务台）</h1>
  <p>为 Windows、macOS 与 Linux 打造的本地服务管理桌面工具。<br />把数据库、中间件、Docker 容器、系统服务和本地程序，收进一个窗口统一管理。</p>

  [![Latest release](https://img.shields.io/github/v/release/TysonCTao/servicedeck?display_name=tag&sort=semver)](https://github.com/TysonCTao/servicedeck/releases)
  [![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-0078D6?logo=linux&logoColor=white)](#运行要求)
  [![License](https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-blue)](LICENSE)
  ![认可linux.do](https://ld.xh.do/ld-badge.svg)
</div>

<p align="center">
  <a href="README.en.md">English</a> | 简体中文
</p>

## 简介

ServiceDeck 是一款轻量的跨平台桌面服务管理工具。它把本机运行的数据库、中间件、Docker 容器、系统服务和普通程序集中到一个界面里：查看状态、启动和停止、了解资源占用、查看日志，以及管理常用模板。

无需账号，也没有云端依赖——配置和服务数据都保存在本机。

本项目积极参与并认可 [LINUX DO 社区](https://linux.do)。

## 界面预览

<table>
  <tr>
    <td colspan="2" align="center"><a href="screenshots/services.webp"><img src="screenshots/services.webp" alt="服务总览界面" width="100%"></a><br><sub>服务总览 · 服务状态、资源占用与快捷操作</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><a href="screenshots/ollama-service.webp"><img src="screenshots/ollama-service.webp" alt="Ollama 服务详情" width="100%"></a><br><sub>Ollama 服务 · 本机纳管与已安装模型备注</sub></td>
    <td width="50%" align="center"><a href="screenshots/servers.webp"><img src="screenshots/servers.webp" alt="服务器管理界面" width="100%"></a><br><sub>服务器 · 本地虚拟服务器与云服务器统一管理</sub></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><a href="screenshots/agents.webp"><img src="screenshots/agents.webp" alt="Agent 环境界面" width="100%"></a><br><sub>Agent 环境 · Claude Code、Codex、Hermes Agent、Qoder CN、Cursor、Antigravity 的版本与专属图标</sub></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><a href="screenshots/environments.webp"><img src="screenshots/environments.webp" alt="开发环境界面" width="100%"></a><br><sub>开发环境 · Git、Node.js、Python、Agent 等工具链的版本检测与手动维护</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><a href="screenshots/logs.webp"><img src="screenshots/logs.webp" alt="执行日志界面" width="100%"></a><br><sub>执行日志 · 本机服务与服务器操作记录</sub></td>
    <td width="50%" align="center"><a href="screenshots/theme-settings.webp"><img src="screenshots/theme-settings.webp" alt="主题设置界面" width="100%"></a><br><sub>主题设置 · 配色预设、玻璃质感与实时预览</sub></td>
  </tr>
</table>

<p align="center">
  <a href="screenshots/compact-overlay.webp"><img src="screenshots/compact-overlay.webp" alt="悬浮窗界面" width="300"></a><br>
  <sub>悬浮窗 · 常驻桌面的轻量服务面板，可切换本机与服务器展示目标</sub>
</p>

## 功能特性

- **统一管理**：支持本地程序、Windows 服务 / systemd unit / launchd agent、Docker 容器与 Ollama，以及 45 个常见模板。
- **状态与启停**：启动、停止、刷新服务状态；状态检查失败时显示“待确认”，不误报为已停止。
- **资源监控**：展示运行时长、CPU 占比和内存占用。
- **日志**：查看服务执行日志，支持自动刷新与导出。
- **开发环境**：自动检测 Git、NVM、Node.js（含 nvm-windows 管理的多个版本）、Agent（Claude Code、Codex、Hermes Agent、Qoder、Cursor、Antigravity 等，各带专属图标）、Python、Java、Go、Rust、.NET 等常见开发环境，展示多版本信息，也支持手动维护。
- **服务发现**：可扫描并导入本机系统服务（Windows 服务、systemd unit、launchd agent）与 Docker 容器，也支持从零新增服务。
- **Ollama 服务**：启动时自动发现并纳管本机 Ollama，也可以通过添加菜单一键导入；支持启动、停止、刷新状态，备注会自动列出已安装模型并在刷新状态时更新。
- **双窗口**：主窗口负责完整管理；悬浮窗常驻桌面，可拖拽、边缘吸附、锁定位置、置顶显示，并记住上次的位置与宽度。
- **主题外观**：内置 13 套配色预设，支持自定义主题主色、页面底色与界面图标颜色；玻璃质感为独立开关，任意配色都可搭配使用。托盘和任务栏图标会跟随主题主色变化。
- **多语言**：界面支持简体中文与英文，可在「设置 › 基础 › 语言」切换，默认跟随系统语言。
- **版本更新**：关于页显示当前版本，可从 GitHub Releases 检查更新；发现新版本后可一键下载、自动替换程序并重启。下载时显示进度条、已下载大小和当前阶段，失败时保留错误提示。也可开启自动检查更新，在启动时及每天检查新版本并提醒。
- **邮件反馈**：关于页新增「邮件反馈」按钮，自动打开系统默认邮箱客户端并预填收件人、版本信息和反馈主题。
- **服务版本**：服务支持版本信息，可在新增、编辑和默认模板中填写；Windows 服务、Docker 容器与 Ollama 导入时会自动识别，并显示在服务卡片、列表和详情中。
- **服务器**：独立的「服务器」标签，分为本地虚拟服务器与云服务器。可扫描 Hyper-V、VirtualBox、VMware Workstation、WSL 中的本地虚拟服务器并开机、关机、重启或打开控制台；可手动添加带 SSH / WinRM 账号的云服务器，查看系统概览，并通过远程连接扫描和管理服务器内的 systemd / Windows 服务、Docker 容器与开发环境。远程日志与远程文件暂不读取。

## 下载

前往 [Releases](https://github.com/TysonCTao/servicedeck/releases) 下载最新版本：

- **Windows**：`ServiceDeck-vX.Y.Z-windows-amd64.zip`（推荐，解压后运行 `servicedeck.exe`）或单文件 `.exe`
- **macOS**：`ServiceDeck-vX.Y.Z-macos-arm64.zip`，解压后把 `ServiceDeck.app` 拖进「应用程序」
- **Linux**：`ServiceDeck-linux-x64.tar.gz`，解压后运行 `servicedeck`

## 运行要求

**Windows**

- Windows 10 / 11 x64
- Microsoft Edge WebView2 Runtime（Windows 11 已自带，Windows 10 通常随 Edge 安装）
- 首次启动需要管理员权限，以便管理 Windows 服务和系统级进程

**macOS**

- macOS 12 或更高版本（Apple Silicon / Intel）
- 当前版本未签名：首次打开请先把 `ServiceDeck.app` 拖进「应用程序」，再通过系统设置 › 隐私与安全性 ›“仍要打开”放行；从“下载”目录直接打开会以只读方式运行，自更新将无法替换应用

**Linux**

- 带 systemd 的发行版（服务扫描与启停依赖 systemd）
- GTK3 与 WebKitGTK 4.1 运行库（Ubuntu 24.04+、Fedora 39+ 等已自带）
- 用户级服务无需 root；系统级服务由 polkit 弹出授权

运行程序无需额外安装 Go、Node.js 或数据库等环境。

## 快速开始

1. 下载并解压（或直接打开单文件版）。
2. 首次启动时允许管理员权限请求。
3. 在「服务」页点击右上角的添加按钮，选择“新增服务”“扫描系统服务”“Docker 容器”或“Ollama 服务”。
4. 在服务卡片上启动、停止服务，或打开详情查看日志、安装目录和更多信息。
5. 在「环境」页自动检测本机的开发环境，在「设置」中调整主题配色和基础偏好。

## 界面与操作

### 主窗口

- 无边框窗口，提供最小化、最大化/还原、切换到悬浮窗和关闭到托盘。
- 服务支持卡片与列表两种视图，可按状态筛选、搜索、置顶排序。
- 点击服务卡片可打开详情抽屉，查看状态、资源占用、端口、安装目录、日志和最近事件。

### 服务器

- 侧边栏「服务器」与「服务」「环境」相互独立；本机服务与服务器分别管理。
- 本地虚拟服务器支持扫描 Hyper-V、VirtualBox、VMware Workstation 和 WSL，并执行开机、关机、重启、刷新状态与打开控制台。
- 云服务器通过手动添加 SSH / WinRM 账号接入；任何能通过 SSH / WinRM 访问的服务器或未列出的虚拟化平台都可以使用「云服务器 / 远程服务器」方式添加。
- 服务器详情包含「概览 / 服务 / 环境」三个标签：概览展示系统、资源、IP 与运行时长；服务和环境通过 SSH / WinRM 远程扫描和维护。
- SSH / WinRM 账号按服务器保存，密码或私钥口令加密后写入本地状态文件：Windows 使用 DPAPI，macOS 使用登录钥匙串，Linux 优先使用桌面密钥环（secret-tool），没有密钥环时退化为本机密钥文件加密。第一版不读取远程日志文件，也不提供远程目录浏览。

### 悬浮窗

- 紧凑显示正在运行的服务和开发环境，可切换回主窗口。
- 可拖拽左右边缘调整宽度（360–720px），宽度和位置会被记住。
- 支持拖动、边缘吸附与锁定（锁定后隐藏顶部其余按钮并禁止拖动边缘调宽，仍可拖动窗口位置和多版本环境的版本按钮）；高度随内容自动调整，并限制在当前屏幕可用范围内。
- 点击顶部的固定按钮可将悬浮窗固定在最顶端，再次点击取消置顶。
- 右键悬浮窗会打开与当前主题一致的自定义菜单，可复制选中文字、打开主窗口或设置、切换置顶与锁定、最小化到托盘或退出。
- 可以通过托盘图标重新显示，或在托盘中彻底退出。

### 主题与外观

- 默认主题为“苔石白 · Moss Deck”，内置 13 套预设配色。
- 支持自定义主题主色、页面底色和界面图标颜色，主窗口与悬浮窗实时共享。
- 玻璃质感可单独开关，开启后 Windows 上使用 Windows 11 Acrylic 原生背景模糊与半透明玻璃层次；macOS / Linux 暂不提供原生模糊，窗口保持不透明背景。
- 托盘图标和任务栏图标会按当前主题主色重新着色。

## 数据与隐私

- 配置与服务数据保存在本机数据目录：Windows 为程序目录下的 `servicedeck/service-state.json`（目录不可写时回退到 `%LOCALAPPDATA%\ServiceDeck`），macOS 为 `~/Library/Application Support/ServiceDeck/servicedeck`，Linux 为 `$XDG_DATA_HOME/ServiceDeck/servicedeck`（默认 `~/.local/share`）。
- 所有服务数据都留在本机，不会上传到网络。版本更新检查会访问 GitHub 公网 API，下载更新时会从 GitHub Releases 下载新版本程序；这些网络访问仅在手动检查/更新或开启“自动检查更新”后才会发起。
- 使用「服务器」标签的远程功能时，程序只会连接你配置的 SSH / WinRM 主机。密码或私钥口令通过 Windows DPAPI 加密保存在本机数据文件中；SSH 私钥本身仍保存在你指定的路径，不会被复制。
- 如需彻底移除程序，请先从托盘菜单退出，再删除程序文件及同目录下的 `servicedeck` 数据目录。

## 反馈

遇到问题或有功能建议，欢迎在 [Issues](https://github.com/TysonCTao/servicedeck/issues) 中反馈。

## 许可

Copyright (c) 2026 soyocan

本项目源码公开，采用 [PolyForm Noncommercial License 1.0.0](LICENSE) 许可：

- 允许个人、科研、教育及非营利组织等以非商业目的使用、修改和分发本项目；
- 禁止将本项目用于商业目的或借此盈利（包括商业产品集成、商业服务、付费分发等），商业使用需另行获得授权；
- 分发或修改后的副本需保留本许可条款及版权声明。

完整条款见 [LICENSE](LICENSE)；第三方图标与依赖的许可见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
