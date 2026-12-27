package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
)

func TestAnalysisCSV(t *testing.T) {
	t.Parallel()
	results := []analysisResult{
		{event: 1, result: "T20", point: &dartboard.Point{Y: 103}, tips: 3},
		{event: 3, result: "unlocated"},
		{event: 4, result: "takeout"},
	}
	var csv, report bytes.Buffer
	if err := writeResults(&csv, results); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csv.String(), "1,T20,0.000,103.000,103.000,3\n") {
		t.Fatal(csv.String())
	}
	results[0].result = "20"
	if err := compareResults(&report, results, &csv); err != nil {
		t.Fatal(err)
	}
	if got := report.String(); got != "event 1: T20 -> 20\n1 of 3 results differ\n" {
		t.Fatal(got)
	}
	report.Reset()
	labels := "event,result\n4,takeout\n1,20\n3,unlocated\n"
	if err := compareResults(&report, results, strings.NewReader(labels)); err != nil || report.String() != "0 of 3 results differ\n" {
		t.Fatalf("%v: %s", err, report.String())
	}
}

func TestAnalysisRejectsMismatchedEvents(t *testing.T) {
	t.Parallel()
	results := []analysisResult{{event: 1, result: "20"}}
	for _, rows := range []string{"", "1,20\n1,20", "2,20", "1,20\n2,20", "1,", "x,20"} {
		var report bytes.Buffer
		if err := compareResults(&report, results, strings.NewReader("event,result\n"+rows)); err == nil {
			t.Errorf("accepted %q", rows)
		}
	}
}
