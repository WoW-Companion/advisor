package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline hit cap, defense cap, resilience, weapon skill cap, profession skill cap and level-based skill benchmark: what the advisor puts in front of the model when a player asks how much hit a
// class needs, what defense makes a tank immune to crits, what resilience does, which stats to prioritise, how high a weapon or defense skill goes at a level, which weapon skills a class starts with,
// what skill a profession rank covers and what character level it asks, and what skill cap a level allows, beside the dataset's rows (item stat types; weapon_skills; profession_notes ranks and
// profession_tiers) and the game's values (the Forever class and profession guides the earlier benchmarks cite; no page was read for this run), with no network. The dataset holds the amount of a rating
// an item carries and nothing else about it: no hit cap, no crit-immunity defense, no resilience effect, no expertise cap, no rating conversion, no stat priority, no weapon or defense skill cap by
// level, so a case it cannot answer checks that the advisor says so, states no figure and lets the model read a guide page (ask.GuideLookup); a game fact the dataset lacks is marked "(data)". A row
// marked "before" gave the model no line, a wrong one, or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	hcRatingSrc = "dataset items.stats (stat types 12 Defense, 16 to 18 Hit, 31 Hit, 32 Crit, 35 Resilience, 37 Expertise: amount only); game: Forever class and stat guides; the dataset holds no cap, immunity, effect or conversion"
	hcPrioSrc   = "dataset items.stats (amounts only); game: the Forever class guides' stat priorities; the dataset holds no stat priority (talent_priorities is talent points only)"
	hcWeaponSrc = "dataset weapon_skills (class, skill, learnable, default_known), weapon_masters (cost, level); game: weapon and defense skill cap 5 per character level (Warcraft Wiki, Weapon skill, Defense); the dataset holds no skill rank or cap"
	hcStartSrc  = "dataset weapon_skills (default_known: known at the start for at least one race of the class)"
	hcRankSrc   = "dataset profession_notes ranks (skill_min, skill_cap, min_level), profession_tiers (tier, skill_required, min_level); the Forever profession guides named in source_url"
	hcLevelSrc  = "dataset profession_notes ranks (skill_cap, min_level): the highest rank a level may train"

	hcRatingLine = "Combat ratings and caps:"
	hcWeaponLine = "Weapon skill levels:"
	hcStackLine  = "Stack size:"
	hcRankLine   = "Profession ranks (what each rank asks"
)

// hcFacts is every facts line the advisor adds for a question of these kinds for a level 60 character, in the order the ask path adds them.
func hcFacts(side, class string) func(string) string {
	return func(q string) string { return mwFacts(q, side, class) }
}

// hcDefaults are the weapon skills the dataset marks as known at the start for a class (weapon_skills.default_known), sorted.
func hcDefaults(t *testing.T, class string) []string {
	t.Helper()
	rows, err := store.NewDir("../../testdata/places_snapshot").Filter("weapon_skills", store.Range{Column: "class_id", Min: classID(class), Max: classID(class)})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rows {
		if l, _ := r["learnable"].(bool); !l {
			continue
		}
		if d, _ := r["default_known"].(bool); d {
			out = append(out, text(r["skill_name"]))
		}
	}
	sort.Strings(out)
	if len(out) == 0 {
		t.Fatalf("%s: the snapshot marks no default weapon skill", class)
	}
	return out
}

// TestOfflineBenchmarkHitCap: how much hit a melee, ranged or spell attacker needs, and whether hit or crit is worth more: the dataset holds the amount of a rating on an item, never a cap.
func TestOfflineBenchmarkHitCap(t *testing.T) {
	mwRun(t, "hit-cap", "Offline hit cap: melee, ranged, spell and dual wield", []mwCase{
		{q: "What is the melee hit cap?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no hit cap", game: "a hit cap against a boss, in the Forever melee guides", src: hcRatingSrc, before: true},
		{q: "How much hit rating do I need to hit a level 63 boss?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no hit cap or miss chance", game: "the hit a boss needs, in the Forever melee guides", src: hcRatingSrc, before: true},
		{q: "What is the spell hit cap for a mage?", side: "Horde", class: "MAGE", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no spell hit cap", game: "the spell hit cap, in the Forever mage guides", src: hcRatingSrc, before: true},
		{q: "What is the ranged hit cap for a hunter?", side: "Horde", class: "HUNTER", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no ranged hit cap", game: "the ranged hit cap, in the Forever hunter guides", src: hcRatingSrc, before: true},
		{q: "How much hit does a dual wield rogue need?", side: "Horde", class: "ROGUE", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no dual wield hit cap", game: "a dual wielder needs more hit than a one-hander, in the Forever rogue guides", src: hcRatingSrc, before: true},
		{q: "What is my miss chance against a boss?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no miss chance by level difference", game: "a miss chance by level difference, in the Forever melee guides", src: hcRatingSrc, before: true},
		{q: "Should a rogue stack hit or crit?", side: "Horde", class: "ROGUE", want: []string{hcRatingLine}, not: []string{hcStackLine}, guide: 1, data: "the dataset holds no hit cap or rating worth", game: "hit up to its cap, then crit, in the Forever rogue guides", src: hcRatingSrc, before: true},
		{q: "Is hit better than crit for a mage?", side: "Horde", class: "MAGE", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no rating worth", game: "hit to its cap, then crit, in the Forever mage guides", src: hcRatingSrc, before: true},
		{q: "Do I need hit rating as a hunter?", side: "Horde", class: "HUNTER", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no hit cap", game: "a hunter needs ranged hit, in the Forever hunter guides", src: hcRatingSrc, before: true},
		{q: "What level does a warrior learn Charge?", side: "Horde", class: "WARRIOR", not: []string{hcRatingLine}, game: "a spell question: no rating line", src: stQuietSrc},
		{q: "What level do I get when I hit 40 on a quest?", side: "Horde", class: "WARRIOR", not: []string{hcRatingLine, hcStackLine}, game: "a level question, no hit rating", src: stQuietSrc},
	})
}

// TestOfflineBenchmarkDefenseCap: the defense that makes a tank immune to crits and what a defense rating does: the dataset has the amount on an item, no skill or cap.
func TestOfflineBenchmarkDefenseCap(t *testing.T) {
	mwRun(t, "defense-cap", "Offline defense cap and crit immunity", []mwCase{
		{q: "What is the defense cap for a tank?", side: "Alliance", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no defense cap", game: "a defense skill that makes a tank uncrittable, in the Forever tank guides", src: hcRatingSrc, before: true},
		{q: "How much defense do I need to be crit immune?", side: "Alliance", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no crit immunity defense", game: "the defense skill or rating for crit immunity, in the Forever tank guides", src: hcRatingSrc, before: true},
		{q: "What defense skill makes a warrior uncrittable?", side: "Alliance", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no crit immunity defense", game: "the defense skill for crit immunity, in the Forever warrior guides", src: hcRatingSrc, before: true},
		{q: "Does a feral druid need defense to be crit immune?", side: "Alliance", class: "DRUID", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no crit immunity defense", game: "a bear tank needs defense, in the Forever druid guides", src: hcRatingSrc, before: true},
		{q: "What does defense rating do?", side: "Alliance", class: "PALADIN", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no defense rating conversion", game: "defense rating raises defense skill, in the Forever tank guides", src: hcRatingSrc, before: true},
		{q: "What is the crit immunity cap for a protection paladin?", side: "Alliance", class: "PALADIN", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no crit immunity defense", game: "the defense a paladin tank needs, in the Forever paladin guides", src: hcRatingSrc, before: true},
		{q: "What is the dodge cap or parry cap?", side: "Alliance", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no avoidance cap", game: "a tank's avoidance has no cap in the guides' tables", src: hcRatingSrc, before: true},
	})
}

// TestOfflineBenchmarkResilience: what resilience does, whether it matters in PvE and how much a player wants, and the talent that shares its name.
func TestOfflineBenchmarkResilience(t *testing.T) {
	mwRun(t, "resilience", "Offline resilience and its PvP role", []mwCase{
		{q: "What does resilience do?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no resilience effect", game: "resilience cuts the damage and crit chance of other players", src: hcRatingSrc, before: true},
		{q: "Is resilience useful in PvE?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no resilience effect", game: "resilience matters against players, not monsters", src: hcRatingSrc, before: true},
		{q: "How much resilience should I get for PvP?", side: "Horde", class: "ROGUE", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no resilience target", game: "a resilience target for PvP, in the Forever PvP guides", src: hcRatingSrc, before: true},
		{q: "Does resilience reduce crit damage?", side: "Horde", class: "MAGE", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no resilience effect", game: "resilience lowers the chance to be crit and the damage of a crit", src: hcRatingSrc, before: true},
		{q: "What is the expertise cap?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no expertise cap", game: "an expertise cap, in the Forever melee guides", src: hcRatingSrc, before: true},
		{q: "What does the Arcane Resilience talent do?", side: "Horde", class: "MAGE", not: []string{hcRatingLine}, game: "a mage talent, no rating", src: stQuietSrc},
	})
}

// TestOfflineBenchmarkStatPriority: which stat a class or spec prioritises: the dataset holds no stat priority.
func TestOfflineBenchmarkStatPriority(t *testing.T) {
	mwRun(t, "stat-priority", "Offline stat priority by class and spec", []mwCase{
		{q: "What stat should a fury warrior prioritise?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no stat priority", game: "a stat priority by spec, in the Forever warrior guides", src: hcPrioSrc, before: true},
		{q: "What stats should a holy priest get?", side: "Alliance", class: "PRIEST", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no stat priority", game: "a stat priority by spec, in the Forever priest guides", src: hcPrioSrc, before: true},
		{q: "What is the stat priority for a protection warrior?", side: "Horde", class: "WARRIOR", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no stat priority", game: "a stat priority by spec, in the Forever warrior guides", src: hcPrioSrc, before: true},
		{q: "Which stats should I prioritize on gear as a mage?", side: "Horde", class: "MAGE", want: []string{hcRatingLine}, guide: 1, data: "the dataset holds no stat priority", game: "a stat priority by spec, in the Forever mage guides", src: hcPrioSrc, before: true},
	})
}

// TestOfflineBenchmarkWeaponSkillCap: how high a weapon or defense skill goes at a level, and which weapon skills a class starts with: the dataset holds the skills a class learns and what it starts with.
func TestOfflineBenchmarkWeaponSkillCap(t *testing.T) {
	startLine := func(class string) string {
		return "- The class starts knowing, for at least one of its races: " + strings.Join(hcDefaults(t, class), ", ")
	}
	mwRun(t, "weapon-skill-cap", "Offline weapon skill cap by level and starting skills", []mwCase{
		{q: "What is the weapon skill cap at level 40?", side: "Horde", class: "WARRIOR", want: []string{hcWeaponLine}, guide: 1, data: "the dataset holds no weapon skill cap by level", game: "a weapon skill caps at 5 per character level", src: hcWeaponSrc, before: true},
		{q: "What is my maximum sword skill at level 30?", side: "Horde", class: "WARRIOR", want: []string{hcWeaponLine}, guide: 1, data: "the dataset holds no weapon skill cap by level", game: "a weapon skill caps at 5 per character level, 150 at level 30", src: hcWeaponSrc, before: true},
		{q: "How high can my defense skill go at level 50?", side: "Alliance", class: "WARRIOR", want: []string{hcWeaponLine}, guide: 1, data: "the dataset holds no defense skill cap by level", game: "defense caps at 5 per character level, 250 at level 50", src: hcWeaponSrc, before: true},
		{q: "How many skill points do I get per level?", side: "Horde", class: "ROGUE", want: []string{hcWeaponLine}, guide: 1, data: "the dataset holds no skill points per level", game: "a weapon skill's cap rises 5 per character level", src: hcWeaponSrc, before: true},
		{q: "What is the highest dagger skill I can have at level 20?", side: "Horde", class: "ROGUE", want: []string{hcWeaponLine}, guide: 1, data: "the dataset holds no weapon skill cap by level", game: "100 at level 20", src: hcWeaponSrc, before: true},
		{q: "What is the weapon skill max for a level 60?", side: "Alliance", class: "PALADIN", want: []string{hcWeaponLine}, guide: 1, data: "the dataset holds no weapon skill cap by level", game: "300 at level 60", src: hcWeaponSrc, before: true},
		{q: "Which weapon skills does a rogue start with?", side: "Horde", class: "ROGUE", want: []string{startLine("ROGUE")}, game: "the rogue starts with daggers, swords, maces and more by race", src: hcStartSrc, before: true},
		{q: "What weapon skills does a mage start with?", side: "Alliance", class: "MAGE", want: []string{startLine("MAGE")}, game: "a mage starts with staves, daggers and wands", src: hcStartSrc, before: true},
		{q: "Which weapon skills does a paladin already have at level 1?", side: "Alliance", class: "PALADIN", want: []string{startLine("PALADIN")}, game: "a paladin starts with maces", src: hcStartSrc, before: true},
		{q: "Which weapons can a priest use?", side: "Alliance", class: "PRIEST", not: []string{"The class starts knowing"}, game: "no start question: the learnable list only", src: hcStartSrc},
	})
}

// hcRankRow is a profession rank question the advisor answers from the dataset's rank table and the profession_tiers row.
func hcRankRow(t *testing.T, q, prof, tier string) sxCase {
	t.Helper()
	span, lvl := sxSpan(t, tier)
	if tier == "Apprentice" {
		return sxCase{q: q, ref: "dataset profession_notes: " + span + ", no level; no profession_tiers row", src: hcRankSrc, facts: ckRank(ckHorde()), want: []string{prof + ": the rank a character starts with", span}}
	}
	r := ckTier(t, prof, tier, "Horde")
	level := r.level
	if level == 0 {
		level = lvl
	}
	want := []string{span}
	ref := fmt.Sprintf("dataset profession_notes: %s; profession_tiers %s %s: skill %d", span, tier, prof, r.skill)
	want = append(want, fmt.Sprintf("needs %s skill %d and ", prof, r.skill))
	ref += fmt.Sprintf(", character level %d", level)
	return sxCase{q: q, ref: ref, src: hcRankSrc, facts: ckRank(ckHorde()), want: want}
}

// TestOfflineBenchmarkProfessionSkillCap: the skill a profession rank covers and the skill and character level it asks, from the rank table and the profession rows.
func TestOfflineBenchmarkProfessionSkillCap(t *testing.T) {
	cases := []sxCase{
		hcRankRow(t, "What is the skill cap for Apprentice Mining?", "Mining", "Apprentice"),
		hcRankRow(t, "What skill do I need for Journeyman Blacksmithing?", "Blacksmithing", "Journeyman"),
		hcRankRow(t, "What level do I need for Journeyman Alchemy?", "Alchemy", "Journeyman"),
		hcRankRow(t, "What is the skill range of Expert Tailoring?", "Tailoring", "Expert"),
		hcRankRow(t, "What level do I need to learn Expert Herbalism?", "Herbalism", "Expert"),
		hcRankRow(t, "What skill do I need for Artisan Leatherworking?", "Leatherworking", "Artisan"),
		hcRankRow(t, "What level do I need for Artisan Cooking?", "Cooking", "Artisan"),
		hcRankRow(t, "What skill do I need for Artisan First Aid?", "First Aid", "Artisan"),
		hcRankRow(t, "What is the max skill for Artisan Engineering?", "Engineering", "Artisan"),
		{q: "What do I need for Master Mining?", ref: "the guide's ranks stop at Artisan: no Master row, so no figure", src: hcRankSrc, facts: ckRank(ckHorde()), want: []string{"no Master rank for Mining"}, not: []string{"Master Mining: needs"}},
		{q: "What are the Enchanting ranks and their skill?", ref: "dataset profession_notes ranks 1 to 75, 75 to 150, 150 to 225, 225 to 300", src: hcRankSrc, facts: ckRank(ckHorde()), want: []string{"Journeyman skill 75 to 150", "Expert skill 150 to 225", "Artisan skill 225 to 300"}},
	}
	sxRun(t, "profession-skill-cap", "Offline profession skill caps and the level each rank asks", cases)
}

// hcCapAt is the highest skill a level may train to by the dataset's rank rows: the largest skill_cap among the ranks whose min_level the level meets.
func hcCapAt(t *testing.T, level int64) int64 {
	t.Helper()
	best := int64(0)
	for _, r := range tsRows(t, "profession_notes", "section", "ranks") {
		if num(r["min_level"]) <= level && num(r["skill_cap"]) > best {
			best = num(r["skill_cap"])
		}
	}
	return best
}

// TestOfflineBenchmarkLevelSkillCap: the skill cap a character level allows, and which question is the rank table's (a profession's) and which a weapon skill's.
func TestOfflineBenchmarkLevelSkillCap(t *testing.T) {
	notes := professions.LoadNotes(tsStore())
	var out []benchRow
	for _, lv := range []int{1, 4, 5, 9, 10, 19, 20, 34, 35, 60} {
		want := hcCapAt(t, int64(lv))
		got, tier := notes.CapAt(lv)
		bad := ""
		if int64(got) != want {
			bad = fmt.Sprintf("the advisor's cap at level %d is %d", lv, got)
		}
		out = append(out, prRow(fmt.Sprintf("What skill cap do I have at level %d?", lv), fmt.Sprintf("%s: skill %d to %d, from character level %d", tier.Name, tier.SkillMin, tier.SkillCap, tier.MinLevel),
			fmt.Sprintf("dataset profession_notes ranks: the highest rank a level %d meets covers up to skill %d", lv, want), hcLevelSrc, false, bad))
	}
	// a question about a named profession's highest skill gets the profession's rank table as its pack: the table's last rank is the dataset's highest cap
	top := notes.Tiers[len(notes.Tiers)-1]
	topBad := ""
	if cl := ask.Classify("What is the highest skill I can reach in Mining?", nil, nil); cl.Topic != ask.TopicProfession || cl.Subject != "mining" {
		topBad = fmt.Sprintf("topic %q subject %q, want the Mining rank table", cl.Topic, cl.Subject)
	} else if want := hcCapAt(t, 60); int64(top.SkillCap) != want {
		topBad = fmt.Sprintf("the table's last rank ends at skill %d", top.SkillCap)
	}
	out = append(out, prRow("What is the highest skill I can reach in Mining?", fmt.Sprintf("%s: skill %d to %d, from character level %d (the last rank of the table)", top.Name, top.SkillMin, top.SkillCap, top.MinLevel),
		fmt.Sprintf("dataset profession_notes ranks: the last rank covers skill %d to %d, no rank above", top.SkillMin, hcCapAt(t, 60)), hcLevelSrc, false, topBad))
	for _, c := range []struct {
		q     string
		ranks bool // the question is the profession rank table's
		why   string
		pre   bool
	}{
		{"What skill cap do I have at level 20?", true, "a profession skill cap by level", false},
		{"When can I train expert?", true, "a profession rank", false},
		{"What level do I need for Artisan?", true, "a profession rank", false},
		{"What is the profession skill cap for apprentice?", true, "a profession rank", false},
		{"What is the weapon skill cap at level 40?", false, "a weapon skill cap: the weapon line's, no profession rank table", true},
		{"What is the max weapon skill for a level 20?", false, "a weapon skill cap: the weapon line's, no profession rank table", false},
		{"How high can my defense skill go at level 50?", false, "a defense skill cap: the weapon line's, no profession rank table", false},
	} {
		cl := ask.Classify(c.q, nil, nil)
		got := fmt.Sprintf("topic %q subject %q", cl.Topic, cl.Subject)
		bad := ""
		if isRanks := cl.Topic == ask.TopicProfession && cl.Subject == "ranks"; isRanks != c.ranks {
			bad = fmt.Sprintf("the profession rank table is %v, want %v", isRanks, c.ranks)
		}
		out = append(out, prRow(c.q, got, c.why, hcLevelSrc, c.pre, bad))
	}
	finish(t, "level-skill-cap", "Offline level-based skill cap answers", out)
}

// ---- the data findings ----

func TestOfflineBenchmarkCombatRatingSkillCapDataFindings(t *testing.T) {
	var out []benchRow
	for _, g := range []struct{ what, game, src string }{
		{"a hit cap (melee, ranged, spell, dual wield), a miss chance by level difference and a rating-to-percentage conversion by level: items.stats holds only the amount of a Hit Rating", "the Forever melee, ranged and spell guides give the hit a boss needs", hcRatingSrc},
		{"a crit-immunity defense skill or rating for a tank, a defense rating conversion and an avoidance cap: items.stats holds only the amount of a Defense, Dodge, Parry or Block Rating", "the Forever tank guides give the defense a tank needs to be uncrittable", hcRatingSrc},
		{"a resilience effect, a PvE or PvP worth and a target: items.stats holds only the amount of a Resilience Rating", "the Forever PvP guides give what resilience does and how much a player wants", hcRatingSrc},
		{"an expertise cap and a rating conversion: items.stats holds only the amount of an Expertise Rating", "the Forever melee guides give an expertise cap", hcRatingSrc},
		{"a stat priority for a class or spec: talent_priorities holds talent points only, and no table holds a stat order", "the Forever class guides give a stat priority by spec", hcPrioSrc},
		{"a weapon skill or defense skill rank and cap by level: weapon_skills holds which skills a class learns and starts with, weapon_masters the cost and level of a master's lesson", "a weapon skill and the defense skill cap at 5 per character level", hcWeaponSrc},
		{"which race starts with which weapon skill: weapon_skills.default_known is set when at least one race of the class starts with the skill, and no race mask is published", "a race starts with its own weapons (a human warrior with swords and maces, an orc warrior with axes)", hcStartSrc},
		{"a profession rank's character level where profession_tiers holds none (Journeyman Mining, Herbalism and Skinning have no min_level: the rank table's level 10 is used)", "Journeyman is learned at character level 10", hcRankSrc},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, g.src, "differ (data): the dataset holds no such row, so the advisor says so and names none"})
	}
	finish(t, "advice-combat-rating-skill-cap-data", "Offline hit cap, defense, resilience and skill caps: what the dataset does not hold", out)
}
