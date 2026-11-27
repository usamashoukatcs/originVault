package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"
)

// EngagementPack is the text posted around a video to start conversation.
type EngagementPack struct {
	PinnedComment string   `json:"pinned_comment"`
	CommunityPost string   `json:"community_post"`
	PollQuestion  string   `json:"poll_question"`
	PollOptions   []string `json:"poll_options"`
}

// GenerateEngagement asks Claude for a pinned comment, a Community tab teaser
// and a poll based on the video's script.
func GenerateEngagement(apiKey, niche, title, summary, script string) (*EngagementPack, error) {
	words := strings.Fields(script)
	if len(words) > 2500 {
		words = words[:2500]
	}

	prompt := fmt.Sprintf(`You run the YouTube channel OriginVault (niche: %s). A new video is going live:

Title: %s
Summary: %s

Script:
"""
%s
"""

Write the text that goes around the video to get viewers talking.

1. pinned_comment: the channel's own pinned comment. 1-3 sentences. Share one surprising detail that is IN the script (do not invent facts), then ask one specific question viewers can answer from their own opinion or experience. No "like and subscribe", no emojis spam (one emoji max), no hashtags.
2. community_post: a Community tab post for launch day, 2-4 short sentences. Tease the story's central tension without revealing the ending and end by pointing to the new video. No hashtags.
3. poll_question: a Community poll question about the story that people will have opinions on, under 100 characters.
4. poll_options: 2 to 4 answers, each under 60 characters, none obviously "correct".

Return ONLY JSON:
{"pinned_comment": "...", "community_post": "...", "poll_question": "...", "poll_options": ["...", "..."]}`,
		niche, title, summary, strings.Join(words, " "))

	raw, err := askClaude(apiKey, prompt, 800)
	if err != nil {
		return nil, err
	}
	if i, j := strings.Index(raw, "{"), strings.LastIndex(raw, "}"); i >= 0 && j > i {
		raw = raw[i : j+1]
	}
	var pack EngagementPack
	if err := json.Unmarshal([]byte(raw), &pack); err != nil {
		return nil, fmt.Errorf("failed to parse engagement JSON: %w\nRaw: %s", err, raw)
	}
	if pack.PinnedComment == "" || pack.CommunityPost == "" {
		return nil, fmt.Errorf("Claude returned an incomplete engagement pack")
	}
	if len(pack.PollOptions) > 4 {
		pack.PollOptions = pack.PollOptions[:4]
	}
	return &pack, nil
}
