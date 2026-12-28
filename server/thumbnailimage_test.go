package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHandleThumbnailImage(t *testing.T) {
	old := store
	store = NewStore(t.TempDir())
	t.Cleanup(func() { store = old })
	p, err := store.CreateProject("Segway")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/projects/{id}/thumbnail-image", handleThumbnailImage)
	get := func(id string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/projects/"+id+"/thumbnail-image", nil))
		return rec
	}

	if rec := get(p.ID); rec.Code != http.StatusNotFound {
		t.Errorf("no thumbnail: got %d, want 404", rec.Code)
	}
	if rec := get("nope"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown project: got %d, want 404", rec.Code)
	}

	writeJPEG(t, filepath.Join(p.OutputDir, "thumbnail.jpg"), 1280, 720)
	want, err := os.ReadFile(filepath.Join(p.OutputDir, "thumbnail.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	rec := get(p.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/jpeg" {
		t.Errorf("Content-Type %q, want image/jpeg", ct)
	}
	if rec.Body.Len() != len(want) {
		t.Errorf("served %d bytes, want %d", rec.Body.Len(), len(want))
	}
	if rec.Header().Get("Cache-Control") != "no-cache" {
		t.Error("thumbnail should be revalidated so a new one shows up")
	}
}
