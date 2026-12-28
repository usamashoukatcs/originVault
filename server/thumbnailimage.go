package main

import (
	"net/http"
	"os"
	"path/filepath"
)

// handleThumbnailImage serves the project's thumbnail picture so the
// Assembly page can preview it the way YouTube shows it.
func handleThumbnailImage(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	path := findThumbnail(p.OutputDir)
	if path == "" {
		jsonErr(w, http.StatusNotFound, "no thumbnail image in the project folder")
		return
	}
	f, err := os.Open(path)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "thumbnail not found")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), f)
}
