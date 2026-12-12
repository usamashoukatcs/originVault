package pipeline

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

const (
	BlackMinSeconds   = 0.5
	SilenceMinSeconds = 2.5
)

type Span struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

var (
	blackLine        = regexp.MustCompile(`black_start:\s*([\d.]+)\s+black_end:\s*([\d.]+)`)
	silenceStartLine = regexp.MustCompile(`silence_start:\s*(-?[\d.]+)`)
	silenceEndLine   = regexp.MustCompile(`silence_end:\s*([\d.]+)`)
)

func parseScan(out string, total float64) (black, silence []Span) {
	black, silence = []Span{}, []Span{}
	for _, m := range blackLine.FindAllStringSubmatch(out, -1) {
		s, err1 := strconv.ParseFloat(m[1], 64)
		e, err2 := strconv.ParseFloat(m[2], 64)
		if err1 == nil && err2 == nil && e-s >= BlackMinSeconds {
			black = append(black, Span{Start: s, End: e})
		}
	}
	starts := silenceStartLine.FindAllStringSubmatchIndex(out, -1)
	for i, idx := range starts {
		s, err := strconv.ParseFloat(out[idx[2]:idx[3]], 64)
		if err != nil {
			continue
		}
		s = max(s, 0)
		e := total
		limit := len(out)
		if i+1 < len(starts) {
			limit = starts[i+1][0]
		}
		if m := silenceEndLine.FindStringSubmatch(out[idx[1]:limit]); m != nil {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				e = v
			}
		}
		if e-s >= SilenceMinSeconds {
			silence = append(silence, Span{Start: s, End: e})
		}
	}
	return black, silence
}

func ScanVideo(path string) (black, silence []Span, err error) {
	total, err := MediaDuration(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read video length: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-nostats", "-i", path,
		"-vf", fmt.Sprintf("scale=320:-2,blackdetect=d=%.1f:pix_th=0.10", BlackMinSeconds),
		"-af", fmt.Sprintf("silencedetect=n=-45dB:d=%.1f", SilenceMinSeconds),
		"-f", "null", "-").CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("scan video: %w\n%s", err, tail(string(out), 400))
	}
	black, silence = parseScan(string(out), total)
	return black, silence, nil
}
