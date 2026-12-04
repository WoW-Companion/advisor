package paths_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline quest colour, group quest, class trainer visit, zone bracket, weapon skill and rare spawn recheck: what the advisor puts in front of the model when a player asks, in words the earlier
// benchmarks did not use, what colour a quest is at a level and when it turns green or grey, which quests need a group and whether to skip them alone, at which levels a class has something new at its
// trainer, which zones suit a level on each side, which weapon skills a class trains and where, and whether a rare or an elite is worth a detour, beside the dataset's rows (quests_observed: title,
// level, tag; class_spells: class_id, level, name, rank; weapon_skills: class_name, skill_name, learnable; weapon_masters: name, city, cost, min_level) and the game's own rules the earlier benchmarks cite
// (Warcraft Wiki, Mob difficulty colors, for the gray level; the Forever leveling and class guides, read live: no browser was used, so a guide value is checked only as "the advisor states the dataset's
// value, says what the dataset lacks and offers the guide lookup"). The dataset holds no zone level range, no elite flag or group size for a quest and no creature marked rare, with no zone, spawn
// point or timer for any creature; a row that asks for such a value is a data finding, marked "(data)". A row marked "before" gave the model no line, a wrong line or a line for the wrong level before
// the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	qtwColourSrc  = "dataset quests_observed (title, level); game: Warcraft Wiki, Mob difficulty colors (red 5 or more levels above, orange 3 to 4, yellow within 2, green down to the gray level, then gray) and the gray level by character level"
	qtwGroupSrc   = "dataset quests_observed (tag \"group\" or \"dungeon\" on some quests; suggested_group empty on every row); game: Warcraft Wiki, Quests (an elite quest is meant for a party)"
	qtwTrainerSrc = "dataset class_spells (class_id, level, name, rank: the levels a class has a new ability or rank); game: the Forever class guides list the abilities each class trains at its trainer"
	qtwZoneSrc    = "dataset: no zone level range or faction (ui_maps has a name, a type and a parent); game: the Forever leveling guides give each side's zones by level"
	qtwWeaponSrc  = "dataset weapon_skills (class_name, skill_name, learnable, min_level), weapon_masters (name, city, place, faction, cost, min_level); game: Warcraft Wiki, Weapon Master"
	qtwRareSrc    = "dataset npcs (classification is zero or empty on every row; no zone, spawn point or timer); game: the Forever zone guides list each zone's rares and elites"

	qtwNoZone = "the dataset holds no level range or faction for a zone"
	qtwNoRare = "the dataset marks no creature a rare or an elite and holds no zone, spawn point or timer for one"
	qtwNoSize = "the dataset holds no group size or elite flag for a quest"

	qtwRareMark  = "Rare spawns and named elites:"
	qtwGroupMark = "Elite and group quests:"
	qtwZoneMark  = "Zone levels:"
)

// qtwGray is the game's gray level for a character level (Warcraft Wiki, Mob difficulty colors): none to level 5, then level - floor(level / 10) - 5 to level 39, level - floor(level / 5) - 1 to level 59
// and level - 9 at level 60.
func qtwGray(p int) int {
	switch {
	case p <= 5:
		return 0
	case p <= 39:
		return p - p/10 - 5
	case p <= 59:
		return p - p/5 - 1
	}
	return p - 9
}

// qtwColour is the colour of a creature or quest of level m for a character of level p, by the game's rule.
func qtwColour(m, p int) string {
	switch d := m - p; {
	case d >= 5:
		return "red"
	case d >= 3:
		return "orange"
	case d >= -2:
		return "yellow"
	case m > qtwGray(p):
		return "green"
	}
	return "gray"
}

// qtwTurnWant is the line the advisor should give for the question "when does a level m quest change colour": each colour with the character levels (1 to 60) it holds for, by the game's rule.
func qtwTurnWant(m int) string {
	var parts []string
	for p := 1; p <= 60; {
		c, q := qtwColour(m, p), p
		for q < 60 && qtwColour(m, q+1) == c {
			q++
		}
		switch {
		case c == "red" && p == 1:
			parts = append(parts, fmt.Sprintf("red up to level %d", q))
		case c == "gray":
			parts = append(parts, fmt.Sprintf("gray from level %d", p))
		case p == q:
			parts = append(parts, fmt.Sprintf("%s level %d", c, p))
		default:
			parts = append(parts, fmt.Sprintf("%s %d to %d", c, p, q))
		}
		p = q + 1
	}
	return fmt.Sprintf("A level %d creature or quest, by the character's level: %s.", m, strings.Join(parts, ", "))
}

// qtwClassIDs are the dataset's class ids (class_spells.class_id) by class name.
var qtwClassIDs = map[string]int64{"WARRIOR": 1, "PALADIN": 2, "HUNTER": 3, "ROGUE": 4, "PRIEST": 5, "SHAMAN": 7, "MAGE": 8, "WARLOCK": 9, "DRUID": 11}

// qtwTalents are the class_spells rows of a level that a talent point buys, no trainer teaches (the game's talent trees; the level is only the lowest the talent can be had at): a level that holds
// nothing else is no trainer visit.
var qtwTalents = map[string][]string{"WARLOCK": {"Pyroclasm"}}

// qtwTalentOnly is true when every row of the level is one of the class's talents.
func qtwTalentOnly(class string, level int64, rowNames []string) bool {
	for _, n := range rowNames {
		if !slices.Contains(qtwTalents[class], n) {
			return false
		}
	}
	return level > 1
}

// qtwTrainerLevels is the levels above 1 at which class_spells holds an ability or a rank of the class, as the line of the trainer levels words them.
func qtwTrainerLevels(t *testing.T, class string) string {
	t.Helper()
	rows, err := pcbStore().Filter("class_spells", store.Range{Column: "class_id", Min: qtwClassIDs[class], Max: qtwClassIDs[class]})
	if err != nil || len(rows) == 0 {
		t.Fatalf("class_spells for %s: %v", class, err)
	}
	seen := map[int64]bool{}
	var lv []int64
	names := map[int64][]string{}
	for _, r := range rows {
		names[num(r["level"])] = append(names[num(r["level"])], text(r["name"]))
	}
	for _, r := range rows {
		if l := num(r["level"]); l > 1 && !seen[l] && num(r["spell_id"]) < 1000000 && !qtwTalentOnly(class, l, names[l]) { // a spell id over a million is a rune ability: a rune item teaches it, no trainer
			seen[l] = true
			lv = append(lv, l)
		}
	}
	for i := range lv { // the rows are by spell: sort the levels
		for j := i + 1; j < len(lv); j++ {
			if lv[j] < lv[i] {
				lv[i], lv[j] = lv[j], lv[i]
			}
		}
	}
	var s []string
	for _, l := range lv {
		s = append(s, fmt.Sprint(l))
	}
	return strings.Join(s, ", ")
}

// qtwCase is one question put by a character of a side, class and level: the markers its facts must carry and must not, whether a guide page may be read, and the dataset and game values it is compared with.
type qtwCase struct {
	q, side, class string
	level          int
	want, not      []string
	guide          bool
	ref, src       string
	data           string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker or the guide lookup was off
}

// qtwFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, for the character that puts it.
func qtwFacts(c qtwCase) string {
	ds := pcbStore()
	side, class, lv := c.side, c.class, c.level
	if side == "" {
		side = "Horde"
	}
	if class == "" {
		class = "MAGE"
	}
	if lv == 0 {
		lv = 22
	}
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	var parts []string
	for _, f := range []string{ask.WeaponFacts(ch, ds, c.q), ask.LimitFacts(c.q), ask.NamedQuestFacts(ds, c.q), ask.CreatureFacts(ds, c.q), ask.TrainerWhereFacts(ch, c.q), ask.SpellFacts(ch, ds, c.q), ask.XPFacts(ch, c.q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// qtwRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func qtwRun(t *testing.T, area, title string, cases []qtwCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := qtwFacts(tc)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if g := pcbGuide(tc.q); bad == "" && tc.guide != g {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// qtwQuestColour is a colour question about a quest of the dataset, put by a character of a level: the facts must give the colour the game's rule gives for that level and the quest's level.
func qtwQuestColour(t *testing.T, q string, quest qdQuest, player int, before ...bool) qtwCase {
	r := qdLevel(t, quest)
	want := qtwColour(int(num(r["level"])), player)
	return qtwCase{q: q, level: player, want: []string{fmt.Sprintf("A level %d creature or quest is %s for a level %d character.", quest.level, want, player)}, guide: true,
		ref: fmt.Sprintf("dataset %q level %d; game: %s at level %d", quest.title, quest.level, want, player), src: qtwColourSrc, before: len(before) > 0 && before[0]}
}

// TestOfflineBenchmarkQuestColourWordings: the colour of a quest at the character's level, asked with the quest's title and level, as "worth doing", "why orange" and "when does it turn green or grey".
func TestOfflineBenchmarkQuestColourWordings(t *testing.T) {
	why := qtwCase{q: "Why are some quests in my log orange?", level: 22, want: []string{"orange 3 or 4 above"}, guide: true, ref: "game: orange is 3 or 4 levels above the character", src: qtwColourSrc, before: true}
	worth := qtwCase{q: "Is a level 14 quest still worth doing at level 22?", level: 22, want: []string{"A level 14 creature or quest is gray for a level 22 character."}, guide: true,
		ref: fmt.Sprintf("game: level 14 is %s for a level 22 character (gray level %d)", qtwColour(14, 22), qtwGray(22)), src: qtwColourSrc, before: true}
	green := qtwCase{q: "When does a level 30 quest turn green?", level: 22, want: []string{qtwTurnWant(30)}, guide: true, ref: "game: " + qtwTurnWant(30), src: qtwColourSrc, before: true}
	grey := qtwCase{q: "At what level does a level 20 quest turn grey for me?", level: 22, want: []string{qtwTurnWant(20)}, guide: true, ref: "game: " + qtwTurnWant(20), src: qtwColourSrc, before: true}
	qtwRun(t, "questcolour-wordings", "Offline quest colours: asked by the quest's level, as worth doing, why orange and when it turns green", []qtwCase{
		qtwQuestColour(t, "Is Stonetalon Standstill, a level 25 quest, red for my level 20 character?", qdQuest{25, "Stonetalon Standstill", 25}, 20),
		qtwQuestColour(t, "Is Solomon's Law, a level 23 quest, too hard at level 20?", qdQuest{91, "Solomon's Law", 23}, 20, true),
		qtwQuestColour(t, "What colour is Jitters' Growling Gut, a level 20 quest, for a level 20 character?", qdQuest{5, "Jitters' Growling Gut", 20}, 20),
		qtwQuestColour(t, "Is The Green Hills of Stranglethorn, a level 40 quest, green for me at level 50?", qdQuest{338, "The Green Hills of Stranglethorn", 40}, 50),
		qtwQuestColour(t, "Is Looking Further, a level 22 quest, grey for a level 30 character?", qdQuest{248, "Looking Further", 22}, 30),
		qtwQuestColour(t, "Is Whiskey Slim's Lost Grog, a level 50 quest, still worth it at level 60?", qdQuest{580, "Whiskey Slim's Lost Grog", 50}, 60, true),
		worth, why, green, grey,
		{q: "Which quests are too easy for me now?", level: 22, want: []string{"gray level 15 and below", "green levels 16 to 19"}, guide: true, ref: fmt.Sprintf("game: at level 22 the gray level is %d, green runs from %d to %d", qtwGray(22), qtwGray(22)+1, 19), src: qtwColourSrc, before: true},
		{q: "How can I tell which quests are too hard for me?", level: 22, want: []string{"red level 27 and up", "orange levels 25 to 26"}, guide: true, ref: "game: at level 22 red starts 5 levels above (27), orange is 25 to 26", src: qtwColourSrc, before: true},
		{q: "What's the lowest level quest that still gives good XP at 40?", level: 40, want: []string{fmt.Sprintf("gray level %d and below", qtwGray(40))}, guide: true, ref: fmt.Sprintf("game: at level 40 a quest of level %d or lower is gray", qtwGray(40)), src: qtwColourSrc, before: true},
		{q: "Should I skip red quests?", level: 22, want: []string{"red from 5 levels above the character"}, guide: true, ref: "game: red is 5 or more levels above the character", src: qtwColourSrc},
	})
}

// TestOfflineBenchmarkQuestGroupWordings: which quests need a group and whether to skip them alone, asked of a quest by title, of a zone and of "this quest": the dataset's tag, and the line that says it holds no group size.
func TestOfflineBenchmarkQuestGroupWordings(t *testing.T) {
	tagged := func(q string, quest qdQuest, tag string) qtwCase {
		r := qdLevel(t, quest)
		return qtwCase{q: q, level: quest.level, want: []string{fmt.Sprintf("%s: level %d, faction %s", quest.title, quest.level, text(r["faction"])), "tag " + tag, qtwGroupMark},
			guide: true, ref: fmt.Sprintf("dataset quests_observed: %q level %d, tag %q, no group size", quest.title, quest.level, tag), src: qtwGroupSrc, data: qtwNoSize}
	}
	qtwRun(t, "questgroup-wordings", "Offline group quests: which to skip alone, asked by title, zone or in general", []qtwCase{
		tagged("Can I solo the quest Humbert's Sword?", qdQuest{547, "Humbert's Sword", 30}, "group"),
		tagged("Is Tharil'zun a quest I should skip when playing solo?", qdQuest{19, "Tharil'zun", 25}, "group"),
		tagged("Does the quest Protecting the Herd need a group?", qdQuest{314, "Protecting the Herd", 12}, "group"),
		tagged("Is the quest Hamuul Runetotem meant for a party?", qdQuest{1489, "Hamuul Runetotem", 16}, "dungeon"),
		{q: "Does the quest Further Concerns need a group?", level: 10, want: []string{"Further Concerns: level 10", "an empty tag says nothing"}, not: []string{"tag group"}, guide: true,
			ref: "dataset quests_observed: \"Further Concerns\" level 10, no tag", src: qtwGroupSrc, data: qtwNoSize},
		{q: "Is there a quest that needs five players around level 20?", level: 20, want: []string{qtwGroupMark}, guide: true, ref: "dataset: a \"group\" tag on some quests, no group size", src: qtwGroupSrc, data: qtwNoSize, before: true},
		{q: "Can I do the quest by myself or do I need help?", level: 20, want: []string{qtwGroupMark}, guide: true, ref: "dataset: a \"group\" tag on some quests, no group size", src: qtwGroupSrc, data: qtwNoSize, before: true},
		{q: "Which quests in Hillsbrad need a group?", level: 30, want: []string{qtwGroupMark}, guide: true, ref: "dataset: tag group on some quests of Hillsbrad Foothills, no group size", src: qtwGroupSrc, data: qtwNoSize},
		{q: "Is this quest too hard to do alone?", level: 30, want: []string{qtwGroupMark}, guide: true, ref: "dataset: a \"group\" or \"dungeon\" tag on some quests, no group size", src: qtwGroupSrc, data: qtwNoSize, before: true},
		{q: "Should I skip the party quests in Stranglethorn Vale?", level: 35, want: []string{qtwGroupMark}, guide: true, ref: "dataset: a \"group\" tag on some quests, no group size", src: qtwGroupSrc, data: qtwNoSize},
	})
}

// TestOfflineBenchmarkQuestGroupMarks: the group flag the plan carries for a quest, asked of the what's-next list for a character of the quest's level: marked only where a player tagged the quest group or dungeon.
func TestOfflineBenchmarkQuestGroupMarks(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q    qdQuest
		tag  string
		want bool
	}{
		{qdQuest{5088, "Arikara", 28}, "group", true},
		{qdQuest{1489, "Hamuul Runetotem", 16}, "dungeon", true},
		{qdQuest{35, "Further Concerns", 10}, "", false},
		{qdQuest{2, "Sharptalon's Claw", 30}, "", false},
	} {
		row := qdLevel(t, tc.q)
		s, ok := qdStep(t, tc.q.level, tc.q.id, false)
		out = append(out, benchRow{fmt.Sprintf("%q at level %d: is the quest marked for a group", tc.q.title, tc.q.level), fmt.Sprintf("listed %v, elite %v", ok, s.Elite),
			fmt.Sprintf("dataset tag %q: marked %v", text(row["tag"]), tc.want), qtwGroupSrc, resultIf(ok && s.Elite == tc.want && text(row["tag"]) == tc.tag, "the group mark is not the dataset's tag")})
	}
	finish(t, "questgroup-marks", "Offline group quests: the mark the plan carries", out)
}

// TestOfflineBenchmarkTrainerVisitWordings: when a class goes back to its trainer, asked as the levels, "again", "worth going back" and "how often": the levels the class has a new ability or rank, from class_spells.
func TestOfflineBenchmarkTrainerVisitWordings(t *testing.T) {
	levels := func(q, class string, lv int, before bool) qtwCase {
		return qtwCase{q: q, class: class, level: lv, want: []string{"Levels a " + strings.ToLower(class) + " learns a new ability or rank", qtwTrainerLevels(t, class)},
			ref: "dataset class_spells: levels " + qtwTrainerLevels(t, class), src: qtwTrainerSrc, before: before}
	}
	qtwRun(t, "trainervisit-wordings", "Offline class trainer visits: the levels with something new, asked by when to go back", []qtwCase{
		levels("Which levels should I go back to my class trainer?", "MAGE", 22, false),
		levels("At which levels do hunters get new abilities?", "HUNTER", 22, false),
		levels("When do I need to visit my trainer again?", "MAGE", 22, true),
		levels("How often should a warlock train?", "WARLOCK", 22, true),
		levels("Which levels should a rogue go back to town for training?", "ROGUE", 22, true),
		levels("Which levels does a shaman get something new?", "SHAMAN", 22, true),
		levels("When can I train my next spell?", "MAGE", 22, true),
		levels("Do I need to go to the trainer at level 10?", "MAGE", 10, true),
		{q: "Is it worth going back to town for training at 13?", class: "MAGE", level: 13, want: []string{"Levels a mage learns a new ability or rank", "12, 14"}, ref: "dataset class_spells: no mage ability or rank at level 13 (12, then 14)", src: qtwTrainerSrc, before: true},
		{q: "Do I have anything new to learn at level 12?", class: "MAGE", level: 12, want: []string{"Learned at level 12 by a mage", "Fireball Rank 3"}, ref: "dataset class_spells: Fireball Rank 3 at level 12", src: qtwTrainerSrc},
	})
}

// TestOfflineBenchmarkZoneBracketWordings: the zone for a level on each side, asked as "where should I be", "when do I leave", "too hard" and "best XP": the data holds no zone bracket, so the line says so and a guide page may be read.
func TestOfflineBenchmarkZoneBracketWordings(t *testing.T) {
	z := func(q, side string, lv int, game string, before bool) qtwCase {
		return qtwCase{q: q, side: side, level: lv, want: []string{qtwZoneMark}, guide: true, ref: game, src: qtwZoneSrc, data: qtwNoZone, before: before}
	}
	qtwRun(t, "zonebracket-wordings", "Offline zone brackets by level and side: where to be and when to move on", []qtwCase{
		z("Where should an Alliance character be at level 25?", "Alliance", 25, "the Forever guides name the Alliance zones for level 25", true),
		z("Where should an Orc be at level 12?", "Horde", 12, "the Forever guides name the Horde zones for level 12", true),
		z("Where can a level 50 Horde character go for good XP?", "Horde", 50, "the Forever guides name the zones for level 50", true),
		z("Level 44 where to?", "Alliance", 44, "the Forever guides name the zones for level 44", true),
		z("When should an Alliance player go to Duskwood?", "Alliance", 20, "the Forever guides give the Duskwood bracket", true),
		z("Can a level 15 survive in Stonetalon Mountains?", "Alliance", 15, "the Forever guides give the Stonetalon Mountains bracket", true),
		z("Where should a Horde character level at 42?", "Horde", 42, "the Forever guides name the Horde zones for level 42", false),
		z("Where should I be questing at 55?", "Horde", 55, "the Forever guides name the zones for level 55", false),
		z("When should I leave Westfall?", "Alliance", 14, "the Forever guides give the Westfall bracket and the next zone", false),
		z("When is it time to move on from the Barrens?", "Horde", 22, "the Forever guides give the Barrens bracket and the next zone", false),
		z("What zone should I move to when I am done with Loch Modan?", "Alliance", 18, "the Forever guides give the zone after Loch Modan", false),
		z("Is Desolace too hard for a level 28 character?", "Horde", 28, "the Forever guides give the Desolace bracket", false),
		z("Which zone gives the best XP at 38?", "Alliance", 38, "the Forever guides name the zones for level 38", false),
	})
}

// TestOfflineBenchmarkWeaponSkillWordings: the weapon skills a class trains and where, asked by class, race and city: the class's learnable list from weapon_skills and the Weapon Masters of the faction from weapon_masters.
func TestOfflineBenchmarkWeaponSkillWordings(t *testing.T) {
	qtwRun(t, "weaponskill-wordings", "Offline weapon skills: what a class trains and where", []qtwCase{
		{q: "Which weapon skills can a rogue train?", side: "Alliance", class: "ROGUE", level: 40, want: []string{"The class can learn: Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Maces, One-Handed Swords, Thrown"}, ref: "weapon_skills learnable by the rogue class", src: qtwWeaponSrc},
		{q: "Can priests use staves?", side: "Horde", class: "PRIEST", level: 40, want: []string{"The class can learn: Daggers, One-Handed Maces, Staves, Wands", "Hanashi in Orgrimmar, Valley of Honor for 10s"}, ref: "weapon_skills: priests learn Staves; weapon_masters: Hanashi in Orgrimmar for 10s", src: qtwWeaponSrc},
		{q: "Which weapon master teaches polearms in Stormwind?", side: "Alliance", class: "WARRIOR", level: 40, want: []string{"Woo Ping in Stormwind City for 1g (level 20)"}, ref: "weapon_masters: Woo Ping in Stormwind City, Polearms 1g, level 20", src: qtwWeaponSrc},
		{q: "Where do I train polearms in Orgrimmar?", side: "Horde", class: "WARRIOR", level: 40, want: []string{"No Weapon Master of the character's faction in Orgrimmar teaches Polearms", "Archibald in Undercity, War Quarter for 1g (level 20)"}, ref: "weapon_masters: Polearms only at Archibald in Undercity for the Horde", src: qtwWeaponSrc},
		{q: "Who trains crossbows in Ironforge?", side: "Alliance", class: "HUNTER", level: 40, want: []string{"No Weapon Master of the character's faction in Ironforge teaches Crossbows", "Woo Ping in Stormwind City for 10s"}, ref: "weapon_masters: Crossbows only at Woo Ping in Stormwind City for the Alliance", src: qtwWeaponSrc},
		{q: "Where can a druid learn staves?", side: "Alliance", class: "DRUID", level: 40, guide: true, want: []string{"Ilyenia Moonfire in Darnassus for 10s", "Woo Ping in Stormwind City for 10s"}, ref: "weapon_masters: Staves at Ilyenia Moonfire in Darnassus and Woo Ping in Stormwind City, 10s", src: qtwWeaponSrc},
		{q: "Can shamans dual wield?", side: "Horde", class: "SHAMAN", level: 40, want: []string{"Dual Wield is a class trainer spell, not a weapon skill", "this class learns it at level 40"}, ref: "class_spells: Dual Wield at level 40 for a shaman; not a Weapon Master skill", src: qtwWeaponSrc},
		{q: "What does a weapons master charge?", side: "Alliance", class: "PALADIN", level: 40, want: []string{"Weapon Masters of the character's faction and what each teaches", "Woo Ping in Stormwind City: "}, ref: "weapon_masters: cost by skill (10s, Polearms 1g)", src: qtwWeaponSrc, before: true},
	})
}

// TestOfflineBenchmarkRareSpawnWordings: whether a rare or an elite is worth a detour in a zone, asked by zone, level and drop: the dataset marks no creature rare and holds no zone or timer, so the line says so.
func TestOfflineBenchmarkRareSpawnWordings(t *testing.T) {
	r := func(q string, lv int, game string) qtwCase {
		return qtwCase{q: q, level: lv, want: []string{qtwRareMark}, guide: true, ref: game, src: qtwRareSrc, data: qtwNoRare}
	}
	qtwRun(t, "rarespawn-wordings", "Offline rare spawns and elites: which are worth killing in a zone", []qtwCase{
		r("Where does the rare Mor'Ladim spawn in Duskwood?", 25, "the Forever Duskwood guide places Mor'Ladim"),
		r("Is there a rare elite worth hunting in the Barrens at 20?", 20, "the Forever Barrens guide lists its rares"),
		r("Which rare mobs are worth killing in Hillsbrad?", 30, "the Forever Hillsbrad guide lists its rares"),
		r("What is the best elite to farm at 30 in Stranglethorn?", 30, "the Forever Stranglethorn guide lists its elites"),
		r("Any rare spawn in Westfall that drops a good weapon?", 14, "the Forever Westfall guide lists its rares and their drops"),
		r("Does Foulmane respawn quickly?", 40, "the Forever guides give a rare's respawn"),
		{q: "Which rare spawns should I kill while questing in Ashenvale?", level: 22, want: []string{qtwRareMark}, not: []string{qtwZoneMark}, guide: true, ref: "the Forever Ashenvale guide lists its rares; no zone level line", src: qtwRareSrc, data: qtwNoRare},
	})
}
