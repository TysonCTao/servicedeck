//go:build windows

package app

import "testing"

// Path comparison is case- and separator-insensitive on Windows only; the
// expectations below would be wrong on a case-sensitive filesystem.
func TestProcessPathMatches(t *testing.T) {
	tests := []struct {
		name        string
		processPath string
		servicePath string
		want        bool
	}{
		{name: "exact exe", processPath: `C:\nginx\nginx.exe`, servicePath: `C:\nginx\nginx.exe`, want: true},
		{name: "case and slash insensitive", processPath: `C:/NGINX/nginx.EXE`, servicePath: `c:\nginx\nginx.exe`, want: true},
		{name: "directory contains process", processPath: `D:\apps\es\bin\elasticsearch.exe`, servicePath: `D:\apps\es`, want: true},
		{name: "different exe", processPath: `C:\nginx\nginx.exe`, servicePath: `D:\nginx\nginx.exe`, want: false},
		{name: "empty service path", processPath: `C:\nginx\nginx.exe`, servicePath: ``, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := processPathMatches(test.processPath, test.servicePath); got != test.want {
				t.Fatalf("processPathMatches(%q, %q) = %v, want %v", test.processPath, test.servicePath, got, test.want)
			}
		})
	}
}
