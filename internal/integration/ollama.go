package integration

import (
	"sort"
	"strings"
)

// OllamaInstallation describes the locally detected Ollama CLI and its
// installed model names.
type OllamaInstallation struct {
	Executable       string
	InstallDirectory string
	Version          string
	Models           []string
}

// parseOllamaModels extracts model names from the table printed by
// `ollama list`. It waits for the "NAME ..." header so warning lines before
// the table are ignored, and it deduplicates names case-insensitively.
func parseOllamaModels(output string) []string {
	output = strings.ReplaceAll(output, "\r\n", "\n")
	output = strings.ReplaceAll(output, "\r", "\n")
	headerFound := false
	seen := make(map[string]struct{})
	models := make([]string, 0)
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if !headerFound {
			if strings.EqualFold(fields[0], "NAME") {
				headerFound = true
			}
			continue
		}
		name := fields[0]
		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		models = append(models, name)
	}
	sort.Slice(models, func(i, j int) bool {
		return strings.ToLower(models[i]) < strings.ToLower(models[j])
	})
	return models
}

// ollamaModelNameFromManifestPath converts a path relative to Ollama's
// manifests directory into the model name shown by `ollama list`.
func ollamaModelNameFromManifestPath(relativePath string) (string, bool) {
	parts := strings.Split(strings.Trim(filepathToSlash(relativePath), "/"), "/")
	if len(parts) < 4 {
		return "", false
	}
	host := parts[0]
	nameParts := append([]string(nil), parts[1:len(parts)-1]...)
	if strings.EqualFold(host, "registry.ollama.ai") || strings.EqualFold(host, "ollama.com") {
		if len(nameParts) > 1 && strings.EqualFold(nameParts[0], "library") {
			nameParts = nameParts[1:]
		}
	} else {
		nameParts = append([]string{host}, nameParts...)
	}
	if len(nameParts) == 0 {
		return "", false
	}
	return strings.Join(nameParts, "/") + ":" + parts[len(parts)-1], true
}

func filepathToSlash(path string) string {
	return strings.ReplaceAll(path, `\`, "/")
}
