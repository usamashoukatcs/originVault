package pipeline

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParseLoudnorm(t *testing.T) {
	out := `[Parsed_loudnorm_0 @ 0x1]
{
	"input_i" : "-25.72",
	"input_tp" : "-4.98",
	"input_lra" : "6.10",
	"input_thresh" : "-36.30",
	"output_i" : "-16.17",
	"normalization_type" : "dynamic",
	"target_offset" : "2.17"
}`
	l, err := parseLoudnorm(out)
	if err != nil {
		t.Fatal(err)
	}
	if l.Integrated != -25.72 || l.TruePeak != -4.98 || l.Range != 6.1 || l.threshold != -36.3 || l.offset != 2.17 {
		t.Errorf("parsed %+v", l)
	}
	if LoudnessOK(l) {
		t.Error("-25.7 LUFS reported as ok")
	}
	if !LoudnessOK(Loudness{Integrated: -14.4, TruePeak: -1.6}) {
		t.Error("-14.4 LUFS reported as not ok")
	}
	if LoudnessOK(Loudness{Integrated: -14, TruePeak: 0.3}) {
		t.Error("clipping peak reported as ok")
	}
	silent := `{ "input_i" : "-inf", "input_tp" : "-inf", "input_lra" : "0.00", "input_thresh" : "-70.00", "target_offset" : "inf" }`
	if _, err := parseLoudnorm(silent); err == nil {
		t.Error("silent audio parsed without error")
	}
	if _, err := parseLoudnorm("no json here"); err == nil {
		t.Error("missing reading parsed without error")
	}
}

func TestNormalizeLoudness(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	path := filepath.Join(t.TempDir(), "quiet.mp4")
	out, err := exec.Command("ffmpeg", "-y", "-hide_banner", "-f", "lavfi", "-i", "color=c=black:s=320x240:d=12",
		"-f", "lavfi", "-i", "sine=frequency=330:duration=12,volume=0.02",
		"-shortest", "-c:v", "libx264", "-c:a", "aac", path).CombinedOutput()
	if err != nil {
		t.Fatalf("make clip: %v\n%s", err, out)
	}
	before, err := MeasureLoudness(path)
	if err != nil {
		t.Fatal(err)
	}
	if LoudnessOK(before) {
		t.Fatalf("test clip already level: %+v", before)
	}
	after, err := NormalizeLoudness(path)
	if err != nil {
		t.Fatal(err)
	}
	if !LoudnessOK(after) {
		t.Errorf("after levelling %+v (before %+v)", after, before)
	}
	dur, err := MediaDuration(path)
	if err != nil || dur < 11.5 || dur > 12.5 {
		t.Errorf("duration after levelling = %v, %v", dur, err)
	}
	again, err := NormalizeLoudness(path)
	if err != nil || again.Integrated != after.Integrated {
		t.Errorf("second pass changed the video: %+v, %v", again, err)
	}
}
