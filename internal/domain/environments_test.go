package domain

import "testing"

func TestEnvironmentTypeNormalizationAndLabels(t *testing.T) {
	tests := []struct {
		input     string
		wantType  string
		wantLabel string
	}{
		{input: "node.js", wantType: "node", wantLabel: "Node.js"},
		{input: "nvm-windows", wantType: "nvm", wantLabel: "NVM"},
		{input: "claude code", wantType: "agent", wantLabel: "Agent"},
		{input: "codex cli", wantType: "agent", wantLabel: "Agent"},
		{input: "golang", wantType: "go", wantLabel: "Go"},
		{input: ".NET", wantType: "dotnet", wantLabel: ".NET"},
		{input: "C++", wantType: "cpp", wantLabel: "C/C++"},
		{input: "C/C++", wantType: "cpp", wantLabel: "C/C++"},
		{input: "R", wantType: "r", wantLabel: "R"},
		{input: "unknown-tool", wantType: "other", wantLabel: "其他环境"},
	}
	for _, test := range tests {
		if got := NormalizeEnvironmentType(test.input); got != test.wantType {
			t.Fatalf("NormalizeEnvironmentType(%q) = %q, want %q", test.input, got, test.wantType)
		}
		if got := EnvironmentTypeLabel(test.input); got != test.wantLabel {
			t.Fatalf("EnvironmentTypeLabel(%q) = %q, want %q", test.input, got, test.wantLabel)
		}
	}
}
