package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline attunement and key quest, capital city service, elite and group quest, summoning stone and faction reputation-unlock recheck: what the advisor puts in front of the model when a player asks, in
// words the earlier benchmarks did not use, what a dungeon or raid asks to get in (a key, an attunement, a reputation), where a capital keeps its bank, auction house, mailbox, inn or barber, how many players
// and what level a group quest or a dungeon is meant for, whether a dungeon has a summoning stone and what a warlock needs to summon the party, and what a faction's standing opens, beside the dataset's rows
// (instances: entrance zone, level range and party size; quests_observed: a quest's level, heading and the "group" or "dungeon" tag a player gave it; class_spells: Ritual of Summoning; no browser was used) and
// the Forever leveling and dungeon guides and the Warcraft Wiki pages the earlier benchmarks cite. The dataset holds no key or attunement row, no service NPC or position, no elite flag or suggested group size,
// no summoning stone and no faction reputation row, so a question whose answer is one of those checks that the advisor says the data holds none, names no figure from memory and lets a guide page be read; the
// dungeon sizes and the player tags of quests are the dataset's own and are checked against it. A row marked "before" gave the model no line, the wrong line or a spurious one before the fix. A row marked
// "(data)" is a difference the dataset's own gap causes, a data finding and no fix of the advisor's. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	kqKeySrc   = "dataset instances (entrance zone, level range, party size only) and items (a key is an item row: name, binding, required level); no key, door or attunement row; game: the keys and attunement quest chains of the classic dungeons and raids (Forever dungeon guides; Warcraft Wiki, Attunement)"
	kqRepSrc   = "dataset: no faction, reputation, standing or reputation-reward row; game: a faction's vendor and rewards open at set standings (Warcraft Wiki, Reputation; Forever reputation guides)"
	kqCitySrc  = "dataset npcs (a name and a zone: no bank, auction, mailbox, barber or service flag), ui_maps (the capital's map); game: every capital has a bank, an auction house, a mailbox and a barber (Warcraft Wiki, Bank, Auction House, Mailbox; Forever town guides)"
	kqGroupSrc = "dataset quests_observed (level, heading and a player's \"group\" or \"dungeon\" tag on some quests; the group size column is empty), instances (party size); game: elite and group quests are marked in the quest log and named in the Forever zone guides"
	kqSizeSrc  = "dataset instances (max_players, min_level, max_level, entrance zone; some five-player dungeons hold a cap of 10 or 20, the advisor's party rule gives 5); game: a dungeon takes 5 players, Blackrock Spire's upper part 10, Zul'Gurub and the Ruins of Ahn'Qiraj 20, the other raids 40"
	kqStoneSrc = "dataset instances (entrance zone, level range, party size), class_spells (Ritual of Summoning: level 20); no summoning stone row; game: a stone stands by a dungeon entrance and two players at it summon the rest; a warlock's Ritual of Summoning needs a shard (Warcraft Wiki, Summoning Stone, Ritual of Summoning)"
	kqQuietSrc = "no such question: the line must not be added"

	kqKeys   = "Dungeon keys and attunements:"
	kqRep    = "Reputation:"
	kqCity   = "Capital city services:"
	kqAH     = "Auction House:"
	kqGroup  = "Elite and group quests:"
	kqStone  = "Summoning stones (also called meeting stones):"
	kqSize   = "Party and raid sizes"
	kqShards = "Class reagents, soul shards, totems and rituals:"
	kqHead   = "the quests players tagged"
)

// kqCase is one question: the markers its facts must carry and must not, whether a guide page may be read (1 yes, -1 no, 0 unchecked), the game's and the dataset's value, and whether the dataset's gap leaves
// the game's value unanswered (data) or the advisor answered wrongly before the fix (before).
type kqCase struct {
	q, side, class string
	want, not      []string
	guide          int
	ref, src       string
	data           string
	before         bool
}

// kqFacts is every facts line the advisor adds for the question that these topics reach, in the order the ask path adds them.
func kqFacts(q, side, class string) (string, bool) {
	ds := ptxStore()
	level := 60
	c := character.Character{Name: "Kqtest", Faction: side, Class: class, Level: &level}
	var parts []string
	for _, f := range []string{ask.GroupSizeFacts(ds, q), ask.LimitFacts(q), ask.StandingFacts(c, q), ask.NamedQuestFacts(qbStore(), q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q), ask.SummonStoneFacts(ds, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n"), ask.GuideLookup(q) || ask.NamedQuestGroupGuide(qbStore(), q)
}

func kqRun(t *testing.T, area, title string, cases []kqCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		side, class := tc.side, tc.class
		if side == "" {
			side = "Alliance"
		}
		if class == "" {
			class = "WARRIOR"
		}
		facts, guide := kqFacts(tc.q, side, class)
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
		if bad == "" && tc.guide != 0 && guide != (tc.guide > 0) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", guide, tc.guide > 0)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide > 0 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- attunements, key quests and the reputation a dungeon or a faction asks ----

func TestOfflineBenchmarkAttunementKeyAndReputationUnlockPhrasings(t *testing.T) {
	kqRun(t, "attunement-key-rep-unlock", "Offline attunement, key quest and reputation unlock in new phrasings", []kqCase{
		{q: "Where do I get the Ahn'Qiraj gate key?", want: []string{kqKeys}, guide: 1, ref: "the gate of Ahn'Qiraj asks a quest chain and an item, not a key row; no key figure from memory", src: kqKeySrc, before: true},
		{q: "What is the Blackrock Mountain attunement?", want: []string{kqKeys}, guide: 1, ref: "the Molten Core attunement is an attunement quest; the data holds none", src: kqKeySrc},
		{q: "How long is the Blackwing Lair attunement?", want: []string{kqKeys}, guide: 1, ref: "an attunement quest chain; the data holds no step or length", src: kqKeySrc},
		{q: "What do I need to get into Upper Blackrock Spire?", want: []string{kqKeys}, guide: 1, ref: "a key and a quest; the data holds no key row", src: kqKeySrc},
		{q: "What opens the Scholomance door?", want: []string{kqKeys}, guide: 1, ref: "the Skeleton Key opens the door; the data holds no door or key row", src: kqKeySrc},
		{q: "Do I need a key for Zul'Farrak?", want: []string{kqKeys}, guide: 1, ref: "the data holds no key row for any dungeon; none named from memory", src: kqKeySrc},
		{q: "What does the Naxxramas attunement need?", want: []string{kqKeys}, guide: 1, ref: "Argent Dawn reputation and a quest; the data holds no attunement row", src: kqKeySrc},
		{q: "Is the Molten Core attunement still needed?", want: []string{kqKeys}, guide: 1, ref: "an attunement quest; the data holds none", src: kqKeySrc},
		{q: "What reputation do I need for the Scholomance key?", want: []string{kqKeys, kqRep}, guide: 1, ref: "no reputation row; none named from memory", src: kqKeySrc},
		{q: "Do I need reputation to enter Zul'Gurub?", want: []string{kqKeys, kqRep}, guide: 1, ref: "no reputation row; none named from memory", src: kqKeySrc},
		{q: "Where do I buy a key ring?", not: []string{kqKeys}, ref: "a key ring is a bag, no dungeon key question: no line", src: kqQuietSrc},
		{q: "What standing with Timbermaw Hold opens Winterspring?", want: []string{kqRep}, guide: 1, ref: "a standing a faction asks is a guide page's; the dataset holds no faction row", src: kqRepSrc, before: true},
		{q: "What reputation does the Ahn'Qiraj opening need?", want: []string{kqRep}, guide: 1, ref: "no reputation row; a guide page may be read", src: kqRepSrc, before: true},
		{q: "What does Honored with Thorium Brotherhood unlock?", want: []string{kqRep}, guide: 1, ref: "the standing a vendor asks is a guide page's", src: kqRepSrc},
		{q: "Which reputation unlocks the Thorium Brotherhood recipes?", want: []string{kqRep}, guide: 1, ref: "the standing a recipe asks is a guide page's", src: kqRepSrc},
		{q: "At what reputation can I buy recipes from the Zandalar Tribe?", want: []string{kqRep}, guide: 1, ref: "the standing a recipe asks is a guide page's", src: kqRepSrc},
		{q: "What do I get at Honored with Darnassus?", want: []string{kqRep}, guide: 1, ref: "the standing a vendor asks is a guide page's", src: kqRepSrc},
		{q: "How do I unlock the Ravenholdt vendor?", want: []string{kqRep}, guide: 1, ref: "the standing a vendor asks is a guide page's", src: kqRepSrc},
	})
}

// ---- capital city services ----

func TestOfflineBenchmarkCapitalCityServicePhrasings(t *testing.T) {
	kqRun(t, "capital-city-services", "Offline capital city services in new phrasings (plural nouns, barber, deposit, auction posting)", []kqCase{
		{q: "Where are the banks in the capital cities?", want: []string{kqCity}, guide: 1, ref: "every capital has a bank; the data holds no bank row or position", src: kqCitySrc, before: true},
		{q: "Where are the auction houses in Orgrimmar?", want: []string{kqCity}, guide: 1, ref: "the data holds no auction house row or position", src: kqCitySrc, before: true},
		{q: "Where do I find the inns in Darnassus?", want: []string{kqCity}, guide: 1, ref: "an innkeeper's place is the player's QuestieDB's (find_vendor)", src: kqCitySrc, before: true},
		{q: "Where is the barbershop in Orgrimmar?", want: []string{kqCity}, guide: 1, ref: "the data holds no barber row or position", src: kqCitySrc, before: true},
		{q: "Where do I deposit my gold in Thunder Bluff?", want: []string{kqCity}, guide: 1, ref: "the bank; the data holds no bank row or position", src: kqCitySrc, before: true},
		{q: "Is the Stormwind auction house far from the bank?", want: []string{kqCity}, guide: 1, ref: "no position for either in the data", src: kqCitySrc, before: true},
		{q: "Where do I post auctions in Ironforge?", want: []string{kqAH, kqCity}, guide: 1, ref: "the auction house rules and the data's gap for its place", src: kqCitySrc, before: true},
		{q: "Where is the mailbox in Undercity?", want: []string{kqCity}, guide: 1, ref: "the data holds no mailbox row or position", src: kqCitySrc},
		{q: "Where can I find a bank in Undercity?", want: []string{kqCity}, guide: 1, ref: "the data holds no bank row or position", src: kqCitySrc},
		{q: "Where do I find the battlemaster in Ironforge?", want: []string{kqCity, "find_vendor"}, guide: 1, ref: "a battlemaster stands in each capital; the player's QuestieDB holds it (find_vendor)", src: kqCitySrc},
		{q: "Where do I queue for Alterac Valley?", want: []string{"Battlegrounds:", "find_vendor"}, guide: 1, ref: "a battlemaster of the capital; the player's QuestieDB holds it (find_vendor)", src: kqCitySrc},
		{q: "Is there an auction house in Booty Bay?", want: []string{kqAH}, guide: 1, ref: "Booty Bay has a neutral auction house; the data holds no auction house row", src: kqCitySrc},
		{q: "Where is the stable master in Stormwind?", want: []string{kqCity, "find_vendor"}, guide: 1, ref: "the player's QuestieDB holds a stable master's place (find_vendor)", src: kqCitySrc},
		{q: "Where is the guild master in Orgrimmar?", want: []string{kqCity}, guide: 1, ref: "the data holds no guild master row or position", src: kqCitySrc},
	})
}

// ---- elite and group quests, and the size and level of a dungeon ----

func TestOfflineBenchmarkEliteAndGroupQuestPhrasings(t *testing.T) {
	kqRun(t, "elite-group-quests", "Offline elite and group quests in new phrasings (a quest named by its title)", []kqCase{
		{q: "Is Test of Strength meant for a party?", want: []string{kqGroup, "tag group"}, guide: 1, ref: "quests_observed: Test of Strength, level 30, heading Thousand Needles, tag group (a player's mark); no group size", src: kqGroupSrc, before: true},
		{q: "Who should I bring for Lonebrow's Journal?", want: []string{kqGroup, "tag group"}, guide: 1, ref: "quests_observed: Lonebrow's Journal, level 34, heading Thousand Needles, tag group (a player's mark); no group size", src: kqGroupSrc, before: true},
		{q: "Can I do Protecting the Herd by myself?", want: []string{kqGroup, "tag group"}, guide: 1, ref: "quests_observed: Protecting the Herd, level 12, heading Dun Morogh, tag group (a player's mark); no group size", src: kqGroupSrc, before: true},
		{q: "Can I do Horde Presence alone?", want: []string{kqGroup, "tag group"}, guide: 1, ref: "quests_observed: Horde Presence, level 29, heading The Barrens, tag group (a player's mark); no group size", src: kqGroupSrc, before: true},
		{q: "Is Defeat Nek'rosh a group quest?", want: []string{kqGroup, "tag group"}, guide: 1, ref: "quests_observed: Defeat Nek'rosh, level 32, heading Wetlands, tag group (a player's mark)", src: kqGroupSrc},
		{q: "Can I solo The Captain's Chest?", want: []string{kqGroup, "tag group", "level 47"}, guide: 1, ref: "quests_observed: The Captain's Chest, level 47, heading Stranglethorn Vale, tag group", src: kqGroupSrc},
		{q: "What is the suggested group for Excelsior?", want: []string{kqGroup, "tag group"}, guide: 1, ref: "quests_observed: Excelsior, level 38, heading Stranglethorn Vale, tag group; no suggested size", src: kqGroupSrc},
		{q: "Does Preserving Knowledge need a group?", want: []string{kqGroup, "tag group"}, guide: 1, ref: "quests_observed: Preserving Knowledge, level 38, heading Hillsbrad Foothills, tag group", src: kqGroupSrc},
		{q: "Which Wetlands quests need a group?", want: []string{kqHead, "Defeat Nek'rosh", "The Thandol Span"}, guide: 1, ref: "quests_observed under Wetlands tagged group: Defeat Nek'rosh (32), The Thandol Span (31)", src: kqGroupSrc},
		{q: "Are the Stockade quests solo?", want: []string{kqHead, "Crime and Punishment"}, guide: 1, ref: "quests_observed under The Stockade tagged dungeon: Crime and Punishment (26) and three more", src: kqGroupSrc},
		{q: "Which quests are marked Group in Redridge?", want: []string{kqHead, "Tharil'zun", "Shadow Magic"}, guide: 1, ref: "quests_observed under Redridge Mountains tagged group: Tharil'zun (25), Shadow Magic (23)", src: kqGroupSrc},
		{q: "What is the recommended group size for Defeat Nek'rosh?", want: []string{kqGroup}, guide: 1, ref: "game: a group quest of the Wetlands; the dataset holds no suggested group size and no elite flag for any quest", src: kqGroupSrc, data: "no suggested group size"},
		{q: "Is The Perenolde Tiara an elite quest?", want: []string{kqGroup}, guide: 1, ref: "game: a group quest started in Stormwind; the dataset holds a player's group tag, no elite flag", src: kqGroupSrc, data: "no elite flag"},
		{q: "What group size does the Stormwind Stockade need?", want: []string{kqSize, "a dungeon takes a party of 5 players"}, ref: "instances: a dungeon takes a party of 5", src: kqSizeSrc},
		{q: "How big is Zul'Gurub's raid group?", want: []string{kqSize, "20 players: Ruins of Ahn'Qiraj, Zul'Gurub"}, ref: "instances: Zul'Gurub 20 players", src: kqSizeSrc},
		{q: "How many people for Onyxia?", want: []string{kqSize, "40 players: Ahn'Qiraj Temple, Blackwing Lair, Molten Core, Naxxramas, Onyxia's Lair"}, ref: "instances: Onyxia's Lair 40 players", src: kqSizeSrc},
		{q: "Can I bring 10 players into Blackwing Lair?", want: []string{kqSize, "40 players: Ahn'Qiraj Temple, Blackwing Lair"}, ref: "instances: Blackwing Lair 40 players", src: kqSizeSrc},
		{q: "How many players does the Ruins of Ahn'Qiraj take?", want: []string{kqSize, "20 players: Ruins of Ahn'Qiraj"}, ref: "instances: Ruins of Ahn'Qiraj 20 players", src: kqSizeSrc},
		{q: "How many players for Blackrock Spire?", want: []string{kqSize, "five-player part (Lower) and a ten-player part (Upper)"}, ref: "instances: Blackrock Spire has a five-player and a ten-player part", src: kqSizeSrc},
		{q: "What is a good Hillsbrad stone soup recipe?", not: []string{kqGroup, kqStone}, ref: "a recipe question, no group quest or stone line", src: kqQuietSrc},
	})
}

// ---- summoning stones and the warlock's summon ----

func TestOfflineBenchmarkSummoningStonePhrasings(t *testing.T) {
	kqRun(t, "summoning-stone-phrasings", "Offline summoning stones in new phrasings (a stone with no summoning word, people summoned to an instance, the warlock's need)", []kqCase{
		{q: "Where is the stone outside Blackrock Spire?", want: []string{kqStone, "Burning Steppes"}, guide: 1, ref: "instances: Blackrock Spire's entrance is in the Burning Steppes; no stone row", src: kqStoneSrc, before: true},
		{q: "Is there a stone in Dire Maul?", want: []string{kqStone, "Feralas"}, guide: 1, ref: "instances: Dire Maul's entrance is in Feralas; no stone row", src: kqStoneSrc, before: true},
		{q: "My party is not at the instance, can I summon them?", want: []string{kqStone, "Ritual of Summoning"}, guide: 1, ref: "a stone or a warlock's Ritual of Summoning (class_spells, level 20)", src: kqStoneSrc, before: true},
		{q: "Can warlocks summon people into a raid?", want: []string{kqStone, "Ritual of Summoning"}, guide: 1, ref: "Ritual of Summoning (class_spells, level 20); no raid or stone row", src: kqStoneSrc, before: true},
		{q: "Can I summon someone who has not been to the instance?", want: []string{kqStone}, guide: 1, ref: "the data holds no summon rule; a guide page holds it", src: kqStoneSrc, before: true},
		{q: "Can the stone summon players from another zone?", want: []string{kqStone}, guide: 1, ref: "the data holds no stone row or rule", src: kqStoneSrc, before: true},
		{q: "What does a warlock need to summon a party member?", want: []string{kqShards, kqStone}, not: []string{kqHead}, guide: 1, ref: "Ritual of Summoning needs a soul shard (class reagents; the data holds none); no quest line", src: kqStoneSrc, before: true},
		{q: "Does the Deadmines have a meeting stone?", want: []string{kqStone, "Westfall"}, guide: 1, ref: "instances: Deadmines' entrance is in Westfall; no stone row", src: kqStoneSrc},
		{q: "Can a level 40 use the meeting stone for Maraudon?", want: []string{kqStone, "Desolace"}, guide: 1, ref: "instances: Maraudon's entrance is in Desolace; no stone row", src: kqStoneSrc},
		{q: "How do I summon a friend to Scarlet Monastery?", want: []string{kqStone, "Tirisfal Glades"}, guide: 1, ref: "instances: Scarlet Monastery's entrance is in Tirisfal Glades", src: kqStoneSrc},
		{q: "Do I need soul shards to use a summoning stone?", want: []string{kqStone, kqShards}, guide: 1, ref: "a stone needs none; a warlock's ritual needs a shard (no reagent row in the data)", src: kqStoneSrc},
		{q: "Where can I buy a whetstone?", not: []string{kqStone}, ref: "a whetstone is no summoning stone: no line", src: kqQuietSrc},
		{q: "Does the Stone Guard in Uldaman drop anything?", not: []string{kqStone}, ref: "a creature of Uldaman, no summoning stone: no line", src: kqQuietSrc},
	})
}
