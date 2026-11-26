package pipeline

import (
	"strings"
	"testing"
)

// fakeTimestamps speaks every word of the script at 0.5s per word.
func fakeTimestamps(script string) []WordTimestamp {
	var out []WordTimestamp
	for i, w := range strings.Fields(script) {
		out = append(out, WordTimestamp{Word: w, Start: float64(i) * 0.5, End: float64(i)*0.5 + 0.4})
	}
	return out
}

func TestSplitChapterSections(t *testing.T) {
	para := func(first string) string {
		return first + " " + strings.Repeat("filler words here and there ", 10)
	}
	script := strings.Join([]string{para("Opening hook"), para("Early years"), para("The launch"), para("The collapse")}, "\n\n")
	words := fakeTimestamps(script)

	secs := SplitChapterSections(script, words, 4)
	if len(secs) != 4 {
		t.Fatalf("got %d sections, want 4", len(secs))
	}
	if secs[0].Start != 0 {
		t.Errorf("first section starts at %v, want 0", secs[0].Start)
	}
	// each paragraph is 52 words, so section i starts at word 52*i
	for i, s := range secs {
		if want := float64(52*i) * 0.5; s.Start != want {
			t.Errorf("section %d starts at %v, want %v", i, s.Start, want)
		}
	}
	if !strings.HasPrefix(secs[2].Text, "The launch") {
		t.Errorf("section 3 text = %q", secs[2].Text[:20])
	}
}

func TestSplitChapterSectionsMergesShort(t *testing.T) {
	script := "Short one.\n\nAlso short.\n\n" + strings.Repeat("long paragraph words ", 30)
	secs := SplitChapterSections(script, fakeTimestamps(script), 3)
	for i := 1; i < len(secs); i++ {
		if secs[i].Start-secs[i-1].Start < chapterMinGap {
			t.Errorf("sections %d and %d are only %vs apart", i-1, i, secs[i].Start-secs[i-1].Start)
		}
	}
}

func TestFormatChapters(t *testing.T) {
	got := FormatChapters([]Chapter{{0, "The Hook"}, {65.7, "Rise"}, {3725, "End"}})
	want := "0:00 The Hook\n1:05 Rise\n1:02:05 End"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
