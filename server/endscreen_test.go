package main

import (
	"testing"

	"github.com/originvault/pipeline"
)

func TestEndScreenReport(t *testing.T) {
	words := []pipeline.WordTimestamp{{Word: "It", Start: 0, End: 0.3}, {Word: "rolled", Start: 85, End: 85.5}, {Word: "away.", Start: 95, End: 98}}
	rep := endScreenReport(words, 100)
	if !rep.Available || rep.Room != 2 || rep.Covered != 18 || rep.LastWordAt != 98 {
		t.Errorf("report = %+v", rep)
	}
	if rep.CoveredWords != "rolled away." {
		t.Errorf("covered words %q", rep.CoveredWords)
	}
	clear := endScreenReport(words, 120)
	if clear.Room != 22 || clear.Covered != 0 || clear.CoveredWords != "" {
		t.Errorf("long outro = %+v", clear)
	}
	if endScreenReport(nil, 100).Available {
		t.Error("no words should not be available")
	}
}
