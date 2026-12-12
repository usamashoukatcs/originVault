package pipeline

import (
	"math"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParseScan(t *testing.T) {
	out := `[silencedetect @ 0x1] silence_start: -0.01
[silencedetect @ 0x1] silence_end: 3.2 | silence_duration: 3.21
[blackdetect @ 0x2] black_start:37.6667 black_end:41.7 black_duration:4.03333
[blackdetect @ 0x2] black_start:50 black_end:50.2 black_duration:0.2
[silencedetect @ 0x1] silence_start: 21.07
[silencedetect @ 0x1] silence_end: 22.9 | silence_duration: 1.83
[silencedetect @ 0x1] silence_start: 100.5`
	black, silence := parseScan(out, 104)
	if len(black) != 1 || black[0] != (Span{37.6667, 41.7}) {
		t.Errorf("black = %+v", black)
	}
	if len(silence) != 2 || silence[0] != (Span{0, 3.2}) || silence[1] != (Span{100.5, 104}) {
		t.Errorf("silence = %+v", silence)
	}
	if b, s := parseScan("nothing", 10); b == nil || s == nil || len(b)+len(s) != 0 {
		t.Errorf("empty scan = %v %v", b, s)
	}
}

func TestScanVideo(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	path := filepath.Join(t.TempDir(), "gaps.mp4")
	out, err := exec.Command("ffmpeg", "-y", "-hide_banner",
		"-f", "lavfi", "-i", "testsrc=s=320x240:d=12:r=25",
		"-f", "lavfi", "-i", "sine=frequency=300:duration=12",
		"-vf", "drawbox=t=fill:c=black:enable='between(t,4,6.5)'",
		"-af", "volume=enable='between(t,8,11)':volume=0",
		"-c:v", "libx264", "-c:a", "aac", path).CombinedOutput()
	if err != nil {
		t.Fatalf("make clip: %v\n%s", err, out)
	}
	black, silence, err := ScanVideo(path)
	if err != nil {
		t.Fatal(err)
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.3 }
	if len(black) != 1 || !near(black[0].Start, 4) || !near(black[0].End, 6.5) {
		t.Errorf("black = %+v", black)
	}
	if len(silence) != 1 || !near(silence[0].Start, 8) || !near(silence[0].End, 11) {
		t.Errorf("silence = %+v", silence)
	}
}
