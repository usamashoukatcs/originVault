package main

import (
	"net/http"
	"path/filepath"
)

type MissingClips struct {
	Cue     int      `json:"cue"`
	Keyword string   `json:"keyword"`
	Missing []string `json:"missing"`
	Left    int      `json:"left"`
}

func missingClips(p *Project) []MissingClips {
	out := []MissingClips{}
	for i, c := range p.Cues {
		m := MissingClips{Cue: i, Keyword: c.Keyword}
		for _, path := range cueClipPaths(c) {
			if fileExists(path) {
				m.Left++
			} else {
				m.Missing = append(m.Missing, filepath.Base(path))
			}
		}
		if len(m.Missing) > 0 {
			out = append(out, m)
		}
	}
	return out
}

func handleMissingClips(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, missingClips(p))
}

func cueClipPaths(c DashboardCue) []string {
	paths := make([]string, 0, len(c.SelectedClips))
	for _, s := range c.SelectedClips {
		paths = append(paths, s.ClipPath)
	}
	if len(paths) == 0 && c.SelectedClipPath != "" {
		paths = append(paths, c.SelectedClipPath)
	}
	return paths
}
