package i18n

// Key names one backend-rendered text. Keys are declared here instead of being
// written inline at the call site so the catalog and TestAllKeysTranslated stay
// exhaustive.
type Key string

const (
	// Tray icon.
	KeyTrayTooltip     Key = "tray.tooltip"
	KeyTrayShowMain    Key = "tray.showMain"
	KeyTrayShowCompact Key = "tray.showCompact"
	KeyTrayQuit        Key = "tray.quit"

	// Desktop notifications.
	KeyNotifyCompactMinimizedTitle Key = "notify.compactMinimized.title"
	KeyNotifyCompactMinimizedBody  Key = "notify.compactMinimized.body"
	KeyUpdateAvailableTitle        Key = "notify.updateAvailable.title"
	KeyUpdateAvailableBody         Key = "notify.updateAvailable.body"
	KeyUpdateFailedTitle           Key = "notify.updateFailed.title"

	// Native dialogs.
	KeyDialogChooseInstallDirectory      Key = "dialog.chooseInstallDirectory"
	KeyDialogChooseEnvironmentExecutable Key = "dialog.chooseEnvironmentExecutable"

	// Resource metrics errors.
	KeyMetricsDockerContainerMissing Key = "errors.metrics.dockerContainerMissing"
	KeyMetricsDockerStatsUnavailable Key = "errors.metrics.dockerStatsUnavailable"
	KeyMetricsServiceProcessMissing  Key = "errors.metrics.serviceProcessMissing"
	KeyMetricsInstallPathMissing     Key = "errors.metrics.installPathMissing"
	KeyMetricsProcessPathMismatch    Key = "errors.metrics.processPathMismatch"
	KeyMetricsProcessNotRunning      Key = "errors.metrics.processNotRunning"

	// Environment and virtual machine validation.
	KeyEnvironmentExecutableMissing Key = "errors.environment.executableMissing"
	KeyVMConnectionNotConfigured    Key = "errors.vm.connectionNotConfigured"

	// Update errors.
	KeyUpdateAlreadyLatest         Key = "errors.update.alreadyLatest"
	KeyUpdateLocateProgramFailed   Key = "errors.update.locateProgramFailed"
	KeyUpdateAssetMissing          Key = "errors.update.assetMissing"
	KeyUpdateDownloadURLInvalid    Key = "errors.update.downloadURLInvalid"
	KeyUpdateDownloadRequestFailed Key = "errors.update.downloadRequestFailed"
	KeyUpdateDownloadFailed        Key = "errors.update.downloadFailed"
	KeyUpdateDownloadHTTPStatus    Key = "errors.update.downloadHTTPStatus"
	KeyUpdateDownloadFailedHint    Key = "errors.update.downloadFailedHint"
	KeyUpdateWriteProgramDirFailed Key = "errors.update.writeProgramDirFailed"
	KeyUpdateSaveFileFailed        Key = "errors.update.saveFileFailed"
	KeyUpdateSizeCheckFailed       Key = "errors.update.sizeCheckFailed"
	KeyUpdateChecksumInfoInvalid   Key = "errors.update.checksumInfoInvalid"
	KeyUpdateChecksumMismatch      Key = "errors.update.checksumMismatch"
	KeyUpdateReadFileFailed        Key = "errors.update.readFileFailed"
	KeyUpdateInvalidExecutable     Key = "errors.update.invalidExecutable"
	KeyUpdateCheckRequestFailed    Key = "errors.update.checkRequestFailed"
	KeyUpdateGitHubUnreachable     Key = "errors.update.githubUnreachable"
	KeyUpdateNoRelease             Key = "errors.update.noRelease"
	KeyUpdateGitHubRateLimited     Key = "errors.update.githubRateLimited"
	KeyUpdateGitHubHTTPStatus      Key = "errors.update.githubHTTPStatus"
	KeyUpdateReleaseParseFailed    Key = "errors.update.releaseParseFailed"
	KeyUpdateReleaseVersionMissing Key = "errors.update.releaseVersionMissing"

	// Environment errors.
	KeyEnvironmentAutoDetectedReadonly      Key = "errors.environment.autoDetectedReadonly"
	KeyEnvironmentAutoDetectedNotDeletable  Key = "errors.environment.autoDetectedNotDeletable"
	KeyEnvironmentExecutablePathRequired    Key = "errors.environment.executablePathRequired"
	KeyEnvironmentAlreadyExists             Key = "errors.environment.alreadyExists"
	KeyEnvironmentVersionFileReadFailed     Key = "errors.environment.versionFileReadFailed"
	KeyEnvironmentVersionDetectTimeout      Key = "errors.environment.versionDetectTimeout"
	KeyEnvironmentVersionDetectFailed       Key = "errors.environment.versionDetectFailed"
	KeyEnvironmentVersionOutputUnrecognized Key = "errors.environment.versionOutputUnrecognized"
	KeyEnvironmentVersionDetectUnsupported  Key = "errors.environment.versionDetectUnsupported"
	KeyEnvironmentExecutableIsDirectory     Key = "errors.environment.executableIsDirectory"
	KeyEnvironmentExecutableNameMismatch    Key = "errors.environment.executableNameMismatch"
	KeyEnvironmentAppAliasDetectUnsupported Key = "errors.environment.appAliasDetectUnsupported"

	// Service errors.
	KeyServiceReloadUnsupported  Key = "errors.service.reloadUnsupported"
	KeyServiceAlreadyImported    Key = "errors.service.alreadyImported"
	KeyServiceDockerReadonly     Key = "errors.service.dockerReadonly"
	KeyServiceControlUnsupported Key = "errors.service.controlUnsupported"
	KeyNativeServiceNotFound      Key = "errors.service.nativeNotFound"

	// Virtual machine errors.
	KeyVMIDRequired                          Key = "errors.vm.idRequired"
	KeyVMNotFound                            Key = "errors.vm.notFound"
	KeyVMNameRequired                        Key = "errors.vm.nameRequired"
	KeyVMCredentialSaveFailed                Key = "errors.vm.credentialSaveFailed"
	KeyVMServiceNameRequired                 Key = "errors.vm.serviceNameRequired"
	KeyVMServiceNotFound                     Key = "errors.vm.serviceNotFound"
	KeyVMServiceAlreadyExists                Key = "errors.vm.serviceAlreadyExists"
	KeyVMStatusCommandMissing                Key = "errors.vm.statusCommandMissing"
	KeyVMOperationUnsupported                Key = "errors.vm.operationUnsupported"
	KeyVMStartCommandMissing                 Key = "errors.vm.startCommandMissing"
	KeyVMStopCommandMissing                  Key = "errors.vm.stopCommandMissing"
	KeyVMAlreadyManaged                      Key = "errors.vm.alreadyManaged"
	KeyVMEnvironmentNotFound                 Key = "errors.vm.environmentNotFound"
	KeyVMEnvironmentAutoDetectedReadonly     Key = "errors.vm.environmentAutoDetectedReadonly"
	KeyVMEnvironmentAutoDetectedNotDeletable Key = "errors.vm.environmentAutoDetectedNotDeletable"
	KeyVMServiceListParseFailed              Key = "errors.vm.serviceListParseFailed"
	KeyVMConnectionAccountRequired           Key = "errors.vm.connectionAccountRequired"
	KeyVMCommandMissing                      Key = "errors.vm.commandMissing"
	KeyVMRemoteProtocolNotConfigured         Key = "errors.vm.remoteProtocolNotConfigured"
	KeyVMHostNotConfigured                   Key = "errors.vm.hostNotConfigured"
	KeyVMUsernameNotConfigured               Key = "errors.vm.usernameNotConfigured"
	KeyVMCredentialReadFailed                Key = "errors.vm.credentialReadFailed"
	KeyVMRemoteCommandTimeout                Key = "errors.vm.remoteCommandTimeout"
	KeyVMSSHConnectFailed                    Key = "errors.vm.sshConnectFailed"
	KeyVMWinRMExecFailed                     Key = "errors.vm.winrmExecFailed"
	KeyVMProtocolUnsupported                 Key = "errors.vm.protocolUnsupported"
	KeyVMWSLDistroNotConfigured              Key = "errors.vm.wslDistroNotConfigured"
	KeyVMWSLCommandTimeout                   Key = "errors.vm.wslCommandTimeout"
	KeyVMWSLCommandFailed                    Key = "errors.vm.wslCommandFailed"
	KeyVMWinRMUnsupported                    Key = "errors.vm.winrmUnsupported"
	KeyVMWinRMPasswordRequired               Key = "errors.vm.winrmPasswordRequired"
	KeyVMWinRMCommandTimeout                 Key = "errors.vm.winrmCommandTimeout"
	KeyVMIdentifierEmpty                     Key = "errors.vm.identifierEmpty"
	KeyVMHyperVStatusUnavailable             Key = "errors.vm.hypervStatusUnavailable"
	KeyVMVirtualBoxStatusUnavailable         Key = "errors.vm.virtualBoxStatusUnavailable"
	KeyVMStatusProbeUnsupported              Key = "errors.vm.statusProbeUnsupported"
	KeyVMLocalStartUnsupported               Key = "errors.vm.localStartUnsupported"
	KeyVMLocalStopUnsupported                Key = "errors.vm.localStopUnsupported"
	KeyVMHyperVConsoleFailed                 Key = "errors.vm.hypervConsoleFailed"
	KeyVMVirtualBoxConsoleFailed             Key = "errors.vm.virtualBoxConsoleFailed"
	KeyVMVMwareConsoleFailed                 Key = "errors.vm.vmwareConsoleFailed"
	KeyVMConsoleUnsupported                  Key = "errors.vm.consoleUnsupported"
	KeyVMScanPlatformUnsupported             Key = "errors.vm.scanPlatformUnsupported"
	KeyVMStatusProbePlatformUnsupported      Key = "errors.vm.statusProbePlatformUnsupported"
	KeyVMStartPlatformUnsupported            Key = "errors.vm.startPlatformUnsupported"
	KeyVMStopPlatformUnsupported             Key = "errors.vm.stopPlatformUnsupported"
	KeyVMConsolePlatformUnsupported          Key = "errors.vm.consolePlatformUnsupported"
	KeyScanWindowsServiceLabel               Key = "errors.vm.scanWindowsServiceLabel"
	KeyScanSystemdServiceLabel               Key = "errors.vm.scanSystemdServiceLabel"
	KeyScanDockerContainerLabel              Key = "errors.vm.scanDockerContainerLabel"
	KeyScanErrorSeparator                    Key = "errors.vm.scanErrorSeparator"

	// Docker errors.
	KeyDockerDaemonUnavailable Key = "errors.docker.daemonUnavailable"
	KeyDockerCLIUnavailable    Key = "errors.docker.cliUnavailable"

	// Ollama errors.
	KeyOllamaNotInstalled              Key = "errors.ollama.notInstalled"
	KeyOllamaVersionOutputUnrecognized Key = "errors.ollama.versionOutputUnrecognized"

	// Windows service errors.
	KeyWindowsServicePortReadFailed Key = "errors.windowsService.portReadFailed"

	// Elevation errors.
	KeyAdminReadExecutableFailed  Key = "errors.admin.readExecutableFailed"
	KeyAdminRequestFailed         Key = "errors.admin.requestFailed"
	KeyAdminRequestFailedWithCode Key = "errors.admin.requestFailedWithCode"

	// Credential encryption errors.
	KeySecretEncryptFailed              Key = "errors.secret.encryptFailed"
	KeySecretEncryptFailedNoDetail      Key = "errors.secret.encryptFailedNoDetail"
	KeySecretFormatInvalid              Key = "errors.secret.formatInvalid"
	KeySecretDecryptFailed              Key = "errors.secret.decryptFailed"
	KeySecretDecryptFailedNoDetail      Key = "errors.secret.decryptFailedNoDetail"
	KeySecretEncryptPlatformUnsupported Key = "errors.secret.encryptPlatformUnsupported"
	KeySecretDecryptPlatformUnsupported Key = "errors.secret.decryptPlatformUnsupported"
	KeySecretAccountRequired            Key = "errors.secret.accountRequired"

	// Launch-at-startup errors.
	KeyStartupOpenRegistryFailed   Key = "errors.startup.openRegistryFailed"
	KeyStartupDisableFailed        Key = "errors.startup.disableFailed"
	KeyStartupReadExecutableFailed Key = "errors.startup.readExecutableFailed"
	KeyStartupSaveFailed           Key = "errors.startup.saveFailed"
	KeyStartupPlatformUnsupported  Key = "errors.startup.platformUnsupported"

	// Update replacement errors.
	KeyUpdateCreateScriptFailed  Key = "errors.update.createScriptFailed"
	KeyUpdateWriteScriptFailed   Key = "errors.update.writeScriptFailed"
	KeyUpdateStartHelperFailed   Key = "errors.update.startHelperFailed"
	KeyUpdatePlatformUnsupported Key = "errors.update.platformUnsupported"
	KeyUpdateNotInBundle         Key = "errors.update.notInBundle"
	KeyUpdateTranslocated        Key = "errors.update.translocated"
)
