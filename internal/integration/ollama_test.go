package integration

import (
	"reflect"
	"testing"
)

func TestParseOllamaModels(t *testing.T) {
	output := "Warning: something to ignore\r\n" +
		"NAME                                     ID              SIZE      MODIFIED\r\n" +
		"richardyoung/xiaomi-ocr-0:Q4_K_M        28f2e9594c00    746 MB    8 days ago\r\n" +
		"deepseek-r1:7b                          755ced02ce7b    4.7 GB    5 weeks ago\r\n" +
		"qwen3-embedding:0.6b                    ac6da0dfba84    639 MB    5 weeks ago\r\n" +
		"DEEPSEEK-R1:7b                          duplicate       4.7 GB    5 weeks ago\r\n"
	got := parseOllamaModels(output)
	want := []string{"deepseek-r1:7b", "qwen3-embedding:0.6b", "richardyoung/xiaomi-ocr-0:Q4_K_M"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseOllamaModels = %#v, want %#v", got, want)
	}
}

func TestParseOllamaModelsWithoutHeaderOrRows(t *testing.T) {
	if got := parseOllamaModels("unexpected warning without a table"); len(got) != 0 {
		t.Fatalf("parseOllamaModels without header = %#v, want empty", got)
	}
	if got := parseOllamaModels("NAME ID SIZE MODIFIED\r\n"); len(got) != 0 {
		t.Fatalf("parseOllamaModels with empty table = %#v, want empty", got)
	}
}

func TestOllamaModelNameFromManifestPath(t *testing.T) {
	tests := []struct {
		path string
		want string
		ok   bool
	}{
		{path: `registry.ollama.ai\library\deepseek-r1\7b`, want: "deepseek-r1:7b", ok: true},
		{path: `registry.ollama.ai\library\qwen3-embedding\0.6b`, want: "qwen3-embedding:0.6b", ok: true},
		{path: `registry.ollama.ai\richardyoung\xiaomi-ocr-0\Q4_K_M`, want: "richardyoung/xiaomi-ocr-0:Q4_K_M", ok: true},
		{path: `ollama.com\library\qwen3-embedding\0.6b`, want: "qwen3-embedding:0.6b", ok: true},
		{path: "example.com/team/model/latest", want: "example.com/team/model:latest", ok: true},
		{path: `registry.ollama.ai\library`, want: "", ok: false},
	}
	for _, test := range tests {
		got, ok := ollamaModelNameFromManifestPath(test.path)
		if got != test.want || ok != test.ok {
			t.Fatalf("ollamaModelNameFromManifestPath(%q) = (%q, %v), want (%q, %v)", test.path, got, ok, test.want, test.ok)
		}
	}
}
