package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsConvertedImageClip(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"clip_04_1.jpg", "clip_04_1.mp4", "clip_02_1.mp4", "clip_07_2.png", "clip_07_2.mp4", "draft_video.mp4"} {
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
	}
	for name, want := range map[string]bool{
		"clip_04_1.mp4":   true,  // made from clip_04_1.jpg
		"clip_07_2.mp4":   true,  // made from clip_07_2.png
		"clip_02_1.mp4":   false, // downloaded stock video, no picture beside it
		"draft_video.mp4": false,
	} {
		if got := isConvertedImageClip(dir, name); got != want {
			t.Errorf("isConvertedImageClip(%q) = %v, want %v", name, got, want)
		}
	}
}
