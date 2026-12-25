package integration

import "testing"

func TestParseProcStat(t *testing.T) {
	line := "4242 (redis-server) S 1 4242 4242 0 -1 4194560 1234 0 0 0 15 7 0 0 20 0 4 0 12345 987654321 4321 18446744073709551615"
	stat, ok := parseProcStat(line)
	if !ok {
		t.Fatalf("parseProcStat rejected a valid line")
	}
	if stat.PID != 4242 || stat.ParentPID != 1 {
		t.Fatalf("stat = %+v", stat)
	}
	if stat.CPUTicks != 22 {
		t.Fatalf("cpu ticks = %d, want 22", stat.CPUTicks)
	}
	if stat.StartTicks != 12345 {
		t.Fatalf("start ticks = %d, want 12345", stat.StartTicks)
	}
}

func TestParseProcStatWithSpacesInComm(t *testing.T) {
	line := "77 (a process (with) parens) R 1 77 77 0 -1 0 0 0 0 0 1 2 0 0 20 0 1 0 99 100 1 0"
	stat, ok := parseProcStat(line)
	if !ok || stat.PID != 77 || stat.CPUTicks != 3 {
		t.Fatalf("stat = %+v, ok = %v", stat, ok)
	}
}

func TestParseProcStatusRSS(t *testing.T) {
	status := "Name:\tredis-server\nVmPeak:\t  100000 kB\nVmRSS:\t   20480 kB\n"
	if got := parseProcStatusRSS(status); got != 20480*1024 {
		t.Fatalf("rss = %d, want %d", got, 20480*1024)
	}
	if got := parseProcStatusRSS("Name: x\n"); got != 0 {
		t.Fatalf("missing rss = %d, want 0", got)
	}
}

func TestParseMemTotalAndBootTime(t *testing.T) {
	if got := parseMemTotal("MemTotal:       16384000 kB\nMemFree: 1 kB\n"); got != 16384000*1024 {
		t.Fatalf("MemTotal = %d", got)
	}
	if got := parseBootTime("cpu  1 2 3\nbtime 1700000000\nintr 0\n"); got != 1700000000 {
		t.Fatalf("btime = %d", got)
	}
}

func TestParseCgroupUnit(t *testing.T) {
	if got := parseCgroupUnit("0::/system.slice/nginx.service\n"); got != "nginx.service" {
		t.Fatalf("system unit = %q", got)
	}
	if got := parseCgroupUnit("12:memory:/user.slice/user-1000.slice/user@1000.service/app.slice/foo.service\n"); got != "foo.service" {
		t.Fatalf("user unit = %q", got)
	}
	if got := parseCgroupUnit("0::/user.slice/user-1000.slice/session-2.scope\n"); got != "" {
		t.Fatalf("non-service cgroup = %q", got)
	}
}
