package main

import (
	"slices"
	"testing"

	"github.com/originvault/pipeline"
)

func speak(start float64, text ...string) []pipeline.WordTimestamp {
	var out []pipeline.WordTimestamp
	for _, w := range text {
		out = append(out, pipeline.WordTimestamp{Word: w, Start: start, End: start + 0.3})
		start += 0.4
	}
	return out
}

func TestSubjectWords(t *testing.T) {
	got := subjectWords(&Project{Title: "The Rise and Fall of the Segway: How Dean Kamen's Invention Flopped"})
	want := []string{"segway", "dean", "kamen", "flopped"}
	if !slices.Equal(got, want) {
		t.Errorf("subjectWords = %v, want %v", got, want)
	}
	if got := subjectWords(&Project{Topic: "Blockbuster video"}); !slices.Equal(got, []string{"blockbuster", "video"}) {
		t.Errorf("topic fallback = %v", got)
	}
}

func TestOpeningCheck(t *testing.T) {
	words := speak(2.0, "In", "2001", "one", "machine", "promised", "to", "change", "cities")
	words = append(words, speak(35, "The", "Segways", "rolled", "out")...)
	cues := []DashboardCue{
		{ClipCue: pipeline.ClipCue{Phrase: "In 2001 one machine"}},
		{ClipCue: pipeline.ClipCue{Phrase: "The Segways rolled out"}},
	}
	p := &Project{Title: "The Rise and Fall of the Segway", Cues: cues}
	rep := openingCheck(p, words, 60)
	if !rep.Available || rep.Window != 30 {
		t.Fatalf("report = %+v", rep)
	}
	if rep.FirstWordAt != 2 {
		t.Errorf("first word at %v, want 2", rep.FirstWordAt)
	}
	if rep.Subject != "Segway" || rep.SubjectAt != 35.4 {
		t.Errorf("subject %q at %v, want segway (plural) at 35.4", rep.Subject, rep.SubjectAt)
	}
	if rep.OpeningLine != "In 2001 one machine promised to change cities" {
		t.Errorf("opening line %q", rep.OpeningLine)
	}
	if len(rep.Pictures) != 1 || rep.Changes != 0 || rep.Longest.Seconds != 30 {
		t.Errorf("pictures %+v changes %d longest %+v", rep.Pictures, rep.Changes, rep.Longest)
	}
	for _, w := range []string{"late_start", "long_picture", "few_changes", "late_subject"} {
		if !slices.Contains(rep.Warnings, w) {
			t.Errorf("missing warning %s in %v", w, rep.Warnings)
		}
	}

	// A quick start, the subject named early and a picture every 3 seconds is clean.
	var many []DashboardCue
	var spoken []pipeline.WordTimestamp
	for i := range 12 {
		w := "Segway"
		if i > 0 {
			w = "word" + string(rune('a'+i))
		}
		spoken = append(spoken, pipeline.WordTimestamp{Word: w, Start: float64(i)*3 + 0.2, End: float64(i)*3 + 0.6})
		many = append(many, DashboardCue{ClipCue: pipeline.ClipCue{Phrase: w}})
	}
	good := openingCheck(&Project{Title: "The Rise and Fall of the Segway", Cues: many}, spoken, 40)
	if len(good.Warnings) != 0 {
		t.Errorf("clean opening warned: %v (pictures %+v)", good.Warnings, good.Pictures)
	}
	if good.Changes < openingMinChanges {
		t.Errorf("changes = %d", good.Changes)
	}

	if empty := openingCheck(p, nil, 0); empty.Available || empty.SubjectAt != -1 {
		t.Errorf("no timing = %+v", empty)
	}
}
