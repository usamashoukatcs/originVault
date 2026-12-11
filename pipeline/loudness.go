package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

const (
	LoudnessTarget    = -14.0
	LoudnessPeak      = -1.5
	loudnessRange     = 11.0
	LoudnessTolerance = 1.0
)

type Loudness struct {
	Integrated float64 `json:"integrated"`
	TruePeak   float64 `json:"true_peak"`
	Range      float64 `json:"range"`
	threshold  float64
	offset     float64
}

var loudnormBlock = regexp.MustCompile(`(?s)\{[^{}]*"input_i"[^{}]*\}`)

func loudnormFilter(target float64) string {
	return fmt.Sprintf("loudnorm=I=%.1f:TP=%.1f:LRA=%.1f", target, LoudnessPeak, loudnessRange)
}

func parseLoudnorm(out string) (Loudness, error) {
	blocks := loudnormBlock.FindAllString(out, -1)
	if len(blocks) == 0 {
		return Loudness{}, fmt.Errorf("no loudness reading in ffmpeg output")
	}
	var raw map[string]string
	if err := json.Unmarshal([]byte(blocks[len(blocks)-1]), &raw); err != nil {
		return Loudness{}, fmt.Errorf("read loudness: %w", err)
	}
	num := func(key string) (float64, error) {
		v, err := strconv.ParseFloat(raw[key], 64)
		if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
			return 0, fmt.Errorf("the audio is silent or unreadable (%s=%q)", key, raw[key])
		}
		return v, nil
	}
	var l Loudness
	var err error
	if l.Integrated, err = num("input_i"); err != nil {
		return Loudness{}, err
	}
	if l.TruePeak, err = num("input_tp"); err != nil {
		return Loudness{}, err
	}
	if l.Range, err = num("input_lra"); err != nil {
		return Loudness{}, err
	}
	if l.threshold, err = num("input_thresh"); err != nil {
		return Loudness{}, err
	}
	if l.offset, err = num("target_offset"); err != nil {
		return Loudness{}, err
	}
	return l, nil
}

func MeasureLoudness(path string) (Loudness, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-nostats", "-i", path,
		"-vn", "-af", loudnormFilter(LoudnessTarget)+":print_format=json", "-f", "null", "-").CombinedOutput()
	if err != nil {
		return Loudness{}, fmt.Errorf("measure loudness: %w\n%s", err, tail(string(out), 400))
	}
	return parseLoudnorm(string(out))
}

func LoudnessOK(l Loudness) bool {
	return math.Abs(l.Integrated-LoudnessTarget) <= LoudnessTolerance && l.TruePeak <= LoudnessPeak+0.5
}

func levelAudio(src, dst string, measured Loudness, target float64) (Loudness, error) {
	filter := fmt.Sprintf("%s:measured_I=%.2f:measured_TP=%.2f:measured_LRA=%.2f:measured_thresh=%.2f:offset=%.2f:linear=true",
		loudnormFilter(target), measured.Integrated, measured.TruePeak, measured.Range, measured.threshold, measured.offset)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffmpeg", "-y", "-hide_banner", "-nostats", "-i", src,
		"-map", "0:v?", "-map", "0:a", "-c:v", "copy", "-af", filter,
		"-c:a", "aac", "-b:a", "192k", "-ar", "48000", "-movflags", "+faststart", dst).CombinedOutput()
	if err != nil {
		return Loudness{}, fmt.Errorf("level audio: %w\n%s", err, tail(string(out), 400))
	}
	return MeasureLoudness(dst)
}

func NormalizeLoudness(path string) (Loudness, error) {
	before, err := MeasureLoudness(path)
	if err != nil {
		return Loudness{}, err
	}
	if LoudnessOK(before) {
		return before, nil
	}
	tmp := path + ".level.mp4"
	target := LoudnessTarget
	var after Loudness
	for range 2 {
		after, err = levelAudio(path, tmp, before, target)
		if err != nil {
			_ = os.Remove(tmp)
			return Loudness{}, err
		}
		if LoudnessOK(after) {
			break
		}
		target = math.Max(LoudnessTarget-3, math.Min(LoudnessTarget+3, target+LoudnessTarget-after.Integrated))
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return Loudness{}, fmt.Errorf("replace video: %w", err)
	}
	return after, nil
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
