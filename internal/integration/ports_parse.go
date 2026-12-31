package integration

import (
	"sort"
	"strconv"
	"strings"
)

// parseLsofListeningPorts reads `lsof -F pcn` output into a PID → ports map.
// Records start with a field letter: p is the PID, n is a listening address.
func parseLsofListeningPorts(output string) map[int][]string {
	ports := make(map[int][]string, 32)
	seen := make(map[int]map[string]struct{}, 32)
	pid := 0
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		switch line[0] {
		case 'p':
			parsed, err := strconv.Atoi(strings.TrimSpace(line[1:]))
			if err != nil {
				pid = 0
				continue
			}
			pid = parsed
		case 'n':
			if pid <= 0 {
				continue
			}
			port := portFromSocketName(line[1:])
			if port == "" {
				continue
			}
			if seen[pid] == nil {
				seen[pid] = make(map[string]struct{}, 4)
			}
			if _, duplicate := seen[pid][port]; duplicate {
				continue
			}
			seen[pid][port] = struct{}{}
			ports[pid] = append(ports[pid], port)
		}
	}
	for _, list := range ports {
		sortPorts(list)
	}
	return ports
}

// portFromSocketName extracts the port from lsof names such as
// "127.0.0.1:3306", "*:8080" or "[::1]:6379".
func portFromSocketName(name string) string {
	name = strings.TrimSpace(name)
	index := strings.LastIndexByte(name, ':')
	if index < 0 || index == len(name)-1 {
		return ""
	}
	port := name[index+1:]
	if _, err := strconv.Atoi(port); err != nil {
		return ""
	}
	return port
}

// parseNetstatListeningPorts reads the local ports of `netstat -an -p tcp`
// LISTEN rows. netstat needs no privileges, so it still reports daemons owned by
// other users, which lsof cannot inspect.
func parseNetstatListeningPorts(output string) map[string]struct{} {
	ports := make(map[string]struct{}, 16)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 || !strings.EqualFold(fields[len(fields)-1], "LISTEN") {
			continue
		}
		local := fields[3]
		index := strings.LastIndexByte(local, '.')
		if index < 0 || index == len(local)-1 {
			continue
		}
		port := local[index+1:]
		if _, err := strconv.Atoi(port); err != nil {
			continue
		}
		ports[port] = struct{}{}
	}
	return ports
}

// parseProcessParents reads `ps -A -o pid=,ppid=` output into a child→parent map.
func parseProcessParents(output string) map[int]int {
	parents := make(map[int]int, 128)
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		parent, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		parents[pid] = parent
	}
	return parents
}

// processTreePorts collects the ports a process and its descendants listen on.
// Services such as nginx hand the listening socket to worker children, so the
// whole tree matters.
func processTreePorts(root int, parents map[int]int, portsByPID map[int][]string) []string {
	if root <= 0 {
		return nil
	}
	children := make(map[int][]int, len(parents))
	for pid, parent := range parents {
		children[parent] = append(children[parent], pid)
	}

	found := make(map[string]struct{}, 4)
	queue := []int{root}
	visited := make(map[int]struct{}, 8)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if _, seen := visited[current]; seen {
			continue
		}
		visited[current] = struct{}{}
		for _, port := range portsByPID[current] {
			found[port] = struct{}{}
		}
		queue = append(queue, children[current]...)
	}

	ports := make([]string, 0, len(found))
	for port := range found {
		ports = append(ports, port)
	}
	sortPorts(ports)
	return ports
}

// sortPorts orders ports numerically so "80" comes before "8080".
func sortPorts(ports []string) {
	sort.SliceStable(ports, func(i, j int) bool {
		left, leftErr := strconv.Atoi(ports[i])
		right, rightErr := strconv.Atoi(ports[j])
		if leftErr == nil && rightErr == nil {
			return left < right
		}
		return ports[i] < ports[j]
	})
}
