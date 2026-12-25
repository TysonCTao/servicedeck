package i18n

// catalog holds every backend-rendered text keyed by Key and language.
// TestAllKeysTranslated fails when a language is missing or empty.
var catalog = map[Key]map[Lang]string{
	// Tray icon.
	KeyTrayTooltip:  {LangZhCN: "ServiceDeck服务台", LangEnUS: "ServiceDeck"},
	KeyTrayShowMain: {LangZhCN: "显示主窗口", LangEnUS: "Show main window"},
	KeyTrayShowCompact: {
		LangZhCN: "显示悬浮窗",
		LangEnUS: "Show floating window",
	},
	KeyTrayQuit: {LangZhCN: "退出程序", LangEnUS: "Quit"},

	// Desktop notifications.
	KeyNotifyCompactMinimizedTitle: {
		LangZhCN: "ServiceDeck 仍在后台运行",
		LangEnUS: "ServiceDeck is still running",
	},
	KeyNotifyCompactMinimizedBody: {
		LangZhCN: "悬浮窗已隐藏，点击托盘图标即可恢复。",
		LangEnUS: "The floating window is hidden. Click the tray icon to restore it.",
	},
	KeyUpdateAvailableTitle: {
		LangZhCN: "ServiceDeck 有新版本可用",
		LangEnUS: "ServiceDeck update available",
	},
	KeyUpdateAvailableBody: {
		LangZhCN: "发现新版本 %s，当前版本 v%s。点击此通知可直接更新。",
		LangEnUS: "Version %s is available (current v%s). Click this notification to update now.",
	},
	KeyUpdateFailedTitle: {
		LangZhCN: "ServiceDeck 更新失败",
		LangEnUS: "ServiceDeck update failed",
	},

	// Native dialogs.
	KeyDialogChooseInstallDirectory: {
		LangZhCN: "选择服务安装目录",
		LangEnUS: "Select the service install directory",
	},
	KeyDialogChooseEnvironmentExecutable: {
		LangZhCN: "选择环境可执行文件",
		LangEnUS: "Select the environment executable",
	},

	// Resource metrics errors.
	KeyMetricsDockerContainerMissing: {
		LangZhCN: "未找到 Docker 容器",
		LangEnUS: "Docker container not found",
	},
	KeyMetricsDockerStatsUnavailable: {
		LangZhCN: "尚未取得 Docker 容器资源数据",
		LangEnUS: "Docker container resource data is not available yet",
	},
	KeyMetricsServiceProcessMissing: {
		LangZhCN: "未找到 Windows 服务进程",
		LangEnUS: "Windows service process not found",
	},
	KeyMetricsInstallPathMissing: {
		LangZhCN: "未配置安装路径，无法匹配运行进程",
		LangEnUS: "No install path is configured, so the running process cannot be matched",
	},
	KeyMetricsProcessPathMismatch: {
		LangZhCN: "未找到与安装路径匹配的运行进程",
		LangEnUS: "No running process matches the install path",
	},
	KeyMetricsProcessNotRunning: {
		LangZhCN: "未找到运行中的进程",
		LangEnUS: "No running process found",
	},

	// Environment and virtual machine validation.
	KeyEnvironmentExecutableMissing: {
		LangZhCN: "未找到可执行文件",
		LangEnUS: "Executable not found",
	},
	KeyVMConnectionNotConfigured: {
		LangZhCN: "尚未配置连接信息",
		LangEnUS: "Connection settings are not configured",
	},

	// Update errors.
	KeyUpdateAlreadyLatest: {
		LangZhCN: "当前已是最新版本",
		LangEnUS: "ServiceDeck is already up to date",
	},
	KeyUpdateLocateProgramFailed: {
		LangZhCN: "无法定位当前程序：",
		LangEnUS: "Could not locate the running program: ",
	},
	KeyUpdateAssetMissing: {
		LangZhCN: "该发布版本没有可用的 Windows 更新程序",
		LangEnUS: "This release has no Windows updater available",
	},
	KeyUpdateDownloadURLInvalid: {
		LangZhCN: "更新下载地址无效",
		LangEnUS: "The update download URL is invalid",
	},
	KeyUpdateDownloadRequestFailed: {
		LangZhCN: "无法创建下载请求：",
		LangEnUS: "Could not create the download request: ",
	},
	KeyUpdateDownloadFailed: {
		LangZhCN: "下载更新失败：",
		LangEnUS: "Update download failed: ",
	},
	KeyUpdateDownloadHTTPStatus: {
		LangZhCN: "下载更新失败：GitHub 返回 HTTP %d",
		LangEnUS: "Update download failed: GitHub returned HTTP %d",
	},
	KeyUpdateDownloadFailedHint: {
		LangZhCN: "下载更新失败：%v\n也可以手动下载：%s",
		LangEnUS: "Update download failed: %v\nYou can also download it manually: %s",
	},
	KeyUpdateWriteProgramDirFailed: {
		LangZhCN: "无法写入程序目录：",
		LangEnUS: "Could not write to the program directory: ",
	},
	KeyUpdateSaveFileFailed: {
		LangZhCN: "保存更新文件失败：",
		LangEnUS: "Could not save the update file: ",
	},
	KeyUpdateSizeCheckFailed: {
		LangZhCN: "更新文件大小校验失败",
		LangEnUS: "The update file size check failed",
	},
	KeyUpdateChecksumInfoInvalid: {
		LangZhCN: "更新文件校验信息无效",
		LangEnUS: "The update checksum information is invalid",
	},
	KeyUpdateChecksumMismatch: {
		LangZhCN: "更新文件校验失败",
		LangEnUS: "The update file failed verification",
	},
	KeyUpdateReadFileFailed: {
		LangZhCN: "无法读取更新文件：",
		LangEnUS: "Could not read the update file: ",
	},
	KeyUpdateInvalidExecutable: {
		LangZhCN: "下载的更新文件不是有效的 Windows 程序",
		LangEnUS: "The downloaded update file is not a valid Windows program",
	},
	KeyUpdateCheckRequestFailed: {
		LangZhCN: "无法创建版本检查请求：",
		LangEnUS: "Could not create the update check request: ",
	},
	KeyUpdateGitHubUnreachable: {
		LangZhCN: "无法连接 GitHub：",
		LangEnUS: "Could not connect to GitHub: ",
	},
	KeyUpdateNoRelease: {
		LangZhCN: "GitHub 仓库还没有发布版本",
		LangEnUS: "The GitHub repository has no published release yet",
	},
	KeyUpdateGitHubRateLimited: {
		LangZhCN: "GitHub 访问受限，请稍后再试",
		LangEnUS: "GitHub access is rate limited, please try again later",
	},
	KeyUpdateGitHubHTTPStatus: {
		LangZhCN: "GitHub 返回了 HTTP %d",
		LangEnUS: "GitHub returned HTTP %d",
	},
	KeyUpdateReleaseParseFailed: {
		LangZhCN: "无法解析 GitHub 发布信息：",
		LangEnUS: "Could not parse the GitHub release information: ",
	},
	KeyUpdateReleaseVersionMissing: {
		LangZhCN: "GitHub 发布信息缺少版本号",
		LangEnUS: "The GitHub release information has no version number",
	},

	// Environment errors.
	KeyEnvironmentAutoDetectedReadonly: {
		LangZhCN: "自动检测的环境不能编辑，请重新检测",
		LangEnUS: "An auto-detected environment cannot be edited, run detection again",
	},
	KeyEnvironmentAutoDetectedNotDeletable: {
		LangZhCN: "自动检测的环境不能删除，请重新检测",
		LangEnUS: "An auto-detected environment cannot be deleted, run detection again",
	},
	KeyEnvironmentExecutablePathRequired: {
		LangZhCN: "可执行文件路径不能为空",
		LangEnUS: "The executable path is required",
	},
	KeyEnvironmentAlreadyExists: {
		LangZhCN: "该环境已存在：%s",
		LangEnUS: "This environment already exists: %s",
	},
	KeyEnvironmentVersionFileReadFailed: {
		LangZhCN: "无法读取 Antigravity 版本文件",
		LangEnUS: "Could not read the Antigravity version file",
	},
	KeyEnvironmentVersionDetectTimeout: {
		LangZhCN: "版本检测超时",
		LangEnUS: "Version detection timed out",
	},
	KeyEnvironmentVersionDetectFailed: {
		LangZhCN: "版本检测失败",
		LangEnUS: "Version detection failed",
	},
	KeyEnvironmentVersionOutputUnrecognized: {
		LangZhCN: "无法识别版本输出",
		LangEnUS: "Could not recognize the version output",
	},
	KeyEnvironmentVersionDetectUnsupported: {
		LangZhCN: "该类型不支持自动检测版本",
		LangEnUS: "This type does not support automatic version detection",
	},
	KeyEnvironmentExecutableIsDirectory: {
		LangZhCN: "选择的是目录，不是可执行文件",
		LangEnUS: "The selection is a directory, not an executable",
	},
	KeyEnvironmentExecutableNameMismatch: {
		LangZhCN: "可执行文件名与所选类型不匹配",
		LangEnUS: "The executable name does not match the selected type",
	},
	KeyEnvironmentAppAliasDetectUnsupported: {
		LangZhCN: "Windows 应用执行别名不能检测版本",
		LangEnUS: "Version detection does not work for Windows app execution aliases",
	},

	// Service errors.
	KeyServiceReloadUnsupported: {
		LangZhCN: "%s 不支持重载",
		LangEnUS: "%s does not support reloading",
	},
	KeyServiceAlreadyImported: {
		LangZhCN: "%s 已经添加过",
		LangEnUS: "%s has already been added",
	},
	KeyServiceDockerReadonly: {
		LangZhCN: "%s 来自 Docker，不能编辑",
		LangEnUS: "%s comes from Docker and cannot be edited",
	},

	// Virtual machine errors.
	KeyVMIDRequired: {
		LangZhCN: "服务器 id 不能为空",
		LangEnUS: "The server id is required",
	},
	KeyVMNotFound: {
		LangZhCN: "服务器 %q 不存在",
		LangEnUS: "Server %q not found",
	},
	KeyVMNameRequired: {
		LangZhCN: "服务器名称不能为空",
		LangEnUS: "The server name is required",
	},
	KeyVMCredentialSaveFailed: {
		LangZhCN: "保存服务器凭据失败",
		LangEnUS: "Could not save the server credential",
	},
	KeyVMServiceNameRequired: {
		LangZhCN: "服务名称不能为空",
		LangEnUS: "The service name is required",
	},
	KeyVMServiceNotFound: {
		LangZhCN: "服务器服务 %q 不存在",
		LangEnUS: "Server service %q not found",
	},
	KeyVMServiceAlreadyExists: {
		LangZhCN: "服务器服务 %q 已存在",
		LangEnUS: "Server service %q already exists",
	},
	KeyVMStatusCommandMissing: {
		LangZhCN: "%s 未配置状态检查命令",
		LangEnUS: "No status check command is configured for %s",
	},
	KeyVMOperationUnsupported: {
		LangZhCN: "不支持的服务操作: %s",
		LangEnUS: "Unsupported service operation: %s",
	},
	KeyVMStartCommandMissing: {
		LangZhCN: "%s 未配置启动命令",
		LangEnUS: "No start command is configured for %s",
	},
	KeyVMStopCommandMissing: {
		LangZhCN: "%s 未配置停止命令",
		LangEnUS: "No stop command is configured for %s",
	},
	KeyVMAlreadyManaged: {
		LangZhCN: "%s 已经在管理列表中",
		LangEnUS: "%s is already in the managed list",
	},
	KeyVMEnvironmentNotFound: {
		LangZhCN: "服务器环境 %q 不存在",
		LangEnUS: "Server environment %q not found",
	},
	KeyVMEnvironmentAutoDetectedReadonly: {
		LangZhCN: "自动检测的环境不能编辑",
		LangEnUS: "An auto-detected environment cannot be edited",
	},
	KeyVMEnvironmentAutoDetectedNotDeletable: {
		LangZhCN: "自动检测的环境不能删除",
		LangEnUS: "An auto-detected environment cannot be deleted",
	},
	KeyVMServiceListParseFailed: {
		LangZhCN: "解析远程 Windows 服务列表失败",
		LangEnUS: "Could not parse the remote Windows service list",
	},
	KeyScanWindowsServiceLabel: {
		LangZhCN: "Windows 服务",
		LangEnUS: "Windows services",
	},
	KeyScanSystemdServiceLabel: {
		LangZhCN: "systemd 服务",
		LangEnUS: "systemd services",
	},
	KeyScanDockerContainerLabel: {
		LangZhCN: "Docker 容器",
		LangEnUS: "Docker containers",
	},
	KeyScanErrorSeparator: {
		LangZhCN: "；",
		LangEnUS: "; ",
	},
	KeyVMConnectionAccountRequired: {
		LangZhCN: "请先在服务器详情中配置账户与远程连接方式（SSH 或 WinRM）",
		LangEnUS: "Configure an account and a remote connection method (SSH or WinRM) in the server details first",
	},
	KeyVMCommandMissing: {
		LangZhCN: "%s 未配置命令",
		LangEnUS: "No command is configured for %s",
	},
	KeyVMRemoteProtocolNotConfigured: {
		LangZhCN: "%s 尚未配置远程连接方式（SSH 或 WinRM）",
		LangEnUS: "No remote connection method (SSH or WinRM) is configured for %s",
	},
	KeyVMHostNotConfigured: {
		LangZhCN: "%s 尚未配置连接地址",
		LangEnUS: "No connection address is configured for %s",
	},
	KeyVMUsernameNotConfigured: {
		LangZhCN: "%s 尚未配置登录用户名",
		LangEnUS: "No login user name is configured for %s",
	},
	KeyVMCredentialReadFailed: {
		LangZhCN: "读取 %s 的凭据失败",
		LangEnUS: "Could not read the credential for %s",
	},
	KeyVMRemoteCommandTimeout: {
		LangZhCN: "远程命令超时",
		LangEnUS: "The remote command timed out",
	},
	KeyVMSSHConnectFailed: {
		LangZhCN: "SSH 连接失败",
		LangEnUS: "SSH connection failed",
	},
	KeyVMWinRMExecFailed: {
		LangZhCN: "WinRM 执行失败",
		LangEnUS: "WinRM execution failed",
	},
	KeyVMProtocolUnsupported: {
		LangZhCN: "%s 的远程连接方式不受支持: %s",
		LangEnUS: "The remote connection method for %s is not supported: %s",
	},
	KeyVMWSLDistroNotConfigured: {
		LangZhCN: "WSL 发行版名称未配置",
		LangEnUS: "No WSL distribution name is configured",
	},
	KeyVMWSLCommandTimeout: {
		LangZhCN: "WSL 命令超时",
		LangEnUS: "The WSL command timed out",
	},
	KeyVMWSLCommandFailed: {
		LangZhCN: "WSL 命令失败",
		LangEnUS: "The WSL command failed",
	},
	KeyVMWinRMUnsupported: {
		LangZhCN: "WinRM 远程执行仅在 Windows 上可用",
		LangEnUS: "WinRM remote execution is only available on Windows",
	},
	KeyVMWinRMPasswordRequired: {
		LangZhCN: "WinRM 需要配置登录密码",
		LangEnUS: "WinRM requires a login password",
	},
	KeyVMWinRMCommandTimeout: {
		LangZhCN: "WinRM 命令超时",
		LangEnUS: "The WinRM command timed out",
	},
	KeyVMIdentifierEmpty: {
		LangZhCN: "服务器标识为空",
		LangEnUS: "The server identifier is empty",
	},
	KeyVMHyperVStatusUnavailable: {
		LangZhCN: "未读取到 Hyper-V 服务器状态",
		LangEnUS: "Could not read the Hyper-V server state",
	},
	KeyVMVirtualBoxStatusUnavailable: {
		LangZhCN: "未读取到 VirtualBox 服务器状态",
		LangEnUS: "Could not read the VirtualBox server state",
	},
	KeyVMStatusProbeUnsupported: {
		LangZhCN: "该服务器类型不支持本地状态探测",
		LangEnUS: "This server type does not support local state probing",
	},
	KeyVMLocalStartUnsupported: {
		LangZhCN: "该服务器类型不支持本地启动，请手动启动或在服务器平台中操作",
		LangEnUS: "This server type cannot be started locally, start it manually or from its own platform",
	},
	KeyVMLocalStopUnsupported: {
		LangZhCN: "该服务器类型不支持本地关机，请手动关闭或在服务器平台中操作",
		LangEnUS: "This server type cannot be shut down locally, shut it down manually or from its own platform",
	},
	KeyVMHyperVConsoleFailed: {
		LangZhCN: "打开 Hyper-V 控制台失败",
		LangEnUS: "Could not open the Hyper-V console",
	},
	KeyVMVirtualBoxConsoleFailed: {
		LangZhCN: "打开 VirtualBox 控制台失败",
		LangEnUS: "Could not open the VirtualBox console",
	},
	KeyVMVMwareConsoleFailed: {
		LangZhCN: "打开 VMware 控制台失败",
		LangEnUS: "Could not open the VMware console",
	},
	KeyVMConsoleUnsupported: {
		LangZhCN: "该服务器类型没有可打开的控制台",
		LangEnUS: "This server type has no console to open",
	},
	KeyVMScanPlatformUnsupported: {
		LangZhCN: "服务器扫描仅在 Windows 上可用",
		LangEnUS: "Server scanning is only available on Windows",
	},
	KeyVMStatusProbePlatformUnsupported: {
		LangZhCN: "服务器状态探测仅在 Windows 上可用",
		LangEnUS: "Server state probing is only available on Windows",
	},
	KeyVMStartPlatformUnsupported: {
		LangZhCN: "服务器启动仅在 Windows 上可用",
		LangEnUS: "Starting servers is only available on Windows",
	},
	KeyVMStopPlatformUnsupported: {
		LangZhCN: "服务器关机仅在 Windows 上可用",
		LangEnUS: "Shutting down servers is only available on Windows",
	},
	KeyVMConsolePlatformUnsupported: {
		LangZhCN: "服务器控制台仅在 Windows 上可用",
		LangEnUS: "Server consoles are only available on Windows",
	},

	// Docker errors.
	KeyDockerDaemonUnavailable: {
		LangZhCN: "Docker 引擎未运行，请先启动 Docker Desktop，等待引擎就绪后点击“重新检测”。",
		LangEnUS: "The Docker engine is not running. Start Docker Desktop, wait until the engine is ready, then click \"Detect again\"",
	},
	KeyDockerCLIUnavailable: {
		LangZhCN: "未找到 Docker 命令，请确认已安装 Docker Desktop 并重新打开应用。",
		LangEnUS: "The Docker command was not found. Confirm Docker Desktop is installed, then reopen the app",
	},

	// Ollama errors.
	KeyOllamaNotInstalled: {
		LangZhCN: "未检测到 Ollama 安装",
		LangEnUS: "No Ollama installation was detected",
	},
	KeyOllamaVersionOutputUnrecognized: {
		LangZhCN: "无法识别 Ollama 版本输出",
		LangEnUS: "Could not recognize the Ollama version output",
	},

	// Windows service errors.
	KeyWindowsServicePortReadFailed: {
		LangZhCN: "读取 Windows 服务实际监听端口失败",
		LangEnUS: "Could not read the listening ports of Windows services",
	},

	// Platform helper errors. Messages that wrap an underlying error end with
	// their connector, so the caller keeps errors.Is/As support by rendering
	// them through fmt.Errorf("%s%w", i18n.Tf(...), err).
	//
	// Elevation errors.
	KeyAdminReadExecutableFailed: {
		LangZhCN: "读取程序路径失败: ",
		LangEnUS: "Could not read the program path: ",
	},
	KeyAdminRequestFailed: {
		LangZhCN: "申请管理员权限失败: ",
		LangEnUS: "Could not request administrator privileges: ",
	},
	KeyAdminRequestFailedWithCode: {
		LangZhCN: "申请管理员权限失败，系统返回代码: ",
		LangEnUS: "Could not request administrator privileges, the system returned code ",
	},

	// Credential encryption errors.
	KeySecretEncryptFailed: {
		LangZhCN: "加密凭据失败: ",
		LangEnUS: "Could not encrypt the credential: ",
	},
	KeySecretEncryptFailedNoDetail: {
		LangZhCN: "加密凭据失败",
		LangEnUS: "Could not encrypt the credential",
	},
	KeySecretFormatInvalid: {
		LangZhCN: "凭据格式无效: ",
		LangEnUS: "The credential format is invalid: ",
	},
	KeySecretDecryptFailed: {
		LangZhCN: "解密凭据失败: ",
		LangEnUS: "Could not decrypt the credential: ",
	},
	KeySecretDecryptFailedNoDetail: {
		LangZhCN: "解密凭据失败",
		LangEnUS: "Could not decrypt the credential",
	},
	KeySecretEncryptPlatformUnsupported: {
		LangZhCN: "服务器凭据加密仅在 Windows 上可用",
		LangEnUS: "Server credential encryption is only available on Windows",
	},
	KeySecretDecryptPlatformUnsupported: {
		LangZhCN: "服务器凭据解密仅在 Windows 上可用",
		LangEnUS: "Server credential decryption is only available on Windows",
	},
	KeySecretAccountRequired: {
		LangZhCN: "保存凭据失败：缺少凭据标识",
		LangEnUS: "Could not save the credential: the credential key is missing",
	},

	// Launch-at-startup errors.
	KeyStartupOpenRegistryFailed: {
		LangZhCN: "打开开机自启注册表失败: ",
		LangEnUS: "Could not open the launch-at-startup registry key: ",
	},
	KeyStartupDisableFailed: {
		LangZhCN: "关闭开机自启失败: ",
		LangEnUS: "Could not disable launch at startup: ",
	},
	KeyStartupReadExecutableFailed: {
		LangZhCN: "读取程序路径失败: ",
		LangEnUS: "Could not read the program path: ",
	},
	KeyStartupSaveFailed: {
		LangZhCN: "保存开机自启失败: ",
		LangEnUS: "Could not save the launch-at-startup setting: ",
	},
	KeyStartupPlatformUnsupported: {
		LangZhCN: "当前平台暂不支持开机自启。",
		LangEnUS: "Launch at startup is not supported on this platform yet.",
	},
	KeyServiceControlUnsupported: {
		LangZhCN: "当前平台暂不支持系统服务控制。",
		LangEnUS: "Native service control is not available on this platform yet.",
	},
	KeyNativeServiceNotFound: {
		LangZhCN: "未找到系统服务 %s",
		LangEnUS: "Service %s was not found",
	},

	// Update replacement errors.
	KeyUpdateCreateScriptFailed: {
		LangZhCN: "无法创建更新脚本：",
		LangEnUS: "Could not create the update script: ",
	},
	KeyUpdateWriteScriptFailed: {
		LangZhCN: "无法写入更新脚本：",
		LangEnUS: "Could not write the update script: ",
	},
	KeyUpdateStartHelperFailed: {
		LangZhCN: "无法启动更新程序：",
		LangEnUS: "Could not start the updater: ",
	},
	KeyUpdatePlatformUnsupported: {
		LangZhCN: "当前平台不支持自动更新",
		LangEnUS: "Automatic updates are not supported on this platform",
	},
	KeyUpdateNotInBundle: {
		LangZhCN: "只有打包后的 .app 才能自动更新，请手动安装新版本。",
		LangEnUS: "Automatic updates need the packaged .app. Please install the new version manually.",
	},
	KeyUpdateTranslocated: {
		LangZhCN: "程序正从“下载”位置以只读方式运行，请先把 ServiceDeck 拖到“应用程序”文件夹再更新。",
		LangEnUS: "ServiceDeck is running read-only from the location it was downloaded to. Move it to Applications before updating.",
	},
}
