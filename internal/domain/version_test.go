package domain

import "testing"

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		current string
		latest  string
		want    bool
	}{
		{current: "0.1.0", latest: "v0.2.0", want: true},
		{current: "0.1.0", latest: "v0.1.0", want: false},
		{current: "0.1.0", latest: "v0.1.1", want: true},
		{current: "0.9.9", latest: "v1.0", want: true},
		{current: "1.0.0", latest: "v0.9.9", want: false},
		{current: "0.1.0", latest: "v0.1.0-beta.1", want: false},
		{current: "0.1.0", latest: "v0.2.0-beta.1", want: true},
		{current: "0.1.0", latest: "", want: false},
		{current: "0.1.0", latest: "dev", want: false},
	}
	for _, test := range tests {
		if got := IsNewerVersion(test.current, test.latest); got != test.want {
			t.Fatalf("IsNewerVersion(%q, %q) = %v, want %v", test.current, test.latest, got, test.want)
		}
	}
}

func TestNormalizeBasicSettingsKeepsAutoCheckUpdates(t *testing.T) {
	defaults := DefaultBasicSettings()
	if defaults.AutoCheckUpdates {
		t.Fatal("AutoCheckUpdates should default to false")
	}
	enabled := NormalizeBasicSettings(BasicSettings{AutoCheckUpdates: true})
	if !enabled.AutoCheckUpdates {
		t.Fatal("NormalizeBasicSettings dropped AutoCheckUpdates")
	}
}
