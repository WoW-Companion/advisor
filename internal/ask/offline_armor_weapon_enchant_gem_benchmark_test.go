package ask

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/benchsummary"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline armor, weapon, enchant and gem benchmark: what the ask facts say a class may wear and wield, and what they say to a question
// about choosing an enchant or a gem, beside the dataset's rows, with no network. The weapon skills a class can learn are the dataset's
// weapon_skills rows (testdata/usability_snapshot); the armor type and shield a class uses are the game's own proficiency rules (the dataset
// holds no armor proficiency table, and the Warcraft Wiki class pages state them); the dataset holds no enchant effect, no enchant item-type
// column and no gem or socket row, so a question that asks which enchant or gem to use must carry the facts line that says so and name no
// enchant, amount or gem. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	agWeaponSrc = "dataset weapon_skills (class_id, skill_name, learnable)"
	agArmorSrc  = "game armor proficiency (plate and mail from level 40; shields: warrior, paladin, shaman); Warcraft Wiki class pages"
	agEnchSrc   = "dataset: no enchant effect, stat or item-type table; recipes hold the Enchanting formulas only; wow-professions Enchanting guide lists the recipes, not the effects"
	agGemSrc    = "dataset items: no gem item (class_id 3) and no socket column; the game data for WoW Forever lists none"
)

var (
	agOnce sync.Once
	agDS   store.DataStore
)

func agStore() store.DataStore {
	agOnce.Do(func() { agDS = store.NewDir("../../testdata/usability_snapshot") })
	return agDS
}

func agFinish(t *testing.T, area, title string, rows []benchRow) {
	t.Helper()
	results := make([]string, len(rows))
	for i, r := range rows {
		results[i] = r.result
		if strings.HasPrefix(r.result, "differ") {
			t.Errorf("%s: advisor %q, reference %q", r.check, r.advisor, r.reference)
		}
	}
	fmt.Println(benchsummary.AreaLine(area, results))
	writeAgTable(t, title, rows)
}

func agResult(ok bool, bad string) string {
	if ok {
		return "match"
	}
	return "differ: " + bad
}

// agClasses are the nine classes: the dataset's class id and the name a player types.
var agClasses = []struct {
	token, word string
	id          int64
}{
	{"WARRIOR", "warrior", 1}, {"PALADIN", "paladin", 2}, {"HUNTER", "hunter", 3}, {"ROGUE", "rogue", 4}, {"PRIEST", "priest", 5},
	{"SHAMAN", "shaman", 7}, {"MAGE", "mage", 8}, {"WARLOCK", "warlock", 9}, {"DRUID", "druid", 11},
}

// agLearnable is the dataset's weapon skills the class can learn, read straight from the rows.
func agLearnable(t *testing.T, classID int64) []string {
	t.Helper()
	rows, err := agStore().Filter("weapon_skills", store.Range{Column: "class_id", Min: classID, Max: classID})
	if err != nil || len(rows) == 0 {
		t.Fatalf("weapon_skills class %d: %v (%d rows)", classID, err, len(rows))
	}
	var out []string
	for _, r := range rows {
		if b, _ := r["learnable"].(bool); b {
			out = append(out, str(r["skill_name"]))
		}
	}
	sort.Strings(out)
	return out
}

// agSkillsIn is the skill names a facts text lists after "can learn": a line "… weapon skills: A, B, C (…" or "The class can learn: A, B."
func agSkillsIn(facts, marker string) []string {
	i := strings.Index(facts, marker)
	if i < 0 {
		return nil
	}
	rest := facts[i+len(marker):]
	if j := strings.IndexAny(rest, "(\n"); j >= 0 {
		rest = rest[:j]
	}
	var out []string
	for _, s := range strings.Split(strings.TrimRight(strings.TrimSpace(rest), ".; "), ", ") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// TestOfflineBenchmarkArmorWeaponClassWeapons: asked about another class, the facts list exactly the weapon skills the dataset says that
// class learns.
func TestOfflineBenchmarkArmorWeaponClassWeapons(t *testing.T) {
	var out []benchRow
	for _, c := range agClasses {
		asker := "WARRIOR"
		if c.token == asker {
			asker = "MAGE"
		}
		q := fmt.Sprintf("What weapons can a %s use?", c.word)
		facts := ProficiencyFacts(character.Character{Class: asker}, agStore(), q)
		got := agSkillsIn(facts, "can learn these weapon skills: ")
		want := agLearnable(t, c.id)
		out = append(out, benchRow{q, strings.Join(got, ", "), strings.Join(want, ", "), agWeaponSrc,
			agResult(strings.Join(got, ",") == strings.Join(want, ",") && len(want) > 0, "the weapon skills listed are not the dataset's learnable skills")})
	}
	agFinish(t, "advice-armor-weapon-class-weapons", "Offline weapons by class: the skills a class learns", out)
}

// TestOfflineBenchmarkArmorWeaponOwnWeapons: the character's own class gets the same skills in the weapon facts.
func TestOfflineBenchmarkArmorWeaponOwnWeapons(t *testing.T) {
	var out []benchRow
	for _, c := range agClasses {
		q := "Which weapons can I use?"
		facts := WeaponFacts(character.Character{Class: c.token}, agStore(), q)
		got := agSkillsIn(facts, "The class can learn: ")
		want := agLearnable(t, c.id)
		out = append(out, benchRow{c.token + " asks: " + q, strings.Join(got, ", "), strings.Join(want, ", "), agWeaponSrc,
			agResult(strings.Join(got, ",") == strings.Join(want, ",") && len(want) > 0, "the weapon skills listed are not the dataset's learnable skills")})
	}
	agFinish(t, "advice-armor-weapon-own-weapons", "Offline weapons by class: the character's own class", out)
}

// agYesNo are single-weapon questions: the facts must list the skill when the dataset says the class learns it and must not otherwise.
var agYesNo = []struct{ class, word, skill, q string }{
	{"PRIEST", "priest", "Staves", "Can a priest use a staff?"}, {"PRIEST", "priest", "One-Handed Swords", "Can a priest use a sword?"},
	{"MAGE", "mage", "One-Handed Swords", "Can a mage use a sword?"}, {"MAGE", "mage", "Wands", "Can a mage use a wand?"},
	{"ROGUE", "rogue", "Two-Handed Swords", "Can a rogue use a two-handed sword?"}, {"ROGUE", "rogue", "Daggers", "Can a rogue use a dagger?"},
	{"PALADIN", "paladin", "Bows", "Can a paladin use a bow?"}, {"PALADIN", "paladin", "Polearms", "Can a paladin use a polearm?"},
	{"WARLOCK", "warlock", "Daggers", "Can a warlock use a dagger?"}, {"DRUID", "druid", "One-Handed Swords", "Can a druid use a sword?"},
	{"DRUID", "druid", "Polearms", "Can a druid use a polearm?"}, {"HUNTER", "hunter", "Two-Handed Axes", "Can a hunter use two-handed axes?"},
	{"SHAMAN", "shaman", "Two-Handed Maces", "Can a shaman use a two-handed mace?"}, {"WARRIOR", "warrior", "Guns", "Can a warrior use a gun?"},
}

func TestOfflineBenchmarkArmorWeaponCanUse(t *testing.T) {
	var out []benchRow
	for _, tc := range agYesNo {
		var id int64
		for _, c := range agClasses {
			if c.token == tc.class {
				id = c.id
			}
		}
		want := false
		for _, s := range agLearnable(t, id) {
			want = want || s == tc.skill
		}
		asker := "WARRIOR"
		if tc.class == asker {
			asker = "MAGE"
		}
		got := false
		for _, s := range agSkillsIn(ProficiencyFacts(character.Character{Class: asker}, agStore(), tc.q), "can learn these weapon skills: ") {
			got = got || s == tc.skill
		}
		ans := map[bool]string{true: "lists " + tc.skill, false: "does not list " + tc.skill}
		out = append(out, benchRow{tc.q, ans[got], ans[want], agWeaponSrc, agResult(got == want, "the skill listing is not the dataset's")})
	}
	agFinish(t, "advice-armor-weapon-can-use", "Offline weapons by class: can this class use this weapon", out)
}

// agArmor is each class's armor ladder and shield, the game's rule.
var agArmor = []struct {
	token, word, ladder string
	shield              bool
}{
	{"WARRIOR", "warrior", "Armor: mail until level 40, then plate.", true}, {"PALADIN", "paladin", "Armor: mail until level 40, then plate.", true},
	{"HUNTER", "hunter", "Armor: leather until level 40, then mail.", false}, {"SHAMAN", "shaman", "Armor: leather until level 40, then mail.", true},
	{"ROGUE", "rogue", "Armor: leather at every level.", false}, {"DRUID", "druid", "Armor: leather at every level.", false},
	{"PRIEST", "priest", "Armor: cloth at every level.", false}, {"MAGE", "mage", "Armor: cloth at every level.", false}, {"WARLOCK", "warlock", "Armor: cloth at every level.", false},
}

func TestOfflineBenchmarkArmorWeaponArmorType(t *testing.T) {
	var out []benchRow
	for _, c := range agArmor {
		asker := "WARRIOR"
		if c.token == asker {
			asker = "MAGE"
		}
		q := fmt.Sprintf("Which armor type should my %s wear?", c.word)
		facts := ProficiencyFacts(character.Character{Class: asker}, agStore(), q)
		shield := "Cannot use a shield."
		if c.shield {
			shield = "Can carry a shield."
		}
		ok := strings.Contains(facts, c.ladder) && strings.Contains(facts, shield)
		out = append(out, benchRow{q, firstSentence(facts, "Armor:"), c.ladder + " " + shield, agArmorSrc, agResult(ok, "the armor type, the level it changes or the shield rule")})
	}
	agFinish(t, "advice-armor-weapon-armor-type", "Offline armor by class: the type and the shield", out)
}

// firstSentence is the text of facts from marker to the end of the sentence that follows the ladder (the shield sentence included).
func firstSentence(facts, marker string) string {
	i := strings.Index(facts, marker)
	if i < 0 {
		return "no armor line"
	}
	rest := facts[i:]
	if j := strings.Index(rest, " The class may"); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// TestOfflineBenchmarkArmorWeaponWearQuestions: questions that name a lighter or heavier type than the class uses are answered from the
// ladder, with the type the class wears.
func TestOfflineBenchmarkArmorWeaponWearQuestions(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, want string }{
		{"Can a rogue wear mail?", "Armor: leather at every level."},
		{"Can my mage wear plate armor?", "Armor: cloth at every level."},
		{"Can a druid wear leather and use shields?", "Cannot use a shield."},
		{"Can a hunter wear mail at 30?", "Armor: leather until level 40, then mail."},
		{"Can a shaman wear plate?", "Armor: leather until level 40, then mail."},
		{"Can a paladin use a shield?", "Can carry a shield."},
		{"Can a priest wear leather?", "Armor: cloth at every level."},
		{"Can a warlock wear a shield?", "Cannot use a shield."},
	} {
		facts := ProficiencyFacts(character.Character{Class: "WARRIOR"}, agStore(), tc.q)
		out = append(out, benchRow{tc.q, firstSentence(facts, "Armor:"), tc.want, agArmorSrc, agResult(strings.Contains(facts, tc.want), "the armor rule for the class named")})
	}
	agFinish(t, "advice-armor-weapon-wear", "Offline armor by class: questions that name a type", out)
}

// agEnchGem are the enchant and gem questions that ask which to use, how much one gives or what it fits; the facts must say the data holds
// none and name no enchant, amount or gem.
var agEnchGem = []struct{ q, src string }{
	{"What is the best enchant for my chest?", agEnchSrc},
	{"Which enchant should I put on my weapon?", agEnchSrc},
	{"Best enchant for boots at level 40?", agEnchSrc},
	{"What enchant should my warrior's two-handed sword have?", agEnchSrc},
	{"Does Enchant Weapon - Crusader work on a dagger?", agEnchSrc},
	{"How much stamina does Enchant Bracer - Minor Stamina give?", agEnchSrc},
	{"Is Enchant Cloak - Minor Resistance worth it?", agEnchSrc},
	{"What should I enchant my gloves with?", agEnchSrc},
	{"Which enchants can I put on a shield?", agEnchSrc},
	{"What enchant do you recommend for my helm?", agEnchSrc},
	{"Which gem should I put in my helm?", agGemSrc},
	{"What are the best gems for my class?", agGemSrc},
	{"Does my chest have a socket for a gem?", agGemSrc},
	{"Which gems give hit rating?", agGemSrc},
	{"Which socket bonus is better, stamina or strength?", agGemSrc},
}

const agHead = "Enchants and gems:"

func TestOfflineBenchmarkArmorWeaponEnchantGemA(t *testing.T) { agEnchGemRows(t, "a", agEnchGem[:5]) }
func TestOfflineBenchmarkArmorWeaponEnchantGemB(t *testing.T) { agEnchGemRows(t, "b", agEnchGem[5:10]) }
func TestOfflineBenchmarkArmorWeaponEnchantGemC(t *testing.T) { agEnchGemRows(t, "c", agEnchGem[10:]) }

func agEnchGemRows(t *testing.T, part string, cases []struct{ q, src string }) {
	var out []benchRow
	for _, tc := range cases {
		facts := LimitFacts(tc.q)
		ok := strings.Contains(facts, agHead) && strings.Contains(facts, "Say so")
		got := "no line saying the data holds no enchant effect or gem: the answer may name one from memory"
		if ok {
			got = agHead + " the data has none, say so"
		}
		out = append(out, benchRow{tc.q, got, "the data holds no enchant effect, item type or gem row: the facts say so and name none", tc.src, agResult(ok, "the question gets no line saying the data holds nothing")})
	}
	agFinish(t, "advice-armor-weapon-enchant-gem-"+part, "Offline enchants and gems: which one to use, the dataset holds none ("+part+")", out)
}

// TestOfflineBenchmarkArmorWeaponEnchantGemControls: questions about Enchanting as a profession, disenchanting and gem bags are not
// questions about an enchant or a gem to use; they get no such line.
func TestOfflineBenchmarkArmorWeaponEnchantGemControls(t *testing.T) {
	var out []benchRow
	for _, q := range []string{
		"How do I level Enchanting from 1 to 75?",
		"Where do I learn Expert Enchanting?",
		"What does disenchanting a green sword give?",
		"Can my druid use a gem bag?",
		"Which weapons can a priest use?",
		"Which armor type should my paladin wear?",
	} {
		facts := LimitFacts(q)
		ok := !strings.Contains(facts, agHead)
		got := map[bool]string{true: "no enchant or gem line", false: "carries the enchant and gem line"}
		out = append(out, benchRow{q, got[ok], got[true], agEnchSrc, agResult(ok, "an enchant and gem line on a question that asks none")})
	}
	agFinish(t, "advice-armor-weapon-enchant-gem-controls", "Offline enchants and gems: questions that are neither", out)
}

// TestOfflineBenchmarkArmorWeaponNoGemRows: the reference of the enchant and gem cases: the dataset holds no gem item.
func TestOfflineBenchmarkArmorWeaponNoGemRows(t *testing.T) {
	rows, err := agStore().Filter("items", store.Range{Column: "class_id", Min: int64(3), Max: int64(3)})
	out := []benchRow{{"dataset items of class 3 (gem)", fmt.Sprintf("%d rows", len(rows)), "0 rows", agGemSrc, agResult(err == nil && len(rows) == 0, "the dataset holds gem items; the facts line says it holds none")}}
	agFinish(t, "advice-armor-weapon-enchant-gem-rows", "Offline enchants and gems: the dataset's gem rows", out)
}

func writeAgTable(t *testing.T, title string, rows []benchRow) {
	path := os.Getenv("WOWC_BENCH_REPORT")
	if path == "" || len(rows) == 0 {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### %s\n\n| Check | Advisor | Reference | Source | Result |\n| --- | --- | --- | --- | --- |\n", title)
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", r.check, r.advisor, r.reference, r.source, r.result)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(b.String() + "\n"); err != nil {
		t.Fatal(err)
	}
}

// TestOfflineBenchmarkArmorWeaponEnchantIsNoWeaponSkill: a question that names a weapon only to ask which enchant it takes is no weapon-skill
// question (a game data without weapon tables would otherwise be told to say it has no weapon facts), while a question that also asks
// which weapons the class uses is one.
func TestOfflineBenchmarkArmorWeaponEnchantIsNoWeaponSkill(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q      string
		weapon bool
	}{
		{"Which enchant should I put on my weapon?", false},
		{"Does Enchant Weapon - Crusader work on a dagger?", false},
		{"What enchant should my warrior's two-handed sword have?", false},
		{"Can my priest use a staff, and which enchant is best for it?", true},
		{"Which weapons can I wield?", true},
		{"Where do I train two-handed swords?", true},
	} {
		got := WeaponFacts(character.Character{Class: "WARRIOR"}, store.NewDir("../../testdata/advice_snapshot"), tc.q) != "" // a snapshot with no weapon_skills table
		word := map[bool]string{true: "weapon-skill facts", false: "no weapon-skill facts"}
		out = append(out, benchRow{tc.q, word[got], word[tc.weapon], agEnchSrc + "; " + agWeaponSrc, agResult(got == tc.weapon, "weapon-skill facts on an enchant question, or none on a weapon question")})
	}
	agFinish(t, "advice-armor-weapon-enchant-weapon-skill", "Offline enchants: an enchant question is no weapon-skill question", out)
}
