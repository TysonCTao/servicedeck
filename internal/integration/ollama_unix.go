//go:build darwin || linux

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
)

const unixOllamaCommandTimeout = 15 * time.Second

// findOllamaExecutable locates the Ollama CLI. macOS keeps the binary inside the
// app bundle and Linux distributions install it under several prefixes, so the
// usual locations are checked as well.
func findOllamaExecutable() string {
	if path, err := exec.LookPath("ollama"); err == nil && isRegularFile(path) {
		return filepath.Clean(path)
	}
	candidates := []string{
		"/opt/homebrew/bin/ollama",
		"/usr/local/bin/ollama",
		"/usr/bin/ollama",
		"/snap/bin/ollama",
		"/Applications/Ollama.app/Contents/Resources/ollama",
	}
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		candidates = append(candidates,
			filepath.Join(home, ".local", "bin", "ollama"),
			filepath.Join(home, "Applications", "Ollama.app", "Contents", "Resources", "ollama"),
		)
	}
	for _, candidate := range candidates {
		if isRegularFile(candidate) {
			return filepath.Clean(candidate)
		}
	}
	return ""
}

// isRegularFile reports whether path names an existing file. Shared by the Unix
// integrations.
func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// DetectOllamaInstallation finds the local Ollama CLI and reads its models.
func DetectOllamaInstallation() (OllamaInstallation, error) {
	executable := findOllamaExecutable()
	if executable == "" {
		return OllamaInstallation{}, errors.New(i18n.Tf(i18n.KeyOllamaNotInstalled))
	}
	installation := OllamaInstallation{
		Executable:       executable,
		InstallDirectory: filepath.Dir(executable),
	}
	if models, err := ListOllamaModels(executable); err == nil {
		installation.Models = models
	}
	if version, err := ListOllamaVersion(executable); err == nil {
		installation.Version = version
	}
	return installation, nil
}

// ListOllamaVersion reads the version printed by `ollama --version`.
func ListOllamaVersion(executable string) (string, error) {
	path, err := resolveOllamaExecutable(executable)
	if err != nil {
		return "", err
	}
	output, err := runOllamaCommand(path, "--version")
	if err != nil {
		return "", err
	}
	version := unixVersionPattern.FindString(output)
	if version == "" {
		return "", errors.New(i18n.Tf(i18n.KeyOllamaVersionOutputUnrecognized))
	}
	return version, nil
}

// ListOllamaModels returns the installed model names. `ollama list` needs the
// daemon, so the manifest directory is read when the daemon is stopped.
func ListOllamaModels(executable string) ([]string, error) {
	path, err := resolveOllamaExecutable(executable)
	if err != nil {
		return nil, err
	}
	output, err := runOllamaCommand(path, "list")
	if err != nil {
		if models := listOllamaManifestModels(); len(models) > 0 {
			return models, nil
		}
		return nil, err
	}
	return parseOllamaModels(output), nil
}

func resolveOllamaExecutable(executable string) (string, error) {
	path := strings.TrimSpace(executable)
	if path == "" {
		path = findOllamaExecutable()
	}
	if path == "" {
		return "", fmt.Errorf("Ollama executable is missing")
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		path = filepath.Join(path, "ollama")
	} else if err != nil {
		if resolved, lookErr := exec.LookPath(filepath.Base(path)); lookErr == nil {
			path = resolved
		}
	}
	if !isRegularFile(path) {
		return "", fmt.Errorf("Ollama executable not found: %s", path)
	}
	return path, nil
}

func runOllamaCommand(executable string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), unixOllamaCommandTimeout)
	defer cancel()

	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = filepath.Dir(executable)
	output, err := command.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("Ollama command timed out: %s", strings.Join(args, " "))
	}
	return string(output), err
}

func ollamaModelsDirectory() string {
	if directory := strings.TrimSpace(os.Getenv("OLLAMA_MODELS")); directory != "" {
		return directory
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
			if name, ok := ollamaModelNameFromManifestPath(relativePath); ok {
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
