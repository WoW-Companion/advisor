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
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/WoW-Companion/advisor/internal/provider"
)

// Guide pages (Icy Veins and Wowhead, both WoW Forever only) are read only at runtime, by the player's own
// AI client: when the player presses Check guides, or by itself when the advisor's data has no answer and
// the player's setting allows it. Nothing is stored or shipped, and no text of them is copied into this
// repository.

// GuideTool is the name of the fetch tool the API agent loop gets.
const GuideTool = "guide_fetch"

// MaxGuideFetches is how many fetches one answer may make
// (one search plus up to three pages).
const MaxGuideFetches = 4

// guideSites are the only parts of the web the fetch tool may read: host and path prefix.
var guideSites = []struct {
	hosts  []string
	prefix string
}{
	{[]string{"www.icy-veins.com", "icy-veins.com"}, "/wow-forever/"},
	{[]string{"www.wowhead.com", "wowhead.com"}, "/forever/"},
}

// ErrGuideURL is why a fetch was refused.
var ErrGuideURL = errors.New("only https://www.icy-veins.com/wow-forever/ and https://www.wowhead.com/forever/ pages can be fetched")

// AllowedGuideURL parses raw and returns it when it is an https page under icy-veins.com/wow-forever/ or
// wowhead.com/forever/ (its search, news, item, quest and npc pages included).
func AllowedGuideURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || strings.Contains(u.Path, "..") {
		return nil, ErrGuideURL
	}
	h := strings.ToLower(u.Hostname())
	for _, s := range guideSites {
		if slices.Contains(s.hosts, h) && strings.HasPrefix(u.Path, s.prefix) && len(u.Path) > len(s.prefix) {
			return u, nil
		}
	}
	return nil, ErrGuideURL
}

// guideSite names the site of an allowed guide URL.
func guideSite(u *url.URL) string {
	if strings.HasSuffix(strings.ToLower(u.Hostname()), "wowhead.com") {
		return "Wowhead"
	}
	return "Icy Veins"
}

// CanBrowse reports whether the client that will answer can read a web page: an API client (the
// advisor gives it the fetch tool) or Claude Code (its own WebFetch). Other CLI clients can't, so the
// Check guides button is hidden for them.
func CanBrowse(cfg Config) bool {
	return cfg.API != nil || ClientName(cfg.Command) == "claude"
}

// WithBrowse lets Claude Code's own WebFetch read Icy Veins and nothing else: the built-in tool list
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

// guideTools adds the fetch tool to an agent loop's tools and remembers the pages it read.
type guideTools struct {
	provider.Tools
	hc    *http.Client
	mu    sync.Mutex
	pages []Source
	tries int
	// searches are the search pages read to find a page; errs the fetches that failed (refused, HTTP error)
	searches, errs []string
}

// Source is a guide page an answer read: its title and address.
type Source struct{ Title, URL string }

func newGuideTools(inner provider.Tools, hc *http.Client) *guideTools {
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	c := *hc
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 3 {
			return errors.New("too many redirects")
		}
		_, err := AllowedGuideURL(req.URL.String())
		return err
	}
	return &guideTools{Tools: inner, hc: &c}
}

func (t *guideTools) List(ctx context.Context) ([]provider.ToolDef, error) {
	defs, err := t.Tools.List(ctx)
	if err != nil {
		return nil, err
	}
	return append(defs, provider.ToolDef{Name: GuideTool,
		Description: "Read one WoW Forever guide page as plain text: an https://www.icy-veins.com/wow-forever/ page, or an https://www.wowhead.com/forever/ page (search?q=..., news/, item=, quest=, npc=). Any other address is refused; at most 4 fetches per answer (one search plus three pages). For a which-of-two or which-to-pick question, open a Wowhead news article or guide whose title names both options.",
		Schema:      json.RawMessage(`{"type":"object","properties":{"url":{"type":"string","description":"the guide page, https://www.icy-veins.com/wow-forever/... or https://www.wowhead.com/forever/..."}},"required":["url"]}`)}), nil
}

func (t *guideTools) Call(ctx context.Context, name string, args json.RawMessage) (string, bool, error) {
	if name != GuideTool {
		return t.Tools.Call(ctx, name, args)
	}
	var in struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(args, &in) != nil {
		return "the arguments weren't valid JSON", true, nil
	}
	u, err := AllowedGuideURL(in.URL)
	if err != nil {
		t.fail(strings.TrimSpace(in.URL) + " (refused)")
		return err.Error(), true, nil
	}
	t.mu.Lock()
	t.tries++
	over := t.tries > MaxGuideFetches
	t.mu.Unlock()
	if over {
		return "that is enough pages for one answer; answer from what you have read", true, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		t.fail(u.String() + " (" + err.Error() + ")")
		return err.Error(), true, nil
	}
	req.Header.Set("User-Agent", "wowc-advisor")
	resp, err := t.hc.Do(req)
	if err != nil {
		t.fail(u.String() + " (couldn't be reached)")
		return "couldn't read the page", true, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.fail(u.String() + " (the page answered " + resp.Status + ")")
		return "the page answered " + resp.Status, true, nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	t.mu.Lock()
	if isSearchURL(u) {
		t.searches = append(t.searches, u.String())
	} else {
		t.pages = append(t.pages, Source{Title: pageTitle(string(body), guideSite(u)), URL: u.String()})
	}
	t.mu.Unlock()
	return guideText(string(body), guideSite(u) == "Wowhead"), false, nil
}

// Pages are the guide pages read, in order.
func (t *guideTools) Pages() []Source {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]Source(nil), t.pages...)
}

func (t *guideTools) fail(what string) {
	t.mu.Lock()
	t.errs = append(t.errs, what)
	t.mu.Unlock()
}

// Note is what the check reports besides the pages read: that none matched (with the searches tried) and
// each fetch that failed.
func (t *guideTools) Note() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return CheckNote(t.pages, t.searches, t.errs)
}

func isSearchURL(u *url.URL) bool { return strings.HasSuffix(u.Path, "/search") }

// CheckNote is the line a guide check adds under its answer besides the Sources line: "No Icy Veins or
// Wowhead WoW Forever page covers this" (and the searches tried) when no page was read, and each fetch that
// failed. "" when pages were read and none failed.
func CheckNote(pages []Source, searches, errs []string) string {
	var parts []string
	if len(pages) == 0 {
		s := "No Icy Veins or Wowhead WoW Forever page covers this."
		if len(searches) > 0 {
			s += " Searches tried: " + strings.Join(searches, "; ") + "."
		}
		parts = append(parts, s)
	}
	if len(errs) > 0 {
		parts = append(parts, "Couldn't read: "+strings.Join(errs, "; ")+".")
	}
	return strings.Join(parts, " ")
}

// WithCheckNote ends the answer with the note, once.
func WithCheckNote(answer, note string) string {
	if note == "" || strings.Contains(answer, note) {
		return answer
	}
	return strings.TrimRight(answer, " \n") + "\n\n" + note
}

var titleRE = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// pageTitle is the page's <title> as one short plain line, the site's name when it has none.
func pageTitle(h, site string) string {
	m := titleRE.FindStringSubmatch(h)
	if m == nil {
		return site
	}
	t := strings.Join(strings.Fields(html.UnescapeString(tagRE.ReplaceAllString(m[1], " "))), " ")
	t = strings.NewReplacer("[", "(", "]", ")").Replace(t)
	if r := []rune(t); len(r) > 90 {
		t = string(r[:90])
	}
	if t == "" {
		return site
	}
	return t
}

// SourcesLine is the line that ends an answer which read guide pages: "Sources: [title](url), ..."; ""
// when none were read. It comes from what was fetched, never from the model.
func SourcesLine(pages []Source) string {
	var parts []string
	for _, p := range pages {
		parts = append(parts, "["+p.Title+"]("+p.URL+")")
	}
	if len(parts) == 0 {
		return ""
	}
	return "Sources: " + strings.Join(parts, ", ")
}

// WithSources ends the answer with the sources line, once.
func WithSources(answer string, pages []Source) string {
	line := SourcesLine(pages)
	if line == "" || strings.Contains(answer, line) {
		return answer
	}
	return strings.TrimRight(answer, " \n") + "\n\n" + line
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

// IcyPage is the first Icy Veins guide page among urls, "" when none (a URL a client's own tool read is
// checked the same way the fetch tool checks it).
func IcyPage(urls []string) string {
	for _, u := range urls {
		if p, err := AllowedGuideURL(u); err == nil && guideSite(p) == "Icy Veins" {
			return p.String()
		}
	}
	return ""
}

// GuidePages are the allowed guide pages among urls (what a client's own tool read), as sources.
func GuidePages(urls []string) []Source {
	var out []Source
	for _, u := range urls {
		if p, err := AllowedGuideURL(u); err == nil && !isSearchURL(p) {
			out = append(out, Source{Title: guideSite(p), URL: p.String()})
		}
	}
	return out
}

// GuideSearches are the allowed search pages among urls.
func GuideSearches(urls []string) []string {
	var out []string
	for _, u := range urls {
		if p, err := AllowedGuideURL(u); err == nil && isSearchURL(p) {
			out = append(out, p.String())
		}
	}
	return out
}
