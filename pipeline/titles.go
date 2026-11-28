package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"
)

// TitleVariant is an alternative video title and the angle it takes.
type TitleVariant struct {
	Title string `json:"title"`
	Angle string `json:"angle"`
}

const titleMaxChars = 100

// GenerateTitleVariants asks Claude for alternative titles that each pull a
// different curiosity lever, for YouTube's title A/B test.
func GenerateTitleVariants(apiKey, niche, currentTitle, summary, script string) ([]TitleVariant, error) {
	words := strings.Fields(script)
	if len(words) > 1500 {
		words = words[:1500]
	}

	prompt := fmt.Sprintf(`You write titles for the YouTube channel OriginVault (niche: %s).

Current title: %s
Summary: %s

Script (start):
"""
%s
"""

Write 6 alternative titles to A/B test against the current one. Each must use a DIFFERENT angle, for example:
- mystery / open question ("Why Nobody Talks About...")
- the number or stat that shocks
- the person behind it
- the twist or reversal
- the stakes ("The Mistake That Cost...")
- the comparison to something famous

Rules:
- 40 to 70 characters (never over %d)
- Every claim must be true according to the script; do not invent numbers
- Title Case, no clickbait in ALL CAPS beyond one word, no emojis, no hashtags
- Do not repeat the current title's wording

Return ONLY a JSON array: [{"title": "...", "angle": "2-4 word angle name"}]`,
		niche, currentTitle, summary, strings.Join(words, " "), titleMaxChars)

	raw, err := askClaude(apiKey, prompt, 800)
	if err != nil {
		return nil, err
	}
	if i, j := strings.Index(raw, "["), strings.LastIndex(raw, "]"); i >= 0 && j > i {
		raw = raw[i : j+1]
	}
	var variants []TitleVariant
	if err := json.Unmarshal([]byte(raw), &variants); err != nil {
		return nil, fmt.Errorf("failed to parse title variants: %w\nRaw: %s", err, raw)
	}
	return cleanTitleVariants(variants, currentTitle), nil
}

// cleanTitleVariants trims titles and drops empty, over-long, duplicate or
// unchanged ones.
func cleanTitleVariants(in []TitleVariant, currentTitle string) []TitleVariant {
	seen := map[string]bool{strings.ToLower(strings.TrimSpace(currentTitle)): true}
	var out []TitleVariant
	for _, v := range in {
		v.Title = strings.TrimSpace(strings.Trim(strings.TrimSpace(v.Title), `"`))
		v.Angle = strings.TrimSpace(v.Angle)
		key := strings.ToLower(v.Title)
		if v.Title == "" || len([]rune(v.Title)) > titleMaxChars || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
	}
	return out
}
