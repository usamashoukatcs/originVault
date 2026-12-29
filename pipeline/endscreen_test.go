package pipeline

import (
	"math"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExtendWithStill(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	path := filepath.Join(t.TempDir(), "clip.mp4")
	out, err := exec.Command("ffmpeg", "-y", "-hide_banner", "-f", "lavfi", "-i", "testsrc=s=320x240:r=30:d=4",
		"-f", "lavfi", "-i", "sine=frequency=330:duration=4",
		"-shortest", "-c:v", "libx264", "-c:a", "aac", path).CombinedOutput()
	if err != nil {
		t.Fatalf("make clip: %v\n%s", err, out)
	}
	if err := ExtendWithStill(path, 3); err != nil {
		t.Fatal(err)
	}
	dur, err := MediaDuration(path)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(dur-7) > 0.15 {
		t.Errorf("duration %.2f, want about 7", dur)
	}
	_, silence, err := ScanVideo(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(silence) != 1 || math.Abs(silence[0].Start-4) > 0.2 {
		t.Errorf("silence = %+v, want one span from about 4s", silence)
	}
	if v, err := streamDuration(path, "v:0"); err != nil || math.Abs(v-7) > 0.15 {
		t.Errorf("picture track %.2f (%v), want about 7", v, err)
	}

	// A picture track that ends before the sound is padded to the new end too.
	short := filepath.Join(t.TempDir(), "short.mp4")
	out, err = exec.Command("ffmpeg", "-y", "-hide_banner", "-f", "lavfi", "-i", "testsrc=s=320x240:r=30:d=2",
		"-f", "lavfi", "-i", "sine=frequency=330:duration=5", "-c:v", "libx264", "-c:a", "aac", short).CombinedOutput()
	if err != nil {
		t.Fatalf("make short clip: %v\n%s", err, out)
	}
	if err := ExtendWithStill(short, 2); err != nil {
		t.Fatal(err)
	}
	v, _ := streamDuration(short, "v:0")
	a, _ := streamDuration(short, "a:0")
	if math.Abs(v-7) > 0.15 || math.Abs(a-7) > 0.15 {
		t.Errorf("picture %.2f, sound %.2f, want both about 7", v, a)
	}
	if err := ExtendWithStill(path, 0); err == nil {
		t.Error("0 extra seconds accepted")
	}
}
