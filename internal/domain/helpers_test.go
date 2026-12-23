package domain

import (
	"runtime"
	"testing"
)

func TestUsesWindowsServiceControl(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows service control is Windows-only")
	}

	tests := []struct {
		name string
		item ManagedService
		want bool
	}{
		{
			name: "Docker Desktop service uses Docker commands",
			item: ManagedService{Type: "docker", IsService: true, ServiceName: "com.docker.service"},
			want: false,
		},
		{
			name: "Docker command service",
			item: ManagedService{Type: "docker"},
			want: false,
		},
		{
			name: "MySQL service uses SCM",
			item: ManagedService{Type: "mysql", IsService: true, ServiceName: "MySQL91"},
			want: true,
		},
		{
			name: "MySQL command service",
			item: ManagedService{Type: "mysql"},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := UsesWindowsServiceControl(tt.item); got != tt.want {
				t.Fatalf("UsesWindowsServiceControl() = %v, want %v", got, tt.want)
			}
		})
	}
}
