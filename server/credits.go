package main

import (
	"net/http"
	"net/url"
	"sort"
	"strings"
)

const (
	licenceFree    = "free"
	licenceCredit  = "credit"
	licenceOwn     = "own"
	licenceUnknown = "unknown"
	licenceAgency  = "agency"
)

type CreditGroup struct {
	Source string   `json:"source"`
	Label  string   `json:"label"`
	URLs   []string `json:"urls"`
}

type RiskyClip struct {
	Cue     int    `json:"cue"`
	Host    string `json:"host"`
	URL     string `json:"url"`
	Licence string `json:"licence"`
}

type CreditsReport struct {
	Total  int            `json:"total"`
	Counts map[string]int `json:"counts"`
	Groups []CreditGroup  `json:"groups"`
	Risky  []RiskyClip    `json:"risky"`
	Text   string         `json:"text"`
}

var stockAgencies = []string{
	"gettyimages", "shutterstock", "alamy", "istockphoto", "dreamstime", "depositphotos",
	"stock.adobe", "agefotostock", "123rf", "bigstockphoto", "pond5", "apimages", "reuters",
	"pngtree", "freepik", "vecteezy",
}

var sourceLabels = map[string]string{
	"pexels": "Pexels", "pixabay": "Pixabay", "unsplash": "Unsplash",
	"wikimedia": "Wikimedia Commons", "flickr": "Flickr",
}

func sourceFamily(source string) string {
	s := strings.ToLower(source)
	switch {
	case strings.HasPrefix(s, "pexels"):
		return "pexels"
	case strings.HasPrefix(s, "pixabay"):
		return "pixabay"
	case s == "unsplash":
		return "unsplash"
	case s == "wikimedia-commons" || s == "commons" || s == "wikipedia":
		return "wikimedia"
	case s == "flickr":
		return "flickr"
	case strings.HasPrefix(s, "ai-") || strings.HasPrefix(s, "fal-") || s == "stat-card" || s == "topic-card" || s == "placeholder":
		return "own"
	}
	return "web"
}

func urlHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func clipLicence(c SelectedClipInfo) string {
	host := urlHost(c.URL)
	for _, a := range stockAgencies {
		if strings.Contains(host, a) {
			return licenceAgency
		}
	}
	switch sourceFamily(c.Source) {
	case "pexels", "pixabay", "unsplash":
		return licenceFree
	case "wikimedia", "flickr":
		return licenceCredit
	case "own":
		return licenceOwn
	}
	return licenceUnknown
}

func clipCredits(p *Project) CreditsReport {
	rep := CreditsReport{Counts: map[string]int{}, Groups: []CreditGroup{}, Risky: []RiskyClip{}}
	urlsBySource := map[string][]string{}
	seen := map[string]bool{}
	for i, cue := range p.Cues {
		for _, c := range cue.SelectedClips {
			rep.Total++
			lic := clipLicence(c)
			rep.Counts[lic]++
			if lic == licenceAgency || lic == licenceUnknown {
				rep.Risky = append(rep.Risky, RiskyClip{Cue: i, Host: urlHost(c.URL), URL: c.URL, Licence: lic})
				continue
			}
			fam := sourceFamily(c.Source)
			if _, ok := sourceLabels[fam]; !ok || c.URL == "" || seen[c.URL] {
				continue
			}
			seen[c.URL] = true
			urlsBySource[fam] = append(urlsBySource[fam], c.URL)
		}
	}
	fams := make([]string, 0, len(urlsBySource))
	for f := range urlsBySource {
		fams = append(fams, f)
	}
	sort.Strings(fams)
	var sb strings.Builder
	for _, f := range fams {
		rep.Groups = append(rep.Groups, CreditGroup{Source: f, Label: sourceLabels[f], URLs: urlsBySource[f]})
		if sb.Len() == 0 {
			sb.WriteString("Footage and images:\n")
		}
		sb.WriteString(sourceLabels[f] + ":\n")
		for _, u := range urlsBySource[f] {
			sb.WriteString(u + "\n")
		}
	}
	rep.Text = strings.TrimSpace(sb.String())
	sort.SliceStable(rep.Risky, func(a, b int) bool {
		if rep.Risky[a].Licence != rep.Risky[b].Licence {
			return rep.Risky[a].Licence == licenceAgency
		}
		return rep.Risky[a].Cue < rep.Risky[b].Cue
	})
	return rep
}

func handleCredits(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, clipCredits(p))
}
