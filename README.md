# ServiceDeck（服务台）

一个基于 Go、React 和 Wails v3 的本地服务台，用来统一管理中间件进程、数据库、Docker 容器、Windows 服务和本地程序：查看状态、启停、读取日志以及管理默认模板。

## 技术栈

- Go 1.26+（`go.mod` 使用 `go 1.26.0`，Go 1.21+ 会自动切换工具链）
- React 18
- Wails v3（`github.com/wailsapp/wails/v3 v3.1.0`）
- `@wailsio/runtime` 3.1.0
- Vite 3 + pnpm

## 开发环境准备

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
npm install -g pnpm
```

安装后确认 `wails3` 在 PATH 中（默认位于 `%USERPROFILE%\go\bin`）：

```bash
wails3 version
```

## 安装前端依赖

```bash
cd frontend
pnpm install
```

## 本地开发

在项目根目录执行：

```bash
wails3 task dev
```

等价于 `wails3 dev -config ./build/config.yml -port 34115`，会启动 Vite 开发服务器并在变更时重新编译 Go 后端。

## 生产构建

在项目根目录执行：

```bash
wails3 build
```

构建完成后，可执行文件输出到 `build/bin/servicedeck.exe`。前端绑定由构建任务通过 `wails3 generate bindings` 自动生成到 `frontend/bindings/`，也可以手动执行：

```bash
wails3 generate bindings -clean=true
```

## 项目结构

```text
servicedeck/
├─ frontend/                React 前端
│  ├─ bindings/             Wails v3 自动生成的绑定（不要手改）
│  └─ src/
│     ├─ api/               Wails 绑定的调用封装
│     ├─ components/        页面、面板与通用组件
│     ├─ hooks/             窗口模式、主题、轮询等自定义 Hooks
│     ├─ utils/             表单转换、主题色、常量与格式化
│     ├─ App.jsx            应用壳与状态编排
│     └─ main.jsx           入口
├─ internal/
│  ├─ app/                  Wails 服务：CRUD、动作、窗口/托盘、存储、导入
│  ├─ command/              命令执行器与状态探测
│  ├─ domain/               领域模型（ManagedService）、默认模板、纯辅助函数
│  ├─ integration/          Docker、Windows 服务、日志文件集成
│  └─ platform/             平台适配（提权、PowerShell、开机自启、窗口位置）
├─ build/                   Wails v3 构建配置
│  ├─ config.yml            应用元数据与 dev 模式配置
│  ├─ Taskfile.yml          公共任务（绑定生成、前端构建等）
│  └─ windows/              Windows 构建任务、清单与图标
├─ Taskfile.yml             项目任务入口
├─ main.go                  应用入口（application.New、主/悬浮窗、托盘挂载）
├─ go.mod / go.sum          Go 模块定义（module servicedeck）
└─ README.md
```

构建配置说明：

- `wails3 build` / `wails3 task build`：生产构建（`-tags production`）。
- `wails3 build DEV=true`：开发构建（供 `wails3 dev` 使用）。
- 应用前端静态资源通过 `//go:embed all:frontend/dist` 打包进可执行文件。

## 窗口模型

Wails v3 支持单进程多窗口，应用只运行一个进程，同时创建两个窗口：

- **主窗口**：完整管理界面，无系统边框，顶部为自绘标题栏，提供最小化、最大化/还原、缩小到悬浮窗、关闭到托盘四个控制。
- **悬浮窗**：无边框紧凑状态窗口，宽度固定 460px，不强制置顶，使用 Windows 11 原生圆角和窗口阴影。顶部显示应用图标、ServiceDeck 标题和“x 个服务 · y 个环境”副标题，右侧提供最小化到托盘、放大到主窗口、锁定位置和打开设置四个按钮；点击最小化会隐藏悬浮窗并弹出系统通知，提示程序仍在后台运行、点击托盘图标即可恢复。内容分为“运行中的服务”和“开发环境”两个区域；运行中服务区展示服务卡片与运行/CPU/内存信息；开发环境区使用两列环境卡片，卡片内含品牌图标、环境名称和版本标签，1–3 个版本直接显示标签，4 个及以上折叠为版本数量按钮并可在当前窗口内展开版本浮层，默认版本以绿色圆点标识；环境区标题中的安装数量可打开主窗口环境页。高度按运行中服务数量和环境卡片行数自动增长，避免列表内部滚动；超过当前屏幕可用高度时才回退为滚动。

两个窗口共享同一个 Go `App` 服务实例和内存状态，切换窗口只做原生显示/隐藏，不再通过子进程 + 控制文件同步状态。关闭主窗口会隐藏到系统托盘；悬浮窗的放大按钮会恢复主窗口；托盘提供“显示主窗口 / 显示悬浮窗 / 退出程序”。

悬浮窗可以按住任意空白区域拖动；位置会被约束在当前显示器的工作区内，靠近屏幕边缘时自动吸附，并在每次缩小/放大之间保留上一次的位置。锁定位置后不能拖动，但窗口层级和其他按钮不受影响，短按锁定按钮会显示“长按解锁”提示并播放动画，按住约 0.8 秒解锁。点击悬浮窗的最小化按钮后，单击托盘图标可直接恢复悬浮窗，其余情况下单击托盘图标打开主窗口；托盘菜单中的“显示悬浮窗”始终可用。切换到另一块显示器或分辨率发生变化后，悬浮窗会自动回到当前可用工作区。悬浮窗默认用于拖动，按住 Shift 后可拖选其中的文字。主界面中服务名、类型、端口、备注、路径、错误和日志等正文内容可选中复制，按钮、导航、状态胶囊和标题栏等控件与窗口装饰不可选中。服务页的标题、筛选、搜索和视图切换固定在顶部，只有卡片/列表区域滚动。整体界面使用默认的苔石白毛玻璃主题，可在设置中心的「主题配色」中自定义主题主色、页面底色和界面图标颜色，主窗口与悬浮窗共享同一套主题。

## 主题

默认主题为 **苔石白 · Moss Deck**：雾白玻璃、苔石绿强调色、统一的运行/启动/停止/待确认状态色、Windows 系统字体。设置中心的「主题配色」提供 13 套预设（默认仍为苔石白），并支持自定义主题主色、页面底色和界面图标颜色；修改时会实时预览，保存后持久化并同步到主窗口与悬浮窗。其中「冰蓝玻璃」采用冰川蓝底色与科技蓝强调色，并启用完整的玻璃样式：主窗口和悬浮窗使用 Windows 11 Acrylic 原生背景模糊，配合半透明玻璃层、顶部边缘高光、蓝灰色文字、柔和阴影与更大的卡片圆角；其他主题保持原有的经典样式。主题颜色不限制明暗或对比度，由用户自行调整显示效果；全局滚动条使用主题强调色的半透明滑块。运行状态色保持语义固定，服务默认设置优先使用程序自身图标，通用程序图标跟随主题图标颜色，服务卡片中的 Nginx、MySQL、Docker 等品牌图标保留原色。

## 命名

- 产品、模块、可执行文件、数据目录与绑定路径统一使用 `ServiceDeck` / `servicedeck`，仓库目录为 `servicedeck`。
- 领域模型使用 `ManagedService`；所有数据库、容器、服务和普通程序都统一为受管服务。
- 数据文件：可执行文件同目录下的 `servicedeck/service-state.json`。
- 开机自启注册表值：`ServiceDeck`。
- 本地界面偏好：localStorage 键 `servicedeck.basic-settings`、`servicedeck.theme-settings`。

## 当前功能

- 服务新增、编辑、删除
- 44 个主流数据库与中间件模板，按数据库/中间件分组并按常见使用热度排序：Nginx、Docker、通用服务，MySQL/MariaDB/PostgreSQL/SQL Server/Oracle/ClickHouse/TiDB、MongoDB/Redis/Memcached/Cassandra/HBase/Neo4j/InfluxDB、Elasticsearch/OpenSearch/Solr、RabbitMQ/Kafka/RocketMQ/ActiveMQ/Pulsar/NATS、ZooKeeper/etcd/Consul/Nacos、OpenResty/Apache/Caddy/Traefik/HAProxy/Kong/APISIX、Tomcat/Jetty/WildFly/WebLogic/WebSphere、MinIO；模板优先使用真实产品图标，通用图标跟随主题图标颜色
- 服务启动、停止、状态刷新；检查失败显示“待确认”而不是误报已停止
- 服务运行时长、CPU 占比与内存占比（Windows 服务、Docker 容器、普通命令服务）
- 服务概览：运行中、已停止、待确认、平均 CPU 占用与服务内存占用摘要
- 卡片与列表均按实例拆分名称；列表展示运行时长、CPU、内存独立列
- 环境页：从 Windows 注册表、卸载信息、PATH、环境变量与常见安装目录自动检测 Git、Node.js、Python、Java、Go、Rust、.NET、Ruby、PHP、Deno、Bun、Kotlin、Scala、C/C++、R、Dart、Lua、Perl、Elixir、Maven、Gradle 等开发环境，并标记当前 PATH 版本；支持手动添加、编辑和删除环境；只读展示，不修改系统 PATH、JAVA_HOME 等环境变量；悬浮窗以两列环境卡片展示环境并支持查看多版本明细
- 服务卡片 / 列表视图、置顶排序、详情抽屉、按服务带入执行日志
- 「苔石白 · Moss Deck」默认主题、13 套预设配色与冰蓝玻璃 Acrylic 样式
- 日志查看与导出
- 无边框主窗口 / 自绘标题栏 / 悬浮窗模式（悬浮窗不强制置顶）
- 关闭主窗口时隐藏到托盘
- 悬浮窗拖动边界约束、边缘吸附与位置记忆
- Docker 容器、Windows 服务扫描导入；扫描到的 Windows 服务端口按服务进程树读取实际 TCP 监听端口，手动新增的服务始终使用用户填写的端口；扫描到的 Docker Desktop Service（com.docker.service）按 Docker Desktop 管理，启动会拉起 Docker Desktop，状态按 Docker 引擎是否可用判断

## 数据与权限

- 数据文件：可执行文件同目录下的 `servicedeck/service-state.json`。
- 程序以管理员身份启动（开发构建以及 `build/bin/` 下的构建产物会跳过启动时自动提权）。

## 版权与许可

Copyright (c) 2026 soyocan

本项目源码公开，采用 [PolyForm Noncommercial License 1.0.0](LICENSE) 许可：

- 允许个人、科研、教育及非营利组织等以非商业目的使用、修改和分发本项目；
- 禁止将本项目用于商业目的或借此盈利（包括商业产品集成、商业服务、付费分发等），商业使用需另行获得授权；
- 分发或修改后的副本需保留本许可条款及版权声明。

完整条款见 [LICENSE](LICENSE)；第三方图标与依赖的许可见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
