package integration

import (
	"strconv"
	"strings"
)

// psProcessRow is one row of the macOS process table sample.
type psProcessRow struct {
	PID            int
	ParentPID      int
	RSSKilobytes   int64
	CPUSeconds     float64
	ElapsedSeconds float64
	Command        string
}

// parsePSRows reads the output of
// `ps -A -ww -o pid=,ppid=,rss=,time=,etime=,comm=`. The command is the last
// column and may contain spaces, so everything after the fifth field belongs to
// it.
func parsePSRows(output string) []psProcessRow {
	rows := make([]psProcessRow, 0, 256)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		parentPID, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		rss, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			continue
		}
		cpuSeconds, ok := parsePSDuration(fields[3])
		if !ok {
			continue
		}
		elapsedSeconds, ok := parsePSDuration(fields[4])
		if !ok {
			continue
		}
		rows = append(rows, psProcessRow{
			PID:            pid,
			ParentPID:      parentPID,
			RSSKilobytes:   rss,
			CPUSeconds:     cpuSeconds,
			ElapsedSeconds: elapsedSeconds,
			Command:        strings.Join(fields[5:], " "),
		})
	}
	return rows
}

// parsePSDuration parses the [[dd-]hh:]mm:ss[.cc] form BSD ps prints for both
// the accumulated CPU time and the elapsed time.
func parsePSDuration(value string) (float64, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}

	days := 0
	if index := strings.IndexByte(value, '-'); index > 0 {
		parsed, err := strconv.Atoi(value[:index])
		if err != nil {
			return 0, false
		}
		days = parsed
		value = value[index+1:]
	}

	parts := strings.Split(value, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}

	seconds, err := strconv.ParseFloat(parts[len(parts)-1], 64)
	if err != nil {
		return 0, false
	}
	minutes, err := strconv.Atoi(parts[len(parts)-2])
	if err != nil {
		return 0, false
	}

	total := float64(days*24*3600) + float64(minutes*60) + seconds
	if len(parts) == 3 {
		hours, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, false
		}
		total += float64(hours * 3600)
	}
	return total, true
}
