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

// BuildSRT groups word timestamps into readable subtitle cues and renders them
// as an SRT document. A cue is closed at sentence-ending punctuation, when it
// would exceed captionMaxChars or captionMaxDur, or when there is a pause
// longer than captionMaxGap between words.
func BuildSRT(words []WordTimestamp) string {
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
			if length > captionMaxChars || w.End-cur.start > captionMaxDur || w.Start-cur.end > captionMaxGap {
				flush()
			}
		}
		if cur == nil {
			cur = &cue{start: w.Start}
		}
		cur.text = append(cur.text, word)
		cur.end = w.End
		if strings.ContainsAny(word[len(word)-1:], ".!?") {
			flush()
		}
	}
	flush()

	var sb strings.Builder
	for i, c := range cues {
		end := c.end
		if i+1 < len(cues) && end > cues[i+1].start {
			end = cues[i+1].start
		}
		fmt.Fprintf(&sb, "%d\n%s --> %s\n%s\n\n", i+1, formatSRTTime(c.start), formatSRTTime(end), strings.Join(c.text, " "))
	}
	return sb.String()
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
