package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMissingClips(t *testing.T) {
	dir := t.TempDir()
	have := filepath.Join(dir, "clip_01_1.jpg")
	if err := os.WriteFile(have, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "clip_01_2.mp4")
	p := &Project{Cues: []DashboardCue{
		{SelectedClips: []SelectedClipInfo{{ClipPath: have}, {ClipPath: gone}}},
		{SelectedClips: []SelectedClipInfo{{ClipPath: have}}},
		{SelectedClipPath: filepath.Join(dir, "clip_03.mp4")},
		{},
	}}
	p.Cues[0].Keyword = "segway"
	got := missingClips(p)
	if len(got) != 2 {
		t.Fatalf("got %d cues with missing clips, want 2: %+v", len(got), got)
	}
	if got[0].Cue != 0 || got[0].Left != 1 || len(got[0].Missing) != 1 || got[0].Missing[0] != "clip_01_2.mp4" || got[0].Keyword != "segway" {
		t.Errorf("cue 0: %+v", got[0])
	}
	if got[1].Cue != 2 || got[1].Left != 0 || got[1].Missing[0] != "clip_03.mp4" {
		t.Errorf("cue 2: %+v", got[1])
	}
	if out := missingClips(&Project{}); out == nil || len(out) != 0 {
		t.Errorf("empty project: %#v, want empty list", out)
	}
}
