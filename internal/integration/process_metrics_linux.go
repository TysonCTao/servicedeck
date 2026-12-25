//go:build linux

package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"servicedeck/internal/command"
)

// linuxCPUTickSeconds is the unit CPUTicks carries on Linux: USER_HZ is 100, so
// one tick is ten milliseconds.
const linuxCPUTickSeconds = 0.01

// linuxClockTicksPerSecond must match USER_HZ, which is 100 on every mainstream
// Linux build.
const linuxClockTicksPerSecond = 100

type linuxProcess struct {
	PID             int
	ParentPID       int
	CPUTicks        uint64
	WorkingSetBytes uint64
	Path            string
	Name            string
	Unit            string
	CreatedAt       time.Time
}

// CollectProcessSnapshot samples /proc twice so callers can derive CPU usage,
// and maps systemd units to their main process through cgroup membership.
func CollectProcessSnapshot(_ *command.Runner) (ProcessSnapshot, error) {
	first, err := readLinuxProcesses()
	if err != nil {
		return ProcessSnapshot{}, err
	}
	if len(first) == 0 {
		return ProcessSnapshot{}, fmt.Errorf("process snapshot returned no data")
	}

	started := time.Now()
	time.Sleep(900 * time.Millisecond)
	second, err := readLinuxProcesses()
	elapsed := time.Since(started).Seconds()
	if err != nil {
		return ProcessSnapshot{}, err
	}

	snapshot := ProcessSnapshot{
		Processes:         make([]ProcessSample, 0, len(first)),
		Samples:           make([]ProcessCPUSample, 0, len(second)),
		Services:          linuxServiceProcesses(first),
		ElapsedSeconds:    elapsed,
		TotalMemoryBytes:  linuxTotalMemoryBytes(),
		LogicalProcessors: runtime.NumCPU(),
		CPUTickSeconds:    linuxCPUTickSeconds,
	}
	for _, process := range first {
		snapshot.Processes = append(snapshot.Processes, ProcessSample{
			PID:             process.PID,
			ParentPID:       process.ParentPID,
			Name:            process.Name,
			Path:            process.Path,
			CreatedAt:       process.CreatedAt,
			WorkingSetBytes: process.WorkingSetBytes,
			CPUTicks:        process.CPUTicks,
		})
	}
	for _, process := range second {
		snapshot.Samples = append(snapshot.Samples, ProcessCPUSample{
			PID:             process.PID,
			WorkingSetBytes: process.WorkingSetBytes,
			CPUTicks:        process.CPUTicks,
		})
	}
	return snapshot, nil
}

// readLinuxProcesses walks /proc/<pid> for the stat, status, exe and cgroup
// files. Entries that vanish mid-walk (a process exited) are skipped.
func readLinuxProcesses() ([]linuxProcess, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	bootTime := uint64(0)
	if bootStat, err := os.ReadFile("/proc/stat"); err == nil {
		bootTime = parseBootTime(string(bootStat))
	}

	processes := make([]linuxProcess, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		base := filepath.Join("/proc", entry.Name())

		statBytes, err := os.ReadFile(filepath.Join(base, "stat"))
		if err != nil {
			continue
		}
		stat, ok := parseProcStat(string(statBytes))
		if !ok {
			continue
		}

		workingSet := uint64(0)
		if statusBytes, err := os.ReadFile(filepath.Join(base, "status")); err == nil {
			workingSet = parseProcStatusRSS(string(statusBytes))
		}

		path := ""
		name := ""
		if target, err := os.Readlink(filepath.Join(base, "exe")); err == nil {
			path = target
			name = filepath.Base(target)
		} else if cmdline, err := os.ReadFile(filepath.Join(base, "cmdline")); err == nil {
			if index := indexNul(cmdline); index >= 0 {
				name = string(cmdline[:index])
				path = name
			}
		}
		if path == "" {
			continue
		}

		unit := ""
		if cgroupBytes, err := os.ReadFile(filepath.Join(base, "cgroup")); err == nil {
			unit = parseCgroupUnit(string(cgroupBytes))
		}

		createdAt := time.Time{}
		if bootTime > 0 {
			createdAt = time.Unix(int64(bootTime), 0).
				Add(time.Duration(stat.StartTicks) * time.Second / linuxClockTicksPerSecond)
		}

		processes = append(processes, linuxProcess{
			PID:             pid,
			ParentPID:       stat.ParentPID,
			CPUTicks:        stat.CPUTicks,
			WorkingSetBytes: workingSet,
			Path:            path,
			Name:            name,
			Unit:            unit,
			CreatedAt:       createdAt,
		})
	}
	return processes, nil
}

// indexNul returns the first NUL byte, the end of the first cmdline argument.
func indexNul(value []byte) int {
	for index, current := range value {
		if current == 0 {
			return index
		}
	}
	return -1
}

// linuxServiceProcesses maps each unit to its lowest PID, which is normally the
// service's main process.
func linuxServiceProcesses(processes []linuxProcess) []WindowsServiceProcess {
	byUnit := make(map[string]int, 16)
	for _, process := range processes {
		if process.Unit == "" {
			continue
		}
		current, exists := byUnit[process.Unit]
		if !exists || process.PID < current {
			byUnit[process.Unit] = process.PID
		}
	}
	services := make([]WindowsServiceProcess, 0, len(byUnit))
	for unit, pid := range byUnit {
		services = append(services, WindowsServiceProcess{Name: unit, ProcessID: pid})
	}
	return services
}

func linuxTotalMemoryBytes() uint64 {
	payload, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return parseMemTotal(string(payload))
}
