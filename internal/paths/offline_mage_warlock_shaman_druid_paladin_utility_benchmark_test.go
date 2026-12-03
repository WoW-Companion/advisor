package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline mage portal, warlock summon, shaman totem, druid form and paladin mount benchmark: what the advisor puts in front of the model when a player asks at what level a class learns a teleport,
// a portal, a demon, a totem or a form, which of them a level has, what a class quest unlocks, and what the paladin's and warlock's class mounts ask, beside the dataset's rows (class_spells by name, rank
// and level; quests_observed by title and level) and the game's own values (the Forever class guides and the Warcraft Wiki spell pages the earlier benchmarks cite), with no network. The dataset
// holds no spell reagent table, no class quest line or reward, no totem quest, and no Summon Warhorse, Summon Charger, Summon Felsteed or Summon Dreadsteed row, so a case it cannot answer checks that
// the advisor says so, names nothing from memory and lets the model read a guide page (ask.GuideLookup); a game fact the dataset lacks is marked "(data)". A row marked "before" gave the
// model no line, or a wrong one, before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	mwSpellSrc = "dataset class_spells (name, rank, level); game: Forever class guides and Warcraft Wiki spell pages (Teleport and Portal spells, Summon spells, totems, shapeshift forms)"
	mwGroupSrc = "dataset class_spells (every totem, form or summon spell of the class, with the level of its first rank); game: the class trainer's list in the Forever class guides"
	mwQuestSrc = "dataset quests_observed (title, level, faction, category; a few Warlock quests only, no Shaman, Druid, Mage or Paladin quest), class_spells; game: Forever class quest pages (Call of Earth 4, Call of Fire 10, Call of Water 20, Call of Air 30, Bear Form 10, Aquatic Form 16, Cat Form 20, Travel Form 30, Voidwalker 10, Succubus 20, Felhunter 30)"
	mwMountSrc = "dataset class_spells (no Summon Warhorse, Summon Charger, Summon Felsteed or Summon Dreadsteed row), items (a mount's level and binding only); game: Forever paladin and warlock class mount pages (level 40 mount quest, level 60 mount quest chain)"
	mwReagSrc  = "dataset recipe_reagents (profession recipes only; no spell reagent table); game: Rune of Teleportation for a Teleport spell, Rune of Portals for a Portal spell, sold by reagent vendors (Warcraft Wiki)"
	mwSideSrc  = "dataset class_spells (every Teleport and Portal row, no side); game: a mage learns the teleports and portals of its own faction's capitals only (Warcraft Wiki, Teleport and Portal pages)"
	mwQuietSrc = "no such question: the line must not be added"

	mwGroupLine = "class_spells (the level a spell becomes learnable, first learned first"
)

// mwSpell is a spell the facts must give a level line for: the dataset's lowest level of the rank (rank 0 is the unranked spell).
type mwSpell struct {
	class, name string
	rank        int64
}

// mwRows are a class's class_spells rows, read once for each class (the case tables repeat them).
var mwRows = map[string][]store.Row{}

func mwClassRows(t *testing.T, class string) []store.Row {
	t.Helper()
	if _, ok := mwRows[class]; !ok {
		mwRows[class] = classRows(t, classID(class), 1, 60)
	}
	return mwRows[class]
}

// mwLevel is the level of the spell in class_spells, the lowest of the rows of its rank.
func mwLevel(t *testing.T, class, name string, rank int64) int64 {
	t.Helper()
	best := int64(-1)
	for _, r := range mwClassRows(t, class) {
		if text(r["name"]) == name && num(r["rank"]) == rank && (best < 0 || num(r["level"]) < best) {
			best = num(r["level"])
		}
	}
	if best < 0 {
		t.Fatalf("%s %s rank %d: not in the snapshot", class, name, rank)
	}
	return best
}

// mwFirst is "Name level N", the first rank's level the group line gives for a spell of the group.
func mwFirst(t *testing.T, class, name string) string {
	t.Helper()
	best := int64(-1)
	for _, r := range mwClassRows(t, class) {
		if text(r["name"]) == name && num(r["rank"]) <= 1 && (best < 0 || num(r["level"]) < best) {
			best = num(r["level"])
		}
	}
	if best < 0 {
		t.Fatalf("%s %s: not in the snapshot", class, name)
	}
	return fmt.Sprintf("%s level %d", name, best)
}

// mwCity is the mage portal line for a city: "Stormwind: Teleport level 20, Portal level 40 (Alliance city)".
func mwCity(t *testing.T, city, side string) string {
	return fmt.Sprintf("%s: Teleport level %d, Portal level %d (%s city)", city, mwLevel(t, "MAGE", "Teleport: "+city, 0), mwLevel(t, "MAGE", "Portal: "+city, 0), side)
}

// mwFacts is every facts line the advisor adds for the question, in the order the ask path adds them, for a character of the side and class at level 60.
func mwFacts(q, side, class string) string {
	lv := 60
	c := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	return cqFacts(q, side, class, 60, nil) + "\n" + ask.PortalFacts(c, cqStore(), q)
}

type mwCase struct {
	q, side, class string
	spells         []mwSpell // each must have its level line with the dataset's level
	want, not      []string  // markers the facts must carry, and must not
	guide          int       // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src      string
	data           string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker or had a wrong one
}

// mwSpellLine is "" when the facts carry the spell's line with the dataset's level, else what is wrong.
func mwSpellLine(t *testing.T, facts string, sp mwSpell) (string, string) {
	lv := mwLevel(t, sp.class, sp.name, sp.rank)
	prefix := fmt.Sprintf("- %s (%s):", sp.name, strings.ToLower(sp.class))
	for _, l := range strings.Split(facts, "\n") {
		if !strings.HasPrefix(l, prefix) {
			continue
		}
		want := fmt.Sprintf(": level %d.", lv)
		if sp.rank > 0 {
			want = fmt.Sprintf("Rank %d level %d", sp.rank, lv)
		}
		if strings.Contains(l, want) {
			return "", l
		}
		return fmt.Sprintf("%s: the line lacks %q", sp.name, want), l
	}
	return fmt.Sprintf("no line for %s (%s)", sp.name, sp.class), ""
}

func mwRun(t *testing.T, area, title string, cases []mwCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := mwFacts(tc.q, tc.side, tc.class)
		bad, got := "", ""
		for _, sp := range tc.spells {
			b, l := mwSpellLine(t, facts, sp)
			if bad == "" {
				bad = b
			}
			if got == "" {
				got = l
			}
		}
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
		if g := ask.GuideLookup(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		for _, sp := range tc.spells {
			ref += fmt.Sprintf("; class_spells: %s %s level %d", strings.ToLower(sp.class), sp.name, mwLevel(t, sp.class, sp.name, sp.rank))
		}
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// TestOfflineBenchmarkClassUtilityMage: the level of each Teleport and Portal a mage learns, the side whose cities a mage may use, and the reagent the dataset does not hold.
func TestOfflineBenchmarkClassUtilityMage(t *testing.T) {
	mwRun(t, "mage-portals", "Offline mage teleports and portals: levels, sides and reagents", []mwCase{
		{q: "At what level does a mage learn Teleport: Stormwind?", side: "Alliance", class: "MAGE", spells: []mwSpell{{"MAGE", "Teleport: Stormwind", 0}}, want: []string{mwCity(t, "Stormwind", "Alliance")}, game: "Teleport: Stormwind at level 20", src: mwSpellSrc},
		{q: "What level is Portal: Orgrimmar?", side: "Horde", class: "MAGE", spells: []mwSpell{{"MAGE", "Portal: Orgrimmar", 0}}, want: []string{mwCity(t, "Orgrimmar", "Horde")}, game: "Portal: Orgrimmar at level 40", src: mwSpellSrc},
		{q: "Which level do mages learn Portal: Thunder Bluff?", side: "Horde", class: "MAGE", spells: []mwSpell{{"MAGE", "Portal: Thunder Bluff", 0}}, want: []string{mwCity(t, "Thunder Bluff", "Horde")}, game: "Portal: Thunder Bluff at level 50", src: mwSpellSrc},
		{q: "What level does a mage get Teleport: Darnassus?", side: "Alliance", class: "MAGE", spells: []mwSpell{{"MAGE", "Teleport: Darnassus", 0}}, want: []string{mwCity(t, "Darnassus", "Alliance")}, game: "Teleport: Darnassus at level 30", src: mwSpellSrc},
		{q: "When can a mage make portals?", side: "Alliance", class: "MAGE", want: []string{mwCity(t, "Ironforge", "Alliance")}, game: "the first Portal at level 40", src: mwSpellSrc},
		{q: "What level do mages open portals for the party?", side: "Horde", class: "MAGE", want: []string{mwCity(t, "Undercity", "Horde")}, game: "Portal: Undercity at level 40", src: mwSpellSrc},
		{q: "Which teleports does a Horde mage get and when?", side: "Horde", class: "MAGE", want: []string{mwCity(t, "Orgrimmar", "Horde"), mwCity(t, "Thunder Bluff", "Horde")}, game: "Teleport: Orgrimmar at 20, Undercity at 20, Thunder Bluff at 30", src: mwSpellSrc},
		{q: "Can a Horde mage teleport to Stormwind?", side: "Horde", class: "MAGE", want: []string{"A mage learns the spells of its own side's cities only", "This character is Horde: the Horde cities above are its own"}, game: "a Horde mage has no Teleport: Stormwind", src: mwSideSrc},
		{q: "Which cities can an Alliance mage portal to?", side: "Alliance", class: "MAGE", want: []string{"This character is Alliance: the Alliance cities above are its own", mwCity(t, "Ironforge", "Alliance")}, game: "Stormwind, Ironforge and Darnassus", src: mwSideSrc},
		{q: "Can a warlock learn Teleport: Orgrimmar?", side: "Horde", class: "WARLOCK", want: []string{"- Teleport: Orgrimmar: no class_spells row for a warlock (the dataset lists it for: mage)"}, game: "only a mage has the Teleport spells", src: mwSpellSrc},
		{q: "What level does a druid learn Teleport: Moonglade?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Teleport: Moonglade", 0}}, not: []string{"Mage teleports and portals"}, game: "the druid's own teleport, level 10, not a mage's", src: mwSpellSrc},
		{q: "What reagent do I need for Portal: Undercity?", side: "Horde", class: "MAGE", want: []string{"Class reagents, soul shards, totems and rituals: the game data holds no spell reagent table"}, guide: 1, data: "game: Rune of Portals; the dataset has no spell reagent table", game: "a Portal needs a Rune of Portals", src: mwReagSrc},
		{q: "What reagent does Teleport: Ironforge need?", side: "Alliance", class: "MAGE", want: []string{"Class reagents, soul shards, totems and rituals: the game data holds no spell reagent table"}, guide: 1, data: "game: Rune of Teleportation; the dataset has no spell reagent table", game: "a Teleport needs a Rune of Teleportation", src: mwReagSrc},
	})
}

// TestOfflineBenchmarkClassUtilityWarlock: the level of each demon and ritual a warlock learns, the demons as a group (which a player asks for as "demons", "summons" or "a second demon"), and the class mounts.
func TestOfflineBenchmarkClassUtilityWarlock(t *testing.T) {
	group := []string{mwGroupLine, mwFirst(t, "WARLOCK", "Summon Imp"), mwFirst(t, "WARLOCK", "Summon Voidwalker"), mwFirst(t, "WARLOCK", "Summon Succubus"), mwFirst(t, "WARLOCK", "Summon Felhunter")}
	mwRun(t, "warlock-summons", "Offline warlock summons: demon and ritual levels, and the class mounts", []mwCase{
		{q: "At what level does a warlock learn Summon Imp?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Summon Imp", 0}}, game: "the Imp from level 1", src: mwSpellSrc},
		{q: "At what level do I get the Voidwalker quest?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Summon Voidwalker", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the Voidwalker class quest, level 10; quests_observed holds no Voidwalker quest", game: "Summon Voidwalker, level 10", src: mwQuestSrc},
		{q: "At what level do I get the Succubus?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Summon Succubus", 0}}, game: "Summon Succubus, level 20", src: mwSpellSrc},
		{q: "What level is the warlock Summon Felhunter quest?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Summon Felhunter", 0}}, want: []string{cqClassLine}, guide: 1, game: "the Felhunter class quest, level 30", src: mwQuestSrc},
		{q: "What level do warlocks get Sense Demons?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Sense Demons", 0}}, game: "Sense Demons at level 24", src: mwSpellSrc},
		{q: "When does a warlock get Ritual of Summoning?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Ritual of Summoning", 0}}, game: "Ritual of Summoning at level 20", src: mwSpellSrc},
		{q: "What level do warlocks get Ritual of Doom?", side: "Horde", class: "WARLOCK", spells: []mwSpell{{"WARLOCK", "Ritual of Doom", 0}}, game: "Ritual of Doom at level 60", src: mwSpellSrc},
		{q: "What are all the warlock summon spells?", side: "Horde", class: "WARLOCK", want: group, game: "Imp 1, Voidwalker 10, Succubus 20, Felhunter 30", src: mwGroupSrc, before: true},
		{q: "What level does a warlock get a second demon?", side: "Horde", class: "WARLOCK", want: group, game: "the Voidwalker at level 10", src: mwGroupSrc, before: true},
		{q: "Which warlock demons do I get at which levels?", side: "Horde", class: "WARLOCK", want: group, guide: 1, game: "Imp 1, Voidwalker 10, Succubus 20, Felhunter 30", src: mwGroupSrc, before: true},
		{q: "What does Summon Imp do?", side: "Horde", class: "WARLOCK", not: []string{mwGroupLine}, game: "an ability question: no list of levels", src: mwQuietSrc},
		{q: "What level is Summon Felsteed?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine}, guide: 1, data: "game: the level 40 warlock mount quest; class_spells has no Summon Felsteed row", game: "Summon Felsteed at level 40", src: mwMountSrc},
		{q: "Where does a warlock do the Dreadsteed of Xoroth quest?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine}, guide: 1, data: "game: the level 60 Dreadsteed quest chain; the dataset holds no such quest", game: "the Dreadsteed chain at level 60", src: mwMountSrc},
	})
}

// TestOfflineBenchmarkClassUtilityWarlockQuests: the two warlock class quests the dataset holds are at the level of the spell they lead to: The Binding (Succubus, level 20) and Tome of the Cabal
// (Felhunter, level 30); the title the dataset holds under more than one id (Tome of the Cabal has one for each race) is named as the several quests it is, each at that level.
func TestOfflineBenchmarkClassUtilityWarlockQuests(t *testing.T) {
	var out []benchRow
	ds := qbStore()
	for _, tc := range []struct{ title, spell string }{{"The Binding", "Summon Succubus"}, {"Tome of the Cabal", "Summon Felhunter"}} {
		rows, err := ds.Filter("quests_observed", store.Range{Column: "title", Min: tc.title, Max: tc.title})
		if err != nil || len(rows) == 0 {
			t.Fatalf("%s: not in the snapshot (%v)", tc.title, err)
		}
		spell := mwLevel(t, "WARLOCK", tc.spell, 0)
		id, _, cands := quests.Resolve(ds, tc.title)
		levels, ids := "", map[int64]bool{}
		allAt := true
		for _, r := range rows {
			ids[num(r["quest_id"])] = true
			f := quests.FactsOf(ds, nil, num(r["quest_id"]))
			if f == nil || int64(f.Level) != spell || num(r["level"]) != spell {
				allAt = false
			}
			if f != nil {
				levels += fmt.Sprintf(" %d:L%d", num(r["quest_id"]), f.Level)
			}
		}
		named := len(rows) == 1 && id == num(rows[0]["quest_id"]) && len(cands) == 0 || len(rows) > 1 && (id == 0 || ids[id]) && len(cands)+boolInt(id != 0) == len(ids)
		out = append(out, benchRow{fmt.Sprintf("%q: the level of the warlock quest", tc.title), fmt.Sprintf("%d quest(s):%s; %d candidates", len(rows), levels, len(cands)),
			fmt.Sprintf("quests_observed: %d row(s), level %d, %s, %s; class_spells: %s level %d", len(rows), num(rows[0]["level"]), text(rows[0]["faction"]), text(rows[0]["category"]), tc.spell, spell), mwQuestSrc,
			resultIf(allAt && named, "another quest, another level, or not the level of the spell")})
	}
	finish(t, "warlock-quests", "Offline warlock class quests: title and level", out)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// TestOfflineBenchmarkClassUtilityShaman: the level of a totem or one of its ranks.
func TestOfflineBenchmarkClassUtilityShaman(t *testing.T) {
	mwRun(t, "shaman-totems", "Offline shaman totems: levels, groups and quests", []mwCase{
		{q: "What level is Windfury Totem?", side: "Horde", class: "SHAMAN", spells: []mwSpell{{"SHAMAN", "Windfury Totem", 1}}, game: "Windfury Totem at level 32", src: mwSpellSrc},
		{q: "At what level does a shaman get Grounding Totem?", side: "Horde", class: "SHAMAN", spells: []mwSpell{{"SHAMAN", "Grounding Totem", 0}}, game: "Grounding Totem at level 30", src: mwSpellSrc},
		{q: "What level does Searing Totem rank 3 come at?", side: "Horde", class: "SHAMAN", spells: []mwSpell{{"SHAMAN", "Searing Totem", 3}}, want: []string{"Rank 3: level 30."}, game: "Searing Totem rank 3 at level 30", src: mwSpellSrc},
		{q: "What level is Tremor Totem?", side: "Horde", class: "SHAMAN", spells: []mwSpell{{"SHAMAN", "Tremor Totem", 0}}, game: "Tremor Totem at level 18", src: mwSpellSrc},
		{q: "What level does a shaman learn Astral Recall?", side: "Horde", class: "SHAMAN", spells: []mwSpell{{"SHAMAN", "Astral Recall", 0}}, game: "Astral Recall at level 30", src: mwSpellSrc},
		{q: "How many ranks does Healing Stream Totem have?", side: "Horde", class: "SHAMAN", spells: []mwSpell{{"SHAMAN", "Healing Stream Totem", 5}}, want: []string{"5 ranks, the highest Rank 5 at level 60"}, game: "Healing Stream Totem has five ranks", src: mwSpellSrc},
		{q: "What level is Mana Tide Totem?", side: "Horde", class: "SHAMAN", spells: []mwSpell{{"SHAMAN", "Mana Tide Totem", 2}}, want: []string{"It is also a talent"}, game: "a Restoration talent; the trainer teaches rank 2 at level 38", src: mwSpellSrc},
	})
}

// TestOfflineBenchmarkClassUtilityShamanGroups: the totems as a group, what an element's quest is, and the rune and quiet cases.
func TestOfflineBenchmarkClassUtilityShamanGroups(t *testing.T) {
	group := []string{mwGroupLine, mwFirst(t, "SHAMAN", "Stoneskin Totem"), mwFirst(t, "SHAMAN", "Earthbind Totem"), mwFirst(t, "SHAMAN", "Searing Totem"), mwFirst(t, "SHAMAN", "Healing Stream Totem"), mwFirst(t, "SHAMAN", "Grounding Totem")}
	mwRun(t, "shaman-totem-groups", "Offline shaman totems: groups, element quests and runes", []mwCase{
		{q: "At what levels do shamans get totems?", side: "Horde", class: "SHAMAN", want: group, game: "Stoneskin 4, Earthbind 6, Searing 10, Healing Stream 20, Grounding 30", src: mwGroupSrc, before: true},
		{q: "List the shaman totems by level", side: "Horde", class: "SHAMAN", want: group, game: "the trainer's totems in order of level", src: mwGroupSrc, before: true},
		{q: "Which totems can a level 20 shaman use?", side: "Horde", class: "SHAMAN", want: []string{mwGroupLine, "learnable by level 20:", mwFirst(t, "SHAMAN", "Healing Stream Totem"), "Not yet at level 20: " + mwFirst(t, "SHAMAN", "Poison Cleansing Totem")}, game: "the totems up to Healing Stream at level 20", src: mwGroupSrc, before: true},
		{q: "What level do I get the first shaman totem?", side: "Horde", class: "SHAMAN", want: group[:2], game: "the first totem, Earth, at level 4", src: mwGroupSrc, before: true},
		{q: "What level is the earth totem quest?", side: "Horde", class: "SHAMAN", want: []string{cqClassLine, mwFirst(t, "SHAMAN", "Stoneskin Totem")}, guide: 1, data: "game: the Call of Earth quest, level 4; quests_observed holds no Shaman quest", game: "Call of Earth, level 4", src: mwQuestSrc, before: true},
		{q: "What level do shamans get the Water Totem quest?", side: "Horde", class: "SHAMAN", want: []string{cqClassLine, mwFirst(t, "SHAMAN", "Healing Stream Totem")}, guide: 1, data: "game: the Call of Water quest, level 20; quests_observed holds no Shaman quest", game: "Call of Water, level 20", src: mwQuestSrc, before: true},
		{q: "What level is the Call of Fire quest?", side: "Horde", class: "SHAMAN", want: []string{cqClassLine}, guide: 1, data: "game: the Call of Fire quest, level 10; quests_observed holds no Shaman quest", game: "Call of Fire, level 10", src: mwQuestSrc},
		{q: "What level is Decoy Totem for a shaman?", side: "Horde", class: "SHAMAN", want: []string{"- Decoy Totem (shaman): a rune ability"}, not: []string{"no class_spells row"}, game: "an engraving, taught by a rune item", src: mwSpellSrc, before: true},
		{q: "What does Searing Totem do?", side: "Horde", class: "SHAMAN", not: []string{mwGroupLine}, game: "an effect question: no list of levels", src: mwQuietSrc},
		{q: "Which totem is best for fire resistance?", side: "Horde", class: "SHAMAN", not: []string{mwGroupLine}, game: "a choice question: no list of levels", src: mwQuietSrc},
	})
}

// TestOfflineBenchmarkClassUtilityDruid: the level of each form, the forms as a group, Moonkin Form as the talent it is, and what a form's quest is.
func TestOfflineBenchmarkClassUtilityDruid(t *testing.T) {
	mwRun(t, "druid-forms", "Offline druid forms: levels, groups, Moonkin Form and quests", []mwCase{
		{q: "At what level does a druid learn Bear Form?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Bear Form", 0}}, game: "Bear Form at level 10", src: mwSpellSrc},
		{q: "What level is Cat Form?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Cat Form", 0}}, game: "Cat Form at level 20", src: mwSpellSrc},
		{q: "What level does a druid get Aquatic Form?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Aquatic Form", 0}}, want: []string{cqClassLine}, guide: 1, game: "Aquatic Form at level 16", src: mwSpellSrc},
		{q: "When does a druid get Travel Form?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Travel Form", 0}}, game: "Travel Form at level 30", src: mwSpellSrc},
		{q: "What level do druids get Dire Bear Form?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Dire Bear Form", 0}}, game: "Dire Bear Form at level 40", src: mwSpellSrc},
	})
}

// TestOfflineBenchmarkClassUtilityDruidGroups: Moonkin Form as the talent it is, the forms as a group, and what a form's quest is.
func TestOfflineBenchmarkClassUtilityDruidGroups(t *testing.T) {
	group := []string{mwGroupLine, mwFirst(t, "DRUID", "Bear Form"), mwFirst(t, "DRUID", "Aquatic Form"), mwFirst(t, "DRUID", "Cat Form"), mwFirst(t, "DRUID", "Travel Form"), mwFirst(t, "DRUID", "Dire Bear Form"), "Moonkin Form (a talent"}
	mwRun(t, "druid-form-groups", "Offline druid forms: groups, Moonkin Form and quests", []mwCase{
		{q: "What level does a druid get Moonkin Form?", side: "Alliance", class: "DRUID", want: []string{"- Moonkin Form (druid): a talent (talent_nodes)"}, not: []string{"no class_spells row"}, game: "a Balance talent, bought with a talent point; no trainer level", src: mwSpellSrc, before: true},
		{q: "What druid forms are there and when are they learned?", side: "Alliance", class: "DRUID", want: group, game: "Bear 10, Aquatic 16, Cat 20, Travel 30, Dire Bear 40, Moonkin a talent", src: mwGroupSrc, before: true},
		{q: "What levels do druids get shapeshift forms?", side: "Alliance", class: "DRUID", want: group, game: "Bear 10, Aquatic 16, Cat 20, Travel 30, Dire Bear 40", src: mwGroupSrc, before: true},
		{q: "When does a druid learn all the forms?", side: "Alliance", class: "DRUID", want: append([]string{cqClassLine}, group...), guide: 1, game: "the last trainer form, Dire Bear Form, at level 40", src: mwGroupSrc, before: true},
		{q: "Do druids need a quest for Cat Form?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Cat Form", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the Cat Form class quest, level 20; quests_observed holds no Druid quest", game: "Cat Form is taught after a class quest", src: mwQuestSrc},
		{q: "What is the druid Travel Form quest?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Travel Form", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the Travel Form class quest, level 30; quests_observed holds no Druid quest", game: "the Travel Form class quest", src: mwQuestSrc},
		{q: "What level is the druid Bear Form quest?", side: "Alliance", class: "DRUID", spells: []mwSpell{{"DRUID", "Bear Form", 0}}, want: []string{cqClassLine}, guide: 1, data: "game: the Bear Form class quest, level 10; quests_observed holds no Druid quest", game: "the Bear Form class quest, level 10", src: mwQuestSrc},
		{q: "What does Cat Form do?", side: "Alliance", class: "DRUID", not: []string{mwGroupLine}, game: "an effect question: no list of levels", src: mwQuietSrc},
	})
}

// TestOfflineBenchmarkClassUtilityMounts: the paladin's and warlock's class mounts: the dataset holds no mount spell row, so the advisor says it holds no riding or class quest line and lets the model read a guide page.
func TestOfflineBenchmarkClassUtilityMounts(t *testing.T) {
	mwRun(t, "class-mounts-2", "Offline paladin and warlock class mounts: levels and quests", []mwCase{
		{q: "At what level does a paladin get Summon Warhorse?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine, cqClassLine}, guide: 1, data: "game: the level 40 paladin mount quest; class_spells has no Summon Warhorse row", game: "Summon Warhorse at level 40", src: mwMountSrc},
		{q: "What level does a paladin get Summon Charger?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine}, guide: 1, data: "game: the level 60 paladin Charger quest chain; class_spells has no Summon Charger row", game: "Summon Charger at level 60", src: mwMountSrc},
		{q: "Does a paladin need a quest for the Warhorse?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine, cqClassLine}, guide: 1, data: "game: the Warhorse is taught after a class quest; the dataset holds no paladin quest", game: "a class quest at level 40", src: mwMountSrc},
		{q: "What level is the paladin mount quest?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine, cqClassLine}, guide: 1, data: "game: the level 40 paladin mount quest; the dataset holds no such quest", game: "the mount quest at level 40", src: mwMountSrc},
		{q: "Do I need riding skill for the paladin mount?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine}, guide: 1, game: "the class mounts need no riding skill; the dataset holds no riding row", src: mwMountSrc},
		{q: "How much gold does the paladin horse cost?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine}, guide: 1, data: "game: the spell and the quest cost gold at the trainer; the dataset holds no price", game: "gold at the trainer", src: mwMountSrc},
		{q: "Do warlocks get a mount at 40?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine}, guide: 1, data: "game: Summon Felsteed at level 40; class_spells has no row", game: "the Felsteed quest at level 40", src: mwMountSrc},
	})
}
