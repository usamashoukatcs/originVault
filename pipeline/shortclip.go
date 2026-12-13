package pipeline

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

const (
	ShortMinSeconds = 5.0
	ShortMaxSeconds = 180.0
	shortWidth      = 1080
	shortHeight     = 1920
	shortCaptionLen = 22
	shortCaptionDur = 2.5
	snapReach       = 6.0
	sentencePause   = 0.45
	longPause       = 1.0
)

// SnapToSentences moves a start and end time onto sentence boundaries so a
// clip neither starts nor stops in the middle of a sentence. A boundary is only
// used when it is within snapReach seconds; otherwise the nearest word edge is
// used. The result never exceeds maxLen seconds.
func SnapToSentences(words []WordTimestamp, start, end, maxLen float64) (float64, float64) {
	if len(words) == 0 || end <= start {
		return start, end
	}

	first := -1
	for i, w := range words {
		if w.End > start {
			first = i
			break
		}
	}
	if first < 0 {
		return start, end
	}
	from := first
	for i := first; i >= 0 && start-words[i].Start <= snapReach; i-- {
		if i == 0 || sentenceBreakAfter(words, i-1) {
			from = i
			break
		}
	}
	newStart := words[from].Start

	limit := newStart + maxLen
	best, bestDist, lastWord := -1, snapReach, -1
	for i := from; i < len(words) && words[i].End <= limit; i++ {
		if words[i].Start < end {
			lastWord = i
		}
		if !sentenceBreakAfter(words, i) || words[i].End-newStart < ShortMinSeconds {
			continue
		}
		if d := math.Abs(words[i].End - end); d <= bestDist {
			best, bestDist = i, d
		}
	}
	to := best
	if to < 0 {
		to = lastWord
	}
	if to < 0 {
		return start, end
	}
	return newStart, words[to].End
}

// sentenceBreakAfter reports whether a sentence ends after words[i]. Word
// timings from transcription carry no punctuation, so a clear pause before a
// capitalised word, or a long pause, also counts.
func sentenceBreakAfter(words []WordTimestamp, i int) bool {
	if endsSentence(words[i].Word) || i+1 >= len(words) {
		return true
	}
	gap := words[i+1].Start - words[i].End
	next := []rune(strings.TrimSpace(words[i+1].Word))
	return gap >= longPause || gap >= sentencePause && len(next) > 0 && unicode.IsUpper(next[0])
}

// WordsBetween returns the words spoken between start and end, shifted so the
// clip starts at zero.
func WordsBetween(words []WordTimestamp, start, end float64) []WordTimestamp {
	var out []WordTimestamp
	for _, w := range words {
		if w.Start < start-0.05 || w.End > end+0.05 {
			continue
		}
		out = append(out, WordTimestamp{Word: w.Word, Start: w.Start - start, End: w.End - start})
	}
	return out
}

// ShortASS renders the captions and an optional headline as an ASS subtitle
// script sized for a 1080x1920 frame. Captions sit just below the centred
// picture, the headline above it.
func ShortASS(words []WordTimestamp, headline string, length float64) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "[Script Info]\nScriptType: v4.00+\nPlayResX: %d\nPlayResY: %d\nWrapStyle: 0\nScaledBorderAndShadow: yes\n\n", shortWidth, shortHeight)
	sb.WriteString("[V4+ Styles]\n")
	sb.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	sb.WriteString("Style: Caption,DejaVu Sans,76,&H00FFFFFF,&H00FFFFFF,&H00000000,&H64000000,-1,0,0,0,100,100,0,0,1,6,2,8,80,80,1330,1\n")
	sb.WriteString("Style: Headline,DejaVu Sans,72,&H0000D7FF,&H0000D7FF,&H00000000,&H64000000,-1,0,0,0,100,100,0,0,1,6,2,2,80,80,1330,1\n\n")
	sb.WriteString("[Events]\nFormat: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
	if h := assText(headline); h != "" {
		fmt.Fprintf(&sb, "Dialogue: 0,%s,%s,Headline,,0,0,0,,%s\n", assTime(0), assTime(length), h)
	}
	for _, c := range GroupCaptions(words, shortCaptionLen, shortCaptionDur) {
		fmt.Fprintf(&sb, "Dialogue: 1,%s,%s,Caption,,0,0,0,,%s\n", assTime(c.Start), assTime(c.End), assText(c.Text))
	}
	return sb.String()
}

func assTime(seconds float64) string {
	if seconds < 0 {
		seconds = 0
	}
	cs := int64(seconds*100 + 0.5)
	return fmt.Sprintf("%d:%02d:%02d.%02d", cs/360000, (cs%360000)/6000, (cs%6000)/100, cs%100)
}

func assText(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.NewReplacer(`\`, `\\`, "{", "(", "}", ")").Replace(s)
}

// CutVerticalShort cuts start..end out of src and renders it as a 1080x1920
// Short: the picture centred over a blurred copy of itself, with burnt-in
// captions and headline from assScript (may be empty). Audio is levelled to
// YouTube's loudness afterwards.
func CutVerticalShort(src, dst string, start, end float64, assScript string) error {
	if end-start < ShortMinSeconds || end-start > ShortMaxSeconds {
		return fmt.Errorf("a Short must be %.0f to %.0f seconds long", ShortMinSeconds, ShortMaxSeconds)
	}
	src, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	filter := fmt.Sprintf("[0:v]split[a][b];"+
		"[a]scale=%[1]d:%[2]d:force_original_aspect_ratio=increase,crop=%[1]d:%[2]d,gblur=sigma=40,eq=brightness=-0.12[bg];"+
		"[b]scale=%[1]d:-2[fg];"+
		"[bg][fg]overlay=(W-w)/2:(H-h)/2,setsar=1", shortWidth, shortHeight)
	if assScript != "" {
		assFile := filepath.Base(dst) + ".ass"
		if err := os.WriteFile(filepath.Join(dir, assFile), []byte(assScript), 0o600); err != nil {
			return err
		}
		defer os.Remove(filepath.Join(dir, assFile))
		filter += ",ass=" + assFile
	}
	filter += "[v]"

	tmp := filepath.Base(dst) + ".part.mp4"
	cmd := exec.Command("ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
		"-ss", fmt.Sprintf("%.3f", start), "-to", fmt.Sprintf("%.3f", end), "-i", src,
		"-filter_complex", filter, "-map", "[v]", "-map", "0:a:0?",
		"-r", "30", "-c:v", "libx264", "-preset", "medium", "-crf", "20", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k", "-ar", "48000",
		"-movflags", "+faststart", tmp)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(filepath.Join(dir, tmp))
		return fmt.Errorf("ffmpeg: %w: %s", err, tail(string(out), 400))
	}
	if err := os.Rename(filepath.Join(dir, tmp), dst); err != nil {
		return err
	}
	if _, err := NormalizeLoudness(dst); err != nil {
		fmt.Printf("    WARNING: could not level Short audio: %v\n", err)
	}
	return nil
}
