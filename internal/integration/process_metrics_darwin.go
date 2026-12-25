//go:build darwin

package integration

import (
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"servicedeck/internal/command"
)

// darwinCPUTickSeconds is the unit CPUTicks carries on macOS. ps reports
// centiseconds in its duration text, so a tick is one centisecond.
const darwinCPUTickSeconds = 0.01

// processSampleInterval is long enough for ps to show a difference on a busy
// process without making the metrics card feel slow.
const processSampleInterval = 900 * time.Millisecond

// CollectProcessSnapshot samples the process table twice so callers can derive
// CPU usage, and reads the launchd job table for the service-to-PID mapping.
func CollectProcessSnapshot(r *command.Runner) (ProcessSnapshot, error) {
	sampledAt := time.Now()
	first, err := sampleDarwinProcesses()
	if err != nil {
		return ProcessSnapshot{}, err
	}
	if len(first) == 0 {
		return ProcessSnapshot{}, fmt.Errorf("process snapshot returned no data")
	}

	started := time.Now()
	time.Sleep(processSampleInterval)
	second, err := sampleDarwinProcesses()
	elapsed := time.Since(started).Seconds()
	if err != nil {
		return ProcessSnapshot{}, err
	}

	snapshot := ProcessSnapshot{
		Processes:         make([]ProcessSample, 0, len(first)),
		Samples:           make([]ProcessCPUSample, 0, len(second)),
		Services:          darwinLaunchdServiceProcesses(r),
		ElapsedSeconds:    elapsed,
		TotalMemoryBytes:  darwinTotalMemoryBytes(),
		LogicalProcessors: runtime.NumCPU(),
		CPUTickSeconds:    darwinCPUTickSeconds,
	}

	for _, row := range first {
		createdAt := time.Time{}
		if row.ElapsedSeconds > 0 {
			createdAt = sampledAt.Add(-time.Duration(row.ElapsedSeconds * float64(time.Second)))
		}
		snapshot.Processes = append(snapshot.Processes, ProcessSample{
			PID:             row.PID,
			ParentPID:       row.ParentPID,
			Name:            filepath.Base(row.Command),
			Path:            row.Command,
			CreatedAt:       createdAt,
			WorkingSetBytes: uint64(row.RSSKilobytes) * 1024,
			CPUTicks:        darwinCPUTicks(row.CPUSeconds),
		})
	}
	for _, row := range second {
		snapshot.Samples = append(snapshot.Samples, ProcessCPUSample{
			PID:             row.PID,
			WorkingSetBytes: uint64(row.RSSKilobytes) * 1024,
			CPUTicks:        darwinCPUTicks(row.CPUSeconds),
		})
	}
	return snapshot, nil
}

// sampleDarwinProcesses reads the current process table. -ww keeps long command
// paths intact, because the install path is what identifies a managed process.
func sampleDarwinProcesses() ([]psProcessRow, error) {
	output, err := exec.Command("/bin/ps", "-A", "-ww", "-o", "pid=,ppid=,rss=,time=,etime=,comm=").Output()
	if err != nil {
		return nil, err
	}
	return parsePSRows(string(output)), nil
}

// darwinLaunchdServiceProcesses maps running launchd labels to their process so
// an imported service can be measured like a Windows service is.
func darwinLaunchdServiceProcesses(r *command.Runner) []WindowsServiceProcess {
	if r == nil {
		return nil
	}
	output, err := r.RunRaw("/bin/launchctl list", "", 15*time.Second)
	if err != nil {
		return nil
	}
	jobs := parseLaunchctlList(output)
	services := make([]WindowsServiceProcess, 0, len(jobs))
	for _, job := range jobs {
		if job.PID <= 0 {
			continue
		}
		services = append(services, WindowsServiceProcess{Name: job.Label, ProcessID: job.PID})
	}
	return services
}

// darwinTotalMemoryBytes reads the physical memory size once. A failure is not
// fatal: the caller then reports memory as a percentage of nothing and omits it.
func darwinTotalMemoryBytes() uint64 {
	output, err := exec.Command("/usr/sbin/sysctl", "-n", "hw.memsize").Output()
	if err != nil {
		return 0
	}
	value, err := strconv.ParseUint(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		return 0
	}
	return value
}

// darwinCPUTicks converts seconds into the tick unit reported in
// CPUTickSeconds.
func darwinCPUTicks(seconds float64) uint64 {
	if seconds <= 0 {
		return 0
	}
	return uint64(math.Round(seconds / darwinCPUTickSeconds))
}
