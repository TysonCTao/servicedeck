package integration

import (
	"strconv"
	"strings"
)

// procStat is the subset of /proc/<pid>/stat ServiceDeck needs.
type procStat struct {
	PID        int
	ParentPID  int
	CPUTicks   uint64
	StartTicks uint64
}

// parseProcStat parses /proc/<pid>/stat. The comm field is wrapped in
// parentheses and may contain spaces, so the numeric fields are read after the
// last ')'. After it: state, ppid, ..., utime(11), stime(12), ..., starttime(19).
func parseProcStat(line string) (procStat, bool) {
	openIndex := strings.IndexByte(line, '(')
	closeIndex := strings.LastIndexByte(line, ')')
	if openIndex <= 0 || closeIndex <= openIndex {
		return procStat{}, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(line[:openIndex]))
	if err != nil {
		return procStat{}, false
	}
	fields := strings.Fields(line[closeIndex+1:])
	if len(fields) < 20 {
		return procStat{}, false
	}
	parentPID, err := strconv.Atoi(fields[1])
	if err != nil {
		return procStat{}, false
	}
	userTicks, err := strconv.ParseUint(fields[11], 10, 64)
	if err != nil {
		return procStat{}, false
	}
	systemTicks, err := strconv.ParseUint(fields[12], 10, 64)
	if err != nil {
		return procStat{}, false
	}
	startTicks, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return procStat{}, false
	}
	return procStat{
		PID:        pid,
		ParentPID:  parentPID,
		CPUTicks:   userTicks + systemTicks,
		StartTicks: startTicks,
	}, true
}

// parseProcStatusRSS reads VmRSS from /proc/<pid>/status and returns bytes.
func parseProcStatusRSS(status string) uint64 {
	for _, line := range strings.Split(status, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "VmRSS" {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			return 0
		}
		kilobytes, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0
		}
		return kilobytes * 1024
	}
	return 0
}

// parseMemTotal reads MemTotal from /proc/meminfo and returns bytes.
func parseMemTotal(meminfo string) uint64 {
	for _, line := range strings.Split(meminfo, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "MemTotal" {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			return 0
		}
		kilobytes, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0
		}
		return kilobytes * 1024
	}
	return 0
}

// parseBootTime reads the btime line of /proc/stat, in Unix seconds.
func parseBootTime(stat string) uint64 {
	for _, line := range strings.Split(stat, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[0] != "btime" {
			continue
		}
		seconds, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return 0
		}
		return seconds
	}
	return 0
}

// parseCgroupUnit returns the systemd unit a process belongs to, or "" when the
// cgroup does not name one. Both cgroup v1 (one line per controller) and v2
// (a single line) end with the unit path.
func parseCgroupUnit(cgroup string) string {
	for _, line := range strings.Split(cgroup, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) < 3 {
			continue
		}
		path := parts[len(parts)-1]
		segment := path
		if index := strings.LastIndexByte(path, '/'); index >= 0 {
			segment = path[index+1:]
		}
		if strings.HasSuffix(segment, ".service") {
			return segment
		}
	}
	return ""
}
