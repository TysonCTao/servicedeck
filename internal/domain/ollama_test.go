package domain

import (
	"strings"
	"testing"
)

func TestOllamaModelsNotesText(t *testing.T) {
	models := []string{"deepseek-r1:7b", "qwen3-embedding:0.6b", "richardyoung/xiaomi-ocr-0:Q4_K_M"}
	got := OllamaModelsNotesText(models)
	want := "已安装模型（3）：deepseek-r1:7b、qwen3-embedding:0.6b、richardyoung/xiaomi-ocr-0:Q4_K_M"
	if got != want {
		t.Fatalf("OllamaModelsNotesText = %q, want %q", got, want)
	}
	if got := OllamaModelsNotesText(nil); got != "已安装模型：暂无" {
		t.Fatalf("empty OllamaModelsNotesText = %q", got)
	}
	if got := OllamaModelsNotesText([]string{"a:latest", "a:latest", " "}); strings.Count(got, "a:latest") != 1 {
		t.Fatalf("duplicate model was not deduplicated: %q", got)
	}
}

func TestSetOllamaModelsNotesMarksGeneratedNotes(t *testing.T) {
	item := ManagedService{Notes: "我的自定义备注"}
	if IsOllamaNotes(item) {
		t.Fatal("a hand-written note must not be reported as generated")
	}

	SetOllamaModelsNotes(&item, []string{"qwen3:8b", "qwen3:8b", " "})
	if !IsOllamaNotes(item) {
		t.Fatal("generated notes were not marked with NotesKind")
	}
	if item.NotesKind != NotesKindOllamaModels {
		t.Fatalf("NotesKind = %q, want %q", item.NotesKind, NotesKindOllamaModels)
	}
	if len(item.NotesArgs) != 1 || item.NotesArgs[0] != "qwen3:8b" {
		t.Fatalf("NotesArgs = %v, want a single deduplicated model", item.NotesArgs)
	}
	if !strings.HasPrefix(item.Notes, OllamaModelsNotesPrefix) {
		t.Fatalf("Notes = %q, want the legacy label for compatibility", item.Notes)
	}
}
