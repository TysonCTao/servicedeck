//go:build windows

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"servicedeck/internal/domain"
)

func TestExtractEnvironmentVersion(t *testing.T) {
	tests := []struct {
		kind   string
		output string
		want   string
	}{
		{kind: "git", output: "git version 2.47.0.windows.1", want: "2.47.0.windows.1"},
		{kind: "node", output: "v22.12.0", want: "22.12.0"},
		{kind: domain.EnvironmentTypeAgent, output: "2.1.161 (Claude Code)", want: "2.1.161"},
		{kind: domain.EnvironmentTypeAgent, output: "codex-cli 0.139.0", want: "0.139.0"},
		{kind: "python", output: "Python 3.10.3", want: "3.10.3"},
		{kind: "java", output: "java version \"23.0.1\" 2024-10-15 LTS", want: "23.0.1"},
		{kind: "java", output: "openjdk version \"1.8.0_431\"", want: "1.8.0_431"},
		{kind: "go", output: "go version go1.22.5 windows/amd64", want: "1.22.5"},
		{kind: "rust", output: "rustc 1.78.0 (9b00956e5 2024-04-29)", want: "1.78.0"},
		{kind: "dotnet", output: "8.0.401", want: "8.0.401"},
		{kind: "php", output: "PHP 8.3.8 (cli) (built: Jun 1 2024)", want: "8.3.8"},
		{kind: "cpp", output: "g++.exe (MinGW-W64) 13.2.0\nCopyright (C) 2023", want: "13.2.0"},
		{kind: "lua", output: "Lua 5.4.6  Copyright (C) 1994-2023", want: "5.4.6"},
		{kind: "perl", output: "This is perl 5, version 38, subversion 2 (v5.38.2)", want: "5.38.2"},
		{kind: "elixir", output: "Erlang/OTP 26 [erts-14.2.5]\nElixir 1.16.2 (compiled with Erlang/OTP 26)", want: "1.16.2"},
		{kind: "maven", output: "Apache Maven 3.9.8 (f8dbf42)\nJava version: 23.0.1", want: "3.9.8"},
		{kind: "gradle", output: "------------------------------------------------------------\nGradle 8.8\n------------------------------------------------------------\nKotlin: 1.9.22", want: "8.8"},
		{kind: "git", output: "no version here", want: ""},
	}
	for _, test := range tests {
		if got := extractEnvironmentVersion(test.kind, test.output); got != test.want {
			t.Fatalf("extractEnvironmentVersion(%q, %q) = %q, want %q", test.kind, test.output, got, test.want)
		}
	}
}

func TestExpectedEnvironmentExecutable(t *testing.T) {
	tests := []struct {
		kind string
		name string
		want bool
	}{
		{kind: domain.EnvironmentTypeGit, name: "git.exe", want: true},
		{kind: domain.EnvironmentTypeNode, name: "node.exe", want: true},
		{kind: domain.EnvironmentTypeAgent, name: "claude.cmd", want: true},
		{kind: domain.EnvironmentTypeAgent, name: "codex.cmd", want: true},
		{kind: domain.EnvironmentTypePython, name: "python.exe", want: true},
		{kind: domain.EnvironmentTypePython, name: "python3.exe", want: true},
		{kind: domain.EnvironmentTypeJava, name: "java.exe", want: true},
		{kind: domain.EnvironmentTypeJava, name: "javac.exe", want: false},
		{kind: "go", name: "go.exe", want: true},
		{kind: "maven", name: "mvn.cmd", want: true},
		{kind: "cpp", name: "clang++.exe", want: true},
		{kind: "cpp", name: "not-a-compiler.exe", want: false},
		{kind: domain.EnvironmentTypeOther, name: "python.exe", want: false},
	}
	for _, test := range tests {
		if got := expectedEnvironmentExecutable(test.kind, test.name); got != test.want {
			t.Fatalf("expectedEnvironmentExecutable(%q, %q) = %v, want %v", test.kind, test.name, got, test.want)
		}
	}
}

func TestEnvironmentVersionArgs(t *testing.T) {
	tests := []struct {
		kind string
		exe  string
		want string
	}{
		{kind: "go", exe: "go.exe", want: "version"},
		{kind: domain.EnvironmentTypeNVM, exe: "nvm.exe", want: "version"},
		{kind: domain.EnvironmentTypeAgent, exe: "claude.cmd", want: "--version"},
		{kind: "maven", exe: "mvn.cmd", want: "-v"},
		{kind: "r", exe: "Rscript.exe", want: "--version"},
		{kind: "java", exe: "java.exe", want: "-version"},
	}
	for _, test := range tests {
		args, ok := environmentVersionArgs(test.kind, test.exe)
		if !ok || len(args) != 1 || args[0] != test.want {
			t.Fatalf("environmentVersionArgs(%q, %q) = %#v, %v; want [%q], true", test.kind, test.exe, args, ok, test.want)
		}
	}
}

func TestEnvironmentInstallPath(t *testing.T) {
	cases := []struct {
		kind string
		path string
		want string
	}{
		{kind: domain.EnvironmentTypeGit, path: filepath.Join("E:", "environment", "Git", "cmd", "git.exe"), want: filepath.Join("E:", "environment", "Git")},
		{kind: domain.EnvironmentTypeJava, path: filepath.Join("E:", "environment", "jdk21", "bin", "java.exe"), want: filepath.Join("E:", "environment", "jdk21")},
		{kind: domain.EnvironmentTypeNode, path: filepath.Join("E:", "environment", "nodejs", "node.exe"), want: filepath.Join("E:", "environment", "nodejs")},
		{kind: "rust", path: filepath.Join("C:", "Users", "me", ".rustup", "toolchains", "stable", "bin", "rustc.exe"), want: filepath.Join("C:", "Users", "me", ".rustup", "toolchains", "stable")},
		{kind: "dart", path: filepath.Join("C:", "dart-sdk", "bin", "dart.exe"), want: filepath.Join("C:", "dart-sdk")},
	}
	for _, test := range cases {
		if got := environmentInstallPath(test.kind, test.path); got != test.want {
			t.Fatalf("environmentInstallPath(%q, %q) = %q, want %q", test.kind, test.path, got, test.want)
		}
	}
}

func TestEnvironmentVersionCompare(t *testing.T) {
	if environmentVersionCompare("23.0.1", "21.0.2") <= 0 {
		t.Fatal("expected 23.0.1 to sort after 21.0.2")
	}
	if environmentVersionCompare("1.8.0_431", "1.8.0_431") != 0 {
		t.Fatal("expected equal versions to compare equal")
	}
}

func TestIsNVMVersionDirectoryName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "v18.20.5", want: true},
		{name: "v22.12.0", want: true},
		{name: "20.11.1", want: true},
		{name: "v20.11.1-rc.1", want: true},
		{name: "node_modules", want: false},
		{name: "v", want: false},
		{name: "vnext", want: false},
		{name: ".cache", want: false},
	}
	for _, test := range tests {
		if got := isNVMVersionDirectoryName(test.name); got != test.want {
			t.Fatalf("isNVMVersionDirectoryName(%q) = %v, want %v", test.name, got, test.want)
		}
	}
}

func TestReadNVMSettingsRoot(t *testing.T) {
	root := t.TempDir()
	settingsPath := filepath.Join(root, "settings.txt")
	content := "arch: 64\r\nroot: C:\\Users\\me\\nvm\r\npath: C:\\Program Files\\nodejs\r\n"
	if err := os.WriteFile(settingsPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := readNVMSettingsRoot(settingsPath), `C:\Users\me\nvm`; got != want {
		t.Fatalf("readNVMSettingsRoot = %q, want %q", got, want)
	}
	if got := readNVMSettingsRoot(filepath.Join(root, "missing.txt")); got != "" {
		t.Fatalf("missing settings file returned %q", got)
	}
}

func TestCollectNVMEnvironmentCandidatesFindsAllNodeVersions(t *testing.T) {
	root := t.TempDir()
	t.Setenv("NVM_HOME", root)
	versions := []string{"v99.1.0", "v99.2.0", "v99.3.0"}
	for _, version := range versions {
		dir := filepath.Join(root, version)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "node.exe"), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	other := filepath.Join(root, "not-a-version")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "node.exe"), []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "nvm.exe"), []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}

	collector := &environmentCollector{seen: make(map[string]struct{})}
	collectNVMEnvironmentCandidates(collector)
	found := make(map[string]bool)
	foundNVM := false
	for _, item := range collector.items {
		if item.Kind == domain.EnvironmentTypeNode && item.SourceDetail == "nvm-windows" {
			found[filepath.Base(filepath.Dir(item.Executable))] = true
		}
		if item.Kind == domain.EnvironmentTypeNVM && strings.EqualFold(item.InstallPath, root) {
			if item.SourceDetail != "nvm-windows" {
				t.Fatalf("NVM entry = %+v, want install path %q from nvm-windows", item, root)
			}
			foundNVM = true
		}
	}
	for _, version := range versions {
		if !found[version] {
			t.Fatalf("NVM version %s was not collected", version)
		}
	}
	if found["not-a-version"] {
		t.Fatal("non-version directory should not be collected")
	}
	if !foundNVM {
		t.Fatal("NVM itself was not collected as an environment entry")
	}
}

func TestAgentEnvironmentIdentity(t *testing.T) {
	tests := []struct {
		path        string
		wantName    string
		wantVariant string
	}{
		{path: `C:\tools\claude.cmd`, wantName: "Claude Code", wantVariant: "Claude Code"},
		{path: `C:\tools\claude.exe`, wantName: "Claude Code", wantVariant: "Claude Code"},
		{path: `C:\tools\codex.cmd`, wantName: "Codex", wantVariant: "Codex"},
		{path: `C:\tools\codex.exe`, wantName: "Codex", wantVariant: "Codex"},
		{path: `C:\tools\hermes.exe`, wantName: "Hermes Agent", wantVariant: "Hermes Agent"},
		{path: `C:\tools\qoderclicn.exe`, wantName: "Qoder CN", wantVariant: "Qoder CN"},
		{path: `C:\tools\qodercli.cmd`, wantName: "Qoder", wantVariant: "Qoder"},
		{path: `C:\tools\cursor.cmd`, wantName: "Cursor", wantVariant: "Cursor"},
		{path: `C:\tools\cursor-agent.exe`, wantName: "Cursor Agent", wantVariant: "Cursor Agent"},
		{path: `C:\Tools\Antigravity.exe`, wantName: "Antigravity", wantVariant: "Antigravity"},
	}
	for _, test := range tests {
		name, variant, ok := agentEnvironmentIdentity(test.path)
		if !ok || name != test.wantName || variant != test.wantVariant {
			t.Fatalf("agentEnvironmentIdentity(%q) = (%q, %q, %v), want (%q, %q, true)", test.path, name, variant, ok, test.wantName, test.wantVariant)
		}
	}
	if _, _, ok := agentEnvironmentIdentity(`C:\tools\other.cmd`); ok {
		t.Fatal("unknown executable should not be identified as an agent")
	}
}

func TestRunEnvironmentVersionReadsAntigravityVersionFile(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "Antigravity.exe")
	if err := os.WriteFile(executable, []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "version"), []byte("44.9.1\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := runEnvironmentVersion(domain.EnvironmentTypeAgent, executable)
	if err != nil || got != "44.9.1" {
		t.Fatalf("runEnvironmentVersion(Antigravity) = (%q, %v), want (44.9.1, nil)", got, err)
	}
}

func TestCollectAgentEnvironmentCandidatesFindsNVMInstalls(t *testing.T) {
	root := t.TempDir()
	t.Setenv("NVM_HOME", root)
	versionDirectory := filepath.Join(root, "v99.4.0")
	if err := os.MkdirAll(versionDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"claude.cmd", "codex.cmd"} {
		if err := os.WriteFile(filepath.Join(versionDirectory, name), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	collector := &environmentCollector{seen: make(map[string]struct{})}
	collectAgentEnvironmentCandidates(collector)
	found := make(map[string]string)
	for _, item := range collector.items {
		if item.Kind == domain.EnvironmentTypeAgent && filepath.Base(filepath.Dir(item.Executable)) == "v99.4.0" {
			found[item.Name] = item.Variant
		}
	}
	if found["Claude Code"] != "Claude Code" || found["Codex"] != "Codex" {
		t.Fatalf("Agent candidates under nvm version = %#v, want Claude Code and Codex", found)
	}
}
