package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Chapter is one YouTube chapter marker.
type Chapter struct {
	Start float64 `json:"start"` // seconds into the video
	Title string  `json:"title"`
}

const (
	chapterMinGap   = 10.0 // YouTube requires chapters to be at least 10s long
	chapterSearchWn = 60   // words either side of the estimated position to search
	chapterMatchLen = 4    // words of a section's opening used to find it in the audio
)

// ChapterSection is a block of script paragraphs that becomes one chapter.
type ChapterSection struct {
	Text  string
	Start float64
}

// SplitChapterSections groups the script's paragraphs into about n sections of
// similar length and finds where each section starts in the voiceover, using
// the word timestamps. The first section always starts at 0. Sections that
// would start less than chapterMinGap after the previous one are merged into it.
func SplitChapterSections(script string, words []WordTimestamp, n int) []ChapterSection {
	var paras []string
	for _, p := range strings.Split(strings.ReplaceAll(script, "\r\n", "\n"), "\n") {
		if p = strings.TrimSpace(p); p != "" {
			paras = append(paras, p)
		}
	}
	if len(paras) == 0 || n < 1 {
		return nil
	}

	total := 0
	for _, p := range paras {
		total += len(normWords(p))
	}
	target := total / n
	if target < 1 {
		target = 1
	}

	// Group paragraphs, remembering the script word offset of each group.
	type group struct {
		paras  []string
		offset int
	}
	var groups []group
	cur := group{}
	count, offset := 0, 0
	for _, p := range paras {
		if len(cur.paras) > 0 && count >= target && len(groups) < n-1 {
			groups = append(groups, cur)
			cur = group{offset: offset}
			count = 0
		}
		cur.paras = append(cur.paras, p)
		w := len(normWords(p))
		count += w
		offset += w
	}
	groups = append(groups, cur)

	spoken := make([]string, len(words))
	for i, w := range words {
		if nw := normWords(w.Word); len(nw) > 0 {
			spoken[i] = strings.Join(nw, "")
		}
	}

	var out []ChapterSection
	for i, g := range groups {
		start := 0.0
		if i > 0 && len(words) > 0 {
			start = locateSection(normWords(g.paras[0]), spoken, words, g.offset*len(words)/max(total, 1))
		}
		text := strings.Join(g.paras, "\n\n")
		if len(out) > 0 && start-out[len(out)-1].Start < chapterMinGap {
			out[len(out)-1].Text += "\n\n" + text
			continue
		}
		out = append(out, ChapterSection{Text: text, Start: start})
	}
	if len(out) > 0 && len(words) > 0 {
		// The last chapter must also be at least chapterMinGap long.
		end := words[len(words)-1].End
		for len(out) > 1 && end-out[len(out)-1].Start < chapterMinGap {
			last := out[len(out)-1]
			out = out[:len(out)-1]
			out[len(out)-1].Text += "\n\n" + last.Text
		}
	}
	return out
}

// locateSection finds the timestamp where the section's opening words are
// spoken, searching around the estimated word index. If no match is found it
// falls back to the estimate.
func locateSection(opening, spoken []string, words []WordTimestamp, est int) float64 {
	if len(opening) > chapterMatchLen {
		opening = opening[:chapterMatchLen]
	}
	best, bestDist := -1, 0
	lo, hi := max(est-chapterSearchWn, 0), min(est+chapterSearchWn, len(spoken)-len(opening))
	for i := lo; i <= hi; i++ {
		ok := true
		for k, w := range opening {
			if spoken[i+k] != w {
				ok = false
				break
			}
		}
		if ok {
			d := i - est
			if d < 0 {
				d = -d
			}
			if best < 0 || d < bestDist {
				best, bestDist = i, d
			}
		}
	}
	if best < 0 {
		best = min(max(est, 0), len(words)-1)
	}
	return words[best].Start
}

// FormatChapters renders chapters as YouTube description lines, e.g. "1:05 The Launch".
func FormatChapters(chapters []Chapter) string {
	var sb strings.Builder
	for _, c := range chapters {
		fmt.Fprintf(&sb, "%s %s\n", formatChapterTime(c.Start), c.Title)
	}
	return strings.TrimRight(sb.String(), "\n")
}

func formatChapterTime(seconds float64) string {
	s := int(seconds)
	if s < 0 {
		s = 0
	}
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s%3600/60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// GenerateChapterTitles asks Claude for a short title for each section.
func GenerateChapterTitles(apiKey, videoTitle string, sections []ChapterSection) ([]string, error) {
	var sb strings.Builder
	for i, s := range sections {
		text := s.Text
		if len(text) > 1200 {
			text = text[:1200] + "..."
		}
		fmt.Fprintf(&sb, "=== SECTION %d ===\n%s\n\n", i+1, text)
	}

	prompt := fmt.Sprintf(`You are writing YouTube chapter titles for the video "%s".

Below are the %d sections of the narration, in order. Write one chapter title per section.

Rules:
- 2 to 6 words each, Title Case, no numbering, no emojis, no trailing punctuation
- Section 1 is the intro: name it after the hook, not "Intro"
- Make each title specific to what happens in that section, and make viewers curious to jump there
- Do not spoil the ending in the titles of early sections

%s
Return ONLY a JSON array of %d strings, nothing else.`, videoTitle, len(sections), sb.String(), len(sections))

	reqBody := claudeRequest{
		Model:     "claude-sonnet-4-6",
		MaxTokens: 600,
		Messages:  []claudeMessage{{Role: "user", Content: prompt}},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal failed: %w", err)
	}
	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("request create failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("Claude API call failed: %w", err)
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Claude API error %d: %s", resp.StatusCode, string(respBytes))
	}
	var claudeResp claudeResponse
	if err := json.Unmarshal(respBytes, &claudeResp); err != nil || len(claudeResp.Content) == 0 {
		return nil, fmt.Errorf("failed to parse Claude response")
	}

	raw := strings.TrimSpace(claudeResp.Content[0].Text)
	if i, j := strings.Index(raw, "["), strings.LastIndex(raw, "]"); i >= 0 && j > i {
		raw = raw[i : j+1]
	}
	var titles []string
	if err := json.Unmarshal([]byte(raw), &titles); err != nil {
		return nil, fmt.Errorf("failed to parse chapter titles: %w\nRaw: %s", err, raw)
	}
	if len(titles) != len(sections) {
		return nil, fmt.Errorf("expected %d chapter titles, got %d", len(sections), len(titles))
	}
	for i := range titles {
		titles[i] = strings.TrimSpace(titles[i])
	}
	return titles, nil
}
