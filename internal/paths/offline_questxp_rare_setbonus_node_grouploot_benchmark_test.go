package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline quest XP and level, rare and elite, item set bonus, ore and herb node and group loot rule benchmark: what the advisor puts in front of the model when a player asks what XP a quest
// gives or what level it takes, where a rare or an elite stands and how strong it is, what an item set gives, where it drops and which pieces it holds, what skill an ore or herb node needs, and how
// group loot, need and greed and a bound drop's trade work, beside the dataset's rows and the game's own rules (the Forever guides and the Warcraft Wiki pages the earlier benchmarks cite), with no
// network. The dataset holds no quest XP, no rare or elite mark, no spawn, no set bonus, no node row for most ores and herbs and no loot rule: a case it cannot answer checks that the advisor says so,
// names nothing from memory and lets the model read a guide page (ask.GuideLookup). A row marked "before" gave the model no such line, or no guide to read, before the fix. A difference the dataset's
// own gap causes is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	qrXPSrc    = "dataset quests_observed (title, level; no XP, quests has no XP column); game: a quest's XP is a table by its level (Forever guides' quest pages), a quest keeps its full XP up to the first colour cut and loses a share after it (Warcraft Wiki, Experience)"
	qrLevelSrc = "dataset quests_observed (the level players saw; no minimum level column); game: the quest's level and its required level are two numbers on the quest page (Forever guides, Warcraft Wiki)"
	qrRareSrc  = "dataset npcs (classification null or 0, no zone, spawn, respawn or group column), loot_sources; game: a rare is a single fixed spawn on a timer, an elite needs a group (Forever guides' creature pages, Warcraft Wiki)"
	qrSetSrc   = "dataset item_sets (set id, name, member item: no bonus, threshold, tier or source); game: a set's bonus and pieces are on its Forever item set page, a bonus applies from its piece count"
	qrNodeSrc  = "dataset gathering_nodes (skill_required for eight herbs and ores), profession_routes (the wow-professions guide's gathering steps and notes); game: the skill to gather a node (Warcraft Wiki, Mining and Herbalism; Forever guides)"
	qrLootSrc  = "dataset items (bonding, class, subclass, allowable classes; no loot method, roll rule, timer or trade rule); game: group loot, need before greed, master looter and the bound-drop trade rule (Forever guides, Warcraft Wiki, Loot)"
	qrQuietSrc = "no such question: the line must not be added"
)

const (
	qrXPLine    = "Quest XP rewards:"
	qrGroupLine = "Elite and group quests:"
	qrMinLine   = "Quest minimum level:"
	qrRareLine  = "Rare spawns and named elites:"
	qrSetLine   = "Item set bonuses:"
	qrNodeLine  = "Gathering nodes"
	qrLootLine  = "Group loot rules:"
)

// qrFacts is every line the advisor adds for a question of this benchmark's kinds: the limit facts, the quest, node, set and creature facts of the snapshots the cases read.
func qrFacts(q string) string {
	var out []string
	for _, p := range []string{ask.LimitFacts(q), ask.NamedQuestFacts(qbStore(), q), ask.GatherFacts(tsStore(), q), ask.SetFacts(itemsStore(), q), ask.CreatureFacts(rdStore(), q)} {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

type qrCase struct {
	q         string
	want, not []string // markers the facts must carry, and must not
	guide     bool     // a guide page may be read for the question
	guideAny  bool     // the dataset answers whatever a guide page holds: the guide lookup is not checked
	game, src string
	data      string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker or the guide lookup was off
}

// qrRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func qrRun(t *testing.T, area, title string, cases []qrCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := qrFacts(tc.q)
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
		if bad == "" && !tc.guideAny && ask.GuideLookup(tc.q) != tc.guide {
			bad = fmt.Sprintf("guide lookup is %v, want %v", !tc.guide, tc.guide)
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref = tc.game + "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide && !tc.guideAny {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// qrQuestLevel is the level the dataset's row of the quest holds.
func qrQuestLevel(t *testing.T, id int64, title string) int64 {
	t.Helper()
	r := qbQuest(t, id)
	if text(r["title"]) != title {
		t.Fatalf("quest %d: the snapshot holds %q, the case names %q", id, text(r["title"]), title)
	}
	return num(r["level"])
}

// qrSetPieces is the number of member rows of the set in item_sets, checked against the set's name.
func qrSetPieces(t *testing.T, id int64, name string) int {
	t.Helper()
	rows, err := itemsStore().Filter("item_sets", store.Range{Column: "set_id", Min: id, Max: id})
	if err != nil || len(rows) == 0 || text(rows[0]["name"]) != name {
		t.Fatalf("set %d: the snapshot holds %d rows (%v), the case names %q", id, len(rows), err, name)
	}
	return len(rows)
}

// TestOfflineBenchmarkQuestXPAndLevelWords: what XP a quest gives and what level it takes, in the words a player uses: the data holds no quest XP and no minimum level, the advisor says so, states no
// figure from memory and lets the model read a guide page; the level players saw on a quest is the dataset's own row.
func TestOfflineBenchmarkQuestXPAndLevelWords(t *testing.T) {
	jitters := qrQuestLevel(t, 5, "Jitters' Growling Gut")
	qrRun(t, "questxp-level-words", "Offline quest XP and level: the player's words and the guide lookup", []qrCase{
		{q: "Does the quest XP change at level 60?", want: []string{qrXPLine}, guide: true, game: "quest XP is fixed by the quest's level and cut after the first colour change", src: qrXPSrc, before: true},
		{q: "How much XP does Sharptalon's Claw give?", want: []string{qrXPLine}, guide: true, data: "game: the quest's XP is on its quest page; the dataset holds none", game: "a level 30 quest's XP at full share", src: qrXPSrc, before: true},
		{q: "How much experience does Jitters' Growling Gut reward?", want: []string{qrXPLine}, guide: true, data: "game: the quest's XP is on its quest page; the dataset holds none", game: "a level 20 quest's XP at full share", src: qrXPSrc, before: true},
		{q: "How much XP does a quest give at my level?", want: []string{qrXPLine}, guide: true, game: "the quest's XP table by level, cut after the first colour change", src: qrXPSrc, before: true},
		{q: "What XP will a quest give a level 20 character?", want: []string{qrXPLine}, guide: true, game: "the quest's XP table by level", src: qrXPSrc, before: true},
		{q: "Which quest gives the most experience at level 25?", want: []string{qrXPLine}, guide: true, game: "the XP table by level; no per-quest XP in the dataset", src: qrXPSrc},
		{q: "What level should I be to do the quest The Defias Brotherhood?", want: []string{qrMinLine}, guide: true, game: "the quest page's required level", src: qrLevelSrc, before: true},
		{q: "Can a level 12 take the quest Sharptalon's Claw?", want: []string{qrMinLine}, guide: true, game: "the quest page's required level", src: qrLevelSrc, before: true},
		{q: "Is this an elite quest?", want: []string{qrGroupLine}, guide: true, game: "an elite quest is marked in its quest page's tag", src: qrXPSrc, before: true},
		{q: "How many players does this quest need?", want: []string{qrGroupLine}, guide: true, game: "the suggested group size of the quest page", src: qrXPSrc, before: true},
		{q: "What level is the quest Jitters' Growling Gut?", not: []string{qrXPLine, qrMinLine}, game: fmt.Sprintf("level %d (the dataset's quests_observed row)", jitters), src: qrLevelSrc},
		{q: "Which quests should I do for XP?", not: []string{qrXPLine}, game: "a ranking the advisor answers from the quest levels and the estimate, not a no-data line", src: qrQuietSrc},
	})
}

// TestOfflineBenchmarkRareAndEliteWords: where a rare or an elite stands and how strong it is, asked in words the rare line did not catch before: the data marks no creature a rare or an elite, holds no zone,
// spawn point or respawn, the advisor says so and names none from memory, and the model may read a guide page for it.
func TestOfflineBenchmarkRareAndEliteWords(t *testing.T) {
	qrRun(t, "rare-elite-words", "Offline rare and elite spawns: the player's words and the guide lookup", []qrCase{
		{q: "Which boss is the strongest elite in Westfall?", want: []string{qrRareLine}, guide: true, game: "an elite's rank is on its creature page; Westfall's elites are listed on the zone page", src: qrRareSrc, before: true},
		{q: "Which elites are in Duskwood?", want: []string{qrRareLine}, guide: true, game: "Duskwood's elites are on the zone page", src: qrRareSrc, before: true},
		{q: "Which rares are around Stranglethorn Vale?", want: []string{qrRareLine}, guide: true, game: "Stranglethorn Vale's rares are on the zone page", src: qrRareSrc, before: true},
		{q: "What are the toughest rares of the Barrens?", want: []string{qrRareLine}, guide: true, game: "the Barrens' rares are on the zone page", src: qrRareSrc, before: true},
		{q: "Where does Mor'Ladim spawn?", want: []string{qrRareLine}, guide: true, game: "Mor'Ladim is a rare of Duskwood", src: qrRareSrc, before: true},
		{q: "When does Lord Condar respawn?", want: []string{qrRareLine}, guide: true, game: "a rare returns on a long timer", src: qrRareSrc, before: true},
		{q: "How many people do I need for the elite Hogger?", want: []string{qrRareLine}, guide: true, game: "an elite is tuned for a group", src: qrRareSrc, before: true},
		{q: "Is Mother Fang an elite?", want: []string{qrRareLine}, guide: true, game: "Mother Fang is a rare elite of Elwynn Forest", src: qrRareSrc, before: true},
		{q: "What level is the Jubling?", want: []string{"Jubling (creature 14878): level"}, not: []string{qrRareLine}, game: "the dataset's npcs row names a level for it", src: qrRareSrc},
		{q: "Does Sneed's Shredder drop a rare item?", not: []string{qrRareLine}, game: "a rare item is a quality, no creature", src: qrQuietSrc},
		{q: "Is there an elite quest in Westfall?", want: []string{qrGroupLine}, not: []string{qrRareLine}, guide: true, game: "an elite quest is no creature: it gets the elite and group quest line", src: qrQuietSrc, before: true},
	})
}

// TestOfflineBenchmarkItemSetWords: what an item set gives, where it drops, whether it is worth it and which pieces it holds: the data holds a set's pieces and no bonus, threshold, tier or source, so the
// advisor lists the pieces from item_sets, says it holds nothing else, and lets the model read a guide page for a bonus or a source.
func TestOfflineBenchmarkItemSetWords(t *testing.T) {
	imperial := qrSetPieces(t, 321, "Imperial Plate")
	thero := qrSetPieces(t, 221, "Garb of Thero-shan")
	earth := qrSetPieces(t, 301, "Champion's Earthshaker")
	aegis := qrSetPieces(t, 401, "Lieutenant Commander's Aegis")
	qrRun(t, "item-set-words", "Offline item sets: bonus, source, worth and pieces", []qrCase{
		{q: "Where do I get the Imperial Plate set?", want: []string{qrSetLine, fmt.Sprintf("Imperial Plate (set 321): %d pieces in the dataset", imperial)}, guide: true, game: "Imperial Plate is a craftable and dropped plate set; the source is on its set page", src: qrSetSrc, before: true},
		{q: "Which dungeon drops the Garb of Thero-shan set?", want: []string{qrSetLine, fmt.Sprintf("Garb of Thero-shan (set 221): %d pieces in the dataset", thero)}, guide: true, game: "the set's source is on its set page", src: qrSetSrc, before: true},
		{q: "Is the Imperial Plate set worth it for a warrior?", want: []string{qrSetLine}, guide: true, game: "worth is a guide's judgement of the set's bonus and pieces", src: qrSetSrc, before: true},
		{q: "What is the best set for a hunter at level 40?", want: []string{qrSetLine}, guide: true, game: "the class guides list the sets by level", src: qrSetSrc, before: true},
		{q: "What is the Dreadmist set bonus?", want: []string{qrSetLine, "Dreadmist Raiment (set 183)"}, guide: true, data: "game: the Dreadmist Raiment bonus is on its set page; the dataset holds none", game: "a 2, 4 and 8 piece bonus", src: qrSetSrc, before: true},
		{q: "What do I get for wearing 8 pieces of the Cenarion set?", want: []string{qrSetLine}, guide: true, data: "game: the Cenarion Raiment bonus is on its set page; the dataset holds none", game: "an 8 piece bonus", src: qrSetSrc, before: true},
		{q: "What does tier 0.5 give?", want: []string{qrSetLine}, guide: true, game: "a tier names a set's raid of origin", src: qrSetSrc, before: true},
		{q: "How many pieces are in the Champion's Earthshaker set?", want: []string{fmt.Sprintf("Champion's Earthshaker (set 301): %d pieces in the dataset", earth)}, not: []string{qrSetLine}, game: fmt.Sprintf("%d pieces (the dataset's item_sets rows)", earth), src: qrSetSrc},
		{q: "Which pieces does the Lieutenant Commander's Aegis set have?", want: []string{fmt.Sprintf("Lieutenant Commander's Aegis (set 401): %d pieces in the dataset", aegis)}, not: []string{qrSetLine}, game: fmt.Sprintf("%d pieces (the dataset's item_sets rows)", aegis), src: qrSetSrc},
		{q: "How many pieces are in the Deathbone Guardian set?", want: []string{"Deathbone Guardian (set 124)", "Deathbone Guardian (set 1786)"}, not: []string{qrSetLine}, game: "two sets of that name in the dataset", src: qrSetSrc},
	})
}

// TestOfflineBenchmarkOreHerbNodeSkills: the skill an ore or herb node needs, by the node's name: the dataset node rows give it for eight nodes and the wow-professions route's notes for a few more; the
// rest has no skill in the data, so the advisor says so for each name and lets the model read a guide page.
func TestOfflineBenchmarkOreHerbNodeSkills(t *testing.T) {
	qrRun(t, "node-skill-words", "Offline ore and herb nodes: the skill a node needs", []qrCase{
		{q: "Where can I mine Silver Veins and at what skill?", want: []string{"- Silver Vein: needs Mining 75;"}, guideAny: true, game: "Silver Vein needs Mining 75", src: qrNodeSrc},
		{q: "At what skill can I pick Kingsblood?", want: []string{"Kingsblood", "its note says it needs Herbalism 125"}, guideAny: true, game: "Kingsblood needs Herbalism 125", src: qrNodeSrc},
		{q: "What herbalism skill does Ghost Mushroom need?", want: []string{"Ghost Mushroom", "its note says it needs Herbalism 245"}, guideAny: true, game: "Ghost Mushroom needs Herbalism 245", src: qrNodeSrc},
		{q: "What skill do I need for Khadgar's Whisker?", want: []string{"its note says it needs Herbalism 185"}, guideAny: true, game: "Khadgar's Whisker needs Herbalism 185", src: qrNodeSrc},
		{q: "How high must my herbalism be for Stranglekelp?", want: []string{"its note says it needs Herbalism 85"}, guideAny: true, game: "Stranglekelp needs Herbalism 85", src: qrNodeSrc},
		{q: "What mining skill do I need to mine Mithril?", want: []string{"Mithril Ore", "Mining 175 to 245"}, guide: true, data: "game: Mithril Deposit needs Mining 175; the node table has no row and the route gives a band only", game: "Mithril Deposit needs Mining 175", src: qrNodeSrc, before: true},
		{q: "What skill do I need to gather Dreamfoil?", want: []string{"Dreamfoil", "Herbalism 270 to 300"}, guide: true, data: "game: Dreamfoil needs Herbalism 270; the node table has no row and the route gives a band only", game: "Dreamfoil needs Herbalism 270", src: qrNodeSrc, before: true},
		{q: "How high must my herbalism be for Sungrass?", want: []string{"Sungrass", "Herbalism 230 to 270"}, guide: true, data: "game: Sungrass needs Herbalism 230; the node table has no row and the route gives a band only", game: "Sungrass needs Herbalism 230", src: qrNodeSrc, before: true},
		{q: "What skill is needed for Arthas' Tears?", want: []string{qrNodeLine, "hold no row for it, so state no skill or zone"}, guide: true, data: "game: Arthas' Tears needs Herbalism 220; neither the node table nor the route holds it", game: "Arthas' Tears needs Herbalism 220", src: qrNodeSrc, before: true},
		{q: "Is Black Lotus worth picking and what skill does it need?", want: []string{qrNodeLine, "hold no row for it, so state no skill or zone"}, guide: true, data: "game: Black Lotus needs Herbalism 300; neither the node table nor the route holds it", game: "Black Lotus needs Herbalism 300", src: qrNodeSrc, before: true},
		{q: "Which zone has Truesilver Deposits?", want: []string{"Truesilver Ore"}, guide: true, data: "game: Truesilver Deposit needs Mining 230; the node table has no row", game: "Truesilver Deposit needs Mining 230", src: qrNodeSrc, before: true},
		{q: "Where do I deposit gold in the bank?", not: []string{qrNodeLine}, guideAny: true, game: "a bank deposit is no ore deposit; a bank location question may read a guide page", src: qrQuietSrc, before: true},
		{q: "Where do I buy a copper ring?", not: []string{qrNodeLine}, guideAny: true, game: "a ring sharing a word with an ore is no node", src: qrQuietSrc, before: true},
	})
}

// TestOfflineBenchmarkGroupLootRules: how group loot works: the loot method, need before greed, master looter, a roll's timer and range, which class may roll Need, and whether a bound drop can be traded
// to a groupmate. The data holds an item's binding and the classes that can use it and no loot rule, so the advisor says so, names no rule, timer or trade window from memory and lets the model read a
// guide page; a linked item gets its own roll from the item row.
func TestOfflineBenchmarkGroupLootRules(t *testing.T) {
	qrRun(t, "group-loot-rules", "Offline group loot: methods, need and greed, rolls and bound drops", []qrCase{
		{q: "What is need before greed?", want: []string{qrLootLine}, guide: true, game: "a group loot method: Need for what you use, Greed for the rest", src: qrLootSrc, before: true},
		{q: "How does group loot work in dungeons?", want: []string{qrLootLine}, guide: true, game: "items of the loot threshold's quality are rolled for", src: qrLootSrc, before: true},
		{q: "What is master looter?", want: []string{qrLootLine}, guide: true, game: "a loot method: the leader hands out each drop", src: qrLootSrc, before: true},
		{q: "Is round robin loot better than group loot?", want: []string{qrLootLine}, guide: true, game: "round robin hands the drops out in turn", src: qrLootSrc, before: true},
		{q: "What is the loot threshold in a party?", want: []string{qrLootLine}, guide: true, game: "the quality from which a drop is rolled for", src: qrLootSrc, before: true},
		{q: "How do I set the loot method to free for all?", want: []string{qrLootLine}, guide: true, game: "the leader picks the loot method in the party menu", src: qrLootSrc, before: true},
		{q: "Who can roll need on a cloth item?", want: []string{qrLootLine}, guide: true, game: "a class that wears cloth", src: qrLootSrc, before: true},
		{q: "Can a priest need on leather armor?", want: []string{qrLootLine}, guide: true, game: "a priest wears cloth only, so Greed", src: qrLootSrc, before: true},
		{q: "Can a rogue need a mace?", want: []string{qrLootLine}, guide: true, game: "a rogue can wield a mace, so Need if it beats the weapon in hand", src: qrLootSrc, before: true},
		{q: "Can I greed on an item I want to disenchant?", want: []string{qrLootLine}, guide: true, game: "an enchanter rolls Greed for a piece they cannot use", src: qrLootSrc, before: true},
		{q: "What happens if I roll pass on loot?", want: []string{qrLootLine}, guide: true, game: "a pass gives the roll up", src: qrLootSrc, before: true},
		{q: "Who gets the item if everyone passes?", want: []string{qrLootLine}, guide: true, game: "the item stays on the corpse for the group to take", src: qrLootSrc, before: true},
		{q: "What happens if two players roll the same number?", want: []string{qrLootLine}, guide: true, game: "a tie is rolled again", src: qrLootSrc, before: true},
		{q: "What is the roll range for need?", want: []string{qrLootLine}, guide: true, game: "a roll of 1 to 100", src: qrLootSrc, before: true},
		{q: "Can I trade a bind on pickup item to a groupmate?", want: []string{qrLootLine}, guide: true, game: "a bound drop is the picker's alone, or tradeable for a short time where the game has the window", src: qrLootSrc, before: true},
		{q: "Can I trade loot after the boss drops it?", want: []string{qrLootLine}, guide: true, game: "a drop is tradeable only where the game has the trade window", src: qrLootSrc, before: true},
		{q: "How much cloth do I need for a bandage?", not: []string{qrLootLine}, game: "a recipe's cloth, no loot roll", src: qrQuietSrc},
		{q: "Which armor should a priest wear?", not: []string{qrLootLine}, game: "an armor question, no loot rule", src: qrQuietSrc},
	})
}

// TestOfflineBenchmarkGroupLootLinkedItems: a question that links an item gets the roll the item's row and the class's gear rules give, beside the group loot line: the roll is the dataset's, the loot rule is
// not.
func TestOfflineBenchmarkGroupLootLinkedItems(t *testing.T) {
	mage := character.Character{Class: "MAGE", Level: ip(50)}
	var out []benchRow
	for _, tc := range []struct {
		q, item, roll string
	}{
		{"should I need on [Robe of Power] in the dungeon?", "Robe of Power", "Need (Bind on Pickup)"},
		{"can I need on [Sergeant Major's Plate Wristguards]?", "Sergeant Major's Plate Wristguards", "Greed (Bind on Pickup)"},
	} {
		facts := ask.LootRollFacts(mage, usabStore(), tc.q) + "\n" + ask.LimitFacts(tc.q)
		bad := ""
		if !strings.Contains(facts, tc.item+": "+tc.roll) || !strings.Contains(facts, qrLootLine) {
			bad = "no roll from the item row, or no group loot line"
		}
		out = append(out, prRow(tc.q, ptxAround(facts, tc.item+": "), "dataset items row: "+tc.roll+"; the loot rule is the game's: carries "+qrLootLine, qrLootSrc, true, bad))
	}
	finish(t, "group-loot-linked-items", "Offline group loot: a linked item's roll beside the loot rule line", out)
}
