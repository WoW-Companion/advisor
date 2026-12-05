package ask

import (
	"strings"
	"testing"
)

// TestMinionSpell: a warlock's Infernal, Doomguard and Incubus are the spells that summon them, so the level of the spell is found; an Infernal Stone and a minion's own spell are left as they are.
func TestMinionSpell(t *testing.T) {
	for _, tc := range []struct{ q, want string }{
		{"When can a warlock summon an Infernal?", "When can a warlock Inferno?"},
		{"When does a warlock get a Doomguard?", "When does a warlock get a Ritual of Doom?"},
		{"When do I get an incubus?", "When do I get an summon incubus?"},
		{"What do I need for an infernal stone?", "What do I need for an infernal stone?"},
		{"Does my Imp's Firebolt scale?", "Does my Imp's Firebolt scale?"},
	} {
		if got := minionSpell(tc.q); got != tc.want {
			t.Errorf("%q: %q, want %q", tc.q, got, tc.want)
		}
	}
}

// TestAuctionUseAsk: what to put on the Auction House, and the level to use it, get the Auction House line; a bag or a bank question does not.
func TestAuctionUseAsk(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"What should I put on the auction house as a skinner at level 30?", true},
		{"What level can I use the auction house?", true},
		{"What should I farm for the AH at level 40?", true},
		{"What should I put in my bank?", false},
		{"What level can I use Heavy Quiver?", false},
	} {
		if got := strings.Contains(LimitFacts(tc.q), "Auction House:"); got != tc.want {
			t.Errorf("%q: Auction House line %v, want %v", tc.q, got, tc.want)
		}
	}
}

// TestQuiverList: the quivers and ammo pouches of the data are told lowest level first with the level each needs and its buy price.
func TestQuiverList(t *testing.T) {
	got := quiverList(map[int64][]quiverRow{
		2: {{"Heavy Quiver", 30, 2000}, {"Light Quiver", 1, 4}},
		3: {{"Thick Leather Ammo Pouch", 40, 4000}},
	})
	for _, w := range []string{"Quivers (arrows) the data lists: Light Quiver (needs level 1, buy price 4c); Heavy Quiver (needs level 30, buy price 20s).", "Ammo pouches (bullets) the data lists: Thick Leather Ammo Pouch (needs level 40, buy price 40s)."} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in %q", w, got)
		}
	}
	if quiverList(nil) != "" {
		t.Error("no quiver rows, no list")
	}
}

// TestRecipeAndRankWordings: the wordings of a recipe's teacher, a recipe's skill range, the level a profession is learned at and the visit to a profession trainer.
func TestRecipeAndRankWordings(t *testing.T) {
	for _, tc := range []struct {
		name string
		got  bool
		want bool
	}{
		{"who teaches", recipeWhoAsk.MatchString("Who teaches Crippling Poison?"), true},
		{"where do I buy", recipeWhoAsk.MatchString("Where do I buy the recipe for Spider Sausage?"), true},
		{"a plain skill", recipeWhoAsk.MatchString("What does Spider Sausage need?"), false},
		{"skill range", skillColorAsk.MatchString("What skill range do I cook Roasted Boar Meat from?"), true},
		{"skill alone", skillColorAsk.MatchString("What skill do I cook Roasted Boar Meat at?"), false},
		{"level to learn", rankLearnLevel.MatchString("what level do i need to learn cooking?"), true},
		{"visit the trainer", rankLearnLevel.MatchString("when should i go back to the cooking trainer?"), true},
		{"a spell level names no profession", len(professionsNamed(" what level do i learn fireball? ")) > 0, false},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}
