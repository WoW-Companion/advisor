package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline weapon and armor proficiency, respec cost, rested XP and skill-up colour benchmark: what the advisor puts in front of the model when a player asks which armor
// and weapons a class can use and when it gains them, whether a class can dual wield and from what level, what a talent respec costs, how rested XP works, and what colour a recipe is
// at a skill or when it turns yellow or grey, beside the dataset's rows and the game's rules, with no network. The dataset holds the weapon skills a class can learn (weapon_skills) and
// each recipe's yellow and grey skill (recipes: the skill it is learned at, yellow_skill, grey_skill), but no armor proficiency table, no respec cost and no rested XP rule, so those
// cases check that the advisor says so and gives no figure. The armor ladder (plate and mail from level 40, shields for warriors, paladins and shamans) and the dual wield levels
// (rogue 10, warrior and hunter 20, shaman 40) are the game's rules (Icy Veins WoW Forever class guides; Warcraft Wiki, Weapon skill and Dual Wield). Green begins halfway between the
// yellow and the grey skill, as the game shows it (Linen Bandage 1/30/45/60, Bolt of Linen Cloth 1/25/37/50, Smelt Copper 1/25/47/70). A row marked "before" gave the model nothing, or the
// wrong line, before the fix; a difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	prArmorSrc  = "game armor proficiency (cloth, leather, mail, plate; plate and mail from level 40; shields: warrior, paladin, shaman); the dataset holds no armor proficiency table"
	prWeaponSrc = "dataset weapon_skills (learnable per class); game weapon proficiency (Warcraft Wiki, Weapon skill)"
	prDualSrc   = "game Dual Wield: rogue 10, warrior 20, hunter 20, shaman 40 (class trainer); the dataset has no Dual Wield row"
	prRespecSrc = "the dataset has no respec cost column or table; game: the cost rises with each reset"
	prRestedSrc = "the dataset has no rested XP rule; the capture holds the character's own rested XP in points"
	prColorSrc  = "dataset recipes (learn_skill, yellow_skill, grey_skill); game: green halfway between yellow and grey (Warcraft Wiki, Profession skill)"
)

var (
	prOnce  sync.Once
	prCache store.DataStore
)

// prTrade is the tradeskills snapshot (every recipe row with its yellow and grey skill), read once for the package.
func prTrade() store.DataStore {
	prOnce.Do(func() { prCache = store.NewDir("../../testdata/tradeskills_snapshot") })
	return prCache
}

// prRow is one table row: the question, the line the advisor gave, the reference, and the verdict; before is true when the question was answered wrongly before the fix.
func prRow(q, got, ref, src string, before bool, bad string) benchRow {
	check := fmt.Sprintf("%q", q)
	if before {
		check += " (before: differ)"
	}
	if len(got) > 220 {
		got = got[:220] + "…"
	}
	return benchRow{check, got, ref, src, resultIf(bad == "", bad)}
}

// prClassLine is the one class's line of the proficiency facts.
func prClassLine(facts, class string) string {
	for _, l := range strings.Split(facts, "\n") {
		if strings.HasPrefix(l, "- "+class+":") {
			return l
		}
	}
	return ""
}

// prFacts is the class's line of the proficiency facts for a question put by a character of no class.
func prFacts(q, class string) string {
	return prClassLine(ask.ProficiencyFacts(character.Character{}, usabStore(), q), class)
}

// prHas is "" when the line has every want and none of the not, else the first failing one.
func prHas(line string, want, not []string) string {
	if line == "" {
		return "no facts line for the class"
	}
	for _, w := range want {
		if !strings.Contains(line, w) {
			return "no " + w
		}
	}
	for _, n := range not {
		if strings.Contains(line, n) {
			return "wrongly has " + n
		}
	}
	return ""
}

func TestOfflineBenchmarkProficiencyArmor(t *testing.T) {
	type tc struct {
		q, class, ref string
		want, not     []string
		before        bool
	}
	cases := []tc{
		{"What armor can a warrior wear?", "Warrior", "mail, plate from level 40", []string{"Armor: mail until level 40, then plate."}, nil, false},
		{"When do warriors get plate armor?", "Warrior", "plate at level 40", []string{"then plate"}, nil, false},
		{"At what level do paladins learn plate?", "Paladin", "plate at level 40", []string{"Armor: mail until level 40, then plate."}, nil, false},
		{"When do hunters get mail?", "Hunter", "mail at level 40", []string{"Armor: leather until level 40, then mail."}, nil, false},
		{"At what level do shamans learn mail?", "Shaman", "mail at level 40", []string{"Armor: leather until level 40, then mail."}, nil, false},
		{"What armor type should my rogue use?", "Rogue", "leather", []string{"Armor: leather at every level."}, []string{"until level"}, false},
		{"Can druids wear mail?", "Druid", "leather only", []string{"Armor: leather at every level."}, []string{"mail until", "then mail"}, false},
		{"Can priests wear leather?", "Priest", "cloth only", []string{"Armor: cloth at every level."}, []string{"leather until", "then leather"}, false},
		{"Can mages wear plate?", "Mage", "cloth only", []string{"Armor: cloth at every level."}, []string{"then plate"}, false},
		{"Can warlocks wear chain mail?", "Warlock", "cloth only", []string{"Armor: cloth at every level."}, []string{"then mail"}, false},
		{"Can paladins use shields?", "Paladin", "yes", []string{"Can carry a shield."}, nil, false},
		{"Can a shaman use a shield?", "Shaman", "yes", []string{"Can carry a shield."}, nil, false},
		{"Can warriors use shields?", "Warrior", "yes", []string{"Can carry a shield."}, nil, false},
		{"Can rogues use a shield?", "Rogue", "no", []string{"Cannot use a shield."}, nil, false},
		{"Can hunters use shields?", "Hunter", "no", []string{"Cannot use a shield."}, nil, false},
		{"Can a druid use a shield?", "Druid", "no", []string{"Cannot use a shield."}, nil, false},
		{"Can priests use shields?", "Priest", "no", []string{"Cannot use a shield."}, nil, false},
	}
	var out []benchRow
	for _, c := range cases {
		line := prFacts(c.q, c.class)
		out = append(out, prRow(c.q, firstSentences(line, 3), c.ref, prArmorSrc, c.before, prHas(line, c.want, c.not)))
	}
	finish(t, "advice-proficiency-armor", "Offline armor proficiency: armor type, the level it changes at, and shields by class", out)
}

// firstSentences is the class label and the first n sentences after the weapon list, so a table row stays short.
func firstSentences(line string, n int) string {
	i := strings.Index(line, "Armor:")
	if i < 0 {
		return line
	}
	parts := strings.SplitAfter(line[i:], ". ")
	if len(parts) > n {
		parts = parts[:n-1]
	}
	return strings.TrimSpace(line[:strings.Index(line, ":")+1] + " " + strings.Join(parts, ""))
}

// prGameWeapons is the weapon skills each class can learn, written from the game's own tables and not read from the dataset or the advisor.
var prGameWeapons = map[string][]string{
	"Warrior": {"Bows", "Crossbows", "Daggers", "Fist Weapons", "Guns", "One-Handed Axes", "One-Handed Maces", "One-Handed Swords", "Polearms", "Staves", "Thrown", "Two-Handed Axes", "Two-Handed Maces", "Two-Handed Swords"},
	"Paladin": {"One-Handed Axes", "One-Handed Maces", "One-Handed Swords", "Polearms", "Two-Handed Axes", "Two-Handed Maces", "Two-Handed Swords"},
	"Hunter":  {"Bows", "Crossbows", "Daggers", "Fist Weapons", "Guns", "One-Handed Axes", "One-Handed Swords", "Polearms", "Staves", "Thrown", "Two-Handed Axes", "Two-Handed Swords"},
	"Rogue":   {"Bows", "Crossbows", "Daggers", "Fist Weapons", "Guns", "One-Handed Axes", "One-Handed Maces", "One-Handed Swords", "Thrown"},
	"Priest":  {"Daggers", "One-Handed Maces", "Staves", "Wands"},
	"Shaman":  {"Daggers", "Fist Weapons", "One-Handed Axes", "One-Handed Maces", "Staves", "Two-Handed Axes", "Two-Handed Maces"},
	"Mage":    {"Daggers", "One-Handed Swords", "Staves", "Wands"},
	"Warlock": {"Daggers", "One-Handed Swords", "Staves", "Wands"},
	"Druid":   {"Daggers", "Fist Weapons", "One-Handed Maces", "Polearms", "Staves", "Two-Handed Maces"},
}

func TestOfflineBenchmarkProficiencyWeaponLists(t *testing.T) {
	var out []benchRow
	for _, class := range []string{"Warrior", "Paladin", "Hunter", "Rogue", "Priest", "Shaman", "Mage", "Warlock", "Druid"} {
		q := "What weapons can a " + strings.ToLower(class) + " use?"
		line := prFacts(q, class)
		want := "can learn these weapon skills: " + strings.Join(prGameWeapons[class], ", ") + " ("
		bad := ""
		if !strings.Contains(line, want) {
			bad = "another weapon list than the game's"
		}
		got := line
		if i := strings.Index(line, " Armor:"); i > 0 {
			got = line[:i]
		}
		out = append(out, prRow(q, got, strings.Join(prGameWeapons[class], ", "), prWeaponSrc, false, bad))
	}
	finish(t, "advice-proficiency-weapon-lists", "Offline weapon proficiency: the weapon skills a class can learn", out)
}

func TestOfflineBenchmarkProficiencyWeaponSingle(t *testing.T) {
	type tc struct {
		q, class, ref string
		want, not     []string
	}
	cases := []tc{
		{"Can a rogue use a two-handed sword?", "Rogue", "no: a rogue learns no Two-Handed Swords", nil, []string{"Two-Handed Swords"}},
		{"Can priests use swords?", "Priest", "no sword skill for a priest", nil, []string{"Swords"}},
		{"Can mages use wands?", "Mage", "yes: Wands", []string{"Wands"}, nil},
		{"Can warlocks use staves?", "Warlock", "yes: Staves", []string{"Staves"}, nil},
		{"Can a warrior use a wand?", "Warrior", "no: a warrior learns no Wands", nil, []string{"Wands"}},
		{"Can paladins use daggers?", "Paladin", "no: a paladin learns no Daggers", nil, []string{"Daggers"}},
		{"Can a hunter use a two-handed axe?", "Hunter", "yes: Two-Handed Axes", []string{"Two-Handed Axes"}, nil},
	}
	var out []benchRow
	for _, c := range cases {
		line := prFacts(c.q, c.class)
		bad := prHas(line, c.want, c.not)
		if i := strings.Index(line, " Armor:"); i > 0 {
			line = line[:i]
		}
		out = append(out, prRow(c.q, line, c.ref, prWeaponSrc, false, bad))
	}
	finish(t, "advice-proficiency-weapon-single", "Offline weapon proficiency: a named weapon against the class's skills", out)
}

func TestOfflineBenchmarkProficiencyDualWield(t *testing.T) {
	type tc struct {
		q, class, ref string
		want, not     []string
	}
	cases := []tc{
		{"At what level can a rogue dual wield?", "Rogue", "level 10", []string{"learns it at level 10"}, nil},
		{"When can a warrior dual wield?", "Warrior", "level 20", []string{"learns it at level 20"}, nil},
		{"Can a hunter dual wield?", "Hunter", "level 20", []string{"learns it at level 20"}, nil},
		{"When do shamans get dual wield?", "Shaman", "level 40", []string{"learns it at level 40"}, nil},
		{"Can a paladin dual wield?", "Paladin", "cannot", []string{"cannot dual wield"}, []string{"learns it at"}},
		{"Can priests dual wield?", "Priest", "cannot", []string{"cannot dual wield"}, []string{"learns it at"}},
		{"Can mages dual wield?", "Mage", "cannot", []string{"cannot dual wield"}, []string{"learns it at"}},
		{"Can a druid dual wield?", "Druid", "cannot", []string{"cannot dual wield"}, []string{"learns it at"}},
	}
	var out []benchRow
	for _, c := range cases {
		line := prFacts(c.q, c.class)
		bad := prHas(line, c.want, c.not)
		got := line
		if i := strings.Index(line, "Dual Wield is a class trainer"); i >= 0 {
			got = line[i:]
		} else if i := strings.Index(line, "Dual Wield: "); i >= 0 {
			got = line[i:]
		}
		out = append(out, prRow(c.q, got, c.ref, prDualSrc, true, bad))
	}
	finish(t, "advice-proficiency-dual-wield", "Offline dual wield: which classes learn it and at what level", out)
}

// prLimit is the limit facts line a question gets and whether it says the data holds nothing with no figure in it.
func prLimit(q, topic string) (string, string) {
	f := ask.LimitFacts(q)
	line := ""
	for _, l := range strings.Split(f, "\n") {
		if strings.HasPrefix(l, topic) {
			line = l
		}
	}
	switch {
	case line == "":
		return firstLine(f), "no " + strings.TrimSuffix(topic, ":") + " line"
	case !strings.Contains(line, "Say so"):
		return line, "no instruction to say the data holds nothing"
	}
	if i := strings.Index(line, "Say so"); i > 0 {
		if evDigit.MatchString(line[:i]) {
			return line, "a figure in the line"
		}
	}
	return line, ""
}

func TestOfflineBenchmarkRespecCost(t *testing.T) {
	cases := []struct {
		q      string
		before bool
	}{
		{"How much does it cost to respec my talents?", false},
		{"How much does a talent respec cost?", false},
		{"Does the respec price go up each time?", false},
		{"How much does it cost to reset my talents the 5th time?", true},
		{"How much gold to unlearn my talents?", true},
		{"What does retraining talents cost?", true},
		{"What's the price to reset talents at the trainer?", true},
		{"Is it expensive to reset my talent points?", true},
	}
	var out []benchRow
	for _, c := range cases {
		line, bad := prLimit(c.q, "Gold and fees:")
		out = append(out, prRow(c.q, firstLine(line), "no respec cost in the data; game: the price rises with each reset", prRespecSrc, c.before, bad))
	}
	finish(t, "advice-respec-cost", "Offline respec cost: the data holds none, so the advisor says so", out)
}

func TestOfflineBenchmarkRestedXP(t *testing.T) {
	cases := []struct {
		q      string
		before bool
	}{
		{"How does rested XP work?", true},
		{"How fast do I earn rested XP?", true},
		{"How much rested XP can I store?", true},
		{"Does an inn give rested XP?", true},
		{"Do I get double XP when I'm rested?", true},
		{"What is the rested XP cap?", true},
		{"Where do I build up rested bonus?", true},
	}
	var out []benchRow
	for _, c := range cases {
		line, bad := prLimit(c.q, "Rested XP:")
		out = append(out, prRow(c.q, firstLine(line), "no rested XP rule in the data; the capture's own rested XP is the only figure", prRestedSrc, c.before, bad))
	}
	finish(t, "advice-rested-rules", "Offline rested XP: the data holds no rule, so the advisor says so", out)
}

// TestOfflineBenchmarkRespecRestedControls: a talent question with no cost, a rest question with no XP and a gear question get neither line.
func TestOfflineBenchmarkRespecRestedControls(t *testing.T) {
	var out []benchRow
	for _, c := range []struct{ q, topic string }{
		{"Should I respec my talents?", "Gold and fees:"},
		{"Which talents should I reset first?", "Gold and fees:"},
		{"Should I rest at the inn before the dungeon?", "Rested XP:"},
		{"How much XP is the next quest worth?", "Rested XP:"},
	} {
		bad := ""
		if strings.Contains(ask.LimitFacts(c.q), c.topic) {
			bad = "the line was added to a question it does not answer"
		}
		out = append(out, prRow(c.q, "no "+strings.TrimSuffix(c.topic, ":")+" line", "not a cost or rested XP question", prRestedSrc, false, bad))
	}
	finish(t, "advice-respec-rested-controls", "Offline respec and rested XP: questions that are neither", out)
}

func TestOfflineBenchmarkSkillColours(t *testing.T) {
	type tc struct {
		q, ref, want string
		before       bool
	}
	cases := []tc{
		{"When does Linen Bandage turn yellow?", "First Aid 1/30/45/60: yellow at 30", "Linen Bandage (First Aid): orange about 1 to 29, yellow 30 to 44, green 45 to 59, grey from 60", true},
		{"At what skill does Linen Bandage turn grey?", "grey at 60", "grey from 60", true},
		{"When does Bolt of Linen Cloth turn grey?", "Tailoring 1/25/37/50: grey at 50", "Bolt of Linen Cloth (Tailoring): orange about 1 to 24, yellow 25 to 36, green 37 to 49, grey from 50", true},
		{"When does Smelt Copper stop giving skill points?", "Mining 1/25/47/70: grey at 70", "Smelt Copper (Mining): orange about 1 to 24, yellow 25 to 46, green 47 to 69, grey from 70", true},
		{"At what skill does Heavy Linen Bandage turn green?", "First Aid 40/50/75/100: green at 75", "Heavy Linen Bandage (First Aid): orange 40 to 49, yellow 50 to 74, green 75 to 99, grey from 100", true},
		{"At what skill does Coarse Dynamite turn yellow?", "Engineering 75/90/97/105: yellow at 90", "Coarse Dynamite (Engineering): orange about 75 to 89, yellow 90 to 96, green 97 to 104, grey from 105", true},
		{"When does Spiced Wolf Meat turn yellow and grey?", "Cooking 10/50/70/90", "Spiced Wolf Meat (Cooking): orange 10 to 49, yellow 50 to 69, green 70 to 89, grey from 90", true},
		{"When does Coarse Sharpening Stone turn yellow?", "row: learn 75, yellow 40, grey 55: the data's learn skill is above its yellow skill (data)", "Coarse Sharpening Stone (Blacksmithing): no orange band (the row's learn skill 75 is not below its yellow skill), yellow 40 to 46, green 47 to 54, grey from 55", true},
		{"What colour is Linen Bandage at skill 40?", "yellow (30 to 44)", "At skill 40 it is yellow.", true},
		{"What colour is Bolt of Linen Cloth at skill 20?", "orange (1 to 24)", "At skill 20 it is orange.", true},
		{"What colour is Heavy Linen Bandage at skill 80?", "green (75 to 99)", "At skill 80 it is green.", true},
		{"Is Smelt Copper still orange at skill 75?", "grey (70 and up)", "At skill 75 it is grey (no skill-up).", true},
		{"What colour is Rough Sharpening Stone at skill 30?", "Blacksmithing yellow 15, grey 55: green from 35, so yellow", "At skill 30 it is yellow.", true},
	}
	var out []benchRow
	for _, c := range cases {
		f := ask.SkillColorFacts(prTrade(), c.q)
		bad := ""
		if !strings.Contains(f, c.want) {
			bad = "the recipe's bands are not in the facts"
		}
		got := f
		if i := strings.Index(f, "Recipes named:\n- "); i >= 0 {
			got = f[i+len("Recipes named:\n- "):]
		}
		out = append(out, prRow(c.q, got, c.ref, prColorSrc, c.before, bad))
	}
	finish(t, "advice-skill-colours-recipes", "Offline skill-up colours: a named recipe's bands and its colour at a skill", out)
}

func TestOfflineBenchmarkSkillColourRule(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"What do the recipe colors mean?",
		"What does an orange recipe mean in a profession?",
		"Which color gives guaranteed skill-ups?",
		"Does a green recipe still give skill points?",
		"When does a recipe turn grey?",
		"What is the difference between yellow and green recipes for skill-ups?",
	} {
		f := ask.SkillColorFacts(prTrade(), q)
		bad := ""
		for _, w := range []string{"orange from the skill the recipe is learned at", "green from halfway between", "grey from its grey skill", "Orange always gives a skill point, yellow usually, green seldom and grey never"} {
			if !strings.Contains(f, w) {
				bad = "no " + w
				break
			}
		}
		out = append(out, prRow(q, firstLine(f), "orange guaranteed, yellow likely, green seldom, grey none; green halfway between yellow and grey", prColorSrc, true, bad))
	}
	finish(t, "advice-skill-colours-rule", "Offline skill-up colours: what each colour means", out)
}

// TestOfflineBenchmarkSkillColourControls: a colour of a quest, an item or a mob is no recipe colour question and gets no colour line.
func TestOfflineBenchmarkSkillColourControls(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"Is a grey quest worth doing?",
		"Can I sell grey items to a vendor?",
		"What does a green quest mean?",
		"Does the orange mob con give good XP?",
		"Which armor can I wear?",
	} {
		bad := ""
		if ask.SkillColorFacts(prTrade(), q) != "" {
			bad = "the colour line was added to a question it does not answer"
		}
		out = append(out, prRow(q, "no colour line", "not a recipe colour question", prColorSrc, false, bad))
	}
	finish(t, "advice-skill-colours-controls", "Offline skill-up colours: questions that are not about a recipe", out)
}
