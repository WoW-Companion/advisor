package ask

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/WoW-Companion/advisor/internal/provider"
)

// Icy Veins is read only at runtime, by the player's own AI client, when the player presses Check Icy
// Veins. Nothing is stored or shipped, and no text of it is copied into this repository.

// IcyTool is the name of the fetch tool the API agent loop gets for that button.
const IcyTool = "icy_veins_fetch"

// icyPrefix and wowheadPrefix are the only parts of the two guide sites the fetch tool may read.
const (
	icyPrefix     = "/wow-forever/"
	wowheadPrefix = "/forever/"
)

// MaxGuideFetches is how many pages one guide check may fetch (a search page counts).
const MaxGuideFetches = 3

// ErrIcyURL is why a fetch was refused.
var ErrIcyURL = errors.New("only https://www.icy-veins.com/wow-forever/ and https://www.wowhead.com/forever/ pages can be fetched")

// AllowedIcyURL parses raw and returns it when it is an https page under icy-veins.com/wow-forever/ or
// wowhead.com/forever/ (its search page included).
func AllowedIcyURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return nil, ErrIcyURL
	}
	prefix := ""
	switch strings.ToLower(u.Hostname()) {
	case "www.icy-veins.com", "icy-veins.com":
		prefix = icyPrefix
	case "www.wowhead.com", "wowhead.com":
		prefix = wowheadPrefix
	default:
		return nil, ErrIcyURL
	}
	if strings.Contains(u.Path, "..") || !strings.HasPrefix(u.Path, prefix) || len(u.Path) == len(prefix) {
		return nil, ErrIcyURL
	}
	return u, nil
}

// GuidePage is one page a guide check read.
type GuidePage struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// GuideCheck is what a guide check did, reported under the answer: the pages read, the searches tried,
// and the fetches that failed. Nothing in Pages and nothing in Errors means nothing matched.
type GuideCheck struct {
	Pages    []GuidePage `json:"pages,omitempty"`
	Searches []string    `json:"searches,omitempty"`
	Errors   []string    `json:"errors,omitempty"`
}

// Used reports whether a guide page was read.
func (g *GuideCheck) Used() bool { return g != nil && len(g.Pages) > 0 }

// Note is what the report says besides the pages read: that no page covers the question (with the
// searches tried) and each failed fetch. "" when pages were read and none failed.
func (g *GuideCheck) Note() string {
	if g == nil {
		return ""
	}
	var parts []string
	if len(g.Pages) == 0 {
		s := "No Icy Veins or Wowhead WoW Forever page covers this."
		if len(g.Searches) > 0 {
			s += " Searches tried: " + strings.Join(g.Searches, "; ") + "."
		}
		parts = append(parts, s)
	}
	for _, e := range g.Errors {
		parts = append(parts, "Couldn't read "+e+".")
	}
	return strings.Join(parts, " ")
}

// Line is the whole report as plain text: "Sources: title (url); …" and the note.
func (g *GuideCheck) Line() string {
	if g == nil {
		return ""
	}
	var parts []string
	if len(g.Pages) > 0 {
		var ps []string
		for _, p := range g.Pages {
			ps = append(ps, p.Title+" ("+p.URL+")")
		}
		parts = append(parts, "Sources: "+strings.Join(ps, "; "))
	}
	if n := g.Note(); n != "" {
		parts = append(parts, n)
	}
	return strings.Join(parts, " ")
}

// CheckReport is what to show under the answer of a question asked with the guide check on: the pages
// read and the note (none matched, a failed fetch, or that the client does not report its reads). Nothing
// when no check ran.
func (u Usage) CheckReport(icy bool) ([]GuidePage, string) {
	if !icy {
		return nil, ""
	}
	if u.Check == nil {
		return nil, "This AI client doesn't report what the guide check read, so the answer's sources are unknown."
	}
	return u.Check.Pages, u.Check.Note()
}

// guideFetch is one attempt of a check.
type guideFetch struct {
	URL, Title, Err string
	Search          bool
}

func isSearchURL(u *url.URL) bool { return strings.Contains(strings.ToLower(u.Path), "search") }

// checkOf is the report of a list of fetches.
func checkOf(fs []guideFetch) *GuideCheck {
	g := &GuideCheck{}
	for _, f := range fs {
		label := f.URL
		if u, err := url.Parse(f.URL); err == nil && f.Search {
			if q := u.Query().Get("q"); q != "" {
				label = u.Hostname() + " search \"" + q + "\""
			}
		}
		switch {
		case f.Err != "":
			g.Errors = append(g.Errors, f.URL+": "+f.Err)
			if f.Search {
				g.Searches = append(g.Searches, label+" (failed)")
			}
		case f.Search:
			g.Searches = append(g.Searches, label)
		default:
			g.Pages = append(g.Pages, GuidePage{Title: f.Title, URL: f.URL})
		}
	}
	return g
}

var titleRE = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// pageTitle is the page's <title>, else a title made of the URL's last path part.
func pageTitle(body, rawURL string) string {
	if m := titleRE.FindStringSubmatch(body); m != nil {
		if t := strings.Join(strings.Fields(html.UnescapeString(tagRE.ReplaceAllString(m[1], " "))), " "); t != "" {
			return t
		}
	}
	return slugTitle(rawURL)
}

// slugTitle is a readable title from the last path part of a URL.
func slugTitle(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	last := u.Path[strings.LastIndex(u.Path, "/")+1:]
	last = strings.TrimSuffix(last, ".html")
	if i := strings.Index(last, "="); i >= 0 {
		last = last[i+1:]
	}
	if last = strings.TrimSpace(strings.ReplaceAll(last, "-", " ")); last != "" {
		return last
	}
	return u.Hostname()
}

// CanBrowse reports whether the client that will answer can read a web page: an API client (the
// advisor gives it the fetch tool) or Claude Code (its own WebFetch). Other CLI clients can't, so the
// Check Icy Veins button is hidden for them.
func CanBrowse(cfg Config) bool {
	return cfg.API != nil || ClientName(cfg.Command) == "claude"
}

// WithBrowse lets Claude Code's own WebFetch read the two guide sites and nothing else: the built-in tool list
// is no longer empty and the one tool is pre-approved for the site. Other argv is returned unchanged.
func WithBrowse(argv, command []string) []string {
	if ClientName(command) != "claude" {
		return argv
	}
	out := append([]string{}, argv...)
	for i := 0; i+1 < len(out); i++ {
		switch out[i] {
		case "--tools":
			if out[i+1] == "" {
				out[i+1] = "WebFetch"
			}
		case "--allowedTools":
			out[i+1] += ",WebFetch(domain:www.icy-veins.com),WebFetch(domain:icy-veins.com),WebFetch(domain:www.wowhead.com),WebFetch(domain:wowhead.com)"
		}
	}
	return out
}

// icyTools adds the fetch tool to an agent loop's tools and remembers the pages it read.
type icyTools struct {
	provider.Tools
	hc    *http.Client
	mu    sync.Mutex
	tries []guideFetch
}

func newIcyTools(inner provider.Tools, hc *http.Client) *icyTools {
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	c := *hc
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 3 {
			return errors.New("too many redirects")
		}
		_, err := AllowedIcyURL(req.URL.String())
		return err
	}
	return &icyTools{Tools: inner, hc: &c}
}

func (t *icyTools) List(ctx context.Context) ([]provider.ToolDef, error) {
	defs, err := t.Tools.List(ctx)
	if err != nil {
		return nil, err
	}
	return append(defs, provider.ToolDef{Name: IcyTool,
		Description: "Read one WoW Forever guide page as plain text, to refine tactics: an https://www.icy-veins.com/wow-forever/ page or an https://www.wowhead.com/forever/ page, and the Wowhead search page https://www.wowhead.com/forever/search?q=<words> to find the right page first. At most 3 fetches per check. Any other address is refused.",
		Schema:      json.RawMessage(`{"type":"object","properties":{"url":{"type":"string","description":"the guide page, https://www.icy-veins.com/wow-forever/... or https://www.wowhead.com/forever/..."}},"required":["url"]}`)}), nil
}

func (t *icyTools) Call(ctx context.Context, name string, args json.RawMessage) (string, bool, error) {
	if name != IcyTool {
		return t.Tools.Call(ctx, name, args)
	}
	var in struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(args, &in) != nil {
		return "the arguments weren't valid JSON", true, nil
	}
	t.mu.Lock()
	n := len(t.tries)
	t.mu.Unlock()
	if n >= MaxGuideFetches {
		return "the limit of 3 fetches for this check is used up; answer from what you have read", true, nil
	}
	u, err := AllowedIcyURL(in.URL)
	if err != nil {
		t.record(guideFetch{URL: strings.TrimSpace(in.URL), Err: "refused (" + err.Error() + ")"})
		return err.Error(), true, nil
	}
	f := guideFetch{URL: u.String(), Search: isSearchURL(u)}
	text, isErr := t.fetch(ctx, u, &f)
	t.record(f)
	return text, isErr, nil
}

func (t *icyTools) record(f guideFetch) {
	t.mu.Lock()
	t.tries = append(t.tries, f)
	t.mu.Unlock()
}

// fetch reads u; a failure is put in f.Err.
func (t *icyTools) fetch(ctx context.Context, u *url.URL, f *guideFetch) (string, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		f.Err = err.Error()
		return f.Err, true
	}
	req.Header.Set("User-Agent", "wowc-advisor")
	resp, err := t.hc.Do(req)
	if err != nil {
		f.Err = "the page couldn't be read"
		return "couldn't read the page", true
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		f.Err = "the page answered " + resp.Status
		return f.Err, true
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	f.Title = pageTitle(string(body), f.URL)
	return pageText(string(body), 20000), false
}

// Check is what the fetches of this check found.
func (t *icyTools) Check() *GuideCheck {
	t.mu.Lock()
	defer t.mu.Unlock()
	return checkOf(t.tries)
}

var (
	dropBlocks = regexp.MustCompile(`(?is)<(script|style|noscript|svg|nav|footer|header)\b.*?</(script|style|noscript|svg|nav|footer|header)>`)
	tagRE      = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRE    = regexp.MustCompile(`[ \t\r\f\v]+`)
	lineRE     = regexp.MustCompile(`\n\s*\n+`)
)

// pageText is html reduced to its text, cut at max runes.
func pageText(h string, max int) string {
	h = dropBlocks.ReplaceAllString(h, " ")
	h = regexp.MustCompile(`(?i)</?(p|div|li|h[1-6]|br|tr|ul|ol|table)\b[^>]*>`).ReplaceAllString(h, "\n")
	h = html.UnescapeString(tagRE.ReplaceAllString(h, " "))
	h = lineRE.ReplaceAllString(spaceRE.ReplaceAllString(h, " "), "\n")
	h = strings.TrimSpace(h)
	if r := []rune(h); len(r) > max {
		h = string(r[:max])
	}
	return h
}
