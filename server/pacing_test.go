package main

import (
	"testing"

	"github.com/originvault/pipeline"
)

func TestCuePacing(t *testing.T) {
	words := []pipeline.WordTimestamp{
		{Word: "the", Start: 0, End: 0.3}, {Word: "first", Start: 0.3, End: 0.6}, {Word: "part", Start: 0.6, End: 1},
		{Word: "then", Start: 10, End: 10.3}, {Word: "second", Start: 10.3, End: 10.6}, {Word: "part", Start: 10.6, End: 11},
		{Word: "and", Start: 40, End: 40.3}, {Word: "last", Start: 40.3, End: 40.6}, {Word: "part", Start: 40.6, End: 41},
	}
	cue := func(phrase string, clips int) DashboardCue {
		c := DashboardCue{}
		c.Phrase = phrase
		for range clips {
			c.SelectedClips = append(c.SelectedClips, SelectedClipInfo{ClipPath: "x.jpg"})
		}
		return c
	}
	p := &Project{Cues: []DashboardCue{cue("the first part", 1), cue("then second part", 2), cue("and last part", 0)}}
	rep := cuePacing(p, words, 60)
	if !rep.Available || rep.Total != 60 || len(rep.Cues) != 3 {
		t.Fatalf("report = %+v", rep)
	}
	want := []struct {
		seconds, per float64
		pictures     int
		slow         bool
	}{{10, 10, 1, false}, {30, 15, 2, true}, {20, 20, 1, true}}
	for i, w := range want {
		c := rep.Cues[i]
		if c.Seconds != w.seconds || c.PerPicture != w.per || c.Pictures != w.pictures || c.Slow != w.slow {
			t.Errorf("cue %d = %+v, want %+v", i, c, w)
		}
	}
	if rep.Slow != 2 {
		t.Errorf("slow = %d, want 2", rep.Slow)
	}
	if empty := cuePacing(&Project{}, words, 60); empty.Available || empty.Cues == nil {
		t.Errorf("empty project: %+v", empty)
	}
	if none := cuePacing(p, nil, 0); none.Available {
		t.Errorf("no voiceover: %+v", none)
	}
}
