package domain

const (
	LaunchModeMain    = "main"
	LaunchModeCompact = "compact"

	CompactWidth     = 460
	CompactHeight    = 280
	CompactMinWidth  = 360
	CompactMaxWidth  = 720
	CompactMinHeight = 220

	SourceDockerContainer       = "docker-container"
	SourceWindowsService        = "windows-service"
	WindowsServiceNotesPrefix   = "来自 Windows 服务："
	TypeDockerApp               = "docker-app"
	DockerContainerLogPathLabel = "docker logs"

	CheckResultSuccess = "success"
	CheckResultError   = "error"

	// StateSchemaVersion is the layout version written to the state file. It
	// lets a load migrate fields that older builds wrote as display text.
	StateSchemaVersion = 1

	// NotesKind* mark notes that the application regenerates, so refreshing a
	// service can replace them without matching on localized text.
	NotesKindOllamaModels   = "notes.ollama.models"
	NotesKindWindowsService = "notes.windowsService"
	NotesKindDockerImport   = "notes.docker.import"

	// Language* are the persisted interface language preferences. Only
	// LanguageSystem defers to the operating system; the rest name a language
	// the backend can render.
	LanguageSystem = "system"
	LanguageZhCN   = "zh-CN"
	LanguageEnUS   = "en-US"
)

// StatusCheck records the outcome of the most recent status probe. It is kept
// separate from Status so a failed probe is not mistaken for a confirmed stop.
type StatusCheck struct {
	CheckedAt string `json:"checkedAt"`
	Result    string `json:"result"`
	Error     string `json:"error,omitempty"`
}

// ManagedService is a locally managed service: a local program, a database,
// a Docker container, a Windows service or a generic command.
type ManagedService struct {
	ID            string       `json:"id"`
	Type          string       `json:"type"`
	Name          string       `json:"name"`
	Version       string       `json:"version,omitempty"`
	Icon          string       `json:"icon"`
	Source        string       `json:"source"`
	SourceRef     string       `json:"sourceRef"`
	Ports         []string     `json:"ports"`
	Status        string       `json:"status"`
	Pinned        bool         `json:"pinned"`
	Path          string       `json:"path"`
	StartCommand  string       `json:"startCommand"`
	StatusCommand string       `json:"statusCommand"`
	StopCommand   string       `json:"stopCommand"`
	WorkingDir    string       `json:"workingDir"`
	Args          string       `json:"args"`
	LogPath       string       `json:"logPath"`
	IsService     bool         `json:"isService"`
	ServiceName   string       `json:"serviceName"`
	Notes         string       `json:"notes"`
	NotesKind     string       `json:"notesKind,omitempty"`
	NotesArgs     []string     `json:"notesArgs,omitempty"`
	LastUpdated   string       `json:"lastUpdated"`
	StatusCheck   *StatusCheck `json:"statusCheck,omitempty"`
}

type ManagedServiceInput struct {
	ID            string   `json:"id"`
	Type          string   `json:"type"`
	Name          string   `json:"name"`
	Version       string   `json:"version,omitempty"`
	Icon          string   `json:"icon"`
	Source        string   `json:"source"`
	SourceRef     string   `json:"sourceRef"`
	Ports         []string `json:"ports"`
	Path          string   `json:"path"`
	StartCommand  string   `json:"startCommand"`
	StatusCommand string   `json:"statusCommand"`
	StopCommand   string   `json:"stopCommand"`
	WorkingDir    string   `json:"workingDir"`
	Args          string   `json:"args"`
	LogPath       string   `json:"logPath"`
	IsService     bool     `json:"isService"`
	ServiceName   string   `json:"serviceName"`
	Notes         string   `json:"notes"`
}

type ManagedServiceDefaults struct {
	Type          string   `json:"type"`
	Label         string   `json:"label"`
	Version       string   `json:"version,omitempty"`
	Icon          string   `json:"icon"`
	Ports         []string `json:"ports"`
	Path          string   `json:"path"`
	StartCommand  string   `json:"startCommand"`
	StatusCommand string   `json:"statusCommand"`
	StopCommand   string   `json:"stopCommand"`
	WorkingDir    string   `json:"workingDir"`
	Args          string   `json:"args"`
	LogPath       string   `json:"logPath"`
	IsService     bool     `json:"isService"`
	ServiceName   string   `json:"serviceName"`
	Notes         string   `json:"notes"`
	Enabled       bool     `json:"enabled"`
}

type BasicSettings struct {
	StatusRefreshDelaySeconds int    `json:"statusRefreshDelaySeconds"`
	LaunchAtStartup           bool   `json:"launchAtStartup"`
	LaunchCompactOnStartup    bool   `json:"launchCompactOnStartup"`
	AutoCheckUpdates          bool   `json:"autoCheckUpdates"`
	Language                  string `json:"language"`
}

type ThemeSettings struct {
	AccentColor     string `json:"accentColor"`
	BackgroundColor string `json:"backgroundColor"`
	IconColor       string `json:"iconColor"`
	BadgeColor      string `json:"badgeColor"`
	Style           string `json:"style"`
}

type ExecutionLog struct {
	Time            string            `json:"time"`
	ServiceID       string            `json:"serviceId"`
	ServiceName     string            `json:"serviceName"`
	ServiceType     string            `json:"serviceType"`
	ServiceTypeKey  string            `json:"serviceTypeKey,omitempty"`
	ServiceTypeArgs map[string]string `json:"serviceTypeArgs,omitempty"`
	Action          string            `json:"action"`
	ActionKey       string            `json:"actionKey,omitempty"`
	ActionArgs      map[string]string `json:"actionArgs,omitempty"`
	Command         string            `json:"command"`
	Workdir         string            `json:"workdir"`
	Success         bool              `json:"success"`
	Output          string            `json:"output"`
	Error           string            `json:"error"`
}

type ServiceResourceMetrics struct {
	ServiceID     string  `json:"serviceId"`
	Running       bool    `json:"running"`
	UptimeSeconds int64   `json:"uptimeSeconds"`
	StartedAt     string  `json:"startedAt,omitempty"`
	CPUPercent    float64 `json:"cpuPercent"`
	MemoryPercent float64 `json:"memoryPercent"`
	SampledAt     string  `json:"sampledAt"`
	Error         string  `json:"error,omitempty"`
}

type AppState struct {
	SchemaVersion            int                      `json:"schemaVersion,omitempty"`
	Items                    []ManagedService         `json:"items"`
	DockerContainers         []DockerContainer        `json:"dockerContainers"`
	Environments             []EnvironmentEntry       `json:"environments,omitempty"`
	EnvironmentLastScannedAt string                   `json:"environmentLastScannedAt,omitempty"`
	VirtualMachines          []VirtualMachine         `json:"virtualMachines,omitempty"`
	Defaults                 []ManagedServiceDefaults `json:"defaults"`
	BasicSettings            BasicSettings            `json:"basicSettings"`
	Theme                    ThemeSettings            `json:"theme"`
	Logs                     []ExecutionLog           `json:"logs"`
	MainWindowPlacement      WindowPlacement          `json:"mainWindowPlacement"`
	CompactWindowBounds      CompactWindowBounds      `json:"compactWindowBounds"`
	SuppressedAutoServices   []string                 `json:"suppressedAutoServices,omitempty"`
	LastUpdated              string                   `json:"lastUpdated"`
	SettingsTime             string                   `json:"settingsTime"`
}

type SettingsState struct {
	Defaults      []ManagedServiceDefaults `json:"defaults"`
	BasicSettings BasicSettings            `json:"basicSettings"`
	Theme         ThemeSettings            `json:"theme"`
	DataFile      string                   `json:"dataFile"`
	Logs          []ExecutionLog           `json:"logs"`
	LastUpdated   string                   `json:"lastUpdated"`
	// ResolvedLanguage is the concrete language the backend renders, so a
	// window without a cached preference can start in the right language
	// instead of guessing what "system" resolves to.
	ResolvedLanguage string `json:"resolvedLanguage,omitempty"`
}

type ManagedServiceLogSnapshot struct {
	ServiceID string `json:"serviceId"`
	Name      string `json:"name"`
	LogPath   string `json:"logPath"`
	Content   string `json:"content"`
	UpdatedAt string `json:"updatedAt"`
}

type DockerContainer struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Image       string   `json:"image"`
	State       string   `json:"state"`
	Status      string   `json:"status"`
	Type        string   `json:"type"`
	Ports       []string `json:"ports"`
	ProgramName string   `json:"programName"`
	Added       bool     `json:"added"`
}

type WindowsServiceCandidate struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"displayName"`
	State       string   `json:"state"`
	Status      string   `json:"status"`
	Type        string   `json:"type"`
	ProgramName string   `json:"programName"`
	InstallPath string   `json:"installPath"`
	Executable  string   `json:"executable"`
	Ports       []string `json:"ports"`
	Added       bool     `json:"added"`
	Description string   `json:"description"`
	ServiceMode bool     `json:"serviceMode"`
}

type WindowPlacement struct {
	X     int  `json:"x"`
	Y     int  `json:"y"`
	Valid bool `json:"valid"`
}

type CompactWindowBounds struct {
	X      int  `json:"x"`
	Y      int  `json:"y"`
	Width  int  `json:"width"`
	Height int  `json:"height"`
	Valid  bool `json:"valid"`
}
