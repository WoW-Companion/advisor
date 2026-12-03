package paths_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline class spell rank, class quest, reagent, ammo and riding benchmark: what the advisor puts in front of the model when a player asks at which level a class learns a rank
// (put as "Rank III", "the third rank", "what does a level 20 mage learn"), how a class quest or a quest-taught spell is got, what a class spell uses up, which ammo a weapon fires and
// what level it needs, and what riding skill and a mount need, beside the dataset's rows (class_spells, talent_nodes, items class 6 ammo) and the Forever guides' class pages they were read from,
// with no network. The dataset holds no class quest line, spell reagent, ammo damage or stack size, riding skill or riding trainer, so each case it cannot answer checks that the advisor says so
// and names nothing from memory. A row marked "before" gave the model nothing, or the wrong line, before the fix. A difference the dataset's own rows cause is marked "(data)".
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	crRankSrc  = "dataset class_spells (name, rank, level; the lowest level of a rank); Forever guide class spell pages"
	crLevelSrc = "dataset class_spells (every ability and rank at one level), talent_nodes (a talent's first rank is bought with a point)"
	crTalSrc   = "dataset class_spells (rank, level), talent_nodes (the spell is a one-point talent); game: a talent point buys the first rank, the trainer the later ones (Forever guide talent pages)"
	crQuestSrc = "dataset quest_lines (none a class's), quests_observed (a few class quests by title); game: class quests are listed by class in the Forever guides' class pages"
	crReagSrc  = "dataset recipe_reagents (profession recipes only), class_spells (name, rank, level; no reagent column); game: class reagents are in the Forever guides' class pages"
	crAmmoSrc  = "dataset items (class_id 6 ammo: subclass 2 arrow, 3 bullet; name, required_level); no ammo damage, stack size or weapon link; game: bows and crossbows fire arrows, guns bullets"
	crRideSrc  = "dataset class_spells (no riding or mount spell row), items (a mount's required level only); game: riding is a trainer skill (Forever guides' mounts page)"
	crQuietSrc = "no such question: the line must not be added"
)

type crCase struct {
	q, class string
	level    int
	// kind: rank (spell, rank), top, level (level of the class), talent, marker, ammo, quiet
	kind    string
	spell   string
	rank    int
	want    []string // markers the facts must carry
	not     []string
	game    string
	src     string
	before  bool
	levelAt int // for ammo: the character level
}

func crFacts(t *testing.T, q, class string, level int) string {
	t.Helper()
	facts, _, _ := cfFacts(t, q)
	c := ieChar(level)
	c.Class = class
	for _, f := range []string{ask.SpellFacts(c, usabStore(), q), crAmmoFacts(c, usabStore(), q)} {
		if f != "" {
			facts += "\n" + f
		}
	}
	return facts
}

var crItem = regexp.MustCompile(`^(.+?)(?: Rank (\d+))?(?: \(a talent[^)]*\))?$`)

// crLevelRef is the names and ranks of a class at one level, straight from class_spells.
func crLevelRef(t *testing.T, class string, level int) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, r := range classRows(t, classID(strings.ToUpper(class)), level, level) {
		k := text(r["name"])
		if n := num(r["rank"]); n > 0 {
			k += fmt.Sprintf(" Rank %d", n)
		}
		out[k] = true
	}
	return out
}

func crTalentNode(t *testing.T, name string) bool {
	t.Helper()
	rows, err := usabStore().Filter("talent_nodes", store.Range{Column: "spell_id", Min: int64(1), Max: int64(1 << 40)})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if text(r["name"]) == name {
			return true
		}
	}
	return false
}

func crRun(t *testing.T, area, title string, cases []crCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		lv := c.levelAt
		if lv == 0 {
			lv = 60
		}
		facts := crFacts(t, c.q, c.class, lv)
		bad, got, ref := "", "", ""
		switch c.kind {
		case "rank", "top":
			rs := csrRef(t, c.class, c.spell)
			sorted := csrSortedRanks(rs)
			if len(sorted) == 0 {
				t.Fatalf("%s %s: not in the snapshot", c.class, c.spell)
			}
			r := c.rank
			if c.kind == "top" {
				r = sorted[len(sorted)-1]
			}
			ref = fmt.Sprintf("%s %s rank %d: level %d", c.class, c.spell, r, rs[r])
			got = firstLineMatching(facts, c.spell+" ("+strings.ToLower(c.class)+")")
			want := fmt.Sprintf("Rank %d: level %d.", r, rs[r])
			if c.kind == "top" {
				want = fmt.Sprintf("the highest Rank %d at level %d", r, rs[r])
			}
			if !strings.Contains(strings.ToLower(got), strings.ToLower(want)) {
				bad = "no " + want
			}
		case "level":
			ref = fmt.Sprintf("class_spells: %d rows of %s at level %d", len(crLevelRef(t, c.class, c.level)), c.class, c.level)
			got = firstLineMatching(facts, fmt.Sprintf("Learned at level %d by a %s", c.level, strings.ToLower(c.class)))
			if got == "" {
				bad = "no list of what the class learns at that level"
				break
			}
			_, list, _ := strings.Cut(got, "): ")
			list, _, _ = strings.Cut(list, ". Give no other")
			rows := crLevelRef(t, c.class, c.level)
			listed := 0
			for _, it := range strings.Split(list, ", ") {
				m := crItem.FindStringSubmatch(it)
				k := m[1]
				if m[2] != "" {
					k += " Rank " + m[2]
				}
				listed++
				if !rows[k] {
					bad = fmt.Sprintf("%q is no row at level %d", k, c.level)
				}
			}
			if bad == "" && listed == 0 {
				bad = "no ability listed"
			}
			if bad == "" && c.spell != "" && !strings.Contains(list, c.spell) {
				bad = "no " + c.spell
			}
			got = fmt.Sprintf("%d listed at level %d", listed, c.level)
		case "talent":
			if !crTalentNode(t, c.spell) {
				t.Fatalf("%s is not in talent_nodes", c.spell)
			}
			rs := csrRef(t, c.class, c.spell)
			ref = fmt.Sprintf("%s %s: a one-point talent (talent_nodes); rank 1 at level %d, rank 2 at level %d", c.class, c.spell, rs[1], rs[2])
			got = firstLineMatching(facts, c.spell+" ("+strings.ToLower(c.class)+")")
			if !strings.Contains(got, "It is also a talent") || !strings.Contains(got, fmt.Sprintf("Rank 1 level %d", rs[1])) {
				bad = "no statement that the spell is a talent, or its level"
			}
		case "marker", "quiet":
			ref = "no row for it: say so, name none; game: " + c.game
			got = "the line(s) " + strings.Join(c.want, " | ")
			for _, w := range c.want {
				if !strings.Contains(facts, w) {
					bad = "no line " + w
				}
			}
			if c.kind == "quiet" {
				ref, got = c.game, "no line added"
			}
		case "ammo":
			ref = "dataset ammo rows; game: " + c.game
			got = firstLineMatching(facts, "Ammunition (items class 6")
			if got == "" {
				bad = "no ammunition facts"
			}
			for _, w := range c.want {
				if bad == "" && !strings.Contains(got, w) {
					bad = "no " + w
				}
			}
		}
		for _, n := range c.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
			}
		}
		if len(got) > 200 {
			got = got[:200] + "…"
		}
		out = append(out, prRow(c.q, got, ref, c.src, c.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkClassRankWordings: the rank of a spell put in digits, Roman numerals and words, and the last rank, for the nine classes.
func TestOfflineBenchmarkClassRankWordings(t *testing.T) {
	crRun(t, "class-rank-wordings", "Offline class spell ranks: a rank asked by number, numeral or word", []crCase{
		{q: "At what level does a mage learn Frostbolt rank 3?", class: "MAGE", kind: "rank", spell: "Frostbolt", rank: 3, src: crRankSrc},
		{q: "What level is the second rank of Fire Blast?", class: "MAGE", kind: "rank", spell: "Fire Blast", rank: 2, src: crRankSrc, before: true},
		{q: "At what level do I learn Rank III of Lesser Healing Wave?", class: "SHAMAN", kind: "rank", spell: "Lesser Healing Wave", rank: 3, src: crRankSrc, before: true},
		{q: "What level is the third rank of Smite?", class: "PRIEST", kind: "rank", spell: "Smite", rank: 3, src: crRankSrc, before: true},
		{q: "When do rogues learn Eviscerate rank 4?", class: "ROGUE", kind: "rank", spell: "Eviscerate", rank: 4, src: crRankSrc},
		{q: "What level is Regrowth rank nine for a druid?", class: "DRUID", kind: "rank", spell: "Regrowth", rank: 9, src: crRankSrc, before: true},
		{q: "When does a hunter learn Arcane Shot rank V?", class: "HUNTER", kind: "rank", spell: "Arcane Shot", rank: 5, src: crRankSrc, before: true},
		{q: "What level does a paladin get Holy Light rank 6?", class: "PALADIN", kind: "rank", spell: "Holy Light", rank: 6, src: crRankSrc},
		{q: "When can a warlock learn Corruption rank 4?", class: "WARLOCK", kind: "rank", spell: "Corruption", rank: 4, src: crRankSrc},
		{q: "At what level does a warrior get Charge rank 2?", class: "WARRIOR", kind: "rank", spell: "Charge", rank: 2, src: crRankSrc},
		{q: "What is the highest rank of Healing Wave and when do I learn it?", class: "SHAMAN", kind: "top", spell: "Healing Wave", src: crRankSrc},
		{q: "When do I get the final rank of Sinister Strike?", class: "ROGUE", kind: "top", spell: "Sinister Strike", src: crRankSrc},
	})
}

// TestOfflineBenchmarkClassLevelContents: what a class learns at one level, and the first rank of a talent that a point buys.
func TestOfflineBenchmarkClassLevelContents(t *testing.T) {
	crRun(t, "class-level-contents", "Offline class trainer: what a class learns at a level, and a talent's first rank", []crCase{
		{q: "What spells does a level 20 mage learn at the trainer?", class: "MAGE", kind: "level", level: 20, spell: "Frostbolt Rank 4", src: crLevelSrc, before: true},
		{q: "What does a level 12 rogue learn?", class: "ROGUE", kind: "level", level: 12, spell: "Backstab Rank 2", src: crLevelSrc, before: true},
		{q: "What new abilities does a priest get at level 30?", class: "PRIEST", kind: "level", level: 30, src: crLevelSrc, before: true},
		{q: "What do I learn at level 40?", class: "PALADIN", kind: "level", level: 40, spell: "Consecration Rank 3", src: crLevelSrc, before: true},
		{q: "Which abilities does a hunter learn at level 10?", class: "HUNTER", kind: "level", level: 10, spell: "Tame Beast", src: crLevelSrc, before: true},
		{q: "At what level does Pyroblast rank 1 come for a mage?", class: "MAGE", kind: "talent", spell: "Pyroblast", src: crTalSrc, before: true},
		{q: "What level is Mortal Strike rank 1?", class: "WARRIOR", kind: "talent", spell: "Mortal Strike", src: crTalSrc, before: true},
		{q: "At what level can a paladin learn Holy Shock?", class: "PALADIN", kind: "talent", spell: "Holy Shock", src: crTalSrc, before: true},
	})
}

// TestOfflineBenchmarkClassTrainerLevelsTalent: a level at which a class has only a talent to take is no level to visit the trainer; the list of levels leaves it out.
func TestOfflineBenchmarkClassTrainerLevelsTalent(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		class, spell string
		level        int
	}{{"WARLOCK", "Conflagrate", 25}} {
		q := "Which levels do " + strings.ToLower(tc.class) + "s visit their trainer?"
		facts := crFacts(t, q, tc.class, 60)
		line := firstLineMatching(facts, "Levels a "+strings.ToLower(tc.class)+" learns")
		var others []string
		for _, r := range classRows(t, classID(tc.class), tc.level, tc.level) {
			if text(r["name"]) != tc.spell {
				others = append(others, text(r["name"]))
			}
		}
		listed := regexp.MustCompile(`[ ,:]` + strconv.Itoa(tc.level) + `[,.]`).MatchString(line)
		bad := ""
		if len(others) == 0 && listed {
			bad = fmt.Sprintf("level %d is listed, and only the talent %s has a row there", tc.level, tc.spell)
		}
		out = append(out, prRow(q, fmt.Sprintf("level %d listed: %v", tc.level, listed), fmt.Sprintf("class_spells: level %d holds only %s Rank 1 (a one-point talent); the trainer has nothing new at it", tc.level, tc.spell), crLevelSrc, true, bad))
	}
	finish(t, "class-trainer-levels-talent", "Offline class trainer: a talent's level is no trainer visit", out)
}

// TestOfflineBenchmarkClassQuestsSpells: a spell a class quest teaches, asked without the word "quest".
func TestOfflineBenchmarkClassQuestsSpells(t *testing.T) {
	q := "Class quest chains:"
	crRun(t, "class-quest-spells", "Offline class quests: how a quest-taught spell is got", []crCase{
		{q: "Where do I get my Water Totem?", class: "SHAMAN", kind: "marker", want: []string{q}, game: "the shaman Call of Water quest at level 20", src: crQuestSrc, before: true},
		{q: "How do I learn Earth Totem?", class: "SHAMAN", kind: "marker", want: []string{q}, game: "the shaman Call of Earth quest at level 4", src: crQuestSrc, before: true},
		{q: "How do I get Travel Form as a druid?", class: "DRUID", kind: "marker", want: []string{q}, game: "the druid Travel Form quest at level 30", src: crQuestSrc, before: true},
		{q: "How do I get Defensive Stance?", class: "WARRIOR", kind: "marker", want: []string{q}, game: "the warrior Defensive Stance quest at level 10", src: crQuestSrc, before: true},
		{q: "How do I learn Tame Beast?", class: "HUNTER", kind: "marker", want: []string{q, "Tame Beast (hunter): level 10"}, game: "the hunter Tame Beast quest at level 10", src: crQuestSrc, before: true},
		{q: "Where do I get the Summon Felhunter spell?", class: "WARLOCK", kind: "marker", want: []string{q}, game: "the warlock Felhunter quest line at level 30", src: crQuestSrc, before: true},
		{q: "What is the warrior level 30 quest?", class: "WARRIOR", kind: "marker", want: []string{q}, game: "the warrior Berserker Stance quest at level 30", src: crQuestSrc},
		{q: "What is the druid Aquatic Form quest?", class: "DRUID", kind: "marker", want: []string{q}, game: "the druid Aquatic Form quest at level 16", src: crQuestSrc},
		{q: "What level do paladins get Redemption, and which quest is it?", class: "PALADIN", kind: "marker", want: []string{q, "Redemption (paladin): Rank 1 level 12"}, game: "the paladin Redemption quest at level 12", src: crQuestSrc, before: true},
		{q: "What is the best DPS spec for a rogue?", class: "ROGUE", kind: "quiet", not: []string{q}, game: "no class quest line on a question about a spec", src: crQuietSrc},
	})
}

// TestOfflineBenchmarkClassReagents: what a class spell uses up, put by the spell's name and by the class.
func TestOfflineBenchmarkClassReagents(t *testing.T) {
	m := "Class reagents, soul shards, totems and rituals:"
	crRun(t, "class-reagents", "Offline class reagents: spells and classes", []crCase{
		{q: "What reagent does Slow Fall use?", class: "MAGE", kind: "marker", want: []string{m}, game: "Light Feather", src: crReagSrc},
		{q: "What does Enslave Demon need?", class: "WARLOCK", kind: "marker", want: []string{m}, game: "a Soul Shard", src: crReagSrc, before: true},
		{q: "Do I need reagents for Create Soulstone?", class: "WARLOCK", kind: "marker", want: []string{m}, game: "a Soul Shard", src: crReagSrc, before: true},
		{q: "What reagent does Blind need?", class: "ROGUE", kind: "marker", want: []string{m}, game: "Blinding Powder", src: crReagSrc},
		{q: "What does Water Breathing use?", class: "SHAMAN", kind: "marker", want: []string{m}, game: "Shiny Fish Scales", src: crReagSrc, before: true},
		{q: "Do hunters use reagents?", class: "HUNTER", kind: "marker", want: []string{m}, game: "hunters use ammo, no spell reagent", src: crReagSrc, before: true},
		{q: "Which classes use reagents?", class: "MAGE", kind: "marker", want: []string{m}, game: "druid, mage, paladin, priest, rogue, shaman, warlock", src: crReagSrc, before: true},
		{q: "What reagent does a druid need for Rebirth?", class: "DRUID", kind: "marker", want: []string{m}, game: "a seed (Maple Seed to Ironwood Seed) by rank", src: crReagSrc},
		{q: "What reagent do paladins need for Blessing of Kings?", class: "PALADIN", kind: "marker", want: []string{m}, game: "Symbol of Kings", src: crReagSrc},
		{q: "What reagents does a mage need for Teleport: Orgrimmar?", class: "MAGE", kind: "marker", want: []string{m}, game: "Rune of Teleportation", src: crReagSrc},
		{q: "How is the Elixir of Fortitude made?", class: "MAGE", kind: "quiet", not: []string{m}, game: "no class reagent line on a profession recipe", src: crQuietSrc},
	})
}

// TestOfflineBenchmarkAmmo: which ammo a weapon fires and the level it needs, beside the dataset's ammo rows.
func TestOfflineBenchmarkAmmo(t *testing.T) {
	crRun(t, "class-ammo", "Offline ammunition: type, level and who fires it", []crCase{
		{q: "What arrows should I use at level 30?", class: "HUNTER", kind: "ammo", levelAt: 30, want: []string{"Razor Arrow (needs level 25)", "a bow or crossbow fires arrows", "The highest arrows the data lists at level 30: Razor Arrow"}, game: "Razor Arrow, level 25", src: crAmmoSrc, before: true},
		{q: "What level is Thorium Shells?", class: "HUNTER", kind: "ammo", want: []string{"Thorium Shells needs character level 52"}, game: "Thorium Shells, level 52 in the data", src: crAmmoSrc, before: true},
		{q: "What level can I use Razor Arrow?", class: "HUNTER", kind: "ammo", want: []string{"Razor Arrow needs character level 25"}, game: "Razor Arrow, level 25", src: crAmmoSrc, before: true},
		{q: "What is the best bullet for a gun at level 20?", class: "HUNTER", kind: "ammo", levelAt: 20, want: []string{"a gun fires bullets", "The highest bullets the data lists at level 20: Crafted Heavy Shot (needs level 15)"}, not: []string{"Arrows the data lists"}, game: "Heavy Shot at 15", src: crAmmoSrc, before: true},
		{q: "What ammo does a crossbow take?", class: "HUNTER", kind: "ammo", want: []string{"a bow or crossbow fires arrows", "Arrows the data lists"}, not: []string{"Bullets the data lists"}, game: "arrows", src: crAmmoSrc, before: true},
		{q: "Can a warrior use a gun and what ammo does it need?", class: "WARRIOR", kind: "ammo", want: []string{"only a hunter, rogue or warrior fires ammo", "Bullets the data lists"}, game: "bullets", src: crAmmoSrc, before: true},
		{q: "Do I need ammo for a wand?", class: "MAGE", kind: "ammo", want: []string{"a thrown weapon and a wand need none"}, not: []string{"Arrows the data lists", "Bullets the data lists"}, game: "a wand needs none", src: crAmmoSrc, before: true},
		{q: "Does a rogue need ammo for a thrown weapon?", class: "ROGUE", kind: "ammo", want: []string{"a thrown weapon and a wand need none"}, not: []string{"Arrows the data lists"}, game: "thrown needs none", src: crAmmoSrc, before: true},
		{q: "How much damage does Razor Arrow add?", class: "HUNTER", kind: "ammo", want: []string{"holds no ammo damage"}, game: "no ammo damage in the data", src: crAmmoSrc, before: true},
		{q: "What is the best arrow for a mage?", class: "MAGE", kind: "ammo", want: []string{"only a hunter, rogue or warrior fires ammo"}, game: "a mage fires no ammo", src: crAmmoSrc, before: true},
		{q: "What is the best Arcane Shot rank at level 36?", class: "HUNTER", kind: "quiet", not: []string{"Ammunition (items class 6"}, game: "no ammo line on a spell question", src: crQuietSrc},
	})
}

// TestOfflineBenchmarkRiding: riding skill, mounts and class mounts: the data holds no riding skill, so each says so.
func TestOfflineBenchmarkRiding(t *testing.T) {
	m := "Riding and mounts:"
	crRun(t, "class-riding", "Offline riding skill and mounts", []crCase{
		{q: "When do I get riding?", class: "MAGE", kind: "marker", want: []string{m}, game: "Apprentice Riding at level 40", src: crRideSrc},
		{q: "When can I learn epic riding?", class: "MAGE", kind: "marker", want: []string{m}, game: "Artisan riding at level 60", src: crRideSrc},
		{q: "What level can I buy a mount?", class: "MAGE", kind: "marker", want: []string{m}, game: "level 40", src: crRideSrc},
		{q: "Do I need to be level 60 for the epic mount?", class: "MAGE", kind: "marker", want: []string{m}, game: "the epic mount needs level 60 and Journeyman Riding", src: crRideSrc},
		{q: "What does it cost to learn riding at the trainer?", class: "MAGE", kind: "marker", want: []string{m}, game: "Apprentice Riding costs gold at the racial riding trainer", src: crRideSrc},
		{q: "Do paladins need riding skill for Summon Warhorse?", class: "PALADIN", kind: "marker", want: []string{m}, game: "the paladin mount quest at level 40", src: crRideSrc},
		{q: "What level do I get Summon Felsteed?", class: "WARLOCK", kind: "marker", want: []string{m, "Class quest chains:"}, game: "the warlock Felsteed quest at level 40", src: crRideSrc, before: true},
		{q: "What riding skill is needed for a ram?", class: "WARRIOR", kind: "marker", want: []string{m}, game: "Apprentice Riding", src: crRideSrc},
	})
}
