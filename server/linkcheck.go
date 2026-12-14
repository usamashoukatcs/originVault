package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	linkCheckMax     = 40
	linkCheckWorkers = 8
	linkCheckTimeout = 10 * time.Second
	linkUserAgent    = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
)

var (
	pexelsLink  = regexp.MustCompile(`^https?://(?:www\.)?pexels\.com/(?:[a-z]{2}-[a-z]{2}/)?(photo|video)/(?:[^/]*-)?(\d+)/?$`)
	pixabayLink = regexp.MustCompile(`^https?://(?:www\.)?pixabay\.com/(?:[a-z]{2}/)?(photos|videos|illustrations|vectors)/(?:[^/]*-)?(\d+)/?$`)
)

type linkChecker struct {
	client     *http.Client
	pexelsKey  string
	pixabayKey string
	pexelsAPI  string
	pixabayAPI string
}

func newLinkChecker() *linkChecker {
	return &linkChecker{
		client:     newLinkClient(),
		pexelsKey:  footageCfg.PexelsAPIKey,
		pixabayKey: footageCfg.PixabayAPIKey,
		pexelsAPI:  "https://api.pexels.com",
		pixabayAPI: "https://pixabay.com/api",
	}
}

var linkPattern = regexp.MustCompile(`https?://[^\s<>"'` + "`" + `]+`)

type LinkResult struct {
	URL      string `json:"url"`
	Status   string `json:"status"`
	Code     int    `json:"code,omitempty"`
	FinalURL string `json:"final_url,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

type LinkReport struct {
	Links   []LinkResult `json:"links"`
	Broken  int          `json:"broken"`
	Unsure  int          `json:"unsure"`
	Skipped int          `json:"skipped"`
}

func extractLinks(text string) []string {
	seen := map[string]bool{}
	var out []string
	for _, raw := range linkPattern.FindAllString(text, -1) {
		link := strings.TrimRight(raw, ".,;:!?")
		for strings.HasSuffix(link, ")") && strings.Count(link, "(") < strings.Count(link, ")") {
			link = strings.TrimSuffix(link, ")")
		}
		u, err := url.Parse(link)
		if err != nil || u.Host == "" || seen[link] {
			continue
		}
		seen[link] = true
		out = append(out, link)
	}
	return out
}

func linkVerdict(code int) string {
	switch {
	case code >= 200 && code < 400:
		return "ok"
	case code == http.StatusNotFound || code == http.StatusGone:
		return "broken"
	case code >= 500:
		return "broken"
	default:
		return "unsure"
	}
}

func fetchStatus(ctx context.Context, client *http.Client, method, link string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, method, link, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("User-Agent", linkUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	return resp.StatusCode, resp.Request.URL.String(), nil
}

// stockLink checks a Pexels or Pixabay page through the site's API, because
// both sites refuse automated page requests. ok is false when the link is not
// a stock page or the API gave no clear answer.
func (c *linkChecker) stockLink(ctx context.Context, link string) (LinkResult, bool) {
	var req *http.Request
	var err error
	site := ""
	if m := pexelsLink.FindStringSubmatch(link); m != nil && c.pexelsKey != "" {
		site = "Pexels"
		path := "/v1/photos/"
		if m[1] == "video" {
			path = "/videos/videos/"
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, c.pexelsAPI+path+m[2], nil)
		if err == nil {
			req.Header.Set("Authorization", c.pexelsKey)
		}
	} else if m := pixabayLink.FindStringSubmatch(link); m != nil && c.pixabayKey != "" {
		site = "Pixabay"
		base := c.pixabayAPI + "/"
		if m[1] == "videos" {
			base = c.pixabayAPI + "/videos/"
		}
		q := url.Values{"key": {c.pixabayKey}, "id": {m[2]}}
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
	}
	if req == nil || err != nil {
		return LinkResult{}, false
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return LinkResult{}, false
	}
	defer resp.Body.Close()
	var body struct {
		TotalHits *int `json:"totalHits"`
	}
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if readErr != nil {
		return LinkResult{}, false
	}
	decodeErr := json.Unmarshal(raw, &body)
	keyProblem := strings.Contains(strings.ToLower(string(raw)), "key")
	res := LinkResult{URL: link, Code: resp.StatusCode}
	switch {
	case resp.StatusCode == http.StatusNotFound,
		resp.StatusCode == http.StatusBadRequest && site == "Pixabay" && !keyProblem,
		site == "Pixabay" && resp.StatusCode == http.StatusOK && decodeErr == nil && body.TotalHits != nil && *body.TotalHits == 0:
		res.Status, res.Detail = "broken", "removed from "+site
	case resp.StatusCode == http.StatusOK:
		res.Status = "ok"
	default:
		return LinkResult{}, false
	}
	return res, true
}

func (c *linkChecker) check(ctx context.Context, link string) LinkResult {
	ctx, cancel := context.WithTimeout(ctx, linkCheckTimeout)
	defer cancel()
	if res, ok := c.stockLink(ctx, link); ok {
		return res
	}
	return checkLink(ctx, c.client, link)
}

func checkLink(ctx context.Context, client *http.Client, link string) LinkResult {
	res := LinkResult{URL: link}

	code, final, err := fetchStatus(ctx, client, http.MethodHead, link)
	if err == nil && linkVerdict(code) != "ok" {
		if c, f, getErr := fetchStatus(ctx, client, http.MethodGet, link); getErr == nil {
			code, final = c, f
		}
	}
	if err != nil {
		code, final, err = fetchStatus(ctx, client, http.MethodGet, link)
	}
	if err != nil {
		var dnsErr *net.DNSError
		switch {
		case errors.As(err, &dnsErr) && dnsErr.IsNotFound:
			res.Status, res.Detail = "broken", "site does not exist"
		case errors.Is(err, context.DeadlineExceeded):
			res.Status, res.Detail = "unsure", "no answer in 10 seconds"
		default:
			res.Status, res.Detail = "unsure", shortErr(err)
		}
		return res
	}
	res.Code = code
	res.Status = linkVerdict(code)
	if final != "" && final != link {
		res.FinalURL = final
	}
	switch {
	case res.Status == "broken":
		res.Detail = fmt.Sprintf("page answers %d", code)
	case res.Status == "unsure":
		res.Detail = fmt.Sprintf("site refused the check (%d), open it yourself", code)
	}
	return res
}

func checkLinks(ctx context.Context, c *linkChecker, links []string) LinkReport {
	report := LinkReport{}
	if len(links) > linkCheckMax {
		report.Skipped = len(links) - linkCheckMax
		links = links[:linkCheckMax]
	}
	report.Links = make([]LinkResult, len(links))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < linkCheckWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				report.Links[i] = c.check(ctx, links[i])
			}
		}()
	}
	for i := range links {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	for _, l := range report.Links {
		switch l.Status {
		case "broken":
			report.Broken++
		case "unsure":
			report.Unsure++
		}
	}
	return report
}

func newLinkClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
}

func handleLinkCheck(w http.ResponseWriter, r *http.Request) {
	if _, err := store.GetProject(r.PathValue("id")); err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	jsonOK(w, checkLinks(r.Context(), newLinkChecker(), extractLinks(body.Text)))
}
