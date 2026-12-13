package pipeline

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func sentenceWords() []WordTimestamp {
	text := "The first part was easy. Then came the hard part nobody saw coming. He sold everything he owned. It still was not enough."
	var words []WordTimestamp
	t := 0.0
	for _, w := range strings.Fields(text) {
		words = append(words, WordTimestamp{Word: w, Start: t, End: t + 0.4})
		t += 0.5
		if endsSentence(w) {
			t += 0.3
		}
	}
	return words
}

func TestSnapToSentences(t *testing.T) {
	words := sentenceWords()
	start, end := SnapToSentences(words, 3.9, 9.3, 60)
	if start != words[5].Start {
		t.Fatalf("start %.2f, want start of 'Then' %.2f", start, words[5].Start)
	}
	if end != words[17].End {
		t.Fatalf("end %.2f, want end of 'owned.' %.2f", end, words[17].End)
	}

	_, end = SnapToSentences(words, 0, 30, 6)
	if end > words[0].Start+6 {
		t.Fatalf("end %.2f is past the 6s limit", end)
	}

	s, e := SnapToSentences(nil, 2, 8, 60)
	if s != 2 || e != 8 {
		t.Fatalf("without words the times must stay, got %.2f-%.2f", s, e)
	}
}

func TestSnapToPauses(t *testing.T) {
	words := []WordTimestamp{
		{"held", 0, 0.4}, {"patents", 0.5, 1}, {"So", 2.2, 2.4}, {"when", 2.5, 2.7}, {"someone", 2.8, 3.2},
		{"like", 3.3, 3.5}, {"that", 3.6, 3.8}, {"talks", 3.9, 4.3}, {"you", 4.4, 4.6}, {"listen", 4.7, 7.5},
		{"The", 8.5, 8.7}, {"machine", 8.8, 9.2},
	}
	start, end := SnapToSentences(words, 3.0, 8.0, 60)
	if start != 2.2 || end != 7.5 {
		t.Fatalf("got %.1f-%.1f, want 2.2-7.5 (pause before 'So' and 'The')", start, end)
	}
	if sentenceBreakAfter(words, 4) {
		t.Fatal("a normal gap between words is not a sentence break")
	}
}

func TestWordsBetween(t *testing.T) {
	words := sentenceWords()
	got := WordsBetween(words, words[5].Start, words[11].End)
	if len(got) != 7 || got[0].Word != "Then" || got[0].Start != 0 {
		t.Fatalf("unexpected words: %+v", got)
	}
}

func TestShortASS(t *testing.T) {
	ass := ShortASS(sentenceWords()[:5], "How {it} began", 4)
	for _, want := range []string{"PlayResY: 1920", "Headline,,0,0,0,,How (it) began", "Dialogue: 1,0:00:00.00,"} {
		if !strings.Contains(ass, want) {
			t.Fatalf("missing %q in:\n%s", want, ass)
		}
	}
	if strings.Contains(ShortASS(nil, "  ", 4), "Headline,,") {
		t.Fatal("blank headline must not be drawn")
	}
}

func TestCutVerticalShort(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src.mp4")
	gen := exec.Command("ffmpeg", "-y", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size=1280x720:rate=30:duration=10",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=10",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", src)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("make source: %v %s", err, out)
	}

	t.Chdir(dir)
	dst := filepath.Join(dir, "clips", "short.mp4")
	ass := ShortASS(WordsBetween(sentenceWords(), 2, 8), "Test headline", 6)
	if err := CutVerticalShort("src.mp4", dst, 2, 8, ass); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height", "-of", "csv=p=0", dst).Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != "1080,1920" {
		t.Fatalf("size %q, want 1080,1920", out)
	}
	d, err := MediaDuration(dst)
	if err != nil || d < 5.8 || d > 6.3 {
		t.Fatalf("duration %.2f (%v), want about 6s", d, err)
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, "clips", "*.ass")); len(matches) != 0 {
		t.Fatalf("caption script left behind: %v", matches)
	}

	if err := CutVerticalShort(src, dst, 2, 4, ""); err == nil {
		t.Fatal("a 2 second Short must be refused")
	}
}
