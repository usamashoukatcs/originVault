package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/originvault/pipeline"
)

func TestUploadKitValidate(t *testing.T) {
	ok := uploadKit{Title: "The Rise and Fall of the Segway", Description: "Story"}
	if err := ok.validate(); err != nil {
		t.Errorf("valid kit: %v", err)
	}
	for _, k := range []uploadKit{
		{Title: "  "},
		{Title: strings.Repeat("é", 101)},
		{Title: "x", Description: strings.Repeat("a", 5001)},
		{Title: "a <b> title"},
	} {
		if k.validate() == nil {
			t.Errorf("kit %q accepted", k.Title)
		}
	}
	if (uploadKit{Title: strings.Repeat("é", 100)}).validate() != nil {
		t.Error("100 accented characters rejected; YouTube counts characters, not bytes")
	}
}

func writeJPEG(t *testing.T, path string, w, h int) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
}

func TestWriteUploadPackage(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "draft_video.mp4")
	if err := os.WriteFile(video, []byte("fake video bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	words, err := json.Marshal([]pipeline.WordTimestamp{{Word: "Hello", Start: 0, End: 0.5}, {Word: "world", Start: 0.5, End: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "voiceover_timestamps.json"), words, 0o600); err != nil {
		t.Fatal(err)
	}
	writeJPEG(t, filepath.Join(dir, "thumbnail.jpg"), 1000, 1000)
	p := &Project{OutputDir: dir, VideoPath: video, PublishAt: "2026-12-20",
		Engagement: &pipeline.EngagementPack{PinnedComment: "Did you ride one?", PollQuestion: "Would you buy one?", PollOptions: []string{"Yes", "No"}}}
	kit := uploadKit{Title: "Segway: the fall", Description: "The story.", Tags: []string{"segway", "dean kamen"}, Warnings: []string{"No chapters yet."}}

	var buf bytes.Buffer
	if err := writeUploadPackage(&buf, p, kit); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		got[f.Name] = string(data)
	}
	want := []string{sanitize(kit.Title) + ".mp4", "title.txt", "description.txt", "tags.txt", "captions.srt", "pinned-comment.txt", "poll.txt", "thumbnail.jpg", "README.txt"}
	for _, name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("missing %s (have %v)", name, len(got))
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d files, want %d", len(got), len(want))
	}
	if got[sanitize(kit.Title)+".mp4"] != "fake video bytes" || got["tags.txt"] != "segway, dean kamen\n" {
		t.Errorf("video/tags content wrong: %q", got["tags.txt"])
	}
	if !strings.Contains(got["captions.srt"], "Hello world") || !strings.Contains(got["poll.txt"], "- No") {
		t.Errorf("captions/poll content wrong: %q %q", got["captions.srt"], got["poll.txt"])
	}
	readme := got["README.txt"]
	for _, s := range []string{"Schedule: 2026-12-20", "captions.srt", "Upload the thumbnail", "No chapters yet.", "1000x1000, not 16:9"} {
		if !strings.Contains(readme, s) {
			t.Errorf("README missing %q:\n%s", s, readme)
		}
	}
}

func TestThumbnailNotes(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.jpg")
	writeJPEG(t, good, 1280, 720)
	if n := thumbnailNotes(good); len(n) != 0 {
		t.Errorf("1280x720 thumbnail flagged: %v", n)
	}
	small := filepath.Join(dir, "small.jpg")
	writeJPEG(t, small, 320, 180)
	if n := thumbnailNotes(small); len(n) != 1 || !strings.Contains(n[0], "at least 640") {
		t.Errorf("small thumbnail notes: %v", n)
	}
	if n := thumbnailNotes(""); len(n) != 1 || !strings.Contains(n[0], "No thumbnail") {
		t.Errorf("missing thumbnail notes: %v", n)
	}
}
