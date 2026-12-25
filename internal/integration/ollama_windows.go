//go:build windows

package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"servicedeck/internal/i18n"
	"servicedeck/internal/platform"
)

const ollamaCommandTimeout = 15 * time.Second

func findOllamaExecutable() string {
	if path, err := exec.LookPath("ollama.exe"); err == nil && isRegularFile(path) {
		return filepath.Clean(path)
	}

	candidates := make([]string, 0, 4)
	if localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localAppData != "" {
		candidates = append(candidates, filepath.Join(localAppData, "Programs", "Ollama", "ollama.exe"))
	}
	if programFiles := strings.TrimSpace(os.Getenv("ProgramFiles")); programFiles != "" {
		candidates = append(candidates, filepath.Join(programFiles, "Ollama", "ollama.exe"))
	}
	if programFilesX86 := strings.TrimSpace(os.Getenv("ProgramFiles(x86)")); programFilesX86 != "" {
		candidates = append(candidates, filepath.Join(programFilesX86, "Ollama", "ollama.exe"))
	}
	if userProfile := strings.TrimSpace(os.Getenv("USERPROFILE")); userProfile != "" {
		candidates = append(candidates, filepath.Join(userProfile, "AppData", "Local", "Programs", "Ollama", "ollama.exe"))
	}
	for _, candidate := range candidates {
		if isRegularFile(candidate) {
			return filepath.Clean(candidate)
		}
	}
	return ""
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// DetectOllamaInstallation finds the local Ollama executable and runs
// `ollama list` to read installed model names.
func DetectOllamaInstallation() (OllamaInstallation, error) {
	executable := findOllamaExecutable()
	if executable == "" {
		return OllamaInstallation{}, errors.New(i18n.Tf(i18n.KeyOllamaNotInstalled))
	}
	installation := OllamaInstallation{
		Executable:       executable,
		InstallDirectory: filepath.Dir(executable),
	}
	models, err := ListOllamaModels(executable)
	if err == nil {
		installation.Models = models
	}
	if version, versionErr := ListOllamaVersion(executable); versionErr == nil {
		installation.Version = version
	}
	return installation, nil
}

// ListOllamaVersion reads the version printed by `ollama --version`.
func ListOllamaVersion(executable string) (string, error) {
	executable = strings.TrimSpace(executable)
	if executable == "" {
		executable = findOllamaExecutable()
	}
	if executable == "" {
		return "", fmt.Errorf("Ollama executable is missing")
	}
	if info, err := os.Stat(executable); err == nil && info.IsDir() {
		executable = filepath.Join(executable, "ollama.exe")
	} else if err != nil {
		if resolved, lookErr := exec.LookPath(filepath.Base(executable)); lookErr == nil {
			executable = resolved
		}
	}
	if !isRegularFile(executable) {
		return "", fmt.Errorf("Ollama executable not found: %s", executable)
	}

	ctx, cancel := context.WithTimeout(context.Background(), ollamaCommandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "--version")
	cmd.Dir = filepath.Dir(executable)
	platform.ApplyHiddenCommandAttrs(cmd)
	output, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("Ollama version detection timed out")
	}
	if err != nil {
		return "", fmt.Errorf("detect Ollama version: %w", err)
	}
	matches := environmentVersionPattern.FindStringSubmatch(string(output))
	if len(matches) < 2 {
		return "", errors.New(i18n.Tf(i18n.KeyOllamaVersionOutputUnrecognized))
	}
	return matches[1], nil
}

// ListOllamaModels returns the model names currently installed for the given
// Ollama executable or installation directory.
func ListOllamaModels(executable string) ([]string, error) {
	executable = strings.TrimSpace(executable)
	if executable == "" {
		executable = findOllamaExecutable()
	}
	if executable == "" {
		return nil, fmt.Errorf("Ollama executable is missing")
	}
	if info, err := os.Stat(executable); err == nil && info.IsDir() {
		executable = filepath.Join(executable, "ollama.exe")
	} else if err != nil {
		if resolved, lookErr := exec.LookPath(filepath.Base(executable)); lookErr == nil {
			executable = resolved
		}
	}
	if !isRegularFile(executable) {
		return nil, fmt.Errorf("Ollama executable not found: %s", executable)
	}

	ctx, cancel := context.WithTimeout(context.Background(), ollamaCommandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "list")
	cmd.Dir = filepath.Dir(executable)
	platform.ApplyHiddenCommandAttrs(cmd)
	output, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("Ollama model list timed out")
	}
	if err != nil {
		// `ollama list` talks to the local daemon. If the server is stopped,
		// read the installed model manifests directly instead.
		if models := listOllamaManifestModels(); len(models) > 0 {
			return models, nil
		}
		return nil, fmt.Errorf("list Ollama models: %w", err)
	}
	return parseOllamaModels(string(output)), nil
}

func ollamaModelsDirectory() string {
	if modelsDirectory := strings.TrimSpace(os.Getenv("OLLAMA_MODELS")); modelsDirectory != "" {
		return modelsDirectory
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".ollama", "models")
	}
	return ""
}

func listOllamaManifestModels() []string {
	modelsDirectory := ollamaModelsDirectory()
	if modelsDirectory == "" {
		return nil
	}
	seen := make(map[string]struct{})
	for _, manifestDirectory := range []string{"manifests", "manifests-v2"} {
		root := filepath.Join(modelsDirectory, manifestDirectory)
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return nil
			}
			relativePath, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return nil
			}
			name, ok := ollamaModelNameFromManifestPath(relativePath)
			if ok {
				seen[name] = struct{}{}
			}
			return nil
		})
	}
	models := make([]string, 0, len(seen))
	for name := range seen {
		models = append(models, name)
	}
	sort.Slice(models, func(i, j int) bool {
		return strings.ToLower(models[i]) < strings.ToLower(models[j])
	})
	return models
}
