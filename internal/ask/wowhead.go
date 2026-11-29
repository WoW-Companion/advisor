package ask

import (
	"encoding/json"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// Wowhead renders a guide or news body from square-bracket markup passed as a string to a script call
// (WH.markup.printHtml("<markup>", "guide-body", {...})), so the text is inside a <script> block that the
// plain reader drops. wowheadBody pulls that string out and turns the markup into plain text lines.

// bodyChars is how much of an article body is returned; other pages keep the smaller page cap.
const (
	pageChars = 20000
	bodyChars = 40000
)

var (
	// printCallRE is the start of a markup render call; its first argument is a JS string literal.
	printCallRE = regexp.MustCompile(`(?i)\bprintHtml\s*\(\s*["']`)
	// bodyElemRE is the opening tag of a guide-body or news-post element, else <main> or <article>.
	bodyElemRE = regexp.MustCompile(`(?is)<(div|section|article)\b[^>]*(?:id|class)\s*=\s*["'][^"']*(?:guide-body|news-post|article-body)[^"']*["'][^>]*>`)
	mainElemRE = regexp.MustCompile(`(?is)<(main|article)\b[^>]*>.*?</(main|article)>`)

	refRE      = regexp.MustCompile(`(?i)\[(item|npc|quest|spell|zone|achievement|object|faction)=(\d+)([^\]]*)\]`)
	refNameRE  = regexp.MustCompile(`(?i)\bname\s*=\s*(?:"([^"]*)"|'([^']*)'|(\S+))`)
	urlRE      = regexp.MustCompile(`(?is)\[url[^\]]*\](.*?)\[/url\]`)
	blockRE    = regexp.MustCompile(`(?i)\[/?(h[1-6]|p|ul|ol|table|tr|br|tabs|tab|toc|div|hr|minibox|quote|pad|ad|li)\b[^\]]*\]`)
	liRE       = regexp.MustCompile(`(?i)\[li[^\]]*\]`)
	cellRE     = regexp.MustCompile(`(?i)\[/?(td|th)\b[^\]]*\]`)
	markupTag  = regexp.MustCompile(`(?i)\[/?[a-z][a-z0-9-]*(?:[= ][^\]]*)?\]`)
	closeRefRE = regexp.MustCompile(`(?i)\[/(item|npc|quest|spell|zone|achievement|object|faction)\]`)
)

// guideText is the text of a fetched page: for Wowhead, the article body when there is one; otherwise
// (and for Icy Veins) the page's visible text.
func guideText(h string, wowhead bool) string {
	if wowhead {
		if b := wowheadBody(h); b != "" {
			return capRunes(b, bodyChars)
		}
	}
	return pageText(h, pageChars)
}

// wowheadBody is the article body of a Wowhead page as plain text lines, "" when none is found.
func wowheadBody(h string) string {
	best := ""
	for _, loc := range printCallRE.FindAllStringIndex(h, -1) {
		quote := h[loc[1]-1]
		lit, ok := jsString(h[loc[1]-1:], quote)
		if !ok {
			continue
		}
		if t := markupText(lit); len(t) > len(best) {
			best = t
		}
	}
	if best != "" {
		return best
	}
	if loc := bodyElemRE.FindStringIndex(h); loc != nil {
		if t := pageText(h[loc[0]:], bodyChars); t != "" {
			return t
		}
	}
	if m := mainElemRE.FindString(h); m != "" {
		return pageText(m, bodyChars)
	}
	return ""
}

// jsString reads the JS string literal that starts at s[0] (a quote) and returns its unescaped value.
func jsString(s string, quote byte) (string, bool) {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case quote:
			lit := s[:i+1]
			if quote == '\'' {
				lit = `"` + strings.NewReplacer(`\'`, `'`, `"`, `\"`).Replace(lit[1:len(lit)-1]) + `"`
			}
			// JS allows escapes JSON doesn't (\x41, \'): fix the common one and give up on the rest.
			var out string
			if json.Unmarshal([]byte(lit), &out) != nil {
				if u, err := strconv.Unquote(lit); err == nil {
					return u, true
				}
				return "", false
			}
			return out, true
		}
	}
	return "", false
}

// markupText converts Wowhead's bracket markup to plain text lines, keeping item, NPC and quest names
// (or their ids when the markup holds no name).
func markupText(m string) string {
	m = urlRE.ReplaceAllString(m, "$1")
	m = refRE.ReplaceAllStringFunc(m, func(s string) string {
		g := refRE.FindStringSubmatch(s)
		kind, id := strings.ToLower(g[1]), g[2]
		if n := refNameRE.FindStringSubmatch(g[3]); n != nil {
			return n[1] + n[2] + n[3] + " (" + kind + " " + id + ")"
		}
		return kind + " " + id
	})
	m = closeRefRE.ReplaceAllString(m, "")
	m = liRE.ReplaceAllString(m, "\n- ")
	m = cellRE.ReplaceAllString(m, " | ")
	m = blockRE.ReplaceAllString(m, "\n")
	m = markupTag.ReplaceAllString(m, "")
	m = html.UnescapeString(tagRE.ReplaceAllString(m, " "))
	m = strings.ReplaceAll(m, `\n`, "\n")
	m = lineRE.ReplaceAllString(spaceRE.ReplaceAllString(m, " "), "\n")
	lines := strings.Split(m, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return strings.TrimSpace(lineRE.ReplaceAllString(strings.Join(lines, "\n"), "\n"))
}

func capRunes(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return string(r[:max])
	}
	return s
}
