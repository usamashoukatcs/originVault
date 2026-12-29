package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/originvault/pipeline"
)

type ScreenIssue struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Cue   int     `json:"cue"`
}

type ScreenReport struct {
	Available bool          `json:"available"`
	Black     []ScreenIssue `json:"black"`
	Silence   []ScreenIssue `json:"silence"`
	Error     string        `json:"error,omitempty"`
}

type screenCache struct {
	Video    string          `json:"video"`
	Size     int64           `json:"size"`
	Modified time.Time       `json:"modified"`
	Black    []pipeline.Span `json:"black"`
	Silence  []pipeline.Span `json:"silence"`
}

func cueStarts(p *Project) []float64 {
	words, total, ok := voiceTiming(p)
	if !ok || len(p.Cues) == 0 {
		return nil
	}
	cues := make([]pipeline.ClipCue, len(p.Cues))
	for i, c := range p.Cues {
		cues[i] = c.ClipCue
	}
	starts := make([]float64, 0, len(cues))
	t := 0.0
	for _, d := range pipeline.CueDurations(words, cues, total) {
		starts = append(starts, t)
		t += d
	}
	return starts
}

func cueAt(starts []float64, t float64) int {
	if len(starts) == 0 {
		return -1
	}
	return max(sort.SearchFloat64s(starts, t+1e-6)-1, 0)
}

func screenIssues(spans []pipeline.Span, starts []float64) []ScreenIssue {
	out := make([]ScreenIssue, 0, len(spans))
	for _, s := range spans {
		out = append(out, ScreenIssue{Start: round1(s.Start), End: round1(s.End), Cue: cueAt(starts, (s.Start+s.End)/2)})
	}
	return out
}

func screenCachePath(p *Project) string {
	return filepath.Join(p.OutputDir, "screencheck.json")
}

func cachedScreen(p *Project, info os.FileInfo) (screenCache, bool) {
	data, err := os.ReadFile(screenCachePath(p))
	if err != nil {
		return screenCache{}, false
	}
	var c screenCache
	if err := json.Unmarshal(data, &c); err != nil {
		return screenCache{}, false
	}
	if c.Video != p.VideoPath || c.Size != info.Size() || !c.Modified.Equal(info.ModTime()) {
		return screenCache{}, false
	}
	return c, true
}

func handleScreenCheck(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	empty := ScreenReport{Black: []ScreenIssue{}, Silence: []ScreenIssue{}}
	info, ok := readyVideo(p)
	if !ok {
		jsonOK(w, empty)
		return
	}
	c, ok := cachedScreen(p, info)
	if !ok {
		black, silence, err := pipeline.ScanVideo(p.VideoPath)
		if err != nil {
			empty.Error = shortErr(err)
			jsonOK(w, empty)
			return
		}
		c = screenCache{Video: p.VideoPath, Size: info.Size(), Modified: info.ModTime(), Black: black, Silence: silence}
		data, err := json.Marshal(c)
		if err == nil {
			err = writeFile(screenCachePath(p), data)
		}
		if err != nil {
			empty.Error = "cannot save screen check: " + err.Error()
			jsonOK(w, empty)
			return
		}
	}
	starts := cueStarts(p)
	jsonOK(w, ScreenReport{Available: true, Black: screenIssues(c.Black, starts), Silence: screenIssues(withoutOutro(c.Silence, p), starts)})
}
