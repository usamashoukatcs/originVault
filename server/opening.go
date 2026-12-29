package main

import (
	"net/http"
	"strings"
	"unicode"

	"github.com/originvault/pipeline"
)

const (
	openingWindow      = 30.0 // seconds that decide whether viewers stay
	openingLateStart   = 1.0  // silence before the first word that feels like a dead start
	openingLongPicture = 8.0  // one picture held longer than this in the opening drags
	openingMinChanges  = 5    // fewer picture changes than this in 30s feels static
)

type OpeningPicture struct {
	Start   float64 `json:"start"`
	Seconds float64 `json:"seconds"`
	Cue     int     `json:"cue"`
}

type OpeningReport struct {
	Available   bool             `json:"available"`
	Window      float64          `json:"window"`
	FirstWordAt float64          `json:"first_word_at"`
	OpeningLine string           `json:"opening_line"`
	Pictures    []OpeningPicture `json:"pictures"`
	Changes     int              `json:"changes"`
	Longest     OpeningPicture   `json:"longest"`
	Subject     string           `json:"subject"`
	SubjectAt   float64          `json:"subject_at"` // -1 when never said
	Warnings    []string         `json:"warnings"`
}

var subjectStopwords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "of": true, "to": true, "in": true, "on": true, "for": true,
	"how": true, "why": true, "what": true, "who": true, "when": true, "that": true, "this": true, "it": true,
	"is": true, "was": true, "rise": true, "fall": true, "story": true, "history": true, "untold": true,
	"true": true, "secret": true, "inside": true, "behind": true, "real": true, "origin": true, "origins": true,
	"from": true, "with": true, "its": true, "their": true, "became": true, "invented": true, "invention": true,
}

func normWord(w string) string {
	w = strings.ToLower(strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }))
	w = strings.TrimSuffix(w, "'s")
	return w
}

// subjectWords picks the words of the title (or topic) that name the subject.
func subjectWords(p *Project) []string {
	src := p.Title
	if strings.TrimSpace(src) == "" {
		src = p.Topic
	}
	var out []string
	for _, f := range strings.FieldsFunc(src, func(r rune) bool { return unicode.IsSpace(r) || r == ':' || r == '-' || r == ',' }) {
		w := normWord(f)
		if len(w) >= 3 && !subjectStopwords[w] {
			out = append(out, w)
		}
	}
	return out
}

// titleSpelling gives a subject word back as the title writes it ("Segway").
func titleSpelling(p *Project, norm string) string {
	for _, src := range []string{p.Title, p.Topic} {
		for _, f := range strings.FieldsFunc(src, func(r rune) bool { return unicode.IsSpace(r) || r == ':' || r == '-' || r == ',' }) {
			if normWord(f) == norm {
				return strings.TrimSuffix(strings.TrimFunc(f, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), "'s")
			}
		}
	}
	return norm
}

func sameWord(spoken, want string) bool {
	return spoken == want || spoken == want+"s" || spoken+"s" == want
}

func openingCheck(p *Project, words []pipeline.WordTimestamp, total float64) OpeningReport {
	rep := OpeningReport{Pictures: []OpeningPicture{}, Warnings: []string{}, SubjectAt: -1}
	if len(words) == 0 || total <= 0 {
		return rep
	}
	rep.Available = true
	rep.Window = min(openingWindow, total)
	rep.FirstWordAt = round1(words[0].Start)

	var line []string
	for i, w := range words {
		if w.Start > 12 || len(line) >= 20 {
			break
		}
		line = append(line, w.Word)
		if i+1 < len(words) && words[i+1].Start-w.End >= 0.45 && len(line) >= 6 {
			break
		}
	}
	rep.OpeningLine = strings.Join(line, " ")

	subjects := subjectWords(p)
	if len(subjects) > 0 {
		rep.Subject = subjects[0]
	}
	for _, w := range words {
		sw := normWord(w.Word)
		for _, s := range subjects {
			if sameWord(sw, s) {
				rep.Subject, rep.SubjectAt = s, round1(w.Start)
				break
			}
		}
		if rep.SubjectAt >= 0 {
			break
		}
	}

	if len(p.Cues) > 0 {
		cues := make([]pipeline.ClipCue, len(p.Cues))
		for i, c := range p.Cues {
			cues[i] = c.ClipCue
		}
		t := 0.0
		for i, d := range pipeline.CueDurations(words, cues, total) {
			n := cuePictures(p.Cues[i])
			for k := 0; k < n && t < rep.Window; k++ {
				seg := d / float64(n)
				shown := min(seg, rep.Window-t)
				pic := OpeningPicture{Start: round1(t), Seconds: round1(shown), Cue: i}
				rep.Pictures = append(rep.Pictures, pic)
				if pic.Seconds > rep.Longest.Seconds {
					rep.Longest = pic
				}
				t += seg
			}
			if t >= rep.Window {
				break
			}
		}
		rep.Changes = max(len(rep.Pictures)-1, 0)
	}

	rep.Subject = titleSpelling(p, rep.Subject)

	if rep.FirstWordAt > openingLateStart {
		rep.Warnings = append(rep.Warnings, "late_start")
	}
	if len(rep.Pictures) > 0 && rep.Longest.Seconds > openingLongPicture {
		rep.Warnings = append(rep.Warnings, "long_picture")
	}
	if len(rep.Pictures) > 0 && rep.Window >= openingWindow && rep.Changes < openingMinChanges {
		rep.Warnings = append(rep.Warnings, "few_changes")
	}
	if rep.Subject != "" && (rep.SubjectAt < 0 || rep.SubjectAt > rep.Window) {
		rep.Warnings = append(rep.Warnings, "late_subject")
	}
	return rep
}

func handleOpening(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	words, total, ok := voiceTiming(p)
	if !ok {
		jsonOK(w, OpeningReport{Pictures: []OpeningPicture{}, Warnings: []string{}, SubjectAt: -1})
		return
	}
	jsonOK(w, openingCheck(p, words, total))
}
