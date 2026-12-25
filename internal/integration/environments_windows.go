//go:build windows

package integration

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows/registry"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
)

const (
	environmentVersionTimeout = 8 * time.Second
	environmentCreateNoWindow = 0x08000000
)

var environmentVersionPattern = regexp.MustCompile(`(?i)(\d+(?:\.\d+)+(?:[._-][0-9A-Za-z]+)*(?:\+[0-9A-Za-z.-]+)?)`)

var environmentDetectionKinds = []string{
	domain.EnvironmentTypeGit,
	domain.EnvironmentTypeNode,
	domain.EnvironmentTypeNVM,
	domain.EnvironmentTypePython,
	domain.EnvironmentTypeJava,
	"go", "rust", "dotnet", "ruby", "php", "deno", "bun",
	"kotlin", "scala", "cpp", "r", "dart", "lua", "perl",
	"elixir", "maven", "gradle",
}

var environmentPathExecutables = map[string][]string{
	domain.EnvironmentTypeGit:    {"git.exe"},
	domain.EnvironmentTypeNode:   {"node.exe"},
	domain.EnvironmentTypeNVM:    {"nvm.exe"},
	domain.EnvironmentTypeAgent:  allAgentExecutableNames(),
	domain.EnvironmentTypePython: {"python.exe", "python3.exe"},
	domain.EnvironmentTypeJava:   {"java.exe"},
	"go":                         {"go.exe"},
	"rust":                       {"rustc.exe"},
	"dotnet":                     {"dotnet.exe"},
	"ruby":                       {"ruby.exe"},
	"php":                        {"php.exe"},
	"deno":                       {"deno.exe"},
	"bun":                        {"bun.exe"},
	"kotlin":                     {"kotlinc.bat", "kotlinc.cmd", "kotlinc.exe"},
	"scala":                      {"scalac.bat", "scalac.cmd", "scala.bat", "scala.cmd"},
	"cpp":                        {"g++.exe", "clang++.exe", "gcc.exe", "clang.exe", "cl.exe"},
	"r":                          {"Rscript.exe"},
	"dart":                       {"dart.exe"},
	"lua":                        {"lua.exe"},
	"perl":                       {"perl.exe"},
	"elixir":                     {"elixir.bat", "elixir.cmd", "elixir.exe"},
	"maven":                      {"mvn.cmd", "mvn.bat"},
	"gradle":                     {"gradle.bat", "gradle.cmd"},
}

type environmentCandidate struct {
	Kind         string
	Name         string
	Variant      string
	Executable   string
	InstallPath  string
	SourceDetail string
}

type environmentCollector struct {
	items []environmentCandidate
	seen  map[string]struct{}
}

type environmentVersionResult struct {
	version string
	err     error
}

type installedProgram struct {
	name            string
	installLocation string
	displayIcon     string
}

func (c *environmentCollector) add(kind, name, variant, executable, installPath, sourceDetail string) {
	executable = strings.TrimSpace(executable)
	if executable == "" {
		return
	}
	if absolute, err := filepath.Abs(executable); err == nil {
		executable = absolute
	}
	executable = filepath.Clean(executable)
	executable = canonicalEnvironmentExecutable(executable)
	if info, err := os.Stat(executable); err != nil || info.IsDir() {
		return
	}
	kind = domain.NormalizeEnvironmentType(kind)
	key := strings.ToLower(kind + "|" + executable)
	if _, exists := c.seen[key]; exists {
		return
	}
	c.seen[key] = struct{}{}
	if installPath == "" {
		installPath = environmentInstallPath(kind, executable)
	}
	if name == "" {
		name = domain.EnvironmentTypeLabel(kind)
	}
	c.items = append(c.items, environmentCandidate{
		Kind:         kind,
		Name:         name,
		Variant:      variant,
		Executable:   executable,
		InstallPath:  filepath.Clean(installPath),
		SourceDetail: sourceDetail,
	})
}

func environmentInstallPath(kind, executable string) string {
	dir := filepath.Dir(filepath.Clean(executable))
	base := strings.ToLower(filepath.Base(dir))
	if base == "bin" || (domain.NormalizeEnvironmentType(kind) == domain.EnvironmentTypeGit && base == "cmd") {
		return filepath.Dir(dir)
	}
	return dir
}

func environmentTypeName(kind, executable string) string {
	if kind == "cpp" {
		switch strings.ToLower(filepath.Base(executable)) {
		case "g++.exe", "gcc.exe":
			return "GCC"
		case "clang++.exe", "clang.exe":
			return "Clang"
		case "cl.exe":
			return "MSVC"
		}
	}
	return domain.EnvironmentTypeLabel(kind)
}

func addDefaultEnvironmentCandidate(collector *environmentCollector, kind, executable, installPath, sourceDetail string) {
	collector.add(kind, environmentTypeName(kind, executable), "", executable, installPath, sourceDetail)
}

// DetectEnvironments discovers registered development toolchains. It is
// read-only: no PATH, registry values or environment variables are modified.
// Version information is read from the installed executable.
func DetectEnvironments() ([]domain.EnvironmentEntry, error) {
	collector := &environmentCollector{seen: make(map[string]struct{})}
	collectNVMEnvironmentCandidates(collector)
	collectAgentEnvironmentCandidates(collector)
	collectRegistryEnvironmentCandidates(collector)
	collectJAVAHomeCandidate(collector)
	collectUninstallEnvironmentCandidates(collector)
	collectAdditionalEnvironmentCandidates(collector)

	versions := make(map[string]environmentVersionResult)
	getVersion := func(kind, executable string) environmentVersionResult {
		key := strings.ToLower(kind + "|" + filepath.Clean(executable))
		if result, ok := versions[key]; ok {
			return result
		}
		version, err := runEnvironmentVersion(kind, executable)
		result := environmentVersionResult{version: version, err: err}
		versions[key] = result
		return result
	}

	entries := make([]domain.EnvironmentEntry, 0, len(collector.items))
	seenEntries := make(map[string]struct{}, len(collector.items))
	for _, candidate := range collector.items {
		key := strings.ToLower(candidate.Kind + "|" + candidate.Executable)
		if _, exists := seenEntries[key]; exists {
			continue
		}
		seenEntries[key] = struct{}{}
		result := getVersion(candidate.Kind, candidate.Executable)
		entry := domain.EnvironmentEntry{
			ID:           environmentDetectedID(candidate.Kind, candidate.Executable),
			Name:         candidate.Name,
			Type:         candidate.Kind,
			Variant:      candidate.Variant,
			Version:      result.version,
			Executable:   candidate.Executable,
			InstallPath:  candidate.InstallPath,
			Source:       domain.EnvironmentSourceDetected,
			SourceDetail: candidate.SourceDetail,
			Available:    true,
		}
		if result.err != nil {
			entry.Error = result.err.Error()
		}
		entries = append(entries, entry)
	}

	entries = markPathEnvironments(entries, seenEntries, getVersion)
	entries = markAgentPathEnvironments(entries)
	sort.SliceStable(entries, func(i, j int) bool {
		leftOrder := environmentKindOrder(entries[i].Type)
		rightOrder := environmentKindOrder(entries[j].Type)
		if leftOrder != rightOrder {
			return leftOrder < rightOrder
		}
		if entries[i].Active != entries[j].Active {
			return entries[i].Active
		}
		if entries[i].Variant != entries[j].Variant {
			return environmentVariantOrder(entries[i].Variant) < environmentVariantOrder(entries[j].Variant)
		}
		if entries[i].Version != entries[j].Version {
			return environmentVersionCompare(entries[i].Version, entries[j].Version) > 0
		}
		return strings.ToLower(entries[i].InstallPath) < strings.ToLower(entries[j].InstallPath)
	})
	return entries, nil
}

func markPathEnvironments(entries []domain.EnvironmentEntry, seenEntries map[string]struct{}, getVersion func(string, string) environmentVersionResult) []domain.EnvironmentEntry {
	activePaths := make(map[string]string, len(environmentDetectionKinds))
	for _, kind := range environmentDetectionKinds {
		activePaths[kind] = detectEnvironmentOnPath(kind)
	}

	for _, kind := range environmentDetectionKinds {
		activeExecutable := activePaths[kind]
		if activeExecutable == "" {
			continue
		}
		activeExecutable = canonicalEnvironmentExecutable(activeExecutable)
		activeKey := strings.ToLower(activeExecutable)
		activeVersion := ""

		foundByPath := -1
		for index := range entries {
			if entries[index].Type == kind && strings.ToLower(entries[index].Executable) == activeKey {
				foundByPath = index
				break
			}
		}
		if foundByPath >= 0 {
			entries[foundByPath].Active = true
			continue
		}

		if kind == domain.EnvironmentTypeJava {
			activeVersion = getVersion(kind, activeExecutable).version
			match := -1
			for index := range entries {
				if entries[index].Type != kind || entries[index].Version == "" || activeVersion == "" {
					continue
				}
				if entries[index].Version != activeVersion {
					continue
				}
				if match < 0 || entries[index].Variant == "JDK" && entries[match].Variant != "JDK" {
					match = index
				}
			}
			if match >= 0 {
				entries[match].Active = true
				continue
			}
		}
		if kind == domain.EnvironmentTypeNode {
			activeVersion = getVersion(kind, activeExecutable).version
			match := -1
			for index := range entries {
				if entries[index].Type != kind || entries[index].Variant != "NVM" || entries[index].Version == "" || activeVersion == "" {
					continue
				}
				if entries[index].Version == activeVersion {
					match = index
					break
				}
			}
			if match >= 0 {
				entries[match].Active = true
				continue
			}
		}

		result := getVersion(kind, activeExecutable)
		key := strings.ToLower(kind + "|" + activeExecutable)
		if _, exists := seenEntries[key]; exists {
			continue
		}
		seenEntries[key] = struct{}{}
		variant := ""
		name := environmentTypeName(kind, activeExecutable)
		if kind == domain.EnvironmentTypeJava {
			if environmentHasJavac(activeExecutable) {
				variant = "JDK"
				name = "Java JDK"
			} else {
				variant = "JRE"
				name = "Java JRE"
			}
		}
		entry := domain.EnvironmentEntry{
			ID:           environmentDetectedID(kind, activeExecutable),
			Name:         name,
			Type:         kind,
			Variant:      variant,
			Version:      result.version,
			Executable:   activeExecutable,
			InstallPath:  environmentInstallPath(kind, activeExecutable),
			Source:       domain.EnvironmentSourceDetected,
			SourceDetail: "环境变量 PATH",
			Active:       true,
			Available:    true,
		}
		if result.err != nil {
			entry.Error = result.err.Error()
		}
		entries = append(entries, entry)
	}
	return entries
}

func environmentKindOrder(kind string) int {
	for index, supported := range environmentDetectionKinds {
		if supported == kind {
			return index
		}
	}
	return len(environmentDetectionKinds)
}

func environmentVariantOrder(variant string) int {
	switch variant {
	case "JDK":
		return 0
	case "JRE":
		return 1
	default:
		return 2
	}
}

func environmentVersionCompare(left, right string) int {
	leftParts := strings.FieldsFunc(left, func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == '+' })
	rightParts := strings.FieldsFunc(right, func(r rune) bool { return r == '.' || r == '_' || r == '-' || r == '+' })
	limit := len(leftParts)
	if len(rightParts) > limit {
		limit = len(rightParts)
	}
	for index := 0; index < limit; index++ {
		leftPart, rightPart := "0", "0"
		if index < len(leftParts) {
			leftPart = leftParts[index]
		}
		if index < len(rightParts) {
			rightPart = rightParts[index]
		}
		leftNumber, leftErr := parseVersionPart(leftPart)
		rightNumber, rightErr := parseVersionPart(rightPart)
		if leftErr == nil && rightErr == nil {
			if leftNumber != rightNumber {
				if leftNumber > rightNumber {
					return 1
				}
				return -1
			}
			continue
		}
		comparison := strings.Compare(strings.ToLower(leftPart), strings.ToLower(rightPart))
		if comparison != 0 {
			return comparison
		}
	}
	return 0
}

func parseVersionPart(value string) (int, error) {
	number := 0
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, fmt.Errorf("not numeric")
		}
		number = number*10 + int(char-'0')
	}
	return number, nil
}

func canonicalEnvironmentExecutable(path string) string {
	cleaned := filepath.Clean(path)
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil && strings.TrimSpace(resolved) != "" {
		return filepath.Clean(resolved)
	}
	return cleaned
}

// collectNVMEnvironmentCandidates discovers Node.js versions installed by
// nvm-windows. Each vX.Y.Z directory under the nvm root contains its own
// node.exe, so all installed versions are collected as Node.js environments.
func collectNVMEnvironmentCandidates(collector *environmentCollector) {
	for _, root := range nvmRootCandidates() {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := strings.TrimSpace(entry.Name())
			if !isNVMVersionDirectoryName(name) {
				continue
			}
			executable := filepath.Join(root, name, "node.exe")
			if !environmentFileExists(executable) {
				continue
			}
			collector.add(domain.EnvironmentTypeNode, "Node.js", "NVM", executable, "", "nvm-windows")
		}
		nvmExecutable := filepath.Join(root, "nvm.exe")
		if environmentFileExists(nvmExecutable) {
			collector.add(domain.EnvironmentTypeNVM, "NVM", "", nvmExecutable, root, "nvm-windows")
		}
	}
}

func isNVMVersionDirectoryName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	start := 0
	if name[0] == 'v' || name[0] == 'V' {
		start = 1
	}
	if start >= len(name) || name[start] < '0' || name[start] > '9' {
		return false
	}
	value := name[start:]
	core := value
	prerelease := ""
	if dash := strings.IndexByte(value, '-'); dash >= 0 {
		core = value[:dash]
		prerelease = value[dash+1:]
		if prerelease == "" {
			return false
		}
		for _, char := range prerelease {
			isLetter := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
			if !isLetter && (char < '0' || char > '9') && char != '.' && char != '-' && char != '_' {
				return false
			}
		}
	}
	if !strings.Contains(core, ".") {
		return false
	}
	for _, part := range strings.Split(core, ".") {
		if part == "" {
			return false
		}
		for _, char := range part {
			if char < '0' || char > '9' {
				return false
			}
		}
	}
	return true
}

func nvmRootCandidates() []string {
	roots := make([]string, 0, 8)
	appendRoot := func(root string) {
		root = cleanEnvironmentPath(root)
		if root == "" || !filepath.IsAbs(root) {
			return
		}
		for _, existing := range roots {
			if strings.EqualFold(existing, root) {
				return
			}
		}
		roots = append(roots, root)
	}

	appendRoot(os.Getenv("NVM_HOME"))
	if appData := cleanEnvironmentPath(os.Getenv("APPDATA")); appData != "" {
		appendRoot(filepath.Join(appData, "nvm"))
	}
	if programFiles := cleanEnvironmentPath(os.Getenv("ProgramFiles")); programFiles != "" {
		appendRoot(filepath.Join(programFiles, "nvm"))
	}
	appendRoot(`C:\nvm4w`)
	if symlink := cleanEnvironmentPath(os.Getenv("NVM_SYMLINK")); symlink != "" {
		if resolved, err := filepath.EvalSymlinks(symlink); err == nil {
			resolved = filepath.Clean(resolved)
			if !strings.EqualFold(resolved, symlink) {
				appendRoot(filepath.Dir(resolved))
			}
		}
	}

	for index := 0; index < len(roots); index++ {
		if configured := readNVMSettingsRoot(filepath.Join(roots[index], "settings.txt")); configured != "" {
			appendRoot(configured)
		}
	}
	return roots
}

func readNVMSettingsRoot(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		separator := strings.Index(line, ":")
		if separator < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:separator]))
		if key != "root" {
			continue
		}
		root := strings.TrimSpace(line[separator+1:])
		root = strings.Trim(root, `"'`)
		return root
	}
	return ""
}

type agentDefinition struct {
	Name            string
	Variant         string
	ExecutableNames []string
}

var agentDefinitions = []agentDefinition{
	{Name: "Claude Code", Variant: "Claude Code", ExecutableNames: []string{"claude.exe", "claude.cmd"}},
	{Name: "Codex", Variant: "Codex", ExecutableNames: []string{"codex.exe", "codex.cmd"}},
	{Name: "Hermes Agent", Variant: "Hermes Agent", ExecutableNames: []string{"hermes.exe", "hermes.cmd"}},
	{Name: "Qoder CN", Variant: "Qoder CN", ExecutableNames: []string{"qoderclicn.exe", "qoderclicn.cmd"}},
	{Name: "Qoder", Variant: "Qoder", ExecutableNames: []string{"qodercli.exe", "qodercli.cmd"}},
	{Name: "Cursor", Variant: "Cursor", ExecutableNames: []string{"cursor.exe", "cursor.cmd"}},
	{Name: "Cursor Agent", Variant: "Cursor Agent", ExecutableNames: []string{"cursor-agent.exe", "cursor-agent.cmd"}},
	{Name: "Antigravity", Variant: "Antigravity", ExecutableNames: []string{"antigravity.exe", "antigravity.cmd"}},
}

var agentExecutableNames = allAgentExecutableNames()

func allAgentExecutableNames() []string {
	names := make([]string, 0)
	for _, agent := range agentDefinitions {
		names = append(names, agent.ExecutableNames...)
	}
	return names
}

// collectAgentEnvironmentCandidates discovers coding-agent CLIs from PATH and
// common local/global install directories. Agent CLIs installed by npm inside
// nvm's per-version folders are intentionally not enumerated: those folders
// retain stale CLIs for every historical Node.js version. The currently active
// nvm CLI is still found through PATH (nvm's symlink resolves to its version).
// All of them share the "agent" environment type, so they are grouped under
// the Agent category while keeping their own names, versions and icons.
func collectAgentEnvironmentCandidates(collector *environmentCollector) {
	for _, name := range agentExecutableNames {
		if path, err := exec.LookPath(name); err == nil && path != "" {
			addAgentEnvironmentCandidate(collector, path, "环境变量 PATH")
		}
	}

	directories := make([]string, 0, 4)
	appendDirectory := func(directory string) {
		directory = cleanEnvironmentPath(directory)
		if directory == "" || !filepath.IsAbs(directory) {
			return
		}
		directories = append(directories, directory)
	}
	if appData := cleanEnvironmentPath(os.Getenv("APPDATA")); appData != "" {
		appendDirectory(filepath.Join(appData, "npm"))
	}
	if localAppData := cleanEnvironmentPath(os.Getenv("LOCALAPPDATA")); localAppData != "" {
		appendDirectory(filepath.Join(localAppData, "pnpm"))
		appendDirectory(filepath.Join(localAppData, "Programs", "antigravity"))
		appendDirectory(filepath.Join(localAppData, "Programs", "cursor", "resources", "app", "bin"))
		appendDirectory(filepath.Join(localAppData, "hermes", "hermes-agent", "venv", "Scripts"))
	}
	appendDirectory(os.Getenv("PNPM_HOME"))
	appendDirectory(os.Getenv("NPM_CONFIG_PREFIX"))
	if userProfile := cleanEnvironmentPath(os.Getenv("USERPROFILE")); userProfile != "" {
		appendDirectory(filepath.Join(userProfile, ".qoder-cn", "bin", "qoderclicn"))
	}
	for _, directory := range directories {
		for _, name := range agentExecutableNames {
			executable := filepath.Join(directory, name)
			if environmentFileExists(executable) {
				addAgentEnvironmentCandidate(collector, executable, "全局 CLI 目录")
			}
		}
	}
}

func addAgentEnvironmentCandidate(collector *environmentCollector, executable, sourceDetail string) {
	name, variant, ok := agentEnvironmentIdentity(executable)
	if !ok {
		return
	}
	collector.add(domain.EnvironmentTypeAgent, name, variant, executable, "", sourceDetail)
}

func agentEnvironmentIdentity(executable string) (name, variant string, ok bool) {
	base := strings.ToLower(filepath.Base(executable))
	for _, agent := range agentDefinitions {
		for _, executableName := range agent.ExecutableNames {
			if base == strings.ToLower(executableName) {
				return agent.Name, agent.Variant, true
			}
		}
	}
	return "", "", false
}

// markAgentPathEnvironments marks each Agent entry whose executable is the
// currently resolved CLI from PATH. Agent has two independent CLIs under one
// environment type, so they are matched separately instead of using the
// single-executable environmentDetectionKinds pass.
func markAgentPathEnvironments(entries []domain.EnvironmentEntry) []domain.EnvironmentEntry {
	active := make(map[string]struct{})
	for _, name := range agentExecutableNames {
		path, err := exec.LookPath(name)
		if err != nil || path == "" {
			continue
		}
		active[strings.ToLower(canonicalEnvironmentExecutable(path))] = struct{}{}
	}
	if len(active) == 0 {
		return entries
	}
	for index := range entries {
		if entries[index].Type != domain.EnvironmentTypeAgent {
			continue
		}
		if _, exists := active[strings.ToLower(entries[index].Executable)]; exists {
			entries[index].Active = true
		}
	}
	return entries
}

func collectRegistryEnvironmentCandidates(collector *environmentCollector) {
	roots := []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER}

	for _, root := range roots {
		forEachRegistryView(root, `SOFTWARE\GitForWindows`, func(key registry.Key) {
			installPath := readRegistryString(key, "InstallPath")
			addGitEnvironmentCandidate(collector, installPath, "Windows 注册表")
		})
		forEachRegistryView(root, `SOFTWARE\Node.js`, func(key registry.Key) {
			installPath := readRegistryString(key, "InstallPath")
			addNodeEnvironmentCandidate(collector, installPath, "Windows 注册表")
		})
		forEachRegistryView(root, `SOFTWARE\Python\PythonCore`, func(core registry.Key) {
			versions, err := core.ReadSubKeyNames(-1)
			if err != nil {
				return
			}
			for _, version := range versions {
				installKey, err := registry.OpenKey(core, version+`\InstallPath`, registry.READ)
				if err != nil {
					continue
				}
				executable := readRegistryString(installKey, "ExecutablePath")
				if executable == "" {
					installPath := readRegistryString(installKey, "")
					if installPath == "" {
						installPath = readRegistryString(installKey, "InstallPath")
					}
					if installPath != "" {
						executable = filepath.Join(installPath, "python.exe")
					}
				}
				_ = installKey.Close()
				collector.add(domain.EnvironmentTypePython, "Python", "", executable, "", "Windows 注册表")
			}
		})

		collectJavaRegistryCandidates(collector, root, `SOFTWARE\JavaSoft\JDK`, "JDK")
		collectJavaRegistryCandidates(collector, root, `SOFTWARE\JavaSoft\Java Development Kit`, "JDK")
		collectJavaRegistryCandidates(collector, root, `SOFTWARE\JavaSoft\JDKs`, "JDK")
		collectJavaRegistryCandidates(collector, root, `SOFTWARE\JavaSoft\Java Runtime Environment`, "JRE")
		collectJavaRegistryCandidates(collector, root, `SOFTWARE\JavaSoft\JRE`, "JRE")
		collectJavaRegistryCandidates(collector, root, `SOFTWARE\JavaSoft\JREs`, "JRE")
	}
}

func collectJavaRegistryCandidates(collector *environmentCollector, root registry.Key, path, variant string) {
	forEachRegistryView(root, path, func(key registry.Key) {
		versions, err := key.ReadSubKeyNames(-1)
		if err != nil {
			return
		}
		for _, version := range versions {
			homeKey, err := registry.OpenKey(key, version, registry.READ)
			if err != nil {
				continue
			}
			home := readRegistryString(homeKey, "JavaHome")
			_ = homeKey.Close()
			addJavaEnvironmentCandidate(collector, home, variant, "Windows 注册表")
		}
	})
}

func collectJAVAHomeCandidate(collector *environmentCollector) {
	home := strings.TrimSpace(os.Getenv("JAVA_HOME"))
	if home == "" {
		return
	}
	executable := filepath.Join(home, "bin", "java.exe")
	variant := "JRE"
	if environmentHasJavac(executable) {
		variant = "JDK"
	}
	addJavaEnvironmentCandidate(collector, home, variant, "JAVA_HOME")
}

func collectUninstallEnvironmentCandidates(collector *environmentCollector) {
	for _, program := range listInstalledPrograms() {
		name := strings.TrimSpace(program.name)
		if name == "" {
			continue
		}
		installLocation := strings.TrimSpace(program.installLocation)
		switch {
		case isGitUninstallName(name):
			addGitEnvironmentCandidate(collector, installLocation, "Windows 卸载信息")
		case isNodeUninstallName(name):
			addNodeEnvironmentCandidate(collector, installLocation, "Windows 卸载信息")
		case isJavaJDKUninstallName(name):
			addJavaEnvironmentCandidate(collector, installLocation, "JDK", "Windows 卸载信息")
		case isJavaJREUninstallName(name):
			addJavaEnvironmentCandidate(collector, installLocation, "JRE", "Windows 卸载信息")
		}
		collectAdditionalUninstallCandidate(collector, name, installLocation)
	}
}

func listInstalledPrograms() []installedProgram {
	paths := []string{
		`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
		`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
	}
	roots := []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER}
	programs := make([]installedProgram, 0, 64)
	for _, root := range roots {
		for _, path := range paths {
			forEachRegistryView(root, path, func(key registry.Key) {
				names, err := key.ReadSubKeyNames(-1)
				if err != nil {
					return
				}
				for _, name := range names {
					programKey, err := registry.OpenKey(key, name, registry.READ)
					if err != nil {
						continue
					}
					displayName := readRegistryString(programKey, "DisplayName")
					if displayName == "" {
						_ = programKey.Close()
						continue
					}
					programs = append(programs, installedProgram{
						name:            displayName,
						installLocation: readRegistryString(programKey, "InstallLocation"),
						displayIcon:     readRegistryString(programKey, "DisplayIcon"),
					})
					_ = programKey.Close()
				}
			})
		}
	}
	return programs
}

func addGitEnvironmentCandidate(collector *environmentCollector, installPath, sourceDetail string) {
	installPath = strings.TrimSpace(installPath)
	if installPath == "" {
		return
	}
	for _, executable := range []string{
		filepath.Join(installPath, "cmd", "git.exe"),
		filepath.Join(installPath, "bin", "git.exe"),
	} {
		if environmentFileExists(executable) {
			collector.add(domain.EnvironmentTypeGit, "Git", "", executable, installPath, sourceDetail)
			return
		}
	}
}

func addNodeEnvironmentCandidate(collector *environmentCollector, installPath, sourceDetail string) {
	installPath = strings.TrimSpace(installPath)
	if installPath == "" {
		return
	}
	executable := filepath.Join(installPath, "node.exe")
	collector.add(domain.EnvironmentTypeNode, "Node.js", "", executable, installPath, sourceDetail)
}

func addJavaEnvironmentCandidate(collector *environmentCollector, home, variant, sourceDetail string) {
	home = strings.TrimSpace(home)
	if home == "" {
		return
	}
	executable := filepath.Join(home, "bin", "java.exe")
	if !environmentFileExists(executable) {
		return
	}
	actualVariant := variant
	if environmentHasJavac(executable) {
		actualVariant = "JDK"
	}
	name := "Java " + actualVariant
	if actualVariant == "" {
		name = "Java"
	}
	collector.add(domain.EnvironmentTypeJava, name, actualVariant, executable, home, sourceDetail)
}

func environmentHasJavac(executable string) bool {
	javac := filepath.Join(filepath.Dir(executable), "javac.exe")
	return environmentFileExists(javac)
}

func cleanEnvironmentPath(value string) string {
	value = strings.Trim(strings.TrimSpace(os.ExpandEnv(value)), `"`)
	if value == "" {
		return ""
	}
	value = filepath.Clean(value)
	if len(value) == 2 && value[1] == ':' {
		value += string(os.PathSeparator)
	}
	return value
}

func addEnvironmentCandidatesFromRoot(collector *environmentCollector, kind, root, sourceDetail string, relatives ...string) {
	root = cleanEnvironmentPath(root)
	if root == "" {
		return
	}
	for _, relative := range relatives {
		executable := filepath.Join(root, relative)
		if environmentFileExists(executable) {
			addDefaultEnvironmentCandidate(collector, kind, executable, root, sourceDetail)
			return
		}
	}
}

func addEnvironmentCandidatesFromGlob(collector *environmentCollector, kind, pattern, sourceDetail string) {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return
	}
	for _, executable := range matches {
		if environmentFileExists(executable) {
			addDefaultEnvironmentCandidate(collector, kind, executable, "", sourceDetail)
		}
	}
}

func addEnvironmentInstallCandidate(collector *environmentCollector, kind, installLocation, sourceDetail string, relatives ...string) {
	addEnvironmentCandidatesFromRoot(collector, kind, installLocation, sourceDetail, relatives...)
}

func collectAdditionalEnvironmentCandidates(collector *environmentCollector) {
	addFromEnv := func(kind, envName string, relatives ...string) {
		root := cleanEnvironmentPath(os.Getenv(envName))
		if root == "" {
			return
		}
		addEnvironmentCandidatesFromRoot(collector, kind, root, "环境变量 "+envName, relatives...)
	}

	addFromEnv("go", "GOROOT", `bin\go.exe`)
	addFromEnv("rust", "CARGO_HOME", `bin\rustc.exe`)
	addFromEnv("dotnet", "DOTNET_ROOT", "dotnet.exe")
	addFromEnv("ruby", "RUBY_HOME", `bin\ruby.exe`)
	addFromEnv("php", "PHP_HOME", "php.exe")
	addFromEnv("r", "R_HOME", `bin\Rscript.exe`)
	addFromEnv("dart", "DART_SDK", `bin\dart.exe`)
	addFromEnv("kotlin", "KOTLIN_HOME", `bin\kotlinc.bat`, `bin\kotlinc.cmd`)
	addFromEnv("scala", "SCALA_HOME", `bin\scalac.bat`, `bin\scalac.cmd`, `bin\scala.bat`, `bin\scala.cmd`)
	addFromEnv("maven", "MAVEN_HOME", `bin\mvn.cmd`, `bin\mvn.bat`)
	addFromEnv("maven", "M2_HOME", `bin\mvn.cmd`, `bin\mvn.bat`)
	addFromEnv("gradle", "GRADLE_HOME", `bin\gradle.bat`, `bin\gradle.cmd`)
	addFromEnv("elixir", "ELIXIR_HOME", `bin\elixir.bat`, `bin\elixir.cmd`, `bin\elixir.exe`)

	programFilesRoots := []string{
		cleanEnvironmentPath(os.Getenv("ProgramFiles")),
		cleanEnvironmentPath(os.Getenv("ProgramFiles(x86)")),
	}
	for _, root := range programFilesRoots {
		if root == "" {
			continue
		}
		addEnvironmentCandidatesFromRoot(collector, "go", filepath.Join(root, "Go"), "常用安装目录", `bin\go.exe`)
		addEnvironmentCandidatesFromRoot(collector, "dotnet", filepath.Join(root, "dotnet"), "常用安装目录", "dotnet.exe")
		addEnvironmentCandidatesFromRoot(collector, "dart", filepath.Join(root, "Dart", "dart-sdk"), "常用安装目录", `bin\dart.exe`)
		addEnvironmentCandidatesFromRoot(collector, "php", filepath.Join(root, "PHP"), "常用安装目录", "php.exe")
		addEnvironmentCandidatesFromRoot(collector, "kotlin", filepath.Join(root, "Kotlin"), "常用安装目录", `bin\kotlinc.bat`, `bin\kotlinc.cmd`)
		addEnvironmentCandidatesFromRoot(collector, "scala", filepath.Join(root, "Scala"), "常用安装目录", `bin\scalac.bat`, `bin\scala.bat`)
		addEnvironmentCandidatesFromRoot(collector, "elixir", filepath.Join(root, "Elixir"), "常用安装目录", `bin\elixir.bat`)
		addEnvironmentCandidatesFromRoot(collector, "cpp", filepath.Join(root, "LLVM"), "常用安装目录", `bin\clang++.exe`, `bin\clang.exe`)
		addEnvironmentCandidatesFromGlob(collector, "ruby", filepath.Join(root, "Ruby*", "bin", "ruby.exe"), "常用安装目录")
		addEnvironmentCandidatesFromGlob(collector, "r", filepath.Join(root, "R", "R-*", "bin", "Rscript.exe"), "常用安装目录")
		addEnvironmentCandidatesFromGlob(collector, "maven", filepath.Join(root, "apache-maven-*", "bin", "mvn.cmd"), "常用安装目录")
		addEnvironmentCandidatesFromGlob(collector, "maven", filepath.Join(root, "Apache", "apache-maven-*", "bin", "mvn.cmd"), "常用安装目录")
		addEnvironmentCandidatesFromGlob(collector, "gradle", filepath.Join(root, "Gradle", "gradle-*", "bin", "gradle.bat"), "常用安装目录")
	}

	localAppData := cleanEnvironmentPath(os.Getenv("LOCALAPPDATA"))
	if localAppData != "" {
		addEnvironmentCandidatesFromRoot(collector, "go", filepath.Join(localAppData, "Programs", "Go"), "常用安装目录", `bin\go.exe`)
		addEnvironmentCandidatesFromGlob(collector, "r", filepath.Join(localAppData, "Programs", "R", "R-*", "bin", "Rscript.exe"), "常用安装目录")
	}

	userProfile := cleanEnvironmentPath(os.Getenv("USERPROFILE"))
	if userProfile != "" {
		addEnvironmentCandidatesFromRoot(collector, "rust", filepath.Join(userProfile, ".cargo"), "用户目录工具链", `bin\rustc.exe`)
		addEnvironmentCandidatesFromRoot(collector, "deno", filepath.Join(userProfile, ".deno"), "用户目录工具链", `bin\deno.exe`)
		addEnvironmentCandidatesFromRoot(collector, "bun", filepath.Join(userProfile, ".bun"), "用户目录工具链", `bin\bun.exe`)
	}

	systemDrive := cleanEnvironmentPath(os.Getenv("SystemDrive"))
	if systemDrive != "" {
		addEnvironmentCandidatesFromGlob(collector, "ruby", filepath.Join(systemDrive, "Ruby*", "bin", "ruby.exe"), "常用安装目录")
		addEnvironmentCandidatesFromRoot(collector, "php", filepath.Join(systemDrive, "php"), "常用安装目录", "php.exe")
		addEnvironmentCandidatesFromRoot(collector, "php", filepath.Join(systemDrive, "xampp", "php"), "常用安装目录", "php.exe")
		addEnvironmentCandidatesFromRoot(collector, "perl", filepath.Join(systemDrive, "Strawberry", "perl"), "常用安装目录", `bin\perl.exe`)
		addEnvironmentCandidatesFromRoot(collector, "perl", filepath.Join(systemDrive, "Perl64"), "常用安装目录", `bin\perl.exe`)
		addEnvironmentCandidatesFromRoot(collector, "cpp", filepath.Join(systemDrive, "msys64", "ucrt64"), "常用安装目录", `bin\g++.exe`, `bin\gcc.exe`)
		addEnvironmentCandidatesFromRoot(collector, "cpp", filepath.Join(systemDrive, "msys64", "mingw64"), "常用安装目录", `bin\g++.exe`, `bin\gcc.exe`)
		addEnvironmentCandidatesFromRoot(collector, "cpp", filepath.Join(systemDrive, "mingw64"), "常用安装目录", `bin\g++.exe`, `bin\gcc.exe`)
	}
}

func collectAdditionalUninstallCandidate(collector *environmentCollector, name, installLocation string) {
	installLocation = cleanEnvironmentPath(installLocation)
	if installLocation == "" {
		return
	}
	lower := strings.ToLower(strings.TrimSpace(name))
	switch {
	case strings.Contains(lower, "go programming language") || strings.Contains(lower, "golang"):
		addEnvironmentInstallCandidate(collector, "go", installLocation, "Windows 卸载信息", `bin\go.exe`)
	case strings.Contains(lower, ".net sdk"):
		addEnvironmentInstallCandidate(collector, "dotnet", installLocation, "Windows 卸载信息", "dotnet.exe")
	case strings.Contains(lower, "ruby"):
		addEnvironmentInstallCandidate(collector, "ruby", installLocation, "Windows 卸载信息", `bin\ruby.exe`)
	case strings.Contains(lower, "php"):
		addEnvironmentInstallCandidate(collector, "php", installLocation, "Windows 卸载信息", "php.exe")
	case strings.Contains(lower, "r for windows"):
		addEnvironmentInstallCandidate(collector, "r", installLocation, "Windows 卸载信息", `bin\Rscript.exe`)
	case strings.Contains(lower, "dart sdk"):
		addEnvironmentInstallCandidate(collector, "dart", installLocation, "Windows 卸载信息", `bin\dart.exe`)
	case strings.Contains(lower, "strawberry perl") || strings.Contains(lower, "activeperl"):
		addEnvironmentInstallCandidate(collector, "perl", installLocation, "Windows 卸载信息", `perl\bin\perl.exe`, `bin\perl.exe`)
	case strings.Contains(lower, "apache maven"):
		addEnvironmentInstallCandidate(collector, "maven", installLocation, "Windows 卸载信息", `bin\mvn.cmd`, `bin\mvn.bat`)
	case strings.Contains(lower, "gradle"):
		addEnvironmentInstallCandidate(collector, "gradle", installLocation, "Windows 卸载信息", `bin\gradle.bat`, `bin\gradle.cmd`)
	case strings.Contains(lower, "kotlin"):
		addEnvironmentInstallCandidate(collector, "kotlin", installLocation, "Windows 卸载信息", `bin\kotlinc.bat`, `bin\kotlinc.cmd`)
	case strings.Contains(lower, "scala"):
		addEnvironmentInstallCandidate(collector, "scala", installLocation, "Windows 卸载信息", `bin\scalac.bat`, `bin\scala.bat`)
	case strings.Contains(lower, "lua"):
		addEnvironmentInstallCandidate(collector, "lua", installLocation, "Windows 卸载信息", "lua.exe")
	case strings.Contains(lower, "elixir"):
		addEnvironmentInstallCandidate(collector, "elixir", installLocation, "Windows 卸载信息", `bin\elixir.bat`)
	}
}

func isGitUninstallName(name string) bool {
	return name == "Git" || strings.HasPrefix(name, "Git version ") || strings.HasPrefix(name, "Git for Windows")
}

func isNodeUninstallName(name string) bool {
	return name == "Node.js" || strings.HasPrefix(name, "Node.js ")
}

func isJavaJDKUninstallName(name string) bool {
	return strings.Contains(name, "JDK") || strings.Contains(name, "Java(TM) SE Development Kit") || strings.Contains(name, "Java SE Development Kit")
}

func isJavaJREUninstallName(name string) bool {
	if isJavaJDKUninstallName(name) {
		return false
	}
	return strings.Contains(name, "Java Runtime Environment") || strings.Contains(name, "Java(TM) Runtime Environment")
}

func forEachRegistryView(root registry.Key, path string, visit func(key registry.Key)) {
	for _, view := range []uint32{registry.WOW64_64KEY, registry.WOW64_32KEY} {
		key, err := registry.OpenKey(root, path, registry.READ|view)
		if err != nil {
			continue
		}
		visit(key)
		_ = key.Close()
	}
}

func readRegistryString(key registry.Key, name string) string {
	value, _, err := key.GetStringValue(name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(os.ExpandEnv(value))
}

func detectEnvironmentOnPath(kind string) string {
	kind = domain.NormalizeEnvironmentType(kind)
	for _, name := range environmentPathExecutables[kind] {
		path, err := exec.LookPath(name)
		if err != nil || path == "" {
			continue
		}
		if absolute, err := filepath.Abs(path); err == nil {
			path = absolute
		}
		path = filepath.Clean(path)
		if kind == domain.EnvironmentTypePython && strings.Contains(strings.ToLower(path), `\microsoft\windowsapps\`) {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		return path
	}
	return ""
}

func runEnvironmentVersion(kind, executable string) (string, error) {
	kind = domain.NormalizeEnvironmentType(kind)
	if kind == domain.EnvironmentTypeAgent && strings.EqualFold(filepath.Base(executable), "antigravity.exe") {
		// Antigravity ships its version as a sibling `version` text file; avoid
		// launching the Electron application just to ask for a version.
		versionFile := filepath.Join(filepath.Dir(executable), "version")
		if data, err := os.ReadFile(versionFile); err == nil {
			if version := strings.TrimSpace(string(data)); version != "" {
				return version, nil
			}
		}
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentVersionFileReadFailed))
	}
	args, ok := environmentVersionArgs(kind, executable)
	if !ok {
		return "", fmt.Errorf("unsupported environment type")
	}

	ctx, cancel := context.WithTimeout(context.Background(), environmentVersionTimeout)
	defer cancel()
	cmd := newEnvironmentVersionCommand(ctx, executable, args)
	output, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentVersionDetectTimeout))
	}
	version := extractEnvironmentVersion(kind, string(output))
	if version == "" {
		if err != nil {
			return "", fmt.Errorf("%s: %w", i18n.Tf(i18n.KeyEnvironmentVersionDetectFailed), err)
		}
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentVersionOutputUnrecognized))
	}
	return version, nil
}

func environmentVersionArgs(kind, executable string) ([]string, bool) {
	switch kind {
	case domain.EnvironmentTypeGit, domain.EnvironmentTypeNode, domain.EnvironmentTypePython,
		"rust", "dotnet", "ruby", "php", "deno", "bun", "dart", "elixir", "r":
		return []string{"--version"}, true
	case domain.EnvironmentTypeNVM:
		return []string{"version"}, true
	case domain.EnvironmentTypeAgent:
		return []string{"--version"}, true
	case domain.EnvironmentTypeJava, "kotlin", "scala":
		return []string{"-version"}, true
	case "go":
		return []string{"version"}, true
	case "cpp":
		if strings.EqualFold(filepath.Base(executable), "cl.exe") {
			return nil, true
		}
		return []string{"--version"}, true
	case "lua", "perl", "maven", "gradle":
		return []string{"-v"}, true
	default:
		return nil, false
	}
}

func newEnvironmentVersionCommand(ctx context.Context, executable string, args []string) *exec.Cmd {
	extension := strings.ToLower(filepath.Ext(executable))
	if extension == ".cmd" || extension == ".bat" {
		commandLine := `cmd.exe /d /s /c ""` + executable + `"`
		for _, arg := range args {
			commandLine += " " + arg
		}
		commandLine += `"`
		cmd := exec.CommandContext(ctx, "cmd.exe")
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: environmentCreateNoWindow,
			CmdLine:       commandLine,
		}
		return cmd
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: environmentCreateNoWindow,
	}
	return cmd
}

// DetectEnvironmentVersion reads a version from a user-selected executable.
// It only executes executables with a known tool name, so arbitrary manual
// entries are never run automatically.
func DetectEnvironmentVersion(kind, executable string) (string, error) {
	kind = domain.NormalizeEnvironmentType(kind)
	if kind == domain.EnvironmentTypeOther {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentVersionDetectUnsupported))
	}
	executable = strings.TrimSpace(executable)
	if executable == "" {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentExecutablePathRequired))
	}
	if absolute, err := filepath.Abs(executable); err == nil {
		executable = absolute
	}
	executable = filepath.Clean(executable)
	info, err := os.Stat(executable)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentExecutableIsDirectory))
	}
	if !expectedEnvironmentExecutable(kind, strings.ToLower(filepath.Base(executable))) {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentExecutableNameMismatch))
	}
	if kind == domain.EnvironmentTypePython && strings.Contains(strings.ToLower(executable), `\microsoft\windowsapps\`) {
		return "", errors.New(i18n.Tf(i18n.KeyEnvironmentAppAliasDetectUnsupported))
	}
	return runEnvironmentVersion(kind, executable)
}

func expectedEnvironmentExecutable(kind, name string) bool {
	for _, allowed := range environmentPathExecutables[domain.NormalizeEnvironmentType(kind)] {
		if strings.EqualFold(name, allowed) {
			return true
		}
	}
	return false
}

func extractEnvironmentVersion(kind, output string) string {
	if version := extractToolSpecificVersion(kind, output); version != "" {
		return version
	}
	matches := environmentVersionPattern.FindStringSubmatch(output)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

func extractToolSpecificVersion(kind, output string) string {
	switch kind {
	case "elixir", "maven", "gradle":
	default:
		return ""
	}
	for _, line := range strings.Split(output, "\n") {
		lower := strings.ToLower(strings.TrimSpace(line))
		switch kind {
		case "elixir":
			if !strings.Contains(lower, "elixir") {
				continue
			}
		case "maven":
			if !strings.Contains(lower, "apache maven") {
				continue
			}
		case "gradle":
			if !strings.HasPrefix(lower, "gradle") {
				continue
			}
		}
		if matches := environmentVersionPattern.FindStringSubmatch(line); len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}

func environmentDetectedID(kind, executable string) string {
	sum := sha1.Sum([]byte(strings.ToLower(filepath.Clean(executable))))
	return "env-" + domain.NormalizeEnvironmentType(kind) + "-" + hex.EncodeToString(sum[:6])
}

func environmentFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
