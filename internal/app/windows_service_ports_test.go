package app

import (
	"testing"

	"servicedeck/internal/domain"
)

func TestIsScannedWindowsServiceForPorts(t *testing.T) {
	tests := []struct {
		name string
		item domain.ManagedService
		want bool
	}{
		{
			name: "scanned Windows service",
			item: domain.ManagedService{Source: domain.SourceWindowsService, IsService: true, ServiceName: "MySQL91"},
			want: true,
		},
		{
			name: "manually added service in Windows service mode",
			item: domain.ManagedService{IsService: true, ServiceName: "MySQL91"},
			want: false,
		},
		{
			name: "manually added command service",
			item: domain.ManagedService{ServiceName: "MySQL91"},
			want: false,
		},
		{
			name: "scanned service without service name",
			item: domain.ManagedService{Source: domain.SourceWindowsService, IsService: true},
			want: false,
		},
		{
			name: "Docker container",
			item: domain.ManagedService{Source: domain.SourceDockerContainer, ServiceName: "MySQL91"},
			want: false,
		},
	}

	for _, test := range tests {
		if got := isScannedWindowsServiceForPorts(test.item); got != test.want {
			t.Fatalf("%s: isScannedWindowsServiceForPorts() = %v, want %v", test.name, got, test.want)
		}
	}
}
