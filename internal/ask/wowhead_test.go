package ask

import (
	"strings"
	"testing"
)

// Synthetic pages shaped like Wowhead's: navigation in HTML, the article only in a script's markup string.
const (
	navHTML    = `<nav>Home Database Tools Navigation Menu</nav>`
	scriptPage = `<html><head><title>Sample guide</title></head><body>` + navHTML +
		`<div id="guide-body"></div><script>WH.markup.printHtml("[h2]Rewards[/h2]\n[ul][li][item=1234 name=\"Sample Totem\"] from [npc=55 name=\"Sample Elder\"][/li]` +
		`[li]Turn in [quest=77][/li][li][url=/forever/item=9]Sample Blade[/url] [b]or[/b] off-hand[/li][/ul]", "guide-body", {});</script></body></html>`
	htmlPage = `<html><body>` + navHTML + `<div class="news-post-body"><h2>Which one</h2><p>Sample text about the pick.</p><ul><li>Sample Ring</li></ul></div></body></html>`
)

func TestWowheadBodyFromScriptMarkup(t *testing.T) {
	got := guideText(scriptPage, true)
	for _, want := range []string{"Rewards", "Sample Totem (item 1234)", "Sample Elder (npc 55)", "quest 77", "- Sample Blade or off-hand"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "[") || strings.Contains(got, "printHtml") {
		t.Errorf("markup left in %q", got)
	}
}

func TestWowheadBodyFromHTML(t *testing.T) {
	got := guideText(htmlPage, true)
	if !strings.Contains(got, "Sample text about the pick.") || !strings.Contains(got, "Sample Ring") {
		t.Errorf("body %q", got)
	}
}

func TestWowheadNavigationDroppedWhenBodyExists(t *testing.T) {
	for _, p := range []string{scriptPage, htmlPage} {
		if got := guideText(p, true); strings.Contains(got, "Navigation Menu") {
			t.Errorf("navigation in %q", got)
		}
	}
}

func TestWowheadFallsBackWithoutMarkup(t *testing.T) {
	if got := guideText(`<body><p>Plain page text</p></body>`, true); got != "Plain page text" {
		t.Errorf("fallback %q", got)
	}
	if got := guideText(scriptPage, false); strings.Contains(got, "Sample Totem") {
		t.Errorf("a non-Wowhead page was read as markup: %q", got)
	}
}
