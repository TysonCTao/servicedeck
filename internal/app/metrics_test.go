package app

import (
	"math"
	"testing"
	"time"

	"servicedeck/internal/domain"
	"servicedeck/internal/i18n"
	"servicedeck/internal/integration"
)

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

func TestCollectProcessTree(t *testing.T) {
	children := map[int][]int{100: {101, 102}, 101: {103}}
	got := collectProcessTree([]int{100}, children)
	if len(got) != 4 {
		t.Fatalf("got %v, want four unique processes", got)
	}
}

func TestApplyProcessResourceMetricsAggregatesTree(t *testing.T) {
	now := time.Now()
	snapshot := integration.ProcessSnapshot{
		Processes: []integration.ProcessSample{
			{PID: 100, Path: `C:\nginx\nginx.exe`, CreatedAt: now.Add(-2 * time.Hour), CPUTicks: 10_000_000, WorkingSetBytes: 1000},
			{PID: 101, ParentPID: 100, Path: `C:\nginx\helper.exe`, CreatedAt: now.Add(-time.Hour), CPUTicks: 5_000_000, WorkingSetBytes: 2000},
			{PID: 200, Path: `C:\other\app.exe`, CreatedAt: now, WorkingSetBytes: 999999},
		},
		Samples: []integration.ProcessCPUSample{
			{PID: 100, CPUTicks: 11_000_000, WorkingSetBytes: 1000},
			{PID: 101, CPUTicks: 6_000_000, WorkingSetBytes: 2000},
			{PID: 200, CPUTicks: 0, WorkingSetBytes: 999999},
		},
		ElapsedSeconds:    1,
		TotalMemoryBytes:  100000,
		LogicalProcessors: 4,
	}
	targets := []resourceMetricTarget{{ID: "nginx", Status: "running", Path: `C:\nginx\nginx.exe`}}
	result := []domain.ServiceResourceMetrics{{ServiceID: "nginx"}}
	index := map[string]int{"nginx": 0}

	applyProcessResourceMetrics(result, index, targets, snapshot, i18n.LangZhCN)
	metric := result[0]
	if !metric.Running {
		t.Fatalf("process tree was not detected")
	}
	if math.Abs(metric.CPUPercent-5) > 0.001 {
		t.Fatalf("cpu = %v, want 5", metric.CPUPercent)
	}
	if math.Abs(metric.MemoryPercent-3) > 0.001 {
		t.Fatalf("memory = %v, want 3", metric.MemoryPercent)
	}
	if metric.UptimeSeconds < 2*3600-5 || metric.UptimeSeconds > 2*3600+5 {
		t.Fatalf("uptime = %d, want about 7200", metric.UptimeSeconds)
	}
}

func TestCollectResourceMetricsWithoutActiveServices(t *testing.T) {
	app := &App{
		managedServices: map[string]domain.ManagedService{
			"nginx": {ID: "nginx", Name: "Nginx", Status: "stopped"},
		},
		order: []string{"nginx"},
	}
	metrics := app.collectResourceMetrics(app.resourceMetricTargets())
	if len(metrics) != 1 {
		t.Fatalf("got %d metrics, want 1", len(metrics))
	}
	if metrics[0].Running || metrics[0].Error != "" {
		t.Fatalf("unexpected metrics: %+v", metrics[0])
	}
}
