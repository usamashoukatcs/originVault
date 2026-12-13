package pipeline

import (
	"fmt"
	"strings"
)

const (
	captionMaxChars = 42
	captionMaxDur   = 5.0
	captionMaxGap   = 0.8
)

// CaptionCue is one subtitle line: its words and when it is on screen.
type CaptionCue struct {
	Start, End float64
	Text       string
}

// BuildSRT groups word timestamps into readable subtitle cues and renders them
// as an SRT document. A cue is closed at sentence-ending punctuation, when it
// would exceed captionMaxChars or captionMaxDur, or when there is a pause
// longer than captionMaxGap between words.
func BuildSRT(words []WordTimestamp) string {
	var sb strings.Builder
	for i, c := range GroupCaptions(words, captionMaxChars, captionMaxDur) {
		fmt.Fprintf(&sb, "%d\n%s --> %s\n%s\n\n", i+1, formatSRTTime(c.Start), formatSRTTime(c.End), c.Text)
	}
	return sb.String()
}

// GroupCaptions splits words into cues of at most maxChars characters and
// maxDur seconds, closing a cue at sentence ends and pauses. A cue never runs
// into the next one.
func GroupCaptions(words []WordTimestamp, maxChars int, maxDur float64) []CaptionCue {
	type cue struct {
		start, end float64
		text       []string
	}

	var cues []cue
	var cur *cue
	flush := func() {
		if cur != nil && len(cur.text) > 0 {
			cues = append(cues, *cur)
		}
		cur = nil
	}

	for _, w := range words {
		word := strings.TrimSpace(w.Word)
		if word == "" {
			continue
		}
		if cur != nil {
			length := len(strings.Join(cur.text, " ")) + 1 + len(word)
			if length > maxChars || w.End-cur.start > maxDur || w.Start-cur.end > captionMaxGap {
				flush()
			}
		}
		if cur == nil {
			cur = &cue{start: w.Start}
		}
		cur.text = append(cur.text, word)
		cur.end = w.End
		if endsSentence(word) {
			flush()
		}
	}
	flush()

	out := make([]CaptionCue, len(cues))
	for i, c := range cues {
		end := c.end
		if i+1 < len(cues) && end > cues[i+1].start {
			end = cues[i+1].start
		}
		out[i] = CaptionCue{Start: c.start, End: end, Text: strings.Join(c.text, " ")}
	}
	return out
}

func endsSentence(word string) bool {
	word = strings.TrimRight(word, "\"')”’")
	return word != "" && strings.ContainsAny(word[len(word)-1:], ".!?")
}

func formatSRTTime(seconds float64) string {
	if seconds < 0 {
		seconds = 0
	}
	ms := int64(seconds*1000 + 0.5)
	h := ms / 3600000
	m := (ms % 3600000) / 60000
	s := (ms % 60000) / 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms%1000)
}
