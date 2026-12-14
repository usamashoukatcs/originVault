package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/originvault/pipeline"
)

func TestPictureCheck(t *testing.T) {
	dir := t.TempDir()
	hashes := map[string]uint64{"a.jpg": 0xF0F0, "b.jpg": 0xF0F1, "c.jpg": 0x0F0F0F0F0F, "d.jpg": 0xF0F0, "page.jpg": 0}
	for name := range hashes {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	at := func(n string) string { return filepath.Join(dir, n) }
	cue := func(files ...string) DashboardCue {
		var c DashboardCue
		for _, f := range files {
			c.SelectedClips = append(c.SelectedClips, SelectedClipInfo{ClipPath: at(f)})
		}
		return c
	}
	p := &Project{OutputDir: dir, Cues: []DashboardCue{
		cue("a.jpg", "c.jpg"),
		cue("page.jpg"),
		cue("b.jpg", "gone.jpg"),
		cue("d.jpg", "d.jpg"),
	}}
	calls := 0
	hash := func(path string) (uint64, error) {
		calls++
		if filepath.Base(path) == "page.jpg" {
			return 0, fmt.Errorf("page.jpg: %w", pipeline.ErrNotPicture)
		}
		return hashes[filepath.Base(path)], nil
	}

	cache := map[string]pictureHash{}
	r := pictureCheck(p, cache, hash)
	if r.Checked != 6 {
		t.Fatalf("checked %d, want 6", r.Checked)
	}
	if len(r.Broken) != 1 || r.Broken[0].Cue != 1 || r.Broken[0].File != "page.jpg" {
		t.Fatalf("broken = %+v", r.Broken)
	}
	if len(r.Duplicates) != 1 || len(r.Duplicates[0]) != 4 {
		t.Fatalf("duplicates = %+v, want one group of a, b, d, d", r.Duplicates)
	}
	for _, u := range r.Duplicates[0] {
		if u.File == "c.jpg" {
			t.Fatal("a different picture was grouped")
		}
	}

	if err := savePictureHashes(p, cache); err != nil {
		t.Fatal(err)
	}
	calls = 0
	pictureCheck(p, loadPictureHashes(p), hash)
	if calls != 0 {
		t.Fatalf("cached files were hashed again %d times", calls)
	}
}
