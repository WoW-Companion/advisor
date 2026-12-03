package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline profession specialization, skill-up colour, weapon skill, language and mount speed benchmark: what the advisor puts before the model when a player asks how a profession specialization is
// chosen or dropped, what colour a recipe is at a skill (and when it turns yellow, green or grey), where a Weapon Master stands, what a weapon skill costs and how far it goes, what language a race speaks,
// and how fast a mount is, beside the dataset's rows and the game, with no network. It adds to the specialization, skill-colour, weapon, racial and riding benchmarks: the questions asked in a second wording
// (unlearn a specialization, a recipe named by the item it makes, a weapon master in a city, "swords" with no hand, a mount by its name, a speed in percent). The recipe colours are read from
// testdata/tradeskills_snapshot (recipes: learn_skill, yellow_skill, grey_skill) and the weapon masters from testdata/usability_snapshot (weapon_masters). The dataset holds no specialization, language, mount
// speed or weapon skill cap, so a case on those checks the advisor says so and names none from memory; the game's own values are listed as data findings. A difference the dataset's gap causes is marked
// "(data)". A row marked "before" gave the model the wrong or no line before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	scwSpecSrc    = "game profession specializations (Warcraft Wiki: Blacksmithing Armorsmith and Weaponsmith with Swordsmith, Axesmith and Hammersmith; Leatherworking Dragonscale, Elemental and Tribal; Engineering Gnomish and Goblin); the dataset has no specialization, branch or trainer row"
	scwColorSrc   = "dataset recipes (learn_skill, yellow_skill, grey_skill); game: green halfway between yellow and grey (Warcraft Wiki, Profession skill)"
	scwWeaponSrc  = "dataset weapon_skills (learnable per class), weapon_masters (name, city, cost); game: Warcraft Wiki, Weapon skill and Weapon Master"
	scwRankSrc    = "game weapon skill (Warcraft Wiki: a skill is capped at five times the character's level and rises by use); the dataset has no weapon skill rank or cap"
	scwLangSrc    = "game languages (Warcraft Wiki, Languages: Common for the Alliance, Orcish for the Horde, each race its own language); the dataset has no language, language skill or trainer row"
	scwMountSrc   = "game mount speed (Warcraft Wiki, Riding: 60% faster at level 40, 100% faster at level 60); the dataset holds a mount item's required level and binding, no speed"
	scwSpecLine   = "Profession specializations:"
	scwLangLine   = "Languages:"
	scwWeapRank   = "Weapon skill levels:"
	scwNoMountTxt = "no mount speed"
)

// ---- profession specializations ----

func TestOfflineBenchmarkSpecUnlearnProfessions(t *testing.T) {
	axRun(t, "spec-unlearn-professions", "Offline specialization: dropping one, and which professions have one", []axCase{
		{q: "How do I unlearn my specialization?", want: []string{scwSpecLine}, guide: 1, game: "a specialization is dropped at its trainer; the dataset holds none", src: scwSpecSrc, before: true},
		{q: "Can I forget my Armorsmith specialization?", want: []string{scwSpecLine}, guide: 1, game: "a specialization can be unlearned at a cost", src: scwSpecSrc},
		{q: "How do I abandon my profession specialization?", want: []string{scwSpecLine}, guide: 1, game: "a specialization can be unlearned at its trainer", src: scwSpecSrc, before: true},
		{q: "Which professions have specializations?", want: []string{scwSpecLine}, guide: 1, game: "Blacksmithing, Leatherworking and Engineering have branches", src: scwSpecSrc, before: true},
		{q: "Which profession has no specializations?", want: []string{scwSpecLine}, guide: 1, game: "Mining, Herbalism, Skinning, Cooking, First Aid and Fishing have none", src: scwSpecSrc, before: true},
		{q: "Are profession specializations permanent?", want: []string{scwSpecLine}, guide: 1, game: "a specialization can be unlearned", src: scwSpecSrc, before: true},
		{q: "Can I change my Blacksmithing specialization later?", want: []string{scwSpecLine}, guide: 1, game: "a branch can be unlearned and another chosen", src: scwSpecSrc},
		{q: "What is the difference between Armorsmith and Weaponsmith?", want: []string{scwSpecLine}, guide: 1, game: "armor recipes or weapon recipes", src: scwSpecSrc},
		{q: "Where do I go to specialize in Tribal Leatherworking?", want: []string{scwSpecLine}, guide: 1, game: "its specialization trainer", src: scwSpecSrc},
		{q: "Are there alchemy specializations?", want: []string{scwSpecLine}, guide: 1, game: "no alchemy specialization in Classic", src: scwSpecSrc},
		{q: "Is Gnomish or Goblin engineering better?", want: []string{scwSpecLine}, guide: 1, game: "Gnomish devices or Goblin explosives", src: scwSpecSrc},
		{q: "Which engineer specialization should I choose?", want: []string{scwSpecLine}, guide: 1, game: "Gnomish or Goblin", src: scwSpecSrc},
		{q: "Who teaches Dragonscale Leatherworking?", want: []string{scwSpecLine}, guide: 1, game: "its specialization trainer", src: scwSpecSrc},
		// class and talent specializations are no profession's
		{q: "What spec should a warrior level in?", not: []string{scwSpecLine}, game: "a talent tree, not a profession specialization", src: axQuietSrc},
		{q: "How do I respec my talents?", not: []string{scwSpecLine}, game: "talents, not a profession specialization", src: axQuietSrc},
		{q: "What is the best specialization for a mage in a raid?", not: []string{scwSpecLine}, game: "a talent tree, not a profession specialization", src: axQuietSrc},
		{q: "Where do I unlearn a talent?", not: []string{scwSpecLine}, game: "talents, not a profession specialization", src: axQuietSrc},
	})
}

// ---- weapon skills: masters, ranks, dual wield ----

func TestOfflineBenchmarkWeaponMastersByCity(t *testing.T) {
	axRun(t, "weapon-masters-by-city", "Offline weapon masters: the master of a city and a skill named plainly", []axCase{
		{q: "Where is the weapon master in Orgrimmar?", want: []string{"Weapon Masters of the character's faction in Orgrimmar", "Hanashi in Orgrimmar, Valley of Honor", "Sayoc in Orgrimmar, Valley of Honor"}, game: "Hanashi and Sayoc, Valley of Honor, Orgrimmar", src: scwWeaponSrc, before: true},
		{q: "Which weapon trainers are in Thunder Bluff?", want: []string{"Weapon Masters of the character's faction in Thunder Bluff", "Ansekhwa in Thunder Bluff, Lower Rise"}, game: "Ansekhwa, Lower Rise, Thunder Bluff", src: scwWeaponSrc, before: true},
		{q: "Is there a weapon master in Undercity?", want: []string{"Weapon Masters of the character's faction in Undercity", "Archibald in Undercity, War Quarter"}, game: "Archibald, War Quarter, Undercity", src: scwWeaponSrc, before: true},
		{q: "Who trains axes in Stormwind?", want: []string{"no Weapon Master of the character's faction in Stormwind", "Hanashi or Sayoc in Orgrimmar"}, game: "Stormwind is an Alliance city: a Horde character trains axes in Orgrimmar", src: scwWeaponSrc, before: true},
		{q: "Where do I train swords?", want: []string{"teach One-Handed Swords", "teach Two-Handed Swords", "Archibald in Undercity"}, game: "Horde swords: Archibald in Undercity", src: scwWeaponSrc, before: true},
		{q: "Where do I learn maces?", want: []string{"teach One-Handed Maces", "teach Two-Handed Maces", "Ansekhwa in Thunder Bluff"}, game: "Horde maces: Ansekhwa in Thunder Bluff", src: scwWeaponSrc, before: true},
		{q: "Who teaches two-handed axes?", want: []string{"teach Two-Handed Axes", "Hanashi or Sayoc in Orgrimmar"}, not: []string{"teach One-Handed Axes"}, game: "Horde axes: Hanashi and Sayoc in Orgrimmar", src: scwWeaponSrc},
		{q: "Who teaches daggers?", want: []string{"teach Daggers", "Sayoc in Orgrimmar"}, game: "Horde daggers: Sayoc in Orgrimmar", src: scwWeaponSrc},
		{q: "How much does it cost to learn staves from the weapon master?", want: []string{"teach Staves", "for 10s"}, game: "a weapon skill costs 10 silver at level 1", src: scwWeaponSrc},
		{q: "Where do I train bows?", want: []string{"teach Bows", "Hanashi"}, game: "Horde bows: Hanashi and Sayoc in Orgrimmar", src: scwWeaponSrc},
	})
}

func TestOfflineBenchmarkWeaponSkillRankAndDualWield(t *testing.T) {
	axRun(t, "weapon-skill-rank-dual-wield", "Offline weapon skill levels, and dual wield by class", []axCase{
		{q: "How do I raise my weapon skill?", want: []string{scwWeapRank}, game: "a skill rises by use", src: scwRankSrc, before: true},
		{q: "What is my max weapon skill at level 60?", want: []string{scwWeapRank}, game: "300, five times the level", src: scwRankSrc, before: true},
		{q: "Is weapon skill capped by level?", want: []string{scwWeapRank}, game: "capped at five times the level", src: scwRankSrc, before: true},
		{q: "How does my sword skill level up?", want: []string{scwWeapRank}, game: "a skill rises by use", src: scwRankSrc, before: true},
		{q: "How many weapon skill points can I have?", want: []string{scwWeapRank}, game: "five per level", src: scwRankSrc, before: true},
		{q: "What weapon skills can a priest learn?", not: []string{scwWeapRank}, game: "a list of skills, not their levels", src: axQuietSrc},
		{q: "Where do I learn two-handed maces?", not: []string{scwWeapRank}, game: "a trainer, not skill levels", src: axQuietSrc},
		{q: "At what level can rogues dual wield?", class: "ROGUE", want: []string{"this class learns it at level 10"}, game: "rogue 10", src: prDualSrc},
		{q: "What level do warriors get dual wield?", want: []string{"this class learns it at level 20"}, game: "warrior 20", src: prDualSrc},
		{q: "When can a shaman dual wield?", class: "SHAMAN", want: []string{"this class learns it at level 40"}, game: "shaman 40", src: prDualSrc},
		{q: "When do hunters learn dual wield?", class: "HUNTER", want: []string{"this class learns it at level 20"}, game: "hunter 20", src: prDualSrc},
		{q: "Can a mage dual wield?", class: "MAGE", want: []string{"this class cannot dual wield"}, game: "mages cannot dual wield", src: prDualSrc},
	})
}

// scwWeaponLists: the weapon skills each class can learn, in the question words a player uses, equal the game's table.
func TestOfflineBenchmarkWeaponSkillListsMoreWords(t *testing.T) {
	var cases []axCase
	for _, c := range []struct{ class, label, q string }{
		{"WARRIOR", "Warrior", "Which weapons can a warrior use?"},
		{"PALADIN", "Paladin", "Which weapon skills does a paladin get?"},
		{"HUNTER", "Hunter", "What weapons can a hunter learn?"},
		{"ROGUE", "Rogue", "What weapon types can rogues use?"},
		{"PRIEST", "Priest", "What weapons can mages and priests wield?"},
		{"SHAMAN", "Shaman", "What can a shaman wield?"},
		{"MAGE", "Mage", "What weapons can mages learn?"},
		{"WARLOCK", "Warlock", "Can warlocks use staves and wands?"},
		{"DRUID", "Druid", "Can druids use swords?"},
	} {
		cases = append(cases, axCase{q: c.q, class: c.class, want: []string{"The class can learn: " + strings.Join(prGameWeapons[c.label], ", ") + "."}, game: "the game's weapon skills of the " + strings.ToLower(c.label), src: scwWeaponSrc})
	}
	axRun(t, "weapon-skill-lists", "Offline weapon skills by class: the list each class may learn", cases)
}

// ---- languages ----

func TestOfflineBenchmarkLanguages(t *testing.T) {
	axRun(t, "languages", "Offline languages: what a race speaks, learning one and the factions' chat", []axCase{
		{q: "What language do orcs speak?", want: []string{scwLangLine}, game: "Orcish", src: scwLangSrc, before: true},
		{q: "Can Horde and Alliance understand each other?", want: []string{scwLangLine}, game: "no: Common and Orcish", src: scwLangSrc, before: true},
		{q: "How do I learn Darnassian?", want: []string{scwLangLine}, game: "the night elves' own language, not learned by another race", src: scwLangSrc, before: true},
		{q: "Can I speak Common as an orc?", want: []string{scwLangLine}, game: "no: a Horde race speaks Orcish", src: scwLangSrc, before: true},
		{q: "What language do Forsaken speak?", want: []string{scwLangLine}, game: "Gutterspeak", src: scwLangSrc, before: true},
		{q: "Which language does a tauren speak?", want: []string{scwLangLine}, game: "Taur-ahe", src: scwLangSrc, before: true},
		{q: "Can I talk to Alliance players in Orcish?", want: []string{scwLangLine}, game: "no: they hear gibberish", src: scwLangSrc, before: true},
		{q: "What languages can my troll speak?", want: []string{scwLangLine}, game: "Orcish and Darkspeak", src: scwLangSrc, before: true},
		{q: "Do I need to learn languages in WoW?", want: []string{scwLangLine}, game: "a race starts with its languages", src: scwLangSrc, before: true},
		{q: "Who teaches Gnomish language?", want: []string{scwLangLine}, game: "no trainer: a gnome starts with it", src: scwLangSrc, before: true},
		{q: "What is the Dwarvish language for?", want: []string{scwLangLine}, game: "the dwarves' own language", src: scwLangSrc, before: true},
		{q: "Why does the Horde chat look like gibberish to me?", want: []string{scwLangLine}, game: "the other faction's language is not understood", src: scwLangSrc, before: true},
		// the client's language, a translation or a drop's rarity is no language of the game
		{q: "How do I change the game language to French?", not: []string{scwLangLine}, game: "the client's language setting", src: axQuietSrc},
		{q: "Is there a translation of this guide?", not: []string{scwLangLine}, game: "a translation, not a game language", src: axQuietSrc},
		{q: "Is it common to find a rare elite in Duskwood?", not: []string{scwLangLine}, game: "common as a word for often", src: axQuietSrc},
		{q: "What is the chat command to talk to my guild?", not: []string{scwLangLine}, game: "chat, not a language", src: axQuietSrc},
	})
}

// ---- mount speed ----

func TestOfflineBenchmarkMountSpeed(t *testing.T) {
	axRun(t, "mount-speed", "Offline mount speed: the 60% and 100% mounts, a mount by name, a skill's speed", []axCase{
		{q: "How fast is a 60% mount?", want: []string{scwNoMountTxt}, guide: 1, game: "60% faster than running", src: scwMountSrc, before: true},
		{q: "What speed does Apprentice Riding give?", want: []string{scwNoMountTxt}, guide: 1, game: "a 60% ground mount", src: scwMountSrc, before: true},
		{q: "How much faster is an epic mount?", want: []string{scwNoMountTxt}, guide: 1, game: "100% faster than running", src: scwMountSrc, before: true},
		{q: "How fast do I run without a mount?", want: []string{scwNoMountTxt}, guide: 1, game: "the base run speed, 7 yards a second", src: scwMountSrc, before: true},
		{q: "What speed is the Swift Frostsaber?", want: []string{scwNoMountTxt}, guide: 1, game: "an epic mount: 100% faster", src: scwMountSrc, before: true},
		{q: "Do epic mounts go 100% faster?", want: []string{scwNoMountTxt}, guide: 1, game: "yes: 100% faster", src: scwMountSrc, before: true},
		{q: "What is the speed of a level 40 mount?", want: []string{scwNoMountTxt}, guide: 1, game: "60% faster", src: scwMountSrc, before: true},
		{q: "Does Expert Riding make my mount faster?", want: []string{scwNoMountTxt}, guide: 1, game: "yes: the epic mount's 100%", src: scwMountSrc, before: true},
		{q: "How fast is the Black War Steed?", want: []string{scwNoMountTxt}, guide: 1, game: "an epic mount: 100% faster", src: scwMountSrc, before: true},
		{q: "Is a Swift Brown Ram faster than a Brown Ram?", want: []string{scwNoMountTxt}, guide: 1, game: "yes: 100% against 60%", src: scwMountSrc, before: true},
		{q: "Are kodos slower than horses?", want: []string{scwNoMountTxt}, guide: 1, game: "no: every racial mount of a speed is as fast", src: scwMountSrc, before: true},
		{q: "How much faster do I move with a mount?", want: []string{scwNoMountTxt}, guide: 1, game: "60% or 100% faster", src: scwMountSrc, before: true},
		{q: "What is the movement speed of a Swift Timber Wolf?", want: []string{scwNoMountTxt}, guide: 1, game: "an epic mount: 100% faster", src: scwMountSrc, before: true},
		// a ghost's, a druid's or a weapon's speed is no mount's
		{q: "How fast is a ghost wolf?", not: []string{axRideLine}, game: "a shaman's own form", src: axQuietSrc},
		{q: "What is the best weapon speed for a rogue?", not: []string{axRideLine}, game: "a weapon's swing speed", src: axQuietSrc},
		{q: "How fast do I run as a ghost?", not: []string{axRideLine}, game: "a ghost's speed", src: axQuietSrc},
		{q: "What does Aspect of the Cheetah do to my speed?", not: []string{axRideLine}, game: "a hunter's aspect", src: axQuietSrc},
	})
}

// ---- skill-up colour ----

// scwRecipe is the recipe row of a name in a profession.
func scwRecipe(ds store.DataStore, name, line string) store.Row {
	rows, _ := ds.Filter("recipes", store.Range{Column: "name", Min: name, Max: name})
	for _, r := range rows {
		if fmt.Sprint(r["skill_line_name"]) == line {
			return r
		}
	}
	return nil
}

// scwColourAt is the colour of a recipe at a skill as the game shows it: orange up to the yellow skill, yellow, green from halfway to the grey skill, grey.
func scwColourAt(skill, yellow, grey int64) string {
	switch {
	case skill >= grey:
		return "grey (no skill-up)"
	case skill >= (yellow+grey)/2:
		return "green"
	case skill >= yellow:
		return "yellow"
	}
	return "orange"
}

type scwColorCase struct {
	q, recipe, line string
	skill           int64 // -1: the question gives none
	before          bool
}

func scwColorRows(t *testing.T, cases []scwColorCase) []benchRow {
	t.Helper()
	ds := prTrade()
	var out []benchRow
	for _, c := range cases {
		r := scwRecipe(ds, c.recipe, c.line)
		if r == nil {
			t.Fatalf("no recipe row %q (%s) in the snapshot", c.recipe, c.line)
		}
		y, g := r["yellow_skill"].(int64), r["grey_skill"].(int64)
		l := r["learn_skill"].(int64)
		facts := ask.SkillColorFacts(ds, c.q)
		want := []string{fmt.Sprintf("%s (%s):", c.recipe, c.line), fmt.Sprintf("yellow %d to %d, green %d to %d, grey from %d", y, (y+g)/2-1, (y+g)/2, g-1, g)}
		ref := fmt.Sprintf("dataset: learned at %d, yellow %d, green %d, grey %d", l, y, (y+g)/2, g)
		if c.skill >= 0 {
			want = append(want, fmt.Sprintf("At skill %d it is %s.", c.skill, scwColourAt(c.skill, y, g)))
			ref += fmt.Sprintf("; at %d: %s", c.skill, scwColourAt(c.skill, y, g))
		}
		bad := ""
		for _, w := range want {
			if !strings.Contains(facts, w) && bad == "" {
				bad = "no " + w
			}
		}
		got := "no colour facts"
		if strings.Contains(facts, c.recipe) {
			got = ptxAround(facts, c.recipe)
		} else if facts != "" {
			got = "the colour rule, no recipe line"
		}
		out = append(out, prRow(c.q, got, ref, scwColorSrc, c.before, bad))
	}
	return out
}

func TestOfflineBenchmarkSkillColorBands(t *testing.T) {
	out := scwColorRows(t, []scwColorCase{
		{"What color is Linen Bandage at skill 50?", "Linen Bandage", "First Aid", 50, false},
		{"When does Heavy Linen Bandage turn yellow?", "Heavy Linen Bandage", "First Aid", -1, false},
		{"What skill does Copper Bracers go grey at?", "Copper Bracers", "Blacksmithing", -1, false},
		{"At what skill does Smelt Iron turn green?", "Smelt Iron", "Mining", -1, false},
		{"What color is Mageweave Bag at 220 tailoring?", "Mageweave Bag", "Tailoring", 220, false},
		{"When will Runecloth Bag stop giving skill-ups?", "Runecloth Bag", "Tailoring", -1, false},
		{"At what skill is Elixir of Agility yellow?", "Elixir of Agility", "Alchemy", -1, false},
		{"What colour is Rough Sharpening Stone at skill 40?", "Rough Sharpening Stone", "Blacksmithing", 40, false},
		{"What number is the grey threshold for Cooked Crab Claw?", "Cooked Crab Claw", "Cooking", -1, false},
		{"Is Bronze Tube grey at 200 engineering?", "Bronze Tube", "Engineering", 200, false},
		{"Is Copper Bar orange at skill 1?", "Smelt Copper", "Mining", 1, true},
		{"What colour is Bronze Bar at skill 100?", "Smelt Bronze", "Mining", 100, true},
		{"At skill 150 is Heavy Leather yellow for me?", "Heavy Leather", "Leatherworking", 150, false},
		{"Does Rough Sharpening Stone give skill points at 20 skill?", "Rough Sharpening Stone", "Blacksmithing", 20, true},
		{"When does Smelt Copper stop giving skill-ups?", "Smelt Copper", "Mining", -1, false},
	})
	// a recipe's colour thresholds in the dataset against the game's own table
	for _, g := range []struct {
		recipe, line     string
		learn, y, gr, gy int64
	}{
		{"Linen Bandage", "First Aid", 1, 30, 45, 60},
		{"Heavy Linen Bandage", "First Aid", 40, 50, 75, 100},
		{"Smelt Copper", "Mining", 1, 25, 47, 70},
	} {
		r := scwRecipe(prTrade(), g.recipe, g.line)
		y, gr := r["yellow_skill"].(int64), r["grey_skill"].(int64)
		bad := ""
		if y != g.y || (y+gr)/2 != g.gr || gr != g.gy {
			bad = fmt.Sprintf("the row gives yellow %d green %d grey %d", y, (y+gr)/2, gr)
		}
		out = append(out, prRow(g.recipe+": the dataset's thresholds against the game's table", fmt.Sprintf("yellow %d, green %d, grey %d", y, (y+gr)/2, gr), fmt.Sprintf("game: %d/%d/%d/%d", g.learn, g.y, g.gr, g.gy), scwColorSrc, false, bad))
	}
	finish(t, "advice-skill-color-bands", "Offline skill-up colour: the bands of a recipe and its colour at a skill", out)
}

// scwColorCase: questions about what a colour means, or about crafting an item at a colour, get the colour rule; the colour of a quest, a mob or a drop gets none.
func TestOfflineBenchmarkSkillColorMeaning(t *testing.T) {
	ds := prTrade()
	var out []benchRow
	for _, c := range []struct {
		q      string
		want   bool
		game   string
		before bool
	}{
		{"What does orange mean for a recipe?", true, "orange: a skill-up every craft", false},
		{"What does a grey recipe mean in crafting?", true, "grey: no skill-up", false},
		{"Does a green recipe give skill points?", true, "green: seldom", false},
		{"How many skill points does a yellow recipe give?", true, "yellow: usually one", false},
		{"Which color recipes should I craft to level fast?", true, "orange and yellow", false},
		{"Does a yellow recipe always give a skill up?", true, "no: usually, not always", false},
		{"Will crafting a green item raise my blacksmithing?", true, "green: seldom a skill-up", true},
		{"Do green items give skill-ups when I craft them?", true, "green: seldom a skill-up", true},
		{"Does crafting a grey item level up my tailoring?", true, "grey: never", true},
		{"Is a green quest item worth keeping?", false, "a quest item, not a recipe", false},
		{"What color is the grey wolf?", false, "a creature", false},
		{"What do I do with grey items?", false, "vendor trash, not a recipe", false},
		{"Is a green drop better than a white one?", false, "a drop's quality", false},
		{"What color is the quest text for a level 60 quest?", false, "a quest's colour", false},
	} {
		f := ask.SkillColorFacts(ds, c.q)
		has := strings.Contains(f, "Recipe colours (from the recipe rows")
		bad := ""
		if has != c.want {
			bad = map[bool]string{true: "no colour rule for a recipe colour question", false: "a colour rule for a question about no recipe"}[c.want]
		}
		got := "no colour rule"
		if has {
			got = "the colour rule: orange always, yellow usually, green seldom, grey never"
		}
		out = append(out, prRow(c.q, got, "game: "+c.game, scwColorSrc, c.before, bad))
	}
	finish(t, "advice-skill-color-meaning", "Offline skill-up colour: what a colour gives, and questions that are no recipe's", out)
}

// ---- the data findings ----

func TestOfflineBenchmarkSpecColorWeaponLanguageMountDataFindings(t *testing.T) {
	var out []benchRow
	for _, g := range []struct{ what, game, src string }{
		{"the profession specializations: which branches, their levels, trainers and costs", "Blacksmithing Armorsmith and Weaponsmith (Swordsmith, Axesmith, Hammersmith), Leatherworking Dragonscale, Elemental and Tribal, Engineering Gnomish and Goblin; each chosen from a specialization trainer", scwSpecSrc},
		{"a weapon skill's cap and how it rises", "capped at five times the character's level; rises by use", scwRankSrc},
		{"the language of each race and the factions' chat", "Common for the Alliance, Orcish for the Horde; Darnassian, Dwarvish, Gnomish, Taur-ahe, Darkspeak and Gutterspeak by race", scwLangSrc},
		{"the speed a riding skill or a mount adds", "60% at Apprentice Riding (level 40), 100% at Expert Riding (level 60)", scwMountSrc},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, g.src, "differ (data): the dataset holds no such row, so the advisor says so and names none"})
	}
	finish(t, "advice-spec-color-weapon-language-mount-data", "Offline specialization, weapon skill cap, language and mount speed: what the dataset does not hold", out)
}
