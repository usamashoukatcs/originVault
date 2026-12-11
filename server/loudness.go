package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/originvault/pipeline"
)

type LoudnessReport struct {
	Available  bool    `json:"available"`
	Integrated float64 `json:"integrated"`
	TruePeak   float64 `json:"true_peak"`
	Range      float64 `json:"range"`
	Target     float64 `json:"target"`
	Verdict    string  `json:"verdict"`
	Error      string  `json:"error,omitempty"`
}

type loudnessCache struct {
	Video    string            `json:"video"`
	Size     int64             `json:"size"`
	Modified time.Time         `json:"modified"`
	Loudness pipeline.Loudness `json:"loudness"`
}

var loudnessFixing sync.Mutex

func loudnessVerdict(l pipeline.Loudness) string {
	switch {
	case pipeline.LoudnessOK(l):
		return "ok"
	case l.Integrated < pipeline.LoudnessTarget-pipeline.LoudnessTolerance:
		return "quiet"
	case l.Integrated > pipeline.LoudnessTarget+pipeline.LoudnessTolerance:
		return "loud"
	default:
		return "peaks"
	}
}

func loudnessReport(l pipeline.Loudness) LoudnessReport {
	return LoudnessReport{
		Available:  true,
		Integrated: round1(l.Integrated),
		TruePeak:   round1(l.TruePeak),
		Range:      round1(l.Range),
		Target:     pipeline.LoudnessTarget,
		Verdict:    loudnessVerdict(l),
	}
}

func loudnessCachePath(p *Project) string {
	return filepath.Join(p.OutputDir, "loudness.json")
}

func cachedLoudness(p *Project, info os.FileInfo) (pipeline.Loudness, bool) {
	data, err := os.ReadFile(loudnessCachePath(p))
	if err != nil {
		return pipeline.Loudness{}, false
	}
	var c loudnessCache
	if err := json.Unmarshal(data, &c); err != nil {
		return pipeline.Loudness{}, false
	}
	if c.Video != p.VideoPath || c.Size != info.Size() || !c.Modified.Equal(info.ModTime()) {
		return pipeline.Loudness{}, false
	}
	return c.Loudness, true
}

func saveLoudness(p *Project, videoPath string, l pipeline.Loudness) error {
	info, err := os.Stat(videoPath)
	if err != nil {
		return err
	}
	data, err := json.Marshal(loudnessCache{Video: videoPath, Size: info.Size(), Modified: info.ModTime(), Loudness: l})
	if err != nil {
		return err
	}
	return writeFile(loudnessCachePath(p), data)
}

func readyVideo(p *Project) (os.FileInfo, bool) {
	if p.Status != "done" || p.VideoPath == "" {
		return nil, false
	}
	info, err := os.Stat(p.VideoPath)
	if err != nil {
		return nil, false
	}
	return info, true
}

func handleLoudness(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	info, ok := readyVideo(p)
	if !ok {
		jsonOK(w, LoudnessReport{})
		return
	}
	if l, ok := cachedLoudness(p, info); ok {
		jsonOK(w, loudnessReport(l))
		return
	}
	l, err := pipeline.MeasureLoudness(p.VideoPath)
	if err != nil {
		jsonOK(w, LoudnessReport{Error: shortErr(err)})
		return
	}
	if err := saveLoudness(p, p.VideoPath, l); err != nil {
		jsonOK(w, LoudnessReport{Error: "cannot save loudness reading: " + err.Error()})
		return
	}
	jsonOK(w, loudnessReport(l))
}

func handleFixLoudness(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	if _, ok := readyVideo(p); !ok {
		jsonErr(w, http.StatusBadRequest, "video not ready yet")
		return
	}
	if !loudnessFixing.TryLock() {
		jsonErr(w, http.StatusConflict, "already levelling a video, try again in a minute")
		return
	}
	defer loudnessFixing.Unlock()
	l, err := pipeline.NormalizeLoudness(p.VideoPath)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, shortErr(err))
		return
	}
	if err := saveLoudness(p, p.VideoPath, l); err != nil {
		jsonErr(w, http.StatusInternalServerError, "cannot save loudness reading: "+err.Error())
		return
	}
	if err := os.MkdirAll(filepath.Dir(exportPath(p)), 0o750); err != nil {
		jsonErr(w, http.StatusInternalServerError, "levelled, but cannot create the exports folder: "+err.Error())
		return
	}
	if err := copyFile(p.VideoPath, exportPath(p)); err != nil {
		jsonErr(w, http.StatusInternalServerError, "levelled, but cannot update the exports copy: "+err.Error())
		return
	}
	jsonOK(w, loudnessReport(l))
}

func exportPath(p *Project) string {
	return filepath.Join(store.RootDir(), "exports", sanitize(p.Title)+".mp4")
}
