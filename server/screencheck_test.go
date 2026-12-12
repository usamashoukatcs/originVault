package main

import (
	"testing"

	"github.com/originvault/pipeline"
)

func TestScreenIssues(t *testing.T) {
	starts := []float64{0, 10, 25, 40}
	got := screenIssues([]pipeline.Span{{Start: 0, End: 1}, {Start: 9.5, End: 12}, {Start: 26, End: 30.04}, {Start: 45, End: 47}}, starts)
	want := []ScreenIssue{{0, 1, 0}, {9.5, 12, 1}, {26, 30, 2}, {45, 47, 3}}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("issue %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if none := screenIssues([]pipeline.Span{{Start: 3, End: 4}}, nil); none[0].Cue != -1 {
		t.Errorf("no timing should give cue -1, got %+v", none)
	}
	if empty := screenIssues(nil, starts); empty == nil || len(empty) != 0 {
		t.Errorf("empty = %#v", empty)
	}
}
