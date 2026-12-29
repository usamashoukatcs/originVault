package main

import (
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/originvault/pipeline"
)

const (
	endScreenMax = 20.0 // YouTube end screens last 5 to 20 seconds
	endScreenMin = 5.0
)

var endScreenFixing sync.Mutex

type EndScreenReport struct {
	Available    bool    `json:"available"`
	Error        string  `json:"error,omitempty"`
	VideoSeconds float64 `json:"video_seconds"`
	LastWordAt   float64 `json:"last_word_at"`
	Room         float64 `json:"room"`          // seconds after the narration ends
	CoveredWords string  `json:"covered_words"` // narration under a full 20s end screen
	Covered      float64 `json:"covered"`       // seconds of narration under a 20s end screen
}

func endScreenReport(words []pipeline.WordTimestamp, video float64) EndScreenReport {
	if len(words) == 0 || video <= 0 {
		return EndScreenReport{}
	}
	last := words[len(words)-1].End
	from := video - endScreenMax
	var covered []string
	for _, w := range words {
		if w.End > from {
			covered = append(covered, w.Word)
		}
	}
	return EndScreenReport{
		Available:    true,
		VideoSeconds: round1(video),
		LastWordAt:   round1(last),
		Room:         round1(math.Max(0, video-last)),
		CoveredWords: strings.Join(covered, " "),
		Covered:      round1(math.Max(0, last-from)),
	}
}

func endScreenFor(p *Project) EndScreenReport {
	if _, ok := readyVideo(p); !ok {
		return EndScreenReport{}
	}
	words, _, ok := voiceTiming(p)
	if !ok {
		return EndScreenReport{}
	}
	video, err := pipeline.MediaDuration(p.VideoPath)
	if err != nil {
		return EndScreenReport{Error: shortErr(err)}
	}
	return endScreenReport(words, video)
}

func handleEndScreen(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, endScreenFor(p))
}

func handleFixEndScreen(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	var body struct {
		Seconds float64 `json:"seconds"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if body.Seconds < endScreenMin || body.Seconds > endScreenMax {
		jsonErr(w, http.StatusBadRequest, "end screen length must be 5 to 20 seconds")
		return
	}
	rep := endScreenFor(p)
	if !rep.Available {
		jsonErr(w, http.StatusBadRequest, "video or voiceover timing not ready yet")
		return
	}
	extra := body.Seconds - rep.Room
	if extra < 0.2 {
		jsonOK(w, rep)
		return
	}
	if !endScreenFixing.TryLock() {
		jsonErr(w, http.StatusConflict, "already adding an end screen, try again in a minute")
		return
	}
	defer endScreenFixing.Unlock()
	if err := pipeline.ExtendWithStill(p.VideoPath, extra); err != nil {
		jsonErr(w, http.StatusInternalServerError, shortErr(err))
		return
	}
	if err := os.MkdirAll(filepath.Dir(exportPath(p)), 0o750); err != nil {
		jsonErr(w, http.StatusInternalServerError, "extended, but cannot create the exports folder: "+err.Error())
		return
	}
	if err := copyFile(p.VideoPath, exportPath(p)); err != nil {
		jsonErr(w, http.StatusInternalServerError, "extended, but cannot update the exports copy: "+err.Error())
		return
	}
	jsonOK(w, endScreenFor(p))
}

// withoutOutro drops silence after the last spoken word: a still outro for
// the end screen is silent on purpose.
func withoutOutro(spans []pipeline.Span, p *Project) []pipeline.Span {
	words, _, ok := voiceTiming(p)
	if !ok {
		return spans
	}
	last := words[len(words)-1].End
	out := make([]pipeline.Span, 0, len(spans))
	for _, s := range spans {
		if s.Start < last-0.5 {
			out = append(out, s)
		}
	}
	return out
}
