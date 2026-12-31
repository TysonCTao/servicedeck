package integration

import (
	"testing"

	"servicedeck/internal/domain"
)

func TestParseLaunchctlList(t *testing.T) {
	output := "PID\tStatus\tLabel\n" +
		"1234\t0\tcom.example.redis\n" +
		"-\t78\tcom.example.broken\n" +
		"-\t0\tcom.example.idle\n" +
		"garbage line\n"
	jobs := parseLaunchctlList(output)
	if len(jobs) != 3 {
		t.Fatalf("parsed %d jobs, want 3: %+v", len(jobs), jobs)
	}
	if jobs[0].Label != "com.example.redis" || jobs[0].PID != 1234 {
		t.Fatalf("first job = %+v", jobs[0])
	}
	if jobs[1].PID != -1 || jobs[1].LastExitStatus != 78 {
		t.Fatalf("broken job = %+v", jobs[1])
	}
	if jobs[2].PID != -1 || jobs[2].LastExitStatus != 0 {
		t.Fatalf("idle job = %+v", jobs[2])
	}
}

func TestParseLaunchdPlistJSON(t *testing.T) {
	payload := []byte(`{"Label":"homebrew.mxcl.redis","Program":"/opt/homebrew/opt/redis/bin/redis-server","ProgramArguments":["/opt/homebrew/opt/redis/bin/redis-server","/opt/homebrew/etc/redis.conf"]}`)
	definition, err := parseLaunchdPlistJSON(payload)
	if err != nil {
		t.Fatalf("parseLaunchdPlistJSON: %v", err)
	}
	if definition.Label != "homebrew.mxcl.redis" {
		t.Fatalf("label = %q", definition.Label)
	}
	if got := launchdProgram(definition); got != "/opt/homebrew/opt/redis/bin/redis-server" {
		t.Fatalf("program = %q", got)
	}
	if got := launchdDescription(definition); got != "/opt/homebrew/etc/redis.conf" {
		t.Fatalf("description = %q", got)
	}
}

func TestBuildLaunchdCandidate(t *testing.T) {
	job := launchdJob{Label: "com.example.redis", PID: 99}
	definition := launchdDefinition{
		Label:            "com.example.redis",
		ProgramArguments: []string{"/usr/local/bin/redis-server", "/usr/local/etc/redis.conf"},
	}
	candidate := buildLaunchdCandidate(job, definition, "/Users/me/Library/LaunchAgents/com.example.redis.plist", launchdScopeGUI)

	if candidate.Name != "com.example.redis" || candidate.Source != domain.SourceLaunchdService {
		t.Fatalf("candidate identity = %+v", candidate)
	}
	if candidate.State != "running" || candidate.Status != "" {
		t.Fatalf("candidate state = %q/%q", candidate.State, candidate.Status)
	}
	if candidate.Type != "redis" {
		t.Fatalf("candidate type = %q, want redis", candidate.Type)
	}
	if candidate.InstallPath != "/usr/local/bin" || candidate.DefinitionPath == "" {
		t.Fatalf("candidate paths = %+v", candidate)
	}

	stopped := buildLaunchdCandidate(launchdJob{Label: "com.example.redis", PID: -1, LastExitStatus: 2}, definition, "", launchdScopeGUI)
	if stopped.State != "stopped" || stopped.Status != "exit 2" {
		t.Fatalf("stopped candidate = %+v", stopped)
	}
}

func TestLaunchdLabelFromPath(t *testing.T) {
	if got := launchdLabelFromPath("/Users/me/Library/LaunchAgents/com.example.redis.plist"); got != "com.example.redis" {
		t.Fatalf("label = %q", got)
	}
}

func TestParseLaunchctlPrintState(t *testing.T) {
	output := "system/com.oracle.oss.mysql.mysqld = {\n" +
		"\tactive count = 1\n" +
		"\tstate = running\n" +
		"\t\t--pid-file=/usr/local/mysql/data/mysqld.local.pid\n" +
		"\tpid = 23105\n" +
		"}\n"
	if running, pid := parseLaunchctlPrintState(output); !running || pid != 23105 {
		t.Fatalf("running=%v pid=%d, want running and 23105", running, pid)
	}
	if running, pid := parseLaunchctlPrintState("state = not running\n"); running || pid != -1 {
		t.Fatalf("idle job reported as running=%v pid=%d", running, pid)
	}
}

func TestLaunchdProgramName(t *testing.T) {
	cases := []struct {
		label   string
		program string
		args    []string
		want    string
	}{
		{
			label:   "local.jenkins",
			program: "/usr/local/jdk/bin/java",
			args:    []string{"/usr/local/jdk/bin/java", "-jar", "/usr/local/jenkins/jenkins.war", "--httpPort=8082"},
			want:    "jenkins",
		},
		{
			label:   "local.tomcat",
			program: "/usr/local/tomcat/bin/catalina.sh",
			args:    []string{"/usr/local/tomcat/bin/catalina.sh", "run"},
			want:    "catalina",
		},
		{
			label:   "com.oracle.oss.mysql.mysqld",
			program: "/usr/local/mysql/bin/mysqld",
			want:    "mysqld",
		},
		{
			label:   "local.jvmthing",
			program: "/usr/bin/java",
			want:    "jvmthing",
		},
	}
	for _, test := range cases {
		if got := launchdProgramName(test.label, test.program, test.args); got != test.want {
			t.Fatalf("launchdProgramName(%q, %q) = %q, want %q", test.label, test.program, got, test.want)
		}
	}
}
