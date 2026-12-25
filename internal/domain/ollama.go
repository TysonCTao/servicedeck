package domain

import (
	"strconv"
	"strings"
)

const (
	// TypeOllama is the managed service template for the local Ollama runner.
	TypeOllama = "ollama"
	// SourceOllamaAuto marks an Ollama service that was added by local discovery.
	SourceOllamaAuto = "ollama-auto"
	// OllamaModelsNotesPrefix is the legacy label of model notes. It is only
	// used to migrate state files written before NotesKind existed; new code
	// must rely on NotesKind instead of matching this text.
	OllamaModelsNotesPrefix = "已安装模型"
)

// OllamaModelsNotesText renders the installed model names as display text.
func OllamaModelsNotesText(models []string) string {
	cleaned := UniqueNonEmpty(models)
	if len(cleaned) == 0 {
		return OllamaModelsNotesPrefix + "：暂无"
	}
	return OllamaModelsNotesPrefix + "（" + strconv.Itoa(len(cleaned)) + "）：" + strings.Join(cleaned, "、")
}

// SetOllamaModelsNotes stores the detected models as structured notes, so the
// wording can be rendered in any language later. A user-edited note clears
// NotesKind and is therefore never overwritten by this function's callers.
func SetOllamaModelsNotes(item *ManagedService, models []string) {
	if item == nil {
		return
	}
	cleaned := UniqueNonEmpty(models)
	item.NotesKind = NotesKindOllamaModels
	item.NotesArgs = cleaned
	item.Notes = OllamaModelsNotesText(cleaned)
}

// IsOllamaNotes reports whether the notes are maintained by model detection, so
// refreshing the status may safely replace them.
func IsOllamaNotes(item ManagedService) bool {
	return item.NotesKind == NotesKindOllamaModels
}
