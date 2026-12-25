package integration

import (
	"math"
	"testing"
)

func TestParsePSDuration(t *testing.T) {
	tests := map[string]float64{
		"0:00":       0,
		"0:01":       1,
		"1:02":       62,
		"1:02:03":    3723,
		"0:00.30":    0.3,
		"1-02:03:04": 93784,
	}
	for input, want := range tests {
		got, ok := parsePSDuration(input)
		if !ok {
			t.Fatalf("parsePSDuration(%q) failed", input)
		}
		if math.Abs(got-want) > 0.0001 {
			t.Fatalf("parsePSDuration(%q) = %v, want %v", input, got, want)
		}
	}
	for _, invalid := range []string{"", "garbage", "1:2:3:4", "-"} {
		if _, ok := parsePSDuration(invalid); ok {
			t.Fatalf("parsePSDuration(%q) accepted an invalid value", invalid)
		}
	}
}

func TestParsePSRows(t *testing.T) {
	output := "  501     1  20480 0:01.20 01-02:00:00 /usr/local/bin/redis-server 6379\n" +
		"  502   501   1024 0:00.00    0:30 /Applications/Google Chrome.app/Contents/MacOS/Google Chrome\n" +
		"not a row\n"
	rows := parsePSRows(output)
	if len(rows) != 2 {
		t.Fatalf("parsed %d rows, want 2: %+v", len(rows), rows)
	}
	if rows[0].PID != 501 || rows[0].ParentPID != 1 || rows[0].RSSKilobytes != 20480 {
		t.Fatalf("first row = %+v", rows[0])
	}
	if math.Abs(rows[0].CPUSeconds-1.2) > 0.0001 {
		t.Fatalf("first row cpu = %v, want 1.2", rows[0].CPUSeconds)
	}
	if rows[0].ElapsedSeconds != 93600 {
		t.Fatalf("first row elapsed = %v, want 93600", rows[0].ElapsedSeconds)
	}
	if rows[0].Command != "/usr/local/bin/redis-server 6379" {
		t.Fatalf("first row command = %q", rows[0].Command)
	}
	if rows[1].Command != "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" {
		t.Fatalf("second row command keeps spaces: %q", rows[1].Command)
	}
}
