package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/originvault/pipeline"
)

type PictureUse struct {
	Cue  int    `json:"cue"`
	File string `json:"file"`
}

type PictureReport struct {
	Checked    int            `json:"checked"`
	Duplicates [][]PictureUse `json:"duplicates"`
	Broken     []PictureUse   `json:"broken"`
}

type pictureHash struct {
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
	Hash     uint64    `json:"hash"`
	Broken   bool      `json:"broken,omitempty"`
}

func pictureCachePath(p *Project) string {
	return filepath.Join(p.OutputDir, "picturecheck.json")
}

func loadPictureHashes(p *Project) map[string]pictureHash {
	cache := map[string]pictureHash{}
	data, err := os.ReadFile(pictureCachePath(p))
	if err != nil {
		return cache
	}
	if err := json.Unmarshal(data, &cache); err != nil {
		return map[string]pictureHash{}
	}
	return cache
}

func savePictureHashes(p *Project, cache map[string]pictureHash) error {
	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(pictureCachePath(p), data, 0o600)
}

type hashFunc func(path string) (uint64, error)

func pictureCheck(p *Project, cache map[string]pictureHash, hash hashFunc) PictureReport {
	report := PictureReport{Duplicates: [][]PictureUse{}, Broken: []PictureUse{}}
	type entry struct {
		use  PictureUse
		path string
		hash uint64
	}
	var entries []entry
	for i, c := range p.Cues {
		for _, path := range cueClipPaths(c) {
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			h, ok := cache[path]
			if !ok || h.Size != info.Size() || !h.Modified.Equal(info.ModTime()) {
				h = pictureHash{Size: info.Size(), Modified: info.ModTime()}
				v, err := hash(path)
				switch {
				case errors.Is(err, pipeline.ErrNotPicture):
					h.Broken = true
				case err != nil:
					continue
				default:
					h.Hash = v
				}
				cache[path] = h
			}
			use := PictureUse{Cue: i, File: filepath.Base(path)}
			report.Checked++
			if h.Broken {
				report.Broken = append(report.Broken, use)
				continue
			}
			entries = append(entries, entry{use, path, h.Hash})
		}
	}

	parent := make([]int, len(entries))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	for i := range entries {
		for j := i + 1; j < len(entries); j++ {
			if entries[i].path == entries[j].path || pipeline.HashDistance(entries[i].hash, entries[j].hash) <= pipeline.SameImageLimit {
				parent[find(j)] = find(i)
			}
		}
	}
	groups := map[int][]PictureUse{}
	for i, e := range entries {
		root := find(i)
		groups[root] = append(groups[root], e.use)
	}
	for _, g := range groups {
		if len(g) > 1 {
			report.Duplicates = append(report.Duplicates, g)
		}
	}
	sort.Slice(report.Duplicates, func(a, b int) bool {
		return report.Duplicates[a][0].Cue < report.Duplicates[b][0].Cue
	})
	return report
}

func handlePictureCheck(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	cache := loadPictureHashes(p)
	report := pictureCheck(p, cache, pipeline.ImageHash)
	if err := savePictureHashes(p, cache); err != nil {
		jsonErr(w, http.StatusInternalServerError, "cannot save picture check: "+err.Error())
		return
	}
	jsonOK(w, report)
}
