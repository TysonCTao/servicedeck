package integration

import "time"

// ProcessSample is one process from the first snapshot of a process scan.
type ProcessSample struct {
	PID             int
	ParentPID       int
	Name            string
	Path            string
	CreatedAt       time.Time
	WorkingSetBytes uint64
	CPUTicks        uint64
}

// ProcessCPUSample is the second CPU/memory reading for a process.
type ProcessCPUSample struct {
	PID             int
	WorkingSetBytes uint64
	CPUTicks        uint64
}

// WindowsServiceProcess links a running Windows service to its process.
type WindowsServiceProcess struct {
	Name      string
	ProcessID int
}

// ProcessSnapshot holds the raw data needed to derive resource usage for
// Windows services and generic command services.
type ProcessSnapshot struct {
	Processes         []ProcessSample
	Samples           []ProcessCPUSample
	Services          []WindowsServiceProcess
	ElapsedSeconds    float64
	TotalMemoryBytes  uint64
	LogicalProcessors int
	// CPUTickSeconds converts CPUTicks into seconds. Windows reports 100ns
	// units; a zero value keeps that default so snapshots built without the
	// field stay valid.
	CPUTickSeconds float64
}
