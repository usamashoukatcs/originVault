package main

import (
	"testing"

	"github.com/originvault/pipeline"
)

func TestLoudnessVerdict(t *testing.T) {
	cases := []struct {
		l    pipeline.Loudness
		want string
	}{
		{pipeline.Loudness{Integrated: -25.7, TruePeak: -5}, "quiet"},
		{pipeline.Loudness{Integrated: -14.2, TruePeak: -1.5}, "ok"},
		{pipeline.Loudness{Integrated: -9, TruePeak: 0}, "loud"},
		{pipeline.Loudness{Integrated: -14, TruePeak: 0.4}, "peaks"},
	}
	for _, c := range cases {
		if got := loudnessVerdict(c.l); got != c.want {
			t.Errorf("verdict(%+v) = %s, want %s", c.l, got, c.want)
		}
	}
	rep := loudnessReport(pipeline.Loudness{Integrated: -25.72, TruePeak: -4.98, Range: 6.1})
	if !rep.Available || rep.Integrated != -25.7 || rep.Target != -14 || rep.Verdict != "quiet" {
		t.Errorf("report = %+v", rep)
	}
}
