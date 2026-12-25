package domain

import "strings"

// LogActionKey identifies the action of an execution log entry without relying
// on display text. Entries persist the key beside the rendered label so the
// interface can translate historical logs after the reader switches language.
type LogActionKey string

// Stable action keys. Add new keys here instead of passing free-form labels to
// command.NewExecutionLog or the app log helpers.
const (
	LogActionCommand            LogActionKey = "log.action.command"
	LogActionNginxStatus        LogActionKey = "log.action.statusNginx"
	LogActionOpenDirectory      LogActionKey = "log.action.openDirectory"
	LogActionServerScanLocal    LogActionKey = "log.action.server.scanLocal"
	LogActionServerRefresh      LogActionKey = "log.action.server.refresh"
	LogActionServerPowerOn      LogActionKey = "log.action.server.powerOn"
	LogActionServerPowerOff     LogActionKey = "log.action.server.powerOff"
	LogActionServerOpenConsole  LogActionKey = "log.action.server.openConsole"
	LogActionServerConnectTest  LogActionKey = "log.action.server.connectTest"
	LogActionServerServiceCheck LogActionKey = "log.action.server.serviceCheck"
	LogActionServerServiceStart LogActionKey = "log.action.server.serviceStart"
	LogActionServerServiceStop  LogActionKey = "log.action.server.serviceStop"
	LogActionServerScanServices LogActionKey = "log.action.server.scanServices"
	LogActionServerScanEnvs     LogActionKey = "log.action.server.scanEnvironments"
	LogActionServerOverview     LogActionKey = "log.action.server.overview"
	LogActionServerLiveStats    LogActionKey = "log.action.server.liveOverview"
)

// logActionLegacyLabel holds the wording used before keys existed. Action is
// still written from this table so exported logs and older builds stay
// readable; the i18n catalog replaces it once it lands.
var logActionLegacyLabel = map[LogActionKey]string{
	LogActionCommand:            "command",
	LogActionNginxStatus:        "status-nginx",
	LogActionOpenDirectory:      "open-directory",
	LogActionServerScanLocal:    "扫描本地虚拟服务器",
	LogActionServerRefresh:      "刷新服务器状态",
	LogActionServerPowerOn:      "开机",
	LogActionServerPowerOff:     "关机",
	LogActionServerOpenConsole:  "打开控制台",
	LogActionServerConnectTest:  "连接测试",
	LogActionServerServiceCheck: "检查服务状态",
	LogActionServerServiceStart: "启动远程服务",
	LogActionServerServiceStop:  "停止远程服务",
	LogActionServerScanServices: "扫描服务器服务",
	LogActionServerScanEnvs:     "检测服务器环境",
	LogActionServerOverview:     "获取系统信息",
	LogActionServerLiveStats:    "获取实时信息",
}

// logActionNamedKeys lists actions whose label describes a target, so the
// legacy text appends " · <name>" after the label.
var logActionNamedKeys = map[LogActionKey]bool{
	LogActionServerServiceCheck: true,
	LogActionServerServiceStart: true,
	LogActionServerServiceStop:  true,
}

// LogActionText renders the legacy label of key. name is appended for actions
// that describe a target; pass an empty string otherwise.
func LogActionText(key LogActionKey, name string) string {
	label, ok := logActionLegacyLabel[key]
	if !ok {
		return ""
	}
	name = strings.TrimSpace(name)
	if name == "" || !logActionNamedKeys[key] {
		return label
	}
	return label + " · " + name
}

// LogActionKeyFromText recovers the key of a label written before keys were
// persisted, so migration can backfill historical entries. It reports false for
// text it does not recognize, and callers must keep the original label then.
func LogActionKeyFromText(text string) (LogActionKey, string, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", "", false
	}
	for key, label := range logActionLegacyLabel {
		if trimmed == label {
			return key, "", true
		}
	}
	for key := range logActionNamedKeys {
		prefix := logActionLegacyLabel[key] + " · "
		if !strings.HasPrefix(trimmed, prefix) {
			continue
		}
		if name := strings.TrimSpace(strings.TrimPrefix(trimmed, prefix)); name != "" {
			return key, name, true
		}
	}
	return "", "", false
}
