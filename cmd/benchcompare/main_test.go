package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeReport(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCompareLatest(t *testing.T) {
	dir := t.TempDir()
	writeReport(t, dir, "2026-12-18T130000Z-1.txt.partial", "in progress")
	writeReport(t, dir, "notes.txt", "ignore")
	writeReport(t, dir, "2026-12-18T120000Z-2.txt", `Revision: abc123
== bench ==
BenchmarkNew-16 10 5 ns/op 0 B/op 0 allocs/op
BenchmarkGameplay-16 10 90 ns/op 16 B/op 1 allocs/op
`)
	// Write older reports last to check that the timestamps in the names win.
	writeReport(t, dir, "2026-12-18T110000Z-9.txt", `Revision: def456
== bench ==
BenchmarkGameplay-16 10 100 ns/op 0 B/op 0 allocs/op
BenchmarkOld-16 10 20 ns/op 0 B/op 0 allocs/op
`)
	writeReport(t, dir, "2026-12-18T100000Z-8.txt", "ignore")

	var out strings.Builder
	if err := compare(dir, &out); err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{
		"Previous 2026-12-18T110000Z-9.txt def456",
		"Latest 2026-12-18T120000Z-2.txt abc123",
		"Gameplay-16 ns/op 100 90 -10.00%",
		"Gameplay-16 B/op 0 16 +16",
		"Gameplay-16 allocs/op 0 1 +1",
		"Old-16 ns/op 20 - removed",
		"New-16 ns/op - 5 added",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, out.String())
		}
	}
}

func TestSaveComparisonPerPair(t *testing.T) {
	dir := t.TempDir()
	const row = "BenchmarkGame 10 100 ns/op 0 B/op 0 allocs/op"
	writeReport(t, dir, "2026-12-18T110000Z-1.txt", row)
	writeReport(t, dir, "2026-12-18T120000Z-2.txt", row)
	path := filepath.Join(dir, "compare-2026-12-18T110000Z-1-2026-12-18T120000Z-2.log")
	var out strings.Builder
	for range 2 {
		out.Reset()
		if err := compare(dir, &out); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if out.String() != string(data)+"Saved comparison to "+path+"\n" {
			t.Fatal("saved comparison differs from terminal output")
		}
	}

	writeReport(t, dir, "2026-12-18T130000Z-3.txt", row)
	if err := compare(dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	logs, err := filepath.Glob(filepath.Join(dir, "compare-*.log"))
	if err != nil || len(logs) != 2 || logs[0] != path {
		t.Fatalf("expected one log per pair, got %v, %v", logs, err)
	}
}

func TestReadReplayMetrics(t *testing.T) {
	path := writeReport(t, t.TempDir(), "run.txt", `== soak ==
frame=0 heap_B=50 objects=4 goroutines=1 total_B=100 gc=3
forced n=10 mean=0.1 p50=0.1
frame=10 heap_B=55 objects=5 goroutines=1 total_B=110 gc=4
forced n=30 mean=0.2 p50=0.2
frame=40 heap_B=60 objects=6 goroutines=1 total_B=150 gc=5
== native ==
frame=0 heap_B=60 objects=6 goroutines=1 total_B=120 gc=3
frame=1200 heap_B=80 objects=8 goroutines=1 total_B=220 gc=5
cadence n=600 mean=1 p50=2 p95=3 p99=4 max=5 ms >16.67ms=0 >25ms=0
all cadence n=1200 mean=16.67 p50=16 p95=17 p99=18 max=27 ms >16.67ms=601 >25ms=2
all work n=1200 mean=0.02 p50=0.01 p95=0.1 p99=0.4 max=1 ms >16.67ms=0 >25ms=0
`)
	r, err := readReport(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]float64{
		"soak mean redraw (ms)":    0.175,
		"soak final heap (B)":      60,
		"soak allocated (B)":       50,
		"native allocated (B)":     100,
		"native p99 interval (ms)": 18,
		"native intervals >25 ms":  2,
		"native p99 work (ms)":     0.4,
	} {
		if got := r.values[name]; got != want {
			t.Errorf("%s = %g, want %g", name, got, want)
		}
	}
}

func TestInsufficientOrMalformedReports(t *testing.T) {
	dir := t.TempDir()
	writeReport(t, dir, "2026-12-18T110000Z-1.txt.partial", "unfinished")
	writeReport(t, dir, "2026-12-18T120000Z-2.txt", "BenchmarkGame 10 100 ns/op 0 B/op 0 allocs/op")
	if err := compare(dir, io.Discard); err == nil || !strings.Contains(err.Error(), "make bench-all") {
		t.Fatalf("expected instructions for missing reports, got %v", err)
	}
	bad := "2026-12-18T130000Z-3.txt"
	writeReport(t, dir, bad, "BenchmarkGame invalid")
	if err := compare(dir, io.Discard); err == nil || !strings.Contains(err.Error(), bad) {
		t.Fatalf("expected error naming invalid report, got %v", err)
	}
	if files, err := filepath.Glob(filepath.Join(dir, "compare-*")); err != nil || len(files) != 0 {
		t.Fatalf("failed comparison left files %v, %v", files, err)
	}
}
