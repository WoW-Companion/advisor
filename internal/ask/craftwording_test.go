package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

// A summoning stone or a summon to the dungeon, said without "meeting" or "summoning" or with "me", is a stone question; a stone that is no summoning stone is not.
func TestSummonWordingsAreStoneQuestions(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"Can a warlock summon me to the dungeon instead of the stone?", true},
		{"Which warlock spell summons us?", true},
		{"Is the Maraudon stone inside or outside the dungeon?", true},
		{"Where do I find the BRD stone?", true},
		{"What level is the Stone Guard in Uldaman?", false},
		{"Which warlock spell summons my imp for me?", false},
	} {
		if got := SummonStoneFacts(nil, tc.q) != ""; got != tc.want {
			t.Errorf("%q: stone facts = %v, want %v", tc.q, got, tc.want)
		}
	}
}

// A disenchant said as "break down" of green or blue gear, and a skill question that names Enchanting by number or by who can do it, are disenchant questions and may read the guide.
func TestDisenchantSkillWordings(t *testing.T) {
	for _, tc := range []struct {
		q          string
		asked, ski bool
	}{
		{"What is the minimum enchanting skill to break down uncommon gear?", true, true},
		{"Can anyone disenchant or only enchanters?", true, true},
		{"Can I shatter a green dagger at enchanting 20?", true, true},
		{"What does a level 35 green armor disenchant into?", true, false},
		{"Can I break down a stack of linen cloth?", false, false},
	} {
		if got := disenchantAsked(tc.q); got != tc.asked {
			t.Errorf("%q: disenchant question = %v, want %v", tc.q, got, tc.asked)
		}
		if got := DisenchantSkillAsked(tc.q); got != tc.ski {
			t.Errorf("%q: skill question = %v, want %v", tc.q, got, tc.ski)
		}
	}
}

// A level a player reads on a green item is its required level; the bands are by item level, so the facts say so and give no band for it. An item level given keeps its band line.
func TestDisenchantRequiredLevelIsNoBand(t *testing.T) {
	ds := store.New(store.ReaderSource{})
	got := DisenchantFacts(ds, "What does a level 35 green armor disenchant into?")
	if !strings.Contains(got, `"level 35" with no item level is the item's required level`) {
		t.Errorf("no required level line:\n%s", got)
	}
	if got := DisenchantFacts(ds, "What does a green armor of item level 35 disenchant into?"); strings.Contains(got, "required level") {
		t.Errorf("an item level got the required level line:\n%s", got)
	}
}

type craftWordingRow struct {
	Name       string `parquet:"name"`
	Skill      string `parquet:"skill_line_name"`
	LearnSkill int16  `parquet:"learn_skill"`
	Source     string `parquet:"learn_skill_source"`
	Creates    int32  `parquet:"creates_item_id"`
}

// "Elixir of Detect Lesser Invisibility" names a demon's ability and is no warlock minion question; a succubus's own spell still is.
func TestDetectInvisibilityElixirIsNoMinionQuestion(t *testing.T) {
	if got := LimitFacts("How do I make Elixir of Detect Lesser Invisibility?"); strings.Contains(got, "Warlock minions:") {
		t.Errorf("the elixir got the minion line:\n%s", got)
	}
	if got := LimitFacts("What does the succubus's Lesser Invisibility do?"); !strings.Contains(got, "Warlock minions:") {
		t.Errorf("the succubus spell lost the minion line:\n%s", got)
	}
}

// Which profession makes armor kits, asked of a tailor or as "how do I make them", gets the kit list; and "what kit should I use" gets the kit rules line.
func TestArmorKitWordings(t *testing.T) {
	for _, q := range []string{"Can a tailor make an armor kit?", "How do I make armor kits as a leatherworker?"} {
		if !kitMakerAsk.MatchString(q) {
			t.Errorf("%q: not a question of who makes the kits", q)
		}
	}
	if kitMakerAsk.MatchString("How do I make Heavy Armor Kit?") {
		t.Error("one named kit is no list of kits")
	}
	if got := LimitFacts("What armor kit should I use at level 40?"); !strings.Contains(got, "Armor kits:") {
		t.Errorf("no armor kit line:\n%s", got)
	}
}

// The elixirs of Alchemy and the recipes of Engineering a skill reaches are listed, the ones nearest the skill kept, each with its learn skill; a recipe above the skill and a question with no skill are not.
func TestSkillListsOfElixirsAndGadgets(t *testing.T) {
	rows := []craftWordingRow{
		{"Elixir of Minor Force", "Alchemy", 1, "estimate", 0}, {"Elixir of Wisdom", "Alchemy", 90, "trainer", 0}, {"Elixir of Agility", "Alchemy", 185, "trainer", 0}, {"Minor Healing Potion", "Alchemy", 1, "trainer", 0},
		{"Goblin Land Mine", "Engineering", 195, "recipe_item", 0}, {"Flash Bomb", "Engineering", 185, "recipe_item", 0}, {"Mechanical Squirrel", "Engineering", 75, "recipe_item", 0},
	}
	ds := store.New(store.ReaderSource{"recipes": table(t, rows)})
	got := strings.Join(craftListLines(ds, strings.ToLower("Which elixir do I learn at 100 alchemy?")), "\n")
	for _, want := range []string{"Alchemy elixirs learned at skill 100 or lower", "Elixir of Wisdom (skill 90)", "Elixir of Minor Force (skill 1)*"} {
		if !strings.Contains(got, want) {
			t.Errorf("elixir list lacks %q:\n%s", want, got)
		}
	}
	for _, not := range []string{"Elixir of Agility", "Minor Healing Potion"} {
		if strings.Contains(got, not) {
			t.Errorf("elixir list holds %q:\n%s", not, got)
		}
	}
	got = strings.Join(craftListLines(ds, strings.ToLower("What engineering gadget can I make at skill 190?")), "\n")
	if !strings.Contains(got, "Flash Bomb (skill 185)") || !strings.Contains(got, "Mechanical Squirrel (skill 75)") || strings.Contains(got, "Goblin Land Mine") {
		t.Errorf("gadget list at 190:\n%s", got)
	}
	for _, q := range []string{"Which elixirs does the alchemy trainer teach?", "Which elixir is best for a mage?", "Where do I learn Elixir of Wisdom in alchemy at skill 90?"} {
		if craftListAsk(q) {
			t.Errorf("%q: asked for a skill list", q)
		}
	}
}

// An item an Engineering recipe makes is named in plain words and still gets its tooltip; an item no recipe makes does not.
func TestEngineeringProduct(t *testing.T) {
	ds := store.New(store.ReaderSource{"recipes": table(t, []craftWordingRow{{"Gnomish Shrink Ray", "Engineering", 205, "estimate", 10716}, {"Elixir of Agility", "Alchemy", 185, "trainer", 8949}})})
	if !engineeringProduct(ds, 10716) {
		t.Error("the Shrink Ray is an engineering product")
	}
	if engineeringProduct(ds, 8949) || engineeringProduct(ds, 1) {
		t.Error("an elixir or an unknown item is no engineering product")
	}
}
