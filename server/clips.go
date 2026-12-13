package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/originvault/pipeline"
)

const clipHeadlineMax = 60

type ShortClip struct {
	File     string    `json:"file"`
	Start    float64   `json:"start"`
	End      float64   `json:"end"`
	Headline string    `json:"headline,omitempty"`
	Captions bool      `json:"captions"`
	Size     int64     `json:"size"`
	Created  time.Time `json:"created"`
}

type clipRequest struct {
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
	Headline string  `json:"headline"`
}

var (
	clipRendering sync.Mutex
	clipFileName  = regexp.MustCompile(`^short_\d{5}-\d{5}\.mp4$`)
)

func clipsDir(p *Project) string {
	return filepath.Join(p.OutputDir, "clips")
}

func clipIndexPath(p *Project) string {
	return filepath.Join(clipsDir(p), "clips.json")
}

func loadClips(p *Project) ([]ShortClip, error) {
	data, err := os.ReadFile(clipIndexPath(p))
	if errors.Is(err, os.ErrNotExist) {
		return []ShortClip{}, nil
	}
	if err != nil {
		return nil, err
	}
	var clips []ShortClip
	if err := json.Unmarshal(data, &clips); err != nil {
		return nil, err
	}
	kept := clips[:0]
	for _, c := range clips {
		if _, err := os.Stat(filepath.Join(clipsDir(p), c.File)); err == nil {
			kept = append(kept, c)
		}
	}
	return kept, nil
}

func saveClips(p *Project, clips []ShortClip) error {
	sort.Slice(clips, func(i, j int) bool { return clips[i].Start < clips[j].Start })
	data, err := json.MarshalIndent(clips, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(clipsDir(p), 0o750); err != nil {
		return err
	}
	return os.WriteFile(clipIndexPath(p), data, 0o600)
}

func clipName(start, end float64) string {
	return fmt.Sprintf("short_%05d-%05d.mp4", int(math.Round(start*10)), int(math.Round(end*10)))
}

func (c clipRequest) validate(videoLength float64) error {
	switch {
	case math.IsNaN(c.Start) || math.IsNaN(c.End) || c.Start < 0 || c.End <= c.Start:
		return errors.New("pick a start time before the end time")
	case c.End-c.Start > pipeline.ShortMaxSeconds:
		return fmt.Errorf("YouTube Shorts can be at most %.0f seconds long", pipeline.ShortMaxSeconds)
	case c.Start >= videoLength:
		return fmt.Errorf("the video is only %s long", clockTime(videoLength))
	case utf8.RuneCountInString(c.Headline) > clipHeadlineMax:
		return fmt.Errorf("keep the headline under %d characters so it fits on a phone screen", clipHeadlineMax)
	}
	return nil
}

func clockTime(t float64) string {
	s := int(t)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func clipTimes(words []pipeline.WordTimestamp, req clipRequest, videoLength float64) (float64, float64, error) {
	end := math.Min(req.End, videoLength)
	start, end := pipeline.SnapToSentences(words, req.Start, end, pipeline.ShortMaxSeconds)
	end = math.Min(end, videoLength)
	start, end = round1(start), round1(end)
	if end-start < pipeline.ShortMinSeconds {
		return 0, 0, fmt.Errorf("a Short must be at least %.0f seconds long", pipeline.ShortMinSeconds)
	}
	if end-start > pipeline.ShortMaxSeconds {
		return 0, 0, fmt.Errorf("YouTube Shorts can be at most %.0f seconds long", pipeline.ShortMaxSeconds)
	}
	return start, end, nil
}

func handleListClips(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	clips, err := loadClips(p)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "cannot read the Shorts list: "+err.Error())
		return
	}
	jsonOK(w, clips)
}

func handleCreateClip(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	if _, ok := readyVideo(p); !ok {
		jsonErr(w, http.StatusBadRequest, "video not ready yet")
		return
	}
	var req clipRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	length, err := pipeline.MediaDuration(p.VideoPath)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "cannot read the video length: "+shortErr(err))
		return
	}
	if err := req.validate(length); err != nil {
		jsonErr(w, http.StatusBadRequest, err.Error())
		return
	}
	words, _, hasTiming := voiceTiming(p)
	start, end, err := clipTimes(words, req, length)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, err.Error())
		return
	}

	if !clipRendering.TryLock() {
		jsonErr(w, http.StatusConflict, "already making a Short, try again in a minute")
		return
	}
	defer clipRendering.Unlock()

	var spoken []pipeline.WordTimestamp
	if hasTiming {
		spoken = pipeline.WordsBetween(words, start, end)
	}
	script := ""
	if len(spoken) > 0 || req.Headline != "" {
		script = pipeline.ShortASS(spoken, req.Headline, end-start)
	}
	name := clipName(start, end)
	dst := filepath.Join(clipsDir(p), name)
	if err := pipeline.CutVerticalShort(p.VideoPath, dst, start, end, script); err != nil {
		jsonErr(w, http.StatusInternalServerError, shortErr(err))
		return
	}
	info, err := os.Stat(dst)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	clips, err := loadClips(p)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "Short made, but cannot read the Shorts list: "+err.Error())
		return
	}
	clip := ShortClip{File: name, Start: start, End: end, Headline: req.Headline, Captions: len(spoken) > 0, Size: info.Size(), Created: time.Now()}
	kept := clips[:0]
	for _, c := range clips {
		if c.File != name {
			kept = append(kept, c)
		}
	}
	if err := saveClips(p, append(kept, clip)); err != nil {
		jsonErr(w, http.StatusInternalServerError, "Short made, but cannot save the Shorts list: "+err.Error())
		return
	}
	jsonOK(w, clip)
}

var errClipNotFound = errors.New("Short not found")

func findClip(p *Project, name string) (string, error) {
	if !clipFileName.MatchString(name) {
		return "", errClipNotFound
	}
	entries, err := os.ReadDir(clipsDir(p))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, e := range entries {
		if e.Type().IsRegular() && e.Name() == name {
			return filepath.Join(clipsDir(p), e.Name()), nil
		}
	}
	return "", errClipNotFound
}

func clipErr(w http.ResponseWriter, err error) {
	if errors.Is(err, errClipNotFound) {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonErr(w, http.StatusInternalServerError, err.Error())
}

func handleServeClip(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	path, err := findClip(p, r.PathValue("file"))
	if err != nil {
		clipErr(w, err)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "Short not found")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if r.URL.Query().Get("download") != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", sanitize(p.Title)+"-"+filepath.Base(path)))
	}
	w.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), f)
}

func handleDeleteClip(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	path, err := findClip(p, r.PathValue("file"))
	if err != nil {
		clipErr(w, err)
		return
	}
	if err := os.Remove(path); err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	clips, err := loadClips(p)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := saveClips(p, clips); err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, clips)
}
