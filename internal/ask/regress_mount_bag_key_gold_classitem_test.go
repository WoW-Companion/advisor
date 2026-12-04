package ask

import (
	"strings"
	"testing"
)

// TestLimitFactsMountBagKeyGoldClassItemWordings: a mount, bag, key, gold and class quest item question in the words below gets its line, and the gold line offers a guide page.
func TestLimitFactsMountBagKeyGoldClassItemWordings(t *testing.T) {
	for _, tc := range []struct{ q, mark string }{
		{"What do I need to learn in order to use my ram?", "Riding and mounts:"},
		{"Is the paladin horse free?", "Riding and mounts:"},
		{"How much space is in the bank?", "Bag and bank size:"},
		{"Do I need to buy the key ring?", "Bag and bank size:"},
		{"Which item opens the way into Onyxia's Lair?", "Dungeon keys and attunements:"},
		{"Is there an item that lets me bypass the Stratholme gate?", "Dungeon keys and attunements:"},
		{"What do I turn in to get into Molten Core?", "Dungeon keys and attunements:"},
		{"What item is needed for the Temple of Atal'Hakkar?", "Dungeon keys and attunements:"},
		{"Which item do I need for the Blackrock Depths Lyceum door?", "Dungeon keys and attunements:"},
		{"What do I need before the Naxxramas raid?", "Dungeon keys and attunements:"},
		{"How rich should I be at level 40?", "Gold targets:"},
		{"How many silver should I have at 10?", "Gold targets:"},
		{"How much will levelling cost me in gold?", "Gold targets:"},
		{"How much gold does a player normally have at level 50?", "Gold targets:"},
		{"How much do I need to save for my epic mount?", "Gold targets:"},
		{"What gold do I need before level 40?", "Gold targets:"},
		{"How many gold for riding lessons plus a horse at 40?", "Gold targets:"},
		{"What quest item do paladins need for their level 12 quest?", "Class quest chains:"},
	} {
		facts := LimitFacts(tc.q)
		if !strings.Contains(facts, tc.mark) {
			t.Errorf("LimitFacts(%q) lacks %q:\n%s", tc.q, tc.mark, facts)
		}
		if !GuideLookup(tc.q) {
			t.Errorf("GuideLookup(%q) = false, want a guide page offered", tc.q)
		}
	}
	// What to turn in to enter a raid is no tier set token question; a token asked by name still is.
	if f := LimitFacts("What do I turn in to get into Molten Core?"); strings.Contains(f, "Tier set tokens:") {
		t.Errorf("an entry question got the tier token line:\n%s", f)
	}
	if f := LimitFacts("Which boss drops the tier 1 token and who do I turn it in to?"); !strings.Contains(f, "Tier set tokens:") {
		t.Errorf("a tier token question lost its line:\n%s", f)
	}
}

// TestLimitFactsMountBagKeyGoldClassItemQuiet: wordings near the ones above that ask no such thing add no line.
func TestLimitFactsMountBagKeyGoldClassItemQuiet(t *testing.T) {
	for _, tc := range []struct{ q, mark string }{
		{"What do I need to learn to use my pet ram?", "Riding and mounts:"},
		{"How much space is left in my bags?", "Bag and bank size:"},
		{"Where do I get a key to my house?", "Dungeon keys and attunements:"},
		{"How much gold did I make today?", "Gold targets:"},
		{"Which item do I need for the Deadmines quest turn in?", "Dungeon keys and attunements:"},
	} {
		if f := LimitFacts(tc.q); strings.Contains(f, tc.mark) {
			t.Errorf("LimitFacts(%q) wrongly has %q:\n%s", tc.q, tc.mark, f)
		}
	}
}

// TestGatherGuideNotForWhatAnOreMakes: which ore or herb makes a bar or a potion is the recipe rows' question, no node zone to read a guide page for; a zone asked of an ore still is.
func TestGatherGuideNotForWhatAnOreMakes(t *testing.T) {
	for _, q := range []string{"What ore makes Bronze?", "Which herbs make a Great Rage Potion?"} {
		if gatherGuideQuestion(q) {
			t.Errorf("gatherGuideQuestion(%q) = true, want false", q)
		}
	}
	for _, q := range []string{"Which ore is in Tanaris?", "Which herbs are in Ashenvale?"} {
		if !gatherGuideQuestion(q) {
			t.Errorf("gatherGuideQuestion(%q) = false, want true", q)
		}
	}
}
