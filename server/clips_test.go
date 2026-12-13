package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/originvault/pipeline"
)

func TestClipRequestValidate(t *testing.T) {
	cases := []struct {
		req  clipRequest
		want string
	}{
		{clipRequest{Start: 10, End: 40}, ""},
		{clipRequest{Start: 40, End: 10}, "before the end"},
		{clipRequest{Start: -1, End: 10}, "before the end"},
		{clipRequest{Start: 500, End: 520}, "only 7:51 long"},
		{clipRequest{Start: 0, End: 400}, "at most 180"},
		{clipRequest{Start: 0, End: 30, Headline: strings.Repeat("é", 61)}, "under 60"},
	}
	for _, c := range cases {
		err := c.req.validate(471.3)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("validate(%+v) = %v, want %q", c.req, err, c.want)
		}
	}
}

func TestClipTimes(t *testing.T) {
	words := []pipeline.WordTimestamp{
		{Word: "It", Start: 0, End: 0.3}, {Word: "began.", Start: 0.4, End: 1},
		{Word: "Then", Start: 1.5, End: 1.8}, {Word: "everything", Start: 1.9, End: 2.5},
		{Word: "changed", Start: 2.6, End: 3}, {Word: "for", Start: 3.1, End: 3.3},
		{Word: "good.", Start: 3.4, End: 8.2}, {Word: "Later", Start: 9, End: 9.4},
	}
	start, end, err := clipTimes(words, clipRequest{Start: 2, End: 7}, 20)
	if err != nil || start != 1.5 || end != 8.2 {
		t.Fatalf("got %.1f-%.1f %v, want 1.5-8.2", start, end, err)
	}
	if _, _, err := clipTimes(nil, clipRequest{Start: 2, End: 4}, 20); err == nil {
		t.Fatal("a 2 second clip must be refused")
	}
	if _, end, err := clipTimes(nil, clipRequest{Start: 10, End: 60}, 20); err != nil || end != 20 {
		t.Fatalf("end must stop at the video length, got %.1f %v", end, err)
	}
	if _, _, err := clipTimes(nil, clipRequest{Start: 0, End: 400}, 471); err == nil {
		t.Fatal("a Short longer than 3 minutes must be refused")
	}
}

func TestClipIndex(t *testing.T) {
	p := &Project{OutputDir: t.TempDir()}
	clips, err := loadClips(p)
	if err != nil || len(clips) != 0 {
		t.Fatalf("empty project: %v %v", clips, err)
	}
	name := clipName(37.7, 81.25)
	if name != "short_00377-00813.mp4" || !clipFileName.MatchString(name) {
		t.Fatalf("clip name %q", name)
	}
	for _, bad := range []string{"../project.json", "short_1-2.mp4", "short_00377-00813.mp4.ass"} {
		if clipFileName.MatchString(bad) {
			t.Fatalf("%q must not be accepted", bad)
		}
	}
	if err := os.MkdirAll(clipsDir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clipsDir(p), name), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveClips(p, []ShortClip{{File: "short_00000-00100.mp4", Start: 0}, {File: name, Start: 37.7}}); err != nil {
		t.Fatal(err)
	}
	clips, err = loadClips(p)
	if err != nil || len(clips) != 1 || clips[0].File != name {
		t.Fatalf("missing files must drop out of the list, got %+v %v", clips, err)
	}
}

func TestFindClip(t *testing.T) {
	p := &Project{OutputDir: t.TempDir()}
	name := clipName(10, 40)
	if _, err := findClip(p, name); !errors.Is(err, errClipNotFound) {
		t.Fatalf("no clips folder yet: %v", err)
	}
	if err := os.MkdirAll(clipsDir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.OutputDir, "project.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clipsDir(p), name), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := findClip(p, name); err != nil || got != filepath.Join(clipsDir(p), name) {
		t.Fatalf("got %q %v", got, err)
	}
	for _, bad := range []string{"../project.json", "clips.json", clipName(1, 9)} {
		if _, err := findClip(p, bad); !errors.Is(err, errClipNotFound) {
			t.Fatalf("%q: %v", bad, err)
		}
	}
}
