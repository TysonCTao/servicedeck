package domain

import "strings"

const (
	EnvironmentSourceDetected = "detected"
	EnvironmentSourceManual   = "manual"

	EnvironmentTypeGit    = "git"
	EnvironmentTypeNode   = "node"
	EnvironmentTypePython = "python"
	EnvironmentTypeJava   = "java"
	EnvironmentTypeNVM    = "nvm"
	EnvironmentTypeAgent  = "agent"
	EnvironmentTypeOther  = "other"

	// SourceDetailRemoteScan marks an entry discovered on a remote server.
	// The display text stays in SourceDetail until the i18n catalog lands.
	SourceDetailRemoteScan = "remote-scan"
)

// EnvironmentEntry describes an installed development toolchain. Detected
// entries are refreshed from Windows registry/PATH data; manual entries are
// owned by the user and are never overwritten by detection.
type EnvironmentEntry struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Type             string `json:"type"`
	Version          string `json:"version"`
	Executable       string `json:"executable"`
	InstallPath      string `json:"installPath"`
	Source           string `json:"source"`
	SourceDetail     string `json:"sourceDetail,omitempty"`
	SourceDetailKind string `json:"sourceDetailKind,omitempty"`
	Variant          string `json:"variant,omitempty"`
	Active           bool   `json:"active,omitempty"`
	Available        bool   `json:"available"`
	Notes            string `json:"notes,omitempty"`
	Error            string `json:"error,omitempty"`
}

type EnvironmentInput struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Version     string `json:"version"`
	Executable  string `json:"executable"`
	InstallPath string `json:"installPath"`
	Notes       string `json:"notes"`
}

type EnvironmentState struct {
	Items         []EnvironmentEntry `json:"items"`
	LastScannedAt string             `json:"lastScannedAt"`
}

func NormalizeEnvironmentType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case EnvironmentTypeGit, "git for windows":
		return EnvironmentTypeGit
	case EnvironmentTypeNode, "nodejs", "node.js":
		return EnvironmentTypeNode
	case EnvironmentTypeNVM, "nvm-windows", "nvm for windows", "node version manager":
		return EnvironmentTypeNVM
	case EnvironmentTypeAgent, "claude", "claude code", "codex", "codex cli":
		return EnvironmentTypeAgent
	case EnvironmentTypePython, "python3", "python2":
		return EnvironmentTypePython
	case EnvironmentTypeJava, "jdk", "jre":
		return EnvironmentTypeJava
	case "go", "golang":
		return "go"
	case "rust":
		return "rust"
	case "dotnet", ".net", "dot-net":
		return "dotnet"
	case "ruby":
		return "ruby"
	case "php":
		return "php"
	case "deno":
		return "deno"
	case "bun":
		return "bun"
	case "kotlin":
		return "kotlin"
	case "scala":
		return "scala"
	case "cpp", "c++", "c/c++", "cplusplus":
		return "cpp"
	case "r", "rlang":
		return "r"
	case "dart":
		return "dart"
	case "lua":
		return "lua"
	case "perl":
		return "perl"
	case "elixir":
		return "elixir"
	case "maven":
		return "maven"
	case "gradle":
		return "gradle"
	default:
		return EnvironmentTypeOther
	}
}

func EnvironmentTypeLabel(value string) string {
	switch NormalizeEnvironmentType(value) {
	case EnvironmentTypeGit:
		return "Git"
	case EnvironmentTypeNode:
		return "Node.js"
	case EnvironmentTypeNVM:
		return "NVM"
	case EnvironmentTypeAgent:
		return "Agent"
	case EnvironmentTypePython:
		return "Python"
	case EnvironmentTypeJava:
		return "Java"
	case "go":
		return "Go"
	case "rust":
		return "Rust"
	case "dotnet":
		return ".NET"
	case "ruby":
		return "Ruby"
	case "php":
		return "PHP"
	case "deno":
		return "Deno"
	case "bun":
		return "Bun"
	case "kotlin":
		return "Kotlin"
	case "scala":
		return "Scala"
	case "cpp":
		return "C/C++"
	case "r":
		return "R"
	case "dart":
		return "Dart"
	case "lua":
		return "Lua"
	case "perl":
		return "Perl"
	case "elixir":
		return "Elixir"
	case "maven":
		return "Maven"
	case "gradle":
		return "Gradle"
	default:
		return "其他环境"
	}
}
