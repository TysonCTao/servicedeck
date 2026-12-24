package domain

import (
	"strings"
	"testing"
)

func TestFormatOllamaModelsNotes(t *testing.T) {
	models := []string{"deepseek-r1:7b", "qwen3-embedding:0.6b", "richardyoung/xiaomi-ocr-0:Q4_K_M"}
	got := FormatOllamaModelsNotes(models)
	want := "已安装模型（3）：deepseek-r1:7b、qwen3-embedding:0.6b、richardyoung/xiaomi-ocr-0:Q4_K_M"
	if got != want {
		t.Fatalf("FormatOllamaModelsNotes = %q, want %q", got, want)
	}
	if got := FormatOllamaModelsNotes(nil); got != "已安装模型：暂无" {
		t.Fatalf("empty FormatOllamaModelsNotes = %q", got)
	}
	if !IsOllamaModelsNotes(got) || IsOllamaModelsNotes("我的自定义备注") {
		t.Fatal("IsOllamaModelsNotes did not identify generated notes only")
	}
	if got := FormatOllamaModelsNotes([]string{"a:latest", "a:latest", " "}); strings.Count(got, "a:latest") != 1 {
		t.Fatalf("duplicate model was not deduplicated: %q", got)
	}
}
