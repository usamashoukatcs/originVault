package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"time"
)

func handleListOverlays(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.Overlays == nil {
		p.Overlays = []Overlay{}
	}
	jsonOK(w, p.Overlays)
}

func handleCreateOverlay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}

	var ov Overlay
	if err := json.NewDecoder(r.Body).Decode(&ov); err != nil {
		jsonErr(w, 400, "invalid overlay body")
		return
	}
	if ov.Text == "" {
		jsonErr(w, 400, "text is required")
		return
	}
	if msg := validateOverlay(&ov); msg != "" {
		jsonErr(w, 400, msg)
		return
	}

	// defaults
	if ov.Color == "" {
		ov.Color = "white"
	}
	if ov.FontSize == 0 {
		ov.FontSize = 40
	}
	if ov.EndTime <= ov.StartTime {
		ov.EndTime = ov.StartTime + 5
	}
	if ov.BgOpacity == 0 {
		ov.BgOpacity = 0.6
	}
	ov.ID = fmt.Sprintf("ov-%d", time.Now().UnixMilli())

	p.Overlays = append(p.Overlays, ov)
	if err := store.SaveProject(p); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, ov)
}

func handleUpdateOverlay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	oid := r.PathValue("oid")

	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}

	var updated Overlay
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		jsonErr(w, 400, "invalid body")
		return
	}
	if msg := validateOverlay(&updated); msg != "" {
		jsonErr(w, 400, msg)
		return
	}

	found := false
	for i, ov := range p.Overlays {
		if ov.ID == oid {
			updated.ID = oid
			p.Overlays[i] = updated
			found = true
			break
		}
	}
	if !found {
		jsonErr(w, 404, fmt.Sprintf("overlay %s not found", oid))
		return
	}

	if err := store.SaveProject(p); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, updated)
}

func handleDeleteOverlay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	oid := r.PathValue("oid")

	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}

	var filtered []Overlay
	for _, ov := range p.Overlays {
		if ov.ID != oid {
			filtered = append(filtered, ov)
		}
	}
	p.Overlays = filtered

	if err := store.SaveProject(p); err != nil {
		jsonErr(w, 500, err.Error())
		return
	}
	jsonOK(w, map[string]string{"status": "deleted"})
}

var overlayColor = regexp.MustCompile(`^([a-zA-Z]{3,20}|#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?)$`)

func validateOverlay(ov *Overlay) string {
	if ov.Color == "" {
		ov.Color = "white"
	}
	if !overlayColor.MatchString(ov.Color) {
		return "color must be a colour name or #RRGGBB"
	}
	if ov.FontSize == 0 {
		ov.FontSize = 40
	}
	if ov.FontSize < 8 || ov.FontSize > 300 {
		return "fontsize must be between 8 and 300"
	}
	if len(ov.Text) > 500 {
		return "text must be at most 500 characters"
	}
	for _, v := range []float64{ov.X, ov.Y, ov.StartTime, ov.EndTime, ov.BgOpacity} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return "position, times and bg_opacity must be non-negative numbers"
		}
	}
	if ov.X > 100 || ov.Y > 100 || ov.BgOpacity > 1 {
		return "x and y must be 0-100 and bg_opacity 0-1"
	}
	return ""
}
