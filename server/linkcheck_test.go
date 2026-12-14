package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestExtractLinks(t *testing.T) {
	text := "Sources:\nhttps://en.wikipedia.org/wiki/Segway_(company).\n(see https://example.com/a), and http://example.com/b; again https://example.com/a\nmailto:x@y.z"
	want := []string{"https://en.wikipedia.org/wiki/Segway_(company)", "https://example.com/a", "http://example.com/b"}
	if got := extractLinks(text); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestCheckLinks(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/gone", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/ok", http.StatusMovedPermanently) })
	mux.HandleFunc("/nohead", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/bot", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	links := []string{srv.URL + "/ok", srv.URL + "/gone", srv.URL + "/moved", srv.URL + "/nohead", srv.URL + "/bot", "https://no-such-host.invalid/x"}
	r := checkLinks(context.Background(), &linkChecker{client: newLinkClient()}, links)
	want := []string{"ok", "broken", "ok", "ok", "unsure", "broken"}
	for i, l := range r.Links {
		if l.Status != want[i] {
			t.Errorf("%s: %s (%s), want %s", l.URL, l.Status, l.Detail, want[i])
		}
	}
	if !strings.HasSuffix(r.Links[2].FinalURL, "/ok") {
		t.Errorf("redirect target not reported: %+v", r.Links[2])
	}
	if r.Broken != 2 || r.Unsure != 1 {
		t.Errorf("counts broken=%d unsure=%d", r.Broken, r.Unsure)
	}

	many := make([]string, linkCheckMax+3)
	for i := range many {
		many[i] = srv.URL + "/ok"
	}
	if r := checkLinks(context.Background(), &linkChecker{client: newLinkClient()}, many); r.Skipped != 3 || len(r.Links) != linkCheckMax {
		t.Errorf("cap: skipped=%d checked=%d", r.Skipped, len(r.Links))
	}
}

func TestStockLinks(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/photos/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "pk" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/111") {
			_, _ = w.Write([]byte(`{"id":111}`))
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/videos/videos/", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"id":5}`)) })
	mux.HandleFunc("/pixabay/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "xk" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("[ERROR 400] Invalid or missing API key"))
			return
		}
		if r.URL.Query().Get("id") == "8940157" {
			_, _ = w.Write([]byte(`{"totalHits":1,"hits":[{}]}`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`[ERROR 400] "id" is out of valid range.`))
	})
	mux.HandleFunc("/pixabay/videos/", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"totalHits":0,"hits":[]}`)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := &linkChecker{client: newLinkClient(), pexelsKey: "pk", pixabayKey: "xk", pexelsAPI: srv.URL, pixabayAPI: srv.URL + "/pixabay"}
	links := []string{
		"https://www.pexels.com/photo/two-women-doing-a-presentation-111/",
		"https://www.pexels.com/photo/gone-222/",
		"https://www.pexels.com/video/a-group-of-people-5/",
		"https://pixabay.com/photos/people-going-scooters-street-8940157/",
		"https://pixabay.com/photos/removed-1/",
		"https://pixabay.com/videos/id-28146/",
	}
	want := []string{"ok", "broken", "ok", "ok", "broken", "broken"}
	r := checkLinks(context.Background(), c, links)
	c.pixabayKey = "wrong"
	if got, ok := c.stockLink(context.Background(), links[4]); ok {
		t.Errorf("a bad API key must not decide the link: %+v", got)
	}
	for i, l := range r.Links {
		if l.Status != want[i] {
			t.Errorf("%s: %s (%s), want %s", l.URL, l.Status, l.Detail, want[i])
		}
	}
}
