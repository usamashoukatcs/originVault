package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/originvault/pipeline"
)

func TestProductionChecklist(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "voiceover.mp3"), []byte("x"), 0o600)
	p := &Project{
		Script:    "text",
		OutputDir: dir,
		Status:    "voice_done",
		Cues:      []DashboardCue{{SelectedClipPath: "a.mp4"}, {}},
		Chapters:  []pipeline.Chapter{{Start: 0, Title: "Hook"}},
		Shorts:    []pipeline.ShortVideo{{Title: "s"}},
	}
	got := map[string]bool{}
	for _, s := range productionChecklist(p) {
		got[s.Key] = s.Done
	}
	want := map[string]bool{"script": true, "voice": true, "clips": false, "video": false, "chapters": true,
		"titles": false, "engagement": false, "blog": false, "shorts": false}
	for k, v := range want {
		if d, ok := got[k]; !ok || d != v {
			t.Errorf("%s: got %v (present %v), want %v", k, d, ok, v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d steps, want %d", len(got), len(want))
	}
}
