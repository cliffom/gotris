// Command benchcompare compares the two latest reports written by make bench-all.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	if err := compare("benchmark-results", os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "bench-compare:", err)
		os.Exit(1)
	}
}

func compare(dir string, out io.Writer) error {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	// ReadDir sorts by name, so copying a file won't change the run order.
	pattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{6}Z-\d+\.txt$`)
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && pattern.MatchString(entry.Name()) {
			files = append(files, entry.Name())
		}
	}
	if len(files) < 2 {
		return fmt.Errorf("found %d completed runs in %s. Run 'make bench-all' until you have two", len(files), dir)
	}

	files = files[len(files)-2:]
	var runs [2]report
	for i, name := range files {
		runs[i], err = readReport(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	var table bytes.Buffer
	printComparison(&table, runs[0], runs[1])
	if _, err := out.Write(table.Bytes()); err != nil {
		return err
	}

	name := "compare-" + strings.TrimSuffix(files[0], ".txt") + "-" + strings.TrimSuffix(files[1], ".txt") + ".log"
	path := filepath.Join(dir, name)
	if err := saveComparison(path, table.Bytes()); err != nil {
		return fmt.Errorf("save comparison: %w", err)
	}
	_, err = fmt.Fprintln(out, "Saved comparison to", path)
	return err
}

func saveComparison(path string, data []byte) error {
	// Keep the previous comparison intact until its replacement is complete.
	f, err := os.CreateTemp(filepath.Dir(path), "compare-*.partial")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func printComparison(out io.Writer, before, after report) {
	fmt.Fprintln(out, "Previous ", before.label)
	fmt.Fprintln(out, "Latest   ", after.label)
	fmt.Fprintf(out, "\n%-43s %12s %12s %10s\n", "Metric", "Previous", "Latest", "Change")
	for _, name := range before.names {
		old := before.values[name]
		now, ok := after.values[name]
		if !ok {
			fmt.Fprintf(out, "%-43s %12.10g %12s %10s\n", name, old, "-", "removed")
			continue
		}
		if old == now && (strings.HasSuffix(name, " B/op") || strings.HasSuffix(name, " allocs/op")) {
			continue
		}
		fmt.Fprintf(out, "%-43s %12.10g %12.10g %10s\n", name, old, now, change(old, now))
	}
	for _, name := range after.names {
		if _, ok := before.values[name]; !ok {
			fmt.Fprintf(out, "%-43s %12s %12.10g %10s\n", name, "-", after.values[name], "added")
		}
	}
}

func change(old, now float64) string {
	if old == now {
		return "="
	}
	if old == 0 {
		return fmt.Sprintf("%+.10g", now)
	}
	percent := (now - old) / old * 100
	if math.Abs(percent) < 0.01 {
		return "~0%"
	}
	return fmt.Sprintf("%+.2f%%", percent)
}

type report struct {
	label  string
	names  []string
	values map[string]float64
}

func (r *report) set(name string, value float64) {
	if _, exists := r.values[name]; !exists {
		r.names = append(r.names, name)
	}
	r.values[name] = value
}

func readReport(path string) (report, error) {
	f, err := os.Open(path)
	if err != nil {
		return report{}, err
	}
	defer f.Close()

	r := report{label: filepath.Base(path), values: make(map[string]float64)}
	var stage string
	var frames, weightedTime, startBytes float64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "Revision: "):
			r.label += "  " + strings.TrimPrefix(line, "Revision: ")
		case strings.HasPrefix(line, "go version "):
			r.label += "  " + strings.TrimPrefix(line, "go version ")
		case strings.HasPrefix(line, "== "):
			stage = strings.Trim(line, "= ")
			startBytes = 0
		case strings.HasPrefix(line, "Benchmark"):
			var name string
			var iterations int
			var ns, bytes, allocs float64
			_, err = fmt.Sscanf(line, "%s %d %f ns/op %f B/op %f allocs/op", &name, &iterations, &ns, &bytes, &allocs)
			name = strings.TrimPrefix(name, "Benchmark")
			r.set(name+" ns/op", ns)
			r.set(name+" B/op", bytes)
			r.set(name+" allocs/op", allocs)
		case strings.HasPrefix(line, "frame="):
			// Each checkpoint replaces the previous one, leaving the final values.
			var frame, heap, objects, goroutines, total float64
			_, err = fmt.Sscanf(line, "frame=%f heap_B=%f objects=%f goroutines=%f total_B=%f", &frame, &heap, &objects, &goroutines, &total)
			if frame == 0 {
				startBytes = total
			} else {
				r.set(stage+" final heap (B)", heap)
				r.set(stage+" allocated (B)", total-startBytes)
				r.set(stage+" final objects", objects)
			}
		case strings.HasPrefix(line, "forced "):
			// The soak test reports one mean per batch.
			var n, mean float64
			_, err = fmt.Sscanf(line, "forced n=%f mean=%f", &n, &mean)
			frames += n
			weightedTime += n * mean
			if frames > 0 {
				r.set("soak mean redraw (ms)", math.Round(weightedTime/frames*1e6)/1e6)
			}
		case strings.HasPrefix(line, "all cadence "), strings.HasPrefix(line, "all work "):
			var kind string
			var n, mean, median, p95, p99, maximum, over, late float64
			_, err = fmt.Sscanf(line, "all %s n=%f mean=%f p50=%f p95=%f p99=%f max=%f ms >16.67ms=%f >25ms=%f",
				&kind, &n, &mean, &median, &p95, &p99, &maximum, &over, &late)
			if kind == "cadence" {
				r.set(stage+" mean interval (ms)", mean)
				r.set(stage+" p99 interval (ms)", p99)
				r.set(stage+" longest interval (ms)", maximum)
				r.set(stage+" intervals >25 ms", late)
			} else {
				r.set(stage+" p99 work (ms)", p99)
			}
		}
		if err != nil {
			return report{}, fmt.Errorf("invalid row %q: %w", line, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return report{}, err
	}
	if len(r.names) == 0 {
		return report{}, fmt.Errorf("no benchmark measurements found")
	}
	return r, nil
}
