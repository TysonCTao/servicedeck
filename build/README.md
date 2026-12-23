# Build Directory

Wails v3 的构建配置与资源目录。

```text
build/
├─ config.yml                    项目元数据与 dev 模式配置
├─ Taskfile.yml                  公共构建任务（绑定生成、前端构建等）
├─ appicon.png                   应用图标源文件（供后续生成图标使用）
├─ windows/
│  ├─ Taskfile.yml               Windows 构建与运行任务
│  ├─ icon.ico                   应用图标（打包进 exe 资源与托盘）
│  ├─ info.json                  exe 版本与厂商信息
│  └─ wails.exe.manifest         Windows 应用清单（DPI 感知等）
└─ bin/                          构建产物（已忽略）
```

- `wails3 task build` / `wails3 build` 会生成 `bin/servicedeck.exe`。
- `build/config.yml` 中的 `info` 字段用于生成 exe 元数据；修改后运行 `wails3 task common:update:build-assets` 或直接重新构建。
- `bin/` 与 `release/` 属于构建产物，不纳入版本控制。
