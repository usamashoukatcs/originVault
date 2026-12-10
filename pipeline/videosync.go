package pipeline

import (
	"fmt"
	"math"
	"os"
	"os/exec"
)

const videoFPS = 30

// frameAlignDurations rounds clip durations to whole frames without letting the
// rounding add up: each clip ends on the frame nearest to where it should end in
// the narration, so clip N always starts within half a frame of its cue.
func frameAlignDurations(durations []float64, fps int) []float64 {
	out := make([]float64, len(durations))
	end, prevFrame := 0.0, 0
	for i, d := range durations {
		end += d
		frame := int(math.Round(end * float64(fps)))
		if frame <= prevFrame {
			frame = prevFrame + 1 // every clip gets at least one frame
		}
		out[i] = float64(frame-prevFrame) / float64(fps)
		prevFrame = frame
	}
	return out
}

// clipsThatFit returns how many of n clips can share d seconds when each needs
// at least minEach seconds on screen (always at least 1).
func clipsThatFit(n int, d, minEach float64) int {
	k := int(d / minEach)
	if k < 1 {
		k = 1
	}
	if k > n {
		k = n
	}
	return k
}

// videoDuration reads a media file's length in seconds.
func videoDuration(path string) (float64, error) {
	return getAudioDuration(path) // ffprobe format=duration works for video too
}

// fitClipDuration makes a clip last exactly want seconds so the pictures stay in
// step with the narration. A clip that came out short (a stock video shorter than
// its cue, a failed join) holds its last frame; one that came out long is cut.
// It returns the length the clip had before fixing.
func fitClipDuration(path string, want float64) (float64, error) {
	got, err := videoDuration(path)
	if err != nil {
		return 0, err
	}
	if math.Abs(got-want) < 0.5/videoFPS {
		return got, nil
	}
	tmp := path + ".fit.mp4"
	args := []string{"-y", "-i", path}
	if got < want {
		args = append(args, "-vf", fmt.Sprintf("tpad=stop_mode=clone:stop_duration=%.3f", want-got+1))
	}
	args = append(args,
		"-t", fmt.Sprintf("%.3f", want),
		"-r", fmt.Sprint(videoFPS),
		"-threads", "2",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-an",
		tmp,
	)
	if out, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
		_ = os.Remove(tmp)
		return got, fmt.Errorf("fit clip to %.2fs: %w\n%s", want, err, out)
	}
	return got, os.Rename(tmp, path)
}

func CueDurations(words []WordTimestamp, cues []ClipCue, total float64) []float64 {
	if len(cues) == 0 || total <= 0 {
		return nil
	}
	return frameAlignDurations(computeClipDurations(&VoiceoverResult{WordTimestamps: words}, cues, len(cues), total), videoFPS)
}

func MediaDuration(path string) (float64, error) {
	return videoDuration(path)
}
