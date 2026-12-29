//go:build darwin || linux

package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

const unixVersionTimeout = 8 * time.Second

// unixVersionPattern matches the first dotted number in tool output, which is
// the version on every command in the table below.
var unixVersionPattern = regexp.MustCompile(`\d+(?:\.\d+){1,3}`)

type unixEnvironmentTool struct {
	kind  string
	args  []string
	names []string
}

// unixEnvironmentTools lists the toolchains a Mac or Linux developer usually
// has. Discovery is PATH based: the login-shell PATH is merged into the runner
// at startup, so Homebrew, nvm and pyenv are already included.
var unixEnvironmentTools = []unixEnvironmentTool{
	{kind: domain.EnvironmentTypeGit, names: []string{"git"}, args: []string{"--version"}},
	{kind: domain.EnvironmentTypeNode, names: []string{"node"}, args: []string{"--version"}},
	{kind: domain.EnvironmentTypePython, names: []string{"python3", "python"}, args: []string{"--version"}},
	{kind: domain.EnvironmentTypeJava, names: []string{"java"}, args: []string{"-version"}},
	{kind: "go", names: []string{"go"}, args: []string{"version"}},
	{kind: "rust", names: []string{"rustc"}, args: []string{"--version"}},
	{kind: "dotnet", names: []string{"dotnet"}, args: []string{"--version"}},
	{kind: "ruby", names: []string{"ruby"}, args: []string{"--version"}},
	{kind: "php", names: []string{"php"}, args: []string{"--version"}},
	{kind: "deno", names: []string{"deno"}, args: []string{"--version"}},
	{kind: "bun", names: []string{"bun"}, args: []string{"--version"}},
	{kind: "kotlin", names: []string{"kotlinc"}, args: []string{"-version"}},
	{kind: "maven", names: []string{"mvn"}, args: []string{"-version"}},
	{kind: "gradle", names: []string{"gradle"}, args: []string{"--version"}},
	{kind: "dart", names: []string{"dart"}, args: []string{"--version"}},
	{kind: "elixir", names: []string{"elixir"}, args: []string{"--version"}},
}

// unixAgents are the coding agents the Windows build also recognises. The
// variant feeds the icon mapping in the frontend.
var unixAgents = []struct {
	name        string
	executables []string
}{
	{name: "Claude Code", executables: []string{"claude"}},
	{name: "Codex", executables: []string{"codex"}},
	{name: "Hermes Agent", executables: []string{"hermes"}},
	{name: "Qoder CN", executables: []string{"qoderclicn"}},
	{name: "Qoder", executables: []string{"qodercli"}},
	{name: "Cursor Agent", executables: []string{"cursor-agent"}},
	{name: "Antigravity", executables: []string{"antigravity"}},
}

// DetectEnvironments looks up the developer toolchains available on PATH.
func DetectEnvironments() ([]domain.EnvironmentEntry, error) {
	entries := make([]domain.EnvironmentEntry, 0, len(unixEnvironmentTools)+len(unixAgents))
	seen := make(map[string]struct{}, len(entries))

	for _, tool := range unixEnvironmentTools {
		for _, name := range tool.names {
			path, err := exec.LookPath(name)
			if err != nil || !isRegularFile(path) {
				continue
			}
			path = filepath.Clean(path)
			if _, duplicate := seen[path]; duplicate {
				break
			}
			seen[path] = struct{}{}
			version, err := unixEnvironmentVersion(path, tool.args)
			if err != nil {
				// Apple ships shims such as /usr/bin/git and /usr/bin/java that
				// only prompt for developer tools; they cannot run, so they are
				// not listed instead of showing an empty version.
				continue
			}
			entries = append(entries, unixEnvironmentEntry(tool.kind, "", path, version))
			break
		}
	}

	for _, agent := range unixAgents {
		for _, name := range agent.executables {
			path, err := exec.LookPath(name)
			if err != nil || !isRegularFile(path) {
				continue
			}
			path = filepath.Clean(path)
			if _, duplicate := seen[path]; duplicate {
				break
			}
			seen[path] = struct{}{}
			version, err := unixEnvironmentVersion(path, []string{"--version"})
			if err != nil {
				continue
			}
			entries = append(entries, unixEnvironmentEntry(domain.EnvironmentTypeAgent, agent.name, path, version))
			break
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		left := unixEnvironmentKindOrder(entries[i].Type)
		right := unixEnvironmentKindOrder(entries[j].Type)
		if left != right {
			return left < right
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries, nil
}

// DetectEnvironmentVersion reads the version of a manually added executable.
func DetectEnvironmentVersion(kind, executable string) (string, error) {
	path := strings.TrimSpace(executable)
	if path == "" {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentExecutablePathRequired))
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentExecutableIsDirectory))
	}
	if !isRegularFile(path) {
		resolved, err := exec.LookPath(filepath.Base(path))
		if err != nil {
			return "", errors.New(i18n.Tf(i18n.KeyEnvironmentExecutableMissing))
		}
		path = resolved
	}
	return unixEnvironmentVersion(path, unixVersionArgs(kind))
}

func unixEnvironmentEntry(kind, variant, path, version string) domain.EnvironmentEntry {
	name := domain.EnvironmentTypeLabel(kind)
	if variant != "" {
		name = variant
	}
	return domain.EnvironmentEntry{
		ID:           unixEnvironmentID(kind, variant, path),
		Name:         name,
		Type:         kind,
		Version:      version,
		Executable:   path,
		InstallPath:  filepath.Dir(path),
		Source:       domain.EnvironmentSourceDetected,
		SourceDetail: unixEnvironmentSourceDetail(path),
		Variant:      variant,
		Active:       true,
		Available:    true,
	}
}

// unixEnvironmentSourceDetail names the package source so the row explains where
// the tool came from.
func unixEnvironmentSourceDetail(path string) string {
	switch {
	case strings.Contains(path, "/Cellar/"), strings.Contains(path, "/homebrew/"):
		return "Homebrew"
	case strings.HasPrefix(path, "/opt/homebrew/"), strings.HasPrefix(path, "/usr/local/"):
		return "Homebrew"
	case strings.HasPrefix(path, "/snap/"):
		return "Snap"
	case strings.HasPrefix(path, "/nix/store/"):
		return "Nix"
	default:
		return "PATH"
	}
}

func unixEnvironmentID(kind, variant, path string) string {
	identity := kind
	if variant != "" {
		identity = kind + "-" + variant
	}
	identity = strings.ToLower(strings.NewReplacer(" ", "-", "/", "-", "\\", "-").Replace(identity))
	identity = strings.Trim(identity, "-")
	if identity == "" {
		return "detected-" + filepath.Base(path)
	}
	return "detected-" + identity
}

func unixVersionArgs(kind string) []string {
	normalized := domain.NormalizeEnvironmentType(kind)
	for _, tool := range unixEnvironmentTools {
		if tool.kind == normalized {
			return tool.args
		}
	}
	return []string{"--version"}
}

func unixEnvironmentKindOrder(kind string) int {
	order := []string{
		domain.EnvironmentTypeGit,
		domain.EnvironmentTypeNode,
		domain.EnvironmentTypeNVM,
		domain.EnvironmentTypePython,
		domain.EnvironmentTypeJava,
		"go", "rust", "dotnet", "ruby", "php", "deno", "bun",
		"kotlin", "maven", "gradle", "dart", "elixir", "cpp", "other",
		domain.EnvironmentTypeAgent,
	}
	for index, name := range order {
		if name == kind {
			return index
		}
	}
	return len(order)
}

// unixEnvironmentVersion runs the tool once and extracts the first version.
// Output on stderr is included because java and kotlinc report there.
func unixEnvironmentVersion(executable string, args []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), unixVersionTimeout)
	defer cancel()

	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = filepath.Dir(executable)
	output, err := command.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentVersionDetectTimeout))
	}
	if version := unixVersionPattern.FindString(string(output)); version != "" {
		return version, nil
	}
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeyEnvironmentVersionDetectFailed), err)
	}
	// The command worked but printed nothing we recognise: keep the entry with
	// an empty version rather than hiding a tool that is actually installed.
	return "", nil
}
