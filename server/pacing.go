package main

import (
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"

	"github.com/originvault/pipeline"
)

const slowPictureSeconds = 12.0

type CuePace struct {
	Cue        int     `json:"cue"`
	Seconds    float64 `json:"seconds"`
	Pictures   int     `json:"pictures"`
	PerPicture float64 `json:"per_picture"`
	Slow       bool    `json:"slow"`
}

type PacingReport struct {
	Available bool      `json:"available"`
	Total     float64   `json:"total"`
	Cues      []CuePace `json:"cues"`
	Slow      int       `json:"slow"`
}

func cuePictures(c DashboardCue) int {
	n := len(c.SelectedClips)
	if n == 0 {
		return 1
	}
	return min(n, 3)
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func cuePacing(p *Project, words []pipeline.WordTimestamp, total float64) PacingReport {
	rep := PacingReport{Cues: []CuePace{}}
	if len(p.Cues) == 0 || total <= 0 {
		return rep
	}
	cues := make([]pipeline.ClipCue, len(p.Cues))
	for i, c := range p.Cues {
		cues[i] = c.ClipCue
	}
	durations := pipeline.CueDurations(words, cues, total)
	rep.Available = true
	rep.Total = round1(total)
	for i, d := range durations {
		n := cuePictures(p.Cues[i])
		per := d / float64(n)
		cp := CuePace{Cue: i, Seconds: round1(d), Pictures: n, PerPicture: round1(per), Slow: per > slowPictureSeconds}
		if cp.Slow {
			rep.Slow++
		}
		rep.Cues = append(rep.Cues, cp)
	}
	return rep
}

func voiceTiming(p *Project) ([]pipeline.WordTimestamp, float64, bool) {
	data, err := os.ReadFile(filepath.Join(p.OutputDir, "voiceover_timestamps.json"))
	if err != nil {
		return nil, 0, false
	}
	var words []pipeline.WordTimestamp
	if err := json.Unmarshal(data, &words); err != nil || len(words) == 0 {
		return nil, 0, false
	}
	total, err := pipeline.MediaDuration(filepath.Join(p.OutputDir, "voiceover.mp3"))
	if err != nil || total <= 0 {
		total = words[len(words)-1].End
	}
	return words, total, true
}

func handlePacing(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	words, total, ok := voiceTiming(p)
	if !ok {
		jsonOK(w, PacingReport{Cues: []CuePace{}})
		return
	}
	jsonOK(w, cuePacing(p, words, total))
}
