package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "sample.log")
	log := strings.Join([]string{
		"2026-10-02T00:00:00Z **ERROR** auth-service Failed to connect: database connection pool exhausted.",
		"bad line",
		"2026-10-01T00:00:00Z FATAL auth-service Database connection pool exhausted",
		"2026-10-01T00:00:00Z ERROR payment-service Database connection pool exhausted",
		"2026-10-01T00:00:00Z INFO user-service Database connection pool exhausted",
	}, "\n")
	if err := os.WriteFile(input, []byte(log), 0600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{input}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("terminal report: exit %d, stderr %q", code, stderr.String())
	}
	firstReport := stdout.String()
	for _, want := range []string{
		"Valid lines: 4", "Malformed lines: 1",
		"DB_POOL_EXHAUSTED | auth-service | CRITICAL | entries: 2 | most common: FATAL",
		"DB_POOL_EXHAUSTED | payment-service | CRITICAL | entries: 1",
		"2026-10-01T00:00:00Z to 2026-10-02T00:00:00Z",
	} {
		if !strings.Contains(firstReport, want) {
			t.Errorf("terminal report does not contain %q", want)
		}
	}
	if strings.Contains(firstReport, "DB_CONNECTION_FAILURE") ||
		strings.Contains(firstReport, "DB_POOL_EXHAUSTED | user-service") {
		t.Error("first-match priority or minimum severity was ignored")
	}

	stdout.Reset()
	output := filepath.Join(dir, "report.json")
	if code := run([]string{input, "-o", output}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("JSON report: exit %d, stderr %q", code, stderr.String())
	}
	if stdout.String() != firstReport {
		t.Error("terminal reports differ between runs")
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		IncidentStats map[string]map[string]struct{ Count int }
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	services := report.IncidentStats["DB_POOL_EXHAUSTED"]
	if len(services) != 2 || services["auth-service"].Count != 2 || services["payment-service"].Count != 1 {
		t.Errorf("unexpected JSON incident groups: %v", report.IncidentStats)
	}
}

func TestRunErrorsAndEmptyInput(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.log")
	if err := os.WriteFile(empty, nil, 0600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args []string
		code int
	}{
		{"no input", nil, 2},
		{"unknown flag", []string{empty, "--unknown"}, 2},
		{"missing output path", []string{empty, "-o"}, 2},
		{"missing input file", []string{filepath.Join(dir, "missing.log")}, 1},
		{"output directory missing", []string{empty, "-o", filepath.Join(dir, "missing", "report.json")}, 1},
		{"output equals input", []string{empty, "-o", empty}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tc.args, &stdout, &stderr); code != tc.code || stderr.Len() == 0 || stdout.Len() != 0 {
				t.Fatalf("exit %d, stderr %q, stdout %q", code, stderr.String(), stdout.String())
			}
		})
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{empty}, &stdout, &stderr); code != 0 || stderr.Len() != 0 ||
		!strings.Contains(stdout.String(), "Valid lines: 0\nMalformed lines: 0") ||
		!strings.Contains(stdout.String(), "Incidents\n  None") {
		t.Fatalf("empty report: exit %d, stderr %q, stdout %q", code, stderr.String(), stdout.String())
	}
}
