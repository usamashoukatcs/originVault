package main

import "testing"

func TestUpsertStat(t *testing.T) {
	var stats []VideoStat
	stats = upsertStat(stats, VideoStat{Date: "2026-11-10", Views: 500})
	stats = upsertStat(stats, VideoStat{Date: "2026-11-03", Views: 100})
	stats = upsertStat(stats, VideoStat{Date: "2026-11-10", Views: 650})
	if len(stats) != 2 || stats[0].Date != "2026-11-03" || stats[1].Views != 650 {
		t.Fatalf("got %+v", stats)
	}
	if l := latestStat(stats); l == nil || l.Views != 650 {
		t.Fatalf("latest = %+v", l)
	}
	stats, found := removeStat(stats, "2026-11-03")
	if !found || len(stats) != 1 {
		t.Fatalf("remove: %v %+v", found, stats)
	}
	if _, found := removeStat(stats, "2026-01-01"); found {
		t.Fatal("removed a date that was not there")
	}
	if latestStat(nil) != nil {
		t.Fatal("latest of empty should be nil")
	}
}

func TestValidateStat(t *testing.T) {
	ok := VideoStat{Date: "2026-11-10", Views: 10, CTR: 4.5, AvgViewPct: 38}
	if err := validateStat(ok); err != nil {
		t.Fatal(err)
	}
	bad := []VideoStat{
		{Date: "10/11/2026"},
		{Date: "2026-11-10", Views: -1},
		{Date: "2026-11-10", CTR: 120},
	}
	for _, s := range bad {
		if validateStat(s) == nil {
			t.Errorf("expected error for %+v", s)
		}
	}
	for u, want := range map[string]bool{"": true, "https://youtu.be/abc": true, "youtube.com/watch?v=1": false, "javascript:alert(1)": false} {
		if validVideoURL(u) != want {
			t.Errorf("validVideoURL(%q) != %v", u, want)
		}
	}
}
