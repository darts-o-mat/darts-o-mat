package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
)

type analysisResult struct {
	event  int
	result string
	point  *dartboard.Point
	tips   int
}

func reportAnalysis(results []analysisResult, output bool, compare string, elapsed time.Duration) error {
	if compare != "" {
		f, err := os.Open(compare)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := compareResults(os.Stderr, results, f); err != nil {
			return err
		}
	}
	fmt.Fprintf(os.Stderr, "%d events in %s (%s per event including image decoding)\n", len(results), elapsed.Round(time.Millisecond), (elapsed / time.Duration(len(results))).Round(time.Millisecond))
	if output {
		return writeResults(os.Stdout, results)
	}
	return nil
}

func writeResults(out io.Writer, results []analysisResult) error {
	w := csv.NewWriter(out)
	w.Write([]string{"event", "result", "x_mm", "y_mm", "radius_mm", "tips"})
	for _, r := range results {
		var x, y, radius string
		if p := r.point; p != nil {
			x = fmt.Sprintf("%.3f", p.X)
			y = fmt.Sprintf("%.3f", p.Y)
			radius = fmt.Sprintf("%.3f", p.Radius())
		}
		w.Write([]string{strconv.Itoa(r.event), r.result, x, y, radius, strconv.Itoa(r.tips)})
	}
	w.Flush()
	return w.Error()
}

// Compare by event number, so missing events never shift the remaining labels.
func compareResults(out io.Writer, results []analysisResult, baseline io.Reader) error {
	rows, err := csv.NewReader(baseline).ReadAll()
	if err != nil {
		return err
	}
	if len(rows) < 2 || len(rows[0]) < 2 || rows[0][0] != "event" || rows[0][1] != "result" {
		return fmt.Errorf("expected a CSV header starting with event,result and at least one event")
	}
	want := make(map[int]string)
	for _, row := range rows[1:] {
		n, err := strconv.Atoi(row[0])
		if err != nil || row[1] == "" || want[n] != "" {
			return fmt.Errorf("invalid or duplicate CSV event %q with result %q", row[0], row[1])
		}
		want[n] = row[1]
	}
	changed := 0
	for _, r := range results {
		old, ok := want[r.event]
		if !ok {
			return fmt.Errorf("event %d missing from comparison CSV", r.event)
		}
		delete(want, r.event)
		if old != r.result {
			fmt.Fprintf(out, "event %d: %s -> %s\n", r.event, old, r.result)
			changed++
		}
	}
	if len(want) > 0 {
		return fmt.Errorf("%d CSV events missing from recording", len(want))
	}
	fmt.Fprintf(out, "%d of %d results differ\n", changed, len(results))
	return nil
}
