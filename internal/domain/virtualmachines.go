package domain

import "strings"

// Virtualization providers supported by the VM tab. "custom" is a manually
// added server or VM whose lifecycle is managed outside ServiceDeck.
const (
	VMProviderHyperV     = "hyperv"
	VMProviderVirtualBox = "virtualbox"
	VMProviderVMware     = "vmware"
	VMProviderWSL        = "wsl"
	VMProviderCustom     = "custom"

	VMProtocolSSH   = "ssh"
	VMProtocolWinRM = "winrm"

	VMAuthPassword = "password"
	VMAuthKey      = "key"

	VMGuestWindows = "windows"
	VMGuestLinux   = "linux"
	VMGuestUnknown = "unknown"

	VMStatusRunning  = "running"
	VMStatusStopped  = "stopped"
	VMStatusStarting = "starting"
	VMStatusPaused   = "paused"
	VMStatusUnknown  = "unknown"

	SourceSystemdService = "systemd-service"
)

// VirtualMachine is a machine managed from the "服务器" tab. Services and
// environments discovered inside the machine live in their own slices so the
// local machine remains a completely separate scope.
type VirtualMachine struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	ProviderRef string `json:"providerRef,omitempty"`
	// CloudProvider identifies the cloud vendor for manually added servers
	// (aliyun, aws, ...). Local hypervisors leave this empty.
	CloudProvider string `json:"cloudProvider,omitempty"`
	GuestOS       string `json:"guestOS"`
	Status        string `json:"status"`
	// StatusDetail carries the provider's original state text (Running, Off,
	// poweroff, Paused ...) without forcing every provider into our status set.
	StatusDetail string       `json:"statusDetail,omitempty"`
	IP           string       `json:"ip,omitempty"`
	Description  string       `json:"description,omitempty"`
	Notes        string       `json:"notes,omitempty"`
	StatusCheck  *StatusCheck `json:"statusCheck,omitempty"`
	LastUpdated  string       `json:"lastUpdated,omitempty"`
	CreatedAt    string       `json:"createdAt,omitempty"`
	Pinned       bool         `json:"pinned,omitempty"`

	// Guest connection settings. Password/passphrase is stored encrypted by
	// Windows DPAPI in CredentialCipher and is never returned to the frontend.
	Protocol         string `json:"protocol,omitempty"`
	Host             string `json:"host,omitempty"`
	Port             int    `json:"port,omitempty"`
	Username         string `json:"username,omitempty"`
	AuthMethod       string `json:"authMethod,omitempty"`
	KeyPath          string `json:"keyPath,omitempty"`
	UseTLS           bool   `json:"useTLS,omitempty"`
	CredentialCipher string `json:"credentialCipher,omitempty"`
	HasCredential    bool   `json:"hasCredential,omitempty"`

	Services                 []ManagedService   `json:"services,omitempty"`
	Environments             []EnvironmentEntry `json:"environments,omitempty"`
	EnvironmentLastScannedAt string             `json:"environmentLastScannedAt,omitempty"`
}

// VirtualMachineInput is used when creating or editing a VM. Password is the
// plain-text password or key passphrase from the form; it is encrypted before
// being persisted and is empty when editing without changing the secret.
type VirtualMachineInput struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Provider        string `json:"provider"`
	ProviderRef     string `json:"providerRef"`
	CloudProvider   string `json:"cloudProvider"`
	GuestOS         string `json:"guestOS"`
	IP              string `json:"ip"`
	Description     string `json:"description"`
	Notes           string `json:"notes"`
	Protocol        string `json:"protocol"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	Username        string `json:"username"`
	AuthMethod      string `json:"authMethod"`
	Password        string `json:"password"`
	KeyPath         string `json:"keyPath"`
	UseTLS          bool   `json:"useTLS"`
	ClearCredential bool   `json:"clearCredential"`
}

// VirtualMachineScanCandidate is returned by local hypervisor discovery.
type VirtualMachineScanCandidate struct {
	Provider     string `json:"provider"`
	ProviderRef  string `json:"providerRef"`
	Name         string `json:"name"`
	GuestOS      string `json:"guestOS"`
	Status       string `json:"status"`
	StatusDetail string `json:"statusDetail,omitempty"`
	Added        bool   `json:"added"`
}

// VMServiceCandidate describes a service found inside a VM. It carries
// everything needed to add the service so the UI does not have to synthesize
// remote commands.
type VMServiceCandidate struct {
	Source        string   `json:"source,omitempty"`
	SourceRef     string   `json:"sourceRef,omitempty"`
	Name          string   `json:"name"`
	DisplayName   string   `json:"displayName,omitempty"`
	Type          string   `json:"type"`
	Icon          string   `json:"icon,omitempty"`
	State         string   `json:"state,omitempty"`
	Status        string   `json:"status,omitempty"`
	StartCommand  string   `json:"startCommand,omitempty"`
	StatusCommand string   `json:"statusCommand,omitempty"`
	StopCommand   string   `json:"stopCommand,omitempty"`
	WorkingDir    string   `json:"workingDir,omitempty"`
	Ports         []string `json:"ports,omitempty"`
	Description   string   `json:"description,omitempty"`
	IsService     bool     `json:"isService,omitempty"`
	ServiceName   string   `json:"serviceName,omitempty"`
	Added         bool     `json:"added,omitempty"`
}

// VirtualMachineOverview is the information shown on the VM overview tab.
type VirtualMachineOverview struct {
	Hostname         string   `json:"hostname"`
	OS               string   `json:"os"`
	Kernel           string   `json:"kernel,omitempty"`
	Arch             string   `json:"arch,omitempty"`
	UptimeSeconds    int64    `json:"uptimeSeconds"`
	CPUCores         int      `json:"cpuCores"`
	CPUUsagePercent  float64  `json:"cpuUsagePercent"`
	LoadAverage      string   `json:"loadAverage,omitempty"`
	MemoryTotalMB    int64    `json:"memoryTotalMB"`
	MemoryUsedMB     int64    `json:"memoryUsedMB"`
	DiskTotalGB      float64  `json:"diskTotalGB"`
	DiskUsedGB       float64  `json:"diskUsedGB"`
	IPs              []string `json:"ips,omitempty"`
	DockerAvailable  bool     `json:"dockerAvailable"`
	SystemdAvailable bool     `json:"systemdAvailable"`
	CollectedAt      string   `json:"collectedAt"`
	Error            string   `json:"error,omitempty"`
}

func NormalizeVMProvider(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "hyper-v", "hyperv":
		return VMProviderHyperV
	case "vmware", "vmware-workstation", "vmware workstation", "vmrun":
		return VMProviderVMware
	case "virtualbox", "virtual-box", "vbox":
		return VMProviderVirtualBox
	case "wsl", "wsl2":
		return VMProviderWSL
	case "custom", "server", "手动", "自定义":
		return VMProviderCustom
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func NormalizeVMProtocol(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ssh", "openssh":
		return VMProtocolSSH
	case "winrm", "powershell-remoting", "psremoting":
		return VMProtocolWinRM
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func NormalizeVMGuestOS(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "windows":
		return VMGuestWindows
	case "linux":
		return VMGuestLinux
	default:
		return VMGuestUnknown
	}
}

func NormalizeVMStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "running", "started", "start", "active", "online":
		return VMStatusRunning
	case "stopped", "stop", "off", "poweroff", "powered off", "down", "saved":
		return VMStatusStopped
	case "paused", "suspended", "suspend":
		return VMStatusPaused
	case "starting", "resuming", "restoring":
		return VMStatusStarting
	default:
		return VMStatusUnknown
	}
}

func VMProviderLabel(provider string) string {
	switch NormalizeVMProvider(provider) {
	case VMProviderHyperV:
		return "Hyper-V"
	case VMProviderVirtualBox:
		return "VirtualBox"
	case VMProviderVMware:
		return "VMware"
	case VMProviderWSL:
		return "WSL"
	case VMProviderCustom:
		return "云服务器"
	default:
		return provider
	}
}
