//go:build darwin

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

const darwinVersionTimeout = 8 * time.Second

// darwinVersionPattern matches the first dotted number in tool output, which is
// the version on every command in the table below.
var darwinVersionPattern = regexp.MustCompile(`\d+(?:\.\d+){1,3}`)

type darwinEnvironmentTool struct {
	kind string
	args []string
	// names are tried in order; the first one on PATH wins.
	names []string
}

// darwinEnvironmentTools lists the toolchains a Mac developer usually has.
// Discovery is PATH based: the login-shell PATH is merged into the runner at
// startup, so Homebrew and version managers are already included.
var darwinEnvironmentTools = []darwinEnvironmentTool{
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

// darwinAgents are the coding agents the Windows build also recognises. Their
// variant feeds the icon mapping in the frontend.
var darwinAgents = []struct {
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
	entries := make([]domain.EnvironmentEntry, 0, len(darwinEnvironmentTools)+len(darwinAgents))
	seen := make(map[string]struct{}, len(entries))

	for _, tool := range darwinEnvironmentTools {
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
			version, _ := darwinEnvironmentVersion(path, tool.args)
			entries = append(entries, darwinEnvironmentEntry(tool.kind, "", path, version))
			break
		}
	}

	for _, agent := range darwinAgents {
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
			version, _ := darwinEnvironmentVersion(path, []string{"--version"})
			entries = append(entries, darwinEnvironmentEntry(domain.EnvironmentTypeAgent, agent.name, path, version))
			break
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		left := darwinEnvironmentKindOrder(entries[i].Type)
		right := darwinEnvironmentKindOrder(entries[j].Type)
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
	return darwinEnvironmentVersion(path, darwinVersionArgs(kind))
}

func darwinEnvironmentEntry(kind, variant, path, version string) domain.EnvironmentEntry {
	name := domain.EnvironmentTypeLabel(kind)
	if variant != "" {
		name = variant
	}
	detail := "PATH"
	switch {
	case strings.Contains(path, "/Cellar/"), strings.Contains(path, "/homebrew/"):
		detail = "Homebrew"
	case strings.HasPrefix(path, "/usr/local/"):
		detail = "Homebrew"
	}
	return domain.EnvironmentEntry{
		ID:           darwinEnvironmentID(kind, variant, path),
		Name:         name,
		Type:         kind,
		Version:      version,
		Executable:   path,
		InstallPath:  filepath.Dir(path),
		Source:       domain.EnvironmentSourceDetected,
		SourceDetail: detail,
		Variant:      variant,
		Active:       true,
		Available:    true,
	}
}

func darwinEnvironmentID(kind, variant, path string) string {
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

func darwinVersionArgs(kind string) []string {
	for _, tool := range darwinEnvironmentTools {
		if tool.kind == domain.NormalizeEnvironmentType(kind) {
			return tool.args
		}
	}
	if domain.NormalizeEnvironmentType(kind) == domain.EnvironmentTypeAgent {
		return []string{"--version"}
	}
	return []string{"--version"}
}

func darwinEnvironmentKindOrder(kind string) int {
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

// darwinEnvironmentVersion runs the tool once and extracts the first version.
// Output on stderr is included because java and kotlinc report there.
func darwinEnvironmentVersion(executable string, args []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), darwinVersionTimeout)
	defer cancel()

	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = filepath.Dir(executable)
	output, err := command.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentVersionDetectTimeout))
	}
	if version := darwinVersionPattern.FindString(string(output)); version != "" {
		return version, nil
	}
	if err != nil {
		return "", fmt.Errorf("%s%w", i18n.Tf(i18n.KeyEnvironmentVersionDetectFailed), err)
	}
	return "", errors.New(i18n.Tf(i18n.KeyEnvironmentVersionOutputUnrecognized))
}
