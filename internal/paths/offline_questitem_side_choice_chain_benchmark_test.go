package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline quest item drop, quest side (race, class, faction), reward choice, quest chain order, quest prerequisite and quest giver benchmark: what the advisor puts before the model when a player asks
// where a quest's item drops, who can take a quest, whether a quest's reward is a choice, in what order a quest chain runs and what comes before a quest, who gives a quest and where, beside the dataset's
// rows (testdata/places_snapshot: quests_observed, quest_lines; testdata/drops_snapshot and consumables_snapshot: items, loot_sources, npcs) and the Forever guides, with no network. The reference of a row
// is read from those rows, never from the advisor. The dataset holds no quest objective, no item-to-quest link, no race or class mask, no reward row, no prerequisite and no giver position: a case on one
// checks that the advisor says so and names none from memory, and lets the model read a guide page (ask.GuideLookup) where a guide page holds the answer (the Forever guides and the Warcraft Wiki Quest
// pages; no browser was used). A row marked "before" gave the model no line, a wrong one (a quest item taken for a quest giver, a quest item called a random drop) or no guide to read before the fix. A
// difference the dataset's own rows cause (an NPC name in French) is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	qzItemSrc  = "dataset quests_observed (title), items (class 12 quest, bonding 4 quest item), loot_sources (creature drops, kills); the dataset holds no quest objective or item-to-quest link; game: Warcraft Wiki, Quest (a quest item drops from the creatures its quest names)"
	qzDropSrc  = "dataset items (class_id, bonding), loot_sources (source_kind creature: drops, kills), npcs (name)"
	qzSideSrc  = "dataset quests_observed (faction, category); the dataset holds no race or class mask; game: Warcraft Wiki, Quest (race, class and faction requirements); a guide page may be read"
	qzRewSrc   = "dataset: no quest reward row; game: Warcraft Wiki, Quest (a quest lists its rewards as fixed items or a choice of one of several)"
	qzChainSrc = "dataset quest_lines (line_id, name, position) holds three lines only; game: Warcraft Wiki, Quest (a chain's quests are taken in order); the Forever guides hold the chains' steps"
	qzGiverSrc = "dataset quests_observed (giver_npc_id for a few quests), npcs (no zone); game: Warcraft Wiki, Quest (an NPC or object starts a quest)"
	qzItemHead = "Quest items and what a quest asks for:"
	qzGiver    = "Quest givers and where a quest starts:"
	qzTurnIn   = "Quest turn-in:"
	qzPrereq   = "Quest prerequisites, follow-ups and breadcrumbs:"
	qzRewards  = "Quest rewards:"
	qzRace     = "Race, class and faction limits on quests:"
)

// qzFacts is every quest facts line the advisor adds for a question, for a level 60 character, with the dataset's quest rows.
func qzFacts(q, _ string) string {
	ds := qbStore()
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.NamedQuestFacts(ds, q), ask.QuestRewardFacts(ieChar(60), ds, nil, q), ask.GuideGapFacts(q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func qzRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, qzFacts, area, title, cases)
}

// qzSide is how the facts must carry the side the dataset holds for a quest: the faction its reporters were of and the heading they saw it under.
func qzSide(t *testing.T, id int64) string {
	t.Helper()
	r := qbQuest(t, id)
	side := text(r["faction"])
	if side == "" {
		side = "no faction given"
	}
	return fmt.Sprintf("%s: faction %s, heading %q", text(r["title"]), side, text(r["category"]))
}

// TestOfflineBenchmarkQuestItemAsk: a question about the item a quest asks for and the creature that carries it gets the line that says the dataset holds no quest objective, never the quest giver's line.
func TestOfflineBenchmarkQuestItemAsk(t *testing.T) {
	item := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{qzItemHead}, not: []string{qzGiver}, game: game, src: qzItemSrc, before: before}
	}
	qzRun(t, "advice-quest-item-ask", "Offline quest item: which creature drops the item a quest asks for", []egCase{
		item("Which mob drops the quest item for Sharptalon's Claw?", "the dataset names no item or creature a quest wants", true),
		item("Where does the quest item come from for The Killing Fields?", "the dataset names no item a quest wants; not the quest giver", true),
		item("What mob drops the item I need for The Killing Fields?", "the dataset names no item a quest wants", true),
		item("Where can I farm the quest item for Tharil'zun?", "the dataset names no item a quest wants", true),
		item("What do I need to collect for the quest A Rogue's Deal?", "the dataset holds no quest objective", true),
		item("Where do I find the items I need to finish the quest Sharptalon's Claw?", "the dataset holds no quest objective", true),
		{q: "Where does the quest start for The Killing Fields?", want: []string{qzGiver}, not: []string{qzItemHead}, game: "an NPC starts a quest; no item line", src: qzGiverSrc},
	})
}

// TestOfflineBenchmarkQuestSideAsk: who can take a quest. The dataset holds the faction players saw a quest under and no race or class mask, so the line says so and gives the dataset's own value for the quest named.
func TestOfflineBenchmarkQuestSideAsk(t *testing.T) {
	side := func(q string, id int64, before bool) egCase {
		return egCase{q: q, want: []string{qzRace, qzSide(t, id)}, game: "the faction the quest was seen under, no race or class mask", src: qzSideSrc, before: before}
	}
	qzRun(t, "advice-quest-side-ask", "Offline quest sides: who can take a quest, from the dataset's faction and heading", []egCase{
		side("Is A Rogue's Deal only for rogues?", 8, true),
		side("Can an Alliance player do Sharptalon's Claw?", 2, true),
		side("Is Tharil'zun a Horde quest?", 19, true),
		side("Does Sharptalon's Claw require a certain race?", 2, true),
		side("Who can do A Rogue's Deal?", 8, true),
		side("Is Sharptalon's Claw available to Alliance?", 2, true),
		side("Can my gnome take Sharptalon's Claw?", 2, true),
		{q: "Is there a quest only for tauren?", want: []string{qzRace}, guide: 1, game: "the dataset holds no race mask; a guide page lists race quests", src: qzSideSrc, before: true},
		{q: "Which quests are class specific?", want: []string{qzRace}, guide: 1, game: "the dataset holds the class heading of a few quests only; a guide page lists class quests", src: qzSideSrc, before: true},
	})
}

// TestOfflineBenchmarkQuestRewardChoiceAsk: whether a quest's reward is a choice or fixed. The dataset holds no reward, so the line says so and names no item; a question about choosing a reward is no giver question.
func TestOfflineBenchmarkQuestRewardChoiceAsk(t *testing.T) {
	rew := func(q string, before bool) egCase {
		return egCase{q: q, want: []string{qzRewards}, not: []string{qzGiver}, guide: 0, game: "the dataset holds no reward row, so no choice or fixed item", src: qzRewSrc, before: before}
	}
	qzRun(t, "advice-quest-reward-choice-ask", "Offline quest reward choice: a choice or a fixed reward, asked for a quest by title", []egCase{
		rew("Do I get to pick between items for Sharptalon's Claw?", true),
		rew("Which reward should I pick from The Killing Fields?", false),
		rew("Is the reward for Tharil'zun fixed?", false),
		rew("Can I choose my reward from Tharil'zun?", false),
		rew("Does Tharil'zun give a choice of reward?", false),
		rew("Which reward is better to choose from The Killing Fields?", false),
		{q: "Does the quest Tharil'zun give a choice of reward?", want: []string{"Quest-line rewards and faction choices:"}, not: []string{qzGiver}, guide: 1, game: "the dataset holds no reward row; a guide page lists a quest's rewards", src: qzRewSrc, before: true},
		{q: "Where do I go to pick up The Killing Fields?", want: []string{qzGiver}, not: []string{qzRewards}, game: "pick up is a giver question, no reward line", src: qzGiverSrc},
	})
}

// TestOfflineBenchmarkQuestChainAsk: the order of a quest chain and what comes before a quest. The dataset holds three quest lines and no prerequisite, so the line says so and names no quest.
func TestOfflineBenchmarkQuestChainAsk(t *testing.T) {
	chain := func(q string, guide int, before bool) egCase {
		return egCase{q: q, want: []string{qzPrereq}, guide: guide, game: "the dataset's quest_lines hold the order of three lines only; no prerequisite column", src: qzChainSrc, before: before}
	}
	qzRun(t, "advice-quest-chain-ask", "Offline quest chain: its order, first, last and length, and what comes before a quest", []egCase{
		chain("What is the first quest of the Toxic Soil chain?", 1, true),
		chain("Which is the last quest in the Toxic Soil chain?", 1, true),
		chain("What order do I do the Toxic Soil quests in?", 1, true),
		chain("How many quests are in the Onyxia chain?", 1, true),
		chain("What do I need to do before Tharil'zun?", 0, false),
		chain("Which quest must I finish before Sharptalon's Claw?", 1, true),
		chain("Do I have to do anything first to unlock Tharil'zun?", 0, false),
		chain("What is the final quest in the Rhok'delar chain?", 1, true),
	})
}

// TestOfflineBenchmarkQuestGuideLookup: where the dataset holds nothing on a quest's giver, turn-in, prerequisite, reward or restriction, a guide page holds the answer, so the model may read one.
func TestOfflineBenchmarkQuestGuideLookup(t *testing.T) {
	g := func(q string, head string) egCase {
		return egCase{q: q, want: []string{head}, guide: 1, game: "the quest's page in a guide holds it", src: qzGiverSrc, before: true}
	}
	qzRun(t, "advice-quest-guide-lookup", "Offline quest facts: the model may read a guide page for a quest giver, turn-in, prerequisite, reward or limit", []egCase{
		g("Where do I find the quest giver for Sharptalon's Claw?", qzGiver),
		g("Where do I turn in the quest Tharil'zun?", qzTurnIn),
		g("What quest comes before the Scarlet Monastery quest?", qzPrereq),
		g("What does the quest Stolen Silver give as a reward?", "Quest-line rewards and faction choices:"),
		g("Is this quest Horde only?", qzRace),
	})
}

// TestOfflineBenchmarkQuestGiverAsk: who gives a quest and where. The dataset names the giver of a few quests (an id) and no position, so the line says so; a quest named by its title and asked in other words still gets it.
func TestOfflineBenchmarkQuestGiverAsk(t *testing.T) {
	give := func(q string) egCase {
		return egCase{q: q, want: []string{qzGiver}, not: []string{qzItemHead}, game: "the dataset names a giver id for a few quests and no position", src: qzGiverSrc}
	}
	qzRun(t, "advice-quest-giver-ask", "Offline quest giver: who gives a quest and where, in the player's own words", []egCase{
		give("Who do I talk to to start Sharptalon's Claw?"),
		give("Which NPC offers Dusky Crab Cakes?"),
		give("Where do I find the person who gives Tharil'zun?"),
		give("Where is the quest giver for The Killing Fields?"),
	})
}

// qzDrop is the dataset's loot rows of an item: the creature rows, and the best creature's kill share.
func qzDrop(t *testing.T, id int64) (creatures int, best float64) {
	t.Helper()
	rows, err := qrStore().Filter("loot_sources", store.Range{Column: "item_id", Min: id, Max: id})
	if err != nil {
		t.Fatalf("loot_sources of item %d: %v", id, err)
	}
	for _, r := range rows {
		if text(r["source_kind"]) != "creature" {
			continue
		}
		creatures++
		if k := num(r["kills"]); k > 0 {
			best = max(best, 100*float64(num(r["drops"]))/float64(k))
		}
	}
	return creatures, best
}

// TestOfflineBenchmarkQuestItemDrops: where a quest item drops, from the dataset's loot rows: the creature and the share of kills, never a random drop for an item a quest asks for, and no source named for an item the dataset holds no row for.
func TestOfflineBenchmarkQuestItemDrops(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		id     int64
		before bool
	}{{1524, false}, {3916, false}, {5805, true}, {5051, false}, {11754, false}, {12735, false}, {13180, false}, {13890, false}} {
		row, err := qrStore().Get("items", tc.id)
		if err != nil {
			t.Fatalf("item %d: %v", tc.id, err)
		}
		if num(row["class_id"]) != 12 && num(row["bonding"]) != 4 && num(row["bonding"]) != 0 && num(row["bonding"]) != 1 {
			t.Fatalf("item %d is no quest item", tc.id)
		}
		got := paths.For(qrChar(t, "Gruk", "WARRIOR", "Orc", "Horde", 40), qrStore(), tc.id, paths.Options{}).Text()
		n, best := qzDrop(t, tc.id)
		check := fmt.Sprintf("%q (item %d): where it drops", text(row["name"]), tc.id)
		if tc.before {
			check += " (before: differ)"
		}
		ref, bad := "", ""
		switch {
		case n == 0:
			ref = "dataset: no loot_sources row, so no source named"
			if strings.Contains(got, "drops from") || strings.Contains(got, "random drop") {
				bad = "a source or a random drop was named for an item the dataset holds no row for"
			}
		default:
			ref = fmt.Sprintf("dataset: %d creature rows, best %.0f%% of its kills; a quest item, no random drop", n, best)
			if strings.Contains(got, "random drop, not worth chasing") || !strings.Contains(got, "drops from") && !strings.Contains(got, "quest item") {
				bad = "an item a quest asks for was called a random drop, or no creature was named"
			}
		}
		if len(got) > 220 {
			got = got[:220] + "…"
		}
		out = append(out, benchRow{check, got, ref, qzDropSrc, resultIf(bad == "", bad)})
	}
	// the dataset's own value: the creature names of a quest item's loot rows are in French in the npcs table
	r, err := qrStore().Get("npcs", 667)
	name := ""
	if err == nil {
		name = text(r["name"])
	}
	out = append(out, benchRow{"the creature name of Skullsplitter Tusk's best source (npc 667)", name, "game: the English client names it Skullsplitter Warrior", qzDropSrc,
		"differ (data): the npcs table holds a French name for the creature; the advisor says what the dataset holds"})
	finish(t, "advice-quest-item-drops", "Offline quest item drops: the creature and its share of kills, from the dataset's loot rows", out)
}
