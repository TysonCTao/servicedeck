//go:build !windows && !darwin && !linux

package integration

import "fmt"

func DetectOllamaInstallation() (OllamaInstallation, error) {
	return OllamaInstallation{}, fmt.Errorf("Ollama detection is only supported on Windows")
}

func ListOllamaModels(executable string) ([]string, error) {
	_ = executable
	return nil, fmt.Errorf("Ollama detection is only supported on Windows")
}

func ListOllamaVersion(executable string) (string, error) {
	_ = executable
	return "", fmt.Errorf("Ollama detection is only supported on Windows")
}
