package main

import (
	"strings"
	"testing"
)

func TestClipLicence(t *testing.T) {
	cases := []struct {
		source, url, want string
	}{
		{"pexels-photo", "https://www.pexels.com/photo/x-1/", licenceFree},
		{"pixabay-video", "https://pixabay.com/videos/id-1/", licenceFree},
		{"unsplash", "https://unsplash.com/photos/a", licenceFree},
		{"wikimedia-commons", "https://commons.wikimedia.org/wiki/File:A.jpg", licenceCredit},
		{"flickr", "https://www.flickr.com/photos/a/1", licenceCredit},
		{"ai-flux-dev", "", licenceOwn},
		{"stat-card", "", licenceOwn},
		{"duckduckgo", "https://example.com/a.jpg", licenceUnknown},
		{"serp-google", "", licenceUnknown},
		{"duckduckgo", "https://www.gettyimages.co.uk/detail/news-photo/1", licenceAgency},
		{"bing", "https://c8.alamy.com/comp/X/a.jpg", licenceAgency},
		{"duckduckgo", "https://png.pngtree.com/a.png", licenceAgency},
		{"pexels", "https://www.shutterstock.com/image-photo/1", licenceAgency},
	}
	for _, c := range cases {
		if got := clipLicence(SelectedClipInfo{Source: c.source, URL: c.url}); got != c.want {
			t.Errorf("clipLicence(%s, %s) = %s, want %s", c.source, c.url, got, c.want)
		}
	}
}

func TestClipCredits(t *testing.T) {
	p := &Project{Cues: []DashboardCue{
		{SelectedClips: []SelectedClipInfo{
			{Source: "pexels-photo", URL: "https://www.pexels.com/photo/a-1/"},
			{Source: "duckduckgo", URL: "https://blog.example.com/a.jpg"},
		}},
		{SelectedClips: []SelectedClipInfo{
			{Source: "pexels", URL: "https://www.pexels.com/photo/a-1/"},
			{Source: "wikimedia-commons", URL: "https://commons.wikimedia.org/wiki/File:B.jpg"},
		}},
		{SelectedClips: []SelectedClipInfo{
			{Source: "duckduckgo", URL: "https://www.gettyimages.com/detail/1"},
			{Source: "ai-flux-dev"},
		}},
		{},
	}}
	rep := clipCredits(p)
	if rep.Total != 6 {
		t.Errorf("total = %d, want 6", rep.Total)
	}
	want := map[string]int{licenceFree: 2, licenceCredit: 1, licenceUnknown: 1, licenceAgency: 1, licenceOwn: 1}
	for k, v := range want {
		if rep.Counts[k] != v {
			t.Errorf("counts[%s] = %d, want %d", k, rep.Counts[k], v)
		}
	}
	if len(rep.Risky) != 2 || rep.Risky[0].Licence != licenceAgency || rep.Risky[0].Cue != 2 || rep.Risky[1].Host != "blog.example.com" {
		t.Errorf("risky = %+v", rep.Risky)
	}
	if len(rep.Groups) != 2 || rep.Groups[0].Label != "Pexels" || len(rep.Groups[0].URLs) != 1 || rep.Groups[1].Label != "Wikimedia Commons" {
		t.Errorf("groups = %+v", rep.Groups)
	}
	if !strings.HasPrefix(rep.Text, "Footage and images:\nPexels:\nhttps://www.pexels.com/photo/a-1/") || strings.Contains(rep.Text, "gettyimages") {
		t.Errorf("text = %q", rep.Text)
	}
	if empty := clipCredits(&Project{}); empty.Text != "" || empty.Risky == nil || empty.Groups == nil {
		t.Errorf("empty project: %+v", empty)
	}
}
