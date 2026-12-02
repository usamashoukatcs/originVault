package pipeline

import (
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFrameAlignDurations(t *testing.T) {
	in := []float64{10.95, 12.04, 6.81, 0.01, 15.82}
	out := frameAlignDurations(in, 30)
	sumIn, sumOut := 0.0, 0.0
	for i := range in {
		sumIn += in[i]
		sumOut += out[i]
		if f := out[i] * 30; math.Abs(f-math.Round(f)) > 1e-9 {
			t.Errorf("clip %d is %.4fs, not a whole number of frames", i, out[i])
		}
		// boundaries stay within half a frame of the real ones, except right
		// after a clip that had to be given its one-frame minimum
		limit := 0.5/30 + 1e-9
		if i == 3 {
			limit = 1.0/30 + 1e-9
		}
		if math.Abs(sumOut-sumIn) > limit {
			t.Errorf("boundary %d drifted by %.3fs", i, sumOut-sumIn)
		}
	}
	if out[3] < 1.0/30-1e-9 {
		t.Errorf("tiny clip got %.4fs, want at least one frame", out[3])
	}
}

func TestClipsThatFit(t *testing.T) {
	for _, c := range []struct {
		n    int
		d    float64
		want int
	}{{3, 10, 3}, {3, 1.2, 2}, {3, 0.3, 1}, {1, 0.1, 1}} {
		if got := clipsThatFit(c.n, c.d, 0.5); got != c.want {
			t.Errorf("clipsThatFit(%d, %.1f) = %d, want %d", c.n, c.d, got, c.want)
		}
	}
}

// End to end: a stock video shorter than its cue must not pull the later
// pictures forward. Before the fix the picture track came out short.
func TestAssembleVideoKeepsPicturesInSync(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		if out, err := exec.Command("ffmpeg", append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("ffmpeg %v: %v\n%s", args, err, out)
		}
	}
	audio := filepath.Join(dir, "voice.mp3")
	run("-f", "lavfi", "-i", "anullsrc=r=44100:cl=mono", "-t", "12", audio)
	short := filepath.Join(dir, "short.mp4") // 2s clip for a 5s cue
	run("-f", "lavfi", "-i", "color=c=red:size=640x360:rate=30:duration=2", "-c:v", "libx264", "-preset", "ultrafast", short)
	long := filepath.Join(dir, "long.mp4")
	run("-f", "lavfi", "-i", "color=c=blue:size=640x360:rate=30:duration=30", "-c:v", "libx264", "-preset", "ultrafast", long)

	words := []WordTimestamp{
		{Word: "the", Start: 0.4, End: 0.6}, {Word: "red", Start: 0.6, End: 0.9}, {Word: "part", Start: 0.9, End: 1.2},
		{Word: "then", Start: 5, End: 5.3}, {Word: "blue", Start: 5.3, End: 5.6}, {Word: "part", Start: 5.6, End: 6},
		{Word: "and", Start: 8.3, End: 8.5}, {Word: "both", Start: 8.5, End: 8.8}, {Word: "together", Start: 8.8, End: 9.4},
	}
	cues := []ClipCue{{Phrase: "the red part"}, {Phrase: "then blue part"}, {Phrase: "and both together"}}
	groups := [][]string{{short}, {long}, {short, long}}
	outPath := filepath.Join(dir, "out.mp4")
	if err := AssembleVideo("t", &VoiceoverResult{AudioPath: audio, WordTimestamps: words}, "", cues, groups, outPath); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=duration", "-of", "csv=p=0", outPath)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var vd float64
	if _, err := fmtSscan(string(out), &vd); err != nil {
		t.Fatalf("parse %q: %v", out, err)
	}
	if math.Abs(vd-12) > 0.1 {
		t.Fatalf("picture track is %.2fs, narration is 12s", vd)
	}
}

func fmtSscan(s string, v *float64) (int, error) { return fmt.Sscan(s, v) }
