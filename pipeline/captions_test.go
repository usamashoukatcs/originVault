package pipeline

import "testing"

func TestBuildSRT(t *testing.T) {
	words := []WordTimestamp{
		{"In", 0.0, 0.2}, {"1975,", 0.2, 0.8}, {"two", 0.9, 1.1}, {"friends", 1.1, 1.5}, {"started.", 1.5, 2.0},
		{"Nobody", 3.5, 3.9}, {"believed", 3.9, 4.3}, {"them", 4.3, 4.6},
	}
	want := "1\n00:00:00,000 --> 00:00:02,000\nIn 1975, two friends started.\n\n" +
		"2\n00:00:03,500 --> 00:00:04,600\nNobody believed them\n\n"
	if got := BuildSRT(words); got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestBuildSRTSplitsLongCues(t *testing.T) {
	var words []WordTimestamp
	for i := 0; i < 20; i++ {
		words = append(words, WordTimestamp{"word", float64(i) * 0.3, float64(i)*0.3 + 0.25})
	}
	srt := BuildSRT(words)
	if n := countCues(srt); n < 3 {
		t.Fatalf("expected long run to be split into several cues, got %d:\n%s", n, srt)
	}
}

func TestFormatSRTTime(t *testing.T) {
	if got := formatSRTTime(3725.0456); got != "01:02:05,046" {
		t.Fatalf("got %s", got)
	}
}

func countCues(srt string) int {
	n := 0
	for i := 0; i+5 <= len(srt); i++ {
		if srt[i:i+5] == " --> " {
			n++
		}
	}
	return n
}
