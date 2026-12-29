package pipeline

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// ExtendWithStill holds the video's last frame, with silence, for extra
// seconds at the end, so YouTube's end screen can sit over it instead of
// covering the story. The file is replaced in place.
func ExtendWithStill(path string, extra float64) error {
	if extra <= 0 || extra > 60 {
		return fmt.Errorf("extra seconds must be between 0 and 60, got %.1f", extra)
	}
	dur, err := videoDuration(path)
	if err != nil {
		return fmt.Errorf("read video length: %w", err)
	}
	// Pad the picture up to the new end even when its track is shorter than
	// the sound, as in videos assembled before the sync fix.
	picture := dur
	if v, err := streamDuration(path, "v:0"); err == nil && v > 0 {
		picture = v
	}
	pad := strconv.FormatFloat(dur+extra-picture+1, 'f', 2, 64)
	whole := strconv.FormatFloat(dur+extra, 'f', 2, 64)
	tmp := path + ".endscreen.mp4"
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffmpeg", "-y", "-hide_banner", "-nostats", "-loglevel", "error", "-i", path,
		"-map", "0:v", "-map", "0:a",
		"-vf", "tpad=stop_mode=clone:stop_duration="+pad,
		"-af", "apad=whole_dur="+whole,
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "18", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k", "-t", whole, "-movflags", "+faststart", tmp).CombinedOutput()
	if err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("extend video: %w\n%s", err, tail(string(out), 400))
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace video: %w", err)
	}
	return nil
}

func streamDuration(path, stream string) (float64, error) {
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", stream,
		"-show_entries", "stream=duration", "-of", "default=noprint_wrappers=1:nokey=1", path).Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}
