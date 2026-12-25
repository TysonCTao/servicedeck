package domain

import "testing"

func TestInferServiceVersionFromMetadata(t *testing.T) {
	tests := []struct {
		values []string
		want   string
	}{
		{values: []string{"Elasticsearch 7.15.0 (elasticsearch-9200)", `E:\environment\es\elasticsearch-7.15.0`}, want: "7.15.0"},
		{values: []string{"MySQL91", `E:\environment\mysql\mysql-9.1.0-winx64`}, want: "9.1.0"},
		{values: []string{"OracleServiceORCL1", `e:\environment\oracle\product\12.1.0\dbhome_1`}, want: "12.1.0"},
		{values: []string{"Ollama", `E:\environment\ollama\ollama.exe`}, want: ""},
		{values: []string{"Custom service", `C:\apps\app`}, want: ""},
	}
	for _, test := range tests {
		if got := InferServiceVersionFromMetadata(test.values...); got != test.want {
			t.Fatalf("InferServiceVersionFromMetadata(%q) = %q, want %q", test.values, got, test.want)
		}
	}
}

func TestVersionFromDockerImage(t *testing.T) {
	tests := []struct {
		image string
		want  string
	}{
		{image: "redis:7.2", want: "7.2"},
		{image: "ghcr.io/example/app:v1.2.3@sha256:abcdef", want: "v1.2.3"},
		{image: "mysql", want: ""},
		{image: "registry.example.com:5000/team/app:2026.1", want: "2026.1"},
	}
	for _, test := range tests {
		if got := VersionFromDockerImage(test.image); got != test.want {
			t.Fatalf("VersionFromDockerImage(%q) = %q, want %q", test.image, got, test.want)
		}
	}
}
