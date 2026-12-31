package integration

import "testing"

func TestParseLsofListeningPorts(t *testing.T) {
	output := "p1234\ncmysqld\nn127.0.0.1:3306\nn[::1]:3306\n" +
		"p4321\ncredis-server\nn127.0.0.1:6379\nn127.0.0.1:6379\n" +
		"p555\ncnginx\nn*:8080\n"
	ports := parseLsofListeningPorts(output)
	if got := ports[1234]; len(got) != 1 || got[0] != "3306" {
		t.Fatalf("mysqld ports = %v", got)
	}
	if got := ports[4321]; len(got) != 1 || got[0] != "6379" {
		t.Fatalf("redis ports = %v (want deduplicated)", got)
	}
	if got := ports[555]; len(got) != 1 || got[0] != "8080" {
		t.Fatalf("nginx ports = %v", got)
	}
}

func TestProcessTreePorts(t *testing.T) {
	parents := map[int]int{1: 0, 100: 1, 101: 100, 102: 100}
	portsByPID := map[int][]string{101: {"8080"}, 102: {"8080", "443"}}
	got := processTreePorts(100, parents, portsByPID)
	if len(got) != 2 || got[0] != "443" || got[1] != "8080" {
		t.Fatalf("tree ports = %v", got)
	}
	if child := processTreePorts(101, parents, portsByPID); len(child) != 1 || child[0] != "8080" {
		t.Fatalf("child ports = %v", child)
	}
}

func TestPortFromSocketName(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1:3306": "3306",
		"*:8080":         "8080",
		"[::1]:6379":     "6379",
		"127.0.0.1":      "",
	}
	for input, want := range cases {
		if got := portFromSocketName(input); got != want {
			t.Fatalf("portFromSocketName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestParseNetstatListeningPorts(t *testing.T) {
	output := "tcp46      0      0  *.3306                 *.*                    LISTEN\n" +
		"tcp4       0      0  127.0.0.1.6379         *.*                    LISTEN\n" +
		"tcp6       0      0  ::1.6379               *.*                    LISTEN\n" +
		"tcp4       0      0  127.0.0.1.55000        127.0.0.1.443          ESTABLISHED\n"
	ports := parseNetstatListeningPorts(output)
	if _, ok := ports["3306"]; !ok {
		t.Fatalf("missing 3306 in %v", ports)
	}
	if _, ok := ports["6379"]; !ok {
		t.Fatalf("missing 6379 in %v", ports)
	}
	if _, ok := ports["55000"]; ok {
		t.Fatalf("established connection must be ignored: %v", ports)
	}
}
