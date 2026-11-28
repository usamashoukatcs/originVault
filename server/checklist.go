package main

import (
	"os"
	"path/filepath"
)

// ProductionStep is one item on a project's road from idea to upload.
type ProductionStep struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Done  bool   `json:"done"`
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// productionChecklist reports which production and publishing steps a
// project has finished. Shorts only appear when the script produced some.
func productionChecklist(p *Project) []ProductionStep {
	clipsDone := len(p.Cues) > 0
	for _, c := range p.Cues {
		if c.SelectedClipPath == "" && len(c.SelectedClips) == 0 {
			clipsDone = false
			break
		}
	}
	steps := []ProductionStep{
		{"script", "Script", p.Script != ""},
		{"voice", "Voiceover", fileExists(filepath.Join(p.OutputDir, "voiceover.mp3"))},
		{"clips", "Clips", clipsDone},
		{"video", "Video", p.Status == "done" && fileExists(p.VideoPath)},
		{"chapters", "Chapters", len(p.Chapters) > 0},
		{"titles", "Title variants", len(p.TitleVariants) > 0},
		{"engagement", "Comments", p.Engagement != nil},
		{"blog", "Blog post", p.BlogPost != nil},
	}
	if len(p.Shorts) > 0 {
		steps = append(steps, ProductionStep{"shorts", "Shorts", len(p.ShortPaths) >= len(p.Shorts)})
	}
	return steps
}
