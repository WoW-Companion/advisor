package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

// What a vendor pays or charges for an item named in plain words (no link) is that item row's sell and buy price, as it is for a linked item; a craft's cost, a level and a question that names no item add no line.
func TestVendorPriceOfPlainNamedItem(t *testing.T) {
	ds := store.NewDir("../../testdata/tradeskills_snapshot")
	for _, tc := range []struct{ q, want string }{
		{"How much does Linen Cloth sell for to a vendor?", "- Linen Cloth: item level 5"},
	} {
		got := ItemTooltipFacts(ds, tc.q)
		if !strings.Contains(got, tc.want) || !strings.Contains(got, "sells to a vendor for") {
			t.Errorf("ItemTooltipFacts(%q) = %q, want a price line with %q", tc.q, got, tc.want)
		}
		if mat := MaterialUseFacts(ds, tc.q); mat != "" {
			t.Errorf("MaterialUseFacts(%q) = %q, want none: a price question is no crafting question", tc.q, mat)
		}
	}
	for _, q := range []string{"How much does it cost to make Linen Cloth?", "What level do I need to use Linen Cloth?"} {
		if got := ItemTooltipFacts(ds, q); strings.Contains(got, "sells to a vendor for") {
			t.Errorf("ItemTooltipFacts(%q) = %q, want no price line", q, got)
		}
	}
}

// A repair price question is no recipe question, and what a rare elite drops is no vendor rule.
func TestRepairCostAndRareDropLines(t *testing.T) {
	ds := store.NewDir("../../testdata/tradeskills_snapshot")
	if got := MaterialUseFacts(ds, "How much does an anvil repair cost for a level 60 warrior?"); got != "" {
		t.Errorf("a repair cost question got a crafting line: %q", got)
	}
	if got := LimitFacts("How much does a rare elite drop?"); strings.Contains(got, "Vendor rules:") || !strings.Contains(got, "Rare spawns and named elites:") {
		t.Errorf("LimitFacts of a rare elite's drop = %q", got)
	}
	if got := LimitFacts("How much does a vendor pay for a rare item?"); !strings.Contains(got, "Vendor rules:") {
		t.Errorf("a vendor's price for a rare-quality item lost the vendor rules line")
	}
}

// Which ore or herb a bar or potion is made from, and which potions take a herb, are recipe rows' questions: no guide page is needed; a node's zone still is.
func TestRecipeMaterialQuestionsKeepNoGuideLookup(t *testing.T) {
	for _, q := range []string{"What ore makes Bronze?", "Which herbs make a Great Rage Potion?", "Which potions use Briarthorn?"} {
		if GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is true, want false: the recipe rows answer it", q)
		}
	}
	for _, q := range []string{"Which ore is in Tanaris?", "Where do I find Briarthorn?"} {
		if !GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is false, want true: a node's zone is a guide page's", q)
		}
	}
}
