package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// VideoStat is one reading of a published video's numbers from YouTube
// Studio, entered by hand. One entry per date.
type VideoStat struct {
	Date        string  `json:"date"` // YYYY-MM-DD
	Views       int     `json:"views"`
	Likes       int     `json:"likes,omitempty"`
	Comments    int     `json:"comments,omitempty"`
	Subscribers int     `json:"subscribers,omitempty"`  // gained from this video
	CTR         float64 `json:"ctr,omitempty"`          // impressions click-through rate, %
	AvgViewPct  float64 `json:"avg_view_pct,omitempty"` // average percentage viewed
}

func validateStat(s VideoStat) error {
	if _, err := time.Parse("2006-01-02", s.Date); err != nil {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	if s.Views < 0 || s.Likes < 0 || s.Comments < 0 || s.Subscribers < 0 {
		return fmt.Errorf("counts cannot be negative")
	}
	if s.CTR < 0 || s.CTR > 100 || s.AvgViewPct < 0 || s.AvgViewPct > 100 {
		return fmt.Errorf("ctr and avg_view_pct are percentages (0-100)")
	}
	return nil
}

// upsertStat replaces the entry for s.Date or adds it, keeping the list
// sorted by date.
func upsertStat(stats []VideoStat, s VideoStat) []VideoStat {
	out := make([]VideoStat, 0, len(stats)+1)
	for _, e := range stats {
		if e.Date != s.Date {
			out = append(out, e)
		}
	}
	out = append(out, s)
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

func removeStat(stats []VideoStat, date string) ([]VideoStat, bool) {
	out := stats[:0:0]
	found := false
	for _, e := range stats {
		if e.Date == date {
			found = true
			continue
		}
		out = append(out, e)
	}
	return out, found
}

func latestStat(stats []VideoStat) *VideoStat {
	if len(stats) == 0 {
		return nil
	}
	s := stats[len(stats)-1]
	return &s
}

// validVideoURL accepts an empty string (to clear) or an http(s) link.
func validVideoURL(s string) bool {
	if s == "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func handleSaveStat(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	var s VideoStat
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		jsonErr(w, 400, "invalid JSON")
		return
	}
	s.Date = strings.TrimSpace(s.Date)
	if err := validateStat(s); err != nil {
		jsonErr(w, 400, err.Error())
		return
	}
	p.Stats = upsertStat(p.Stats, s)
	if err := store.SaveProject(p); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, p)
}

func handleDeleteStat(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	stats, found := removeStat(p.Stats, r.PathValue("date"))
	if !found {
		jsonErr(w, 404, "no stats for that date")
		return
	}
	p.Stats = stats
	if err := store.SaveProject(p); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, p)
}
