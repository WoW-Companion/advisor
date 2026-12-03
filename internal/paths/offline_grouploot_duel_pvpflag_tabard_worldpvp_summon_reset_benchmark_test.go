package paths_test

import (
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline group loot, duel, PvP flag, tabard, world PvP, summoning and instance reset benchmark: what the advisor puts in front of the model when a player asks how a loot mode (group loot, need before
// greed, master loot, round robin, free for all) or the loot threshold works, how to duel and what a duel costs, how the PvP flag and a sanctuary work, what a tabard does, what the objectives of world PvP are,
// how to summon the party to a dungeon, or when an instance resets and how many a character may enter in an hour, beside the dataset (an item row's binding, slot and class mask; a dungeon's entrance zone,
// level range and group size; a class spell's level) and the guides (the Forever guides the earlier benchmarks cite: no page was read for this run), with no network. The dataset holds none of the game's rules
// for these: no loot method or threshold, no duel, no PvP flag or sanctuary, no world PvP objective, no summoning stone, no lockout or reset period. A question about one of those gets the line that says so,
// no figure from memory, and a guide page the model may read (ask.GuideLookup); a question that links an item by [name], or names a dungeon, gets what its row holds. A game value the dataset lacks is
// marked "(data)". A row marked "before" gave the model no line, a wrong one, or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	gpLootSrc   = "dataset items.bonding and allowable_class_mask (an item's own binding and class use); no loot method, loot threshold, roll timer or trade rule; guides: the loot modes and the threshold are guide values"
	gpDuelSrc   = "dataset has no duel row (no spell, item or quest starts a duel; no rule on range, flag, cost or reward); guides: how a duel is started and what it costs are guide values"
	gpFlagSrc   = "dataset ui_maps (name, type, parent) and areas (name, parent): no PvP flag, flag timer, sanctuary, PvP zone or server type; guides: the flag rules and the safe towns are guide values"
	gpWorldSrc  = "dataset has no world PvP objective, tower, capture or buff row (ui_maps and areas name a zone and no PvP rule); guides: what each objective is and gives is a guide value"
	gpTabardSrc = "dataset items (slot 19 tabard, quality, bonding, sell and buy price, allowable_class_mask: no stats, no armor, no effect) and vendor_sources; no tabard reputation rule; guides: a tabard's reputation and where it is sold are guide values"
	gpSummonSrc = "dataset instances (entrance zone, level range, group size) and class_spells (Ritual of Summoning: name, rank, level only); no summoning stone row or position; guides: how the stone and the ritual work are guide values"
	gpResetSrc  = "dataset instances (group size, level range, entrance zone): no lockout, reset period or entry limit; guides: the reset days, the saved-instance rule and the entries per hour are guide values"
	gpQuietSrc  = "no such question: the duel, PvP flag, world PvP and reset lines must not be added"

	gpLoot   = "Group loot rules:"
	gpDuel   = "Duels:"
	gpFlag   = "PvP flagging and sanctuaries:"
	gpWorld  = "World PvP objectives:"
	gpSummon = "Summoning stones (also called meeting stones):"
	gpReset  = "Raid lockouts and resets:"
	gpShirt  = "Shirts and tabards:"
	gpVanity = "Companion pets and vanity items:"
)

// gpFacts is every facts line the advisor adds for a question of these kinds, in the order the ask path adds them: the limit lines, the item lines, the loot roll of a linked item and the summoning stone.
func gpFacts(q, class string, level int, dir string) string {
	ds := swStore(dir)
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: class, Level: &level}
	return swFacts(q, class, level, dir) + "\n" + ask.LootRollFacts(c, ds, q) + "\n" + ask.SummonStoneFacts(ds, q)
}

func gpRun(t *testing.T, area, title string, cases []swCase) {
	t.Helper()
	swRunWith(t, area, title, cases, gpFacts)
}

// TestOfflineBenchmarkGroupLootModes: the loot modes, the threshold and the roll.
func TestOfflineBenchmarkGroupLootModes(t *testing.T) {
	gpRun(t, "group-loot-modes", "Offline group loot modes, threshold and rolls", []swCase{
		{q: "What is the difference between group loot and master loot?", want: []string{gpLoot, "master looter"}, guide: 1, data: "the dataset holds no loot method", game: "master loot: the leader assigns a drop at or above the threshold; group loot: the party rolls for it", src: gpLootSrc},
		{q: "How does round robin loot work?", want: []string{gpLoot, "round robin"}, guide: 1, data: "the dataset holds no loot method", game: "round robin: drops go to the members in turn", src: gpLootSrc},
		{q: "Who gets the loot with free for all?", want: []string{gpLoot, "free for all"}, guide: 1, data: "the dataset holds no loot method", game: "free for all: any member may loot a drop first", src: gpLootSrc},
		{q: "How do I set the loot threshold in a party?", want: []string{gpLoot, "no loot threshold"}, guide: 1, data: "the dataset holds no loot threshold", game: "the leader sets the quality from which a drop is rolled for or assigned", src: gpLootSrc},
		{q: "What loot quality triggers a roll?", want: []string{gpLoot, "no loot threshold"}, guide: 1, data: "the dataset holds no loot threshold", game: "the threshold is a guide value", src: gpLootSrc, before: true},
		{q: "How long do I have to roll on an item?", want: []string{gpLoot, "roll timer"}, guide: 1, data: "the dataset holds no roll timer", game: "a roll has a timer; its length is a guide value", src: gpLootSrc},
		{q: "Who can change the loot method in a raid?", want: []string{gpLoot}, guide: 1, data: "the dataset holds no loot method", game: "the party or raid leader sets it", src: gpLootSrc},
		{q: "What happens to loot nobody wants?", want: []string{gpLoot, "nobody rolls for"}, guide: 1, data: "the dataset holds no rule on a drop nobody rolls for", game: "an unrolled drop is left for the group to loot or goes to the leader or round robin holder: a guide value", src: gpLootSrc, before: true},
		{q: "What is ninja looting and how do I avoid it?", want: []string{gpLoot}, guide: 1, data: "the dataset holds no loot method", game: "taking a drop without a roll or against the group's rule; a loot mode or a master looter avoids it", src: gpLootSrc, before: true},
		{q: "Should I greed on cloth as a warrior?", want: []string{gpLoot}, guide: 1, data: "the dataset holds no roll rule by armor type", game: "a class that cannot use an item may roll Greed or pass", src: gpLootSrc},
		{q: "Can I need on a bind on equip item I will sell?", want: []string{gpLoot}, guide: 1, data: "the dataset holds no roll rule", game: "Need is meant for an item the player will use; the rule is a guide value", src: gpLootSrc},
		{q: "Should I need or greed on [Robe of Power]?", dir: "usability_snapshot", class: "MAGE", level: 50, want: []string{"Robe of Power: Need (Bind on Pickup)"}, guide: 1, game: "item Robe of Power binds on pickup and a mage can use it", src: gpLootSrc},
	})
}

// TestOfflineBenchmarkDuel: how to duel and what a duel costs or gives.
func TestOfflineBenchmarkDuel(t *testing.T) {
	gpRun(t, "duel", "Offline duels", []swCase{
		{q: "How do I duel another player?", want: []string{gpDuel, "no way to challenge a player"}, guide: 1, data: "the dataset holds no duel rule", game: "a duel is asked from the target player's menu or by a slash command: a guide value", src: gpDuelSrc, before: true},
		{q: "Do I lose anything if I lose a duel?", want: []string{gpDuel, "durability"}, guide: 1, data: "the dataset holds no duel rule", game: "a lost duel costs no death and no gear durability: a guide value", src: gpDuelSrc, before: true},
		{q: "Can I duel in a city?", want: []string{gpDuel, "in a city"}, guide: 1, data: "the dataset holds no duel rule", game: "where a duel may be fought is a guide value", src: gpDuelSrc, before: true},
		{q: "Does a duel give honor?", want: []string{gpDuel, "no honorable kill", "Honor and PvP ranks:"}, guide: 1, data: "the dataset holds no honor or duel rule", game: "a duel gives no honor", src: gpDuelSrc, before: true},
		{q: "Can I duel a player from the other faction?", want: []string{gpDuel, "the same or the other faction"}, guide: 1, data: "the dataset holds no duel rule", game: "who may duel whom is a guide value", src: gpDuelSrc, before: true},
		{q: "How far away can I duel?", want: []string{gpDuel, "range or boundary"}, guide: 1, data: "the dataset holds no duel rule", game: "a duel has a range and a boundary: a guide value", src: gpDuelSrc, before: true},
		{q: "What happens to my pets and cooldowns in a duel?", class: "HUNTER", want: []string{gpDuel, "pets, buffs, cooldowns"}, guide: 1, data: "the dataset holds no duel rule", game: "what a duel does to a pet and a cooldown is a guide value", src: gpDuelSrc, before: true},
	})
}

// TestOfflineBenchmarkPvPFlag: the PvP flag, sanctuaries and PvP zones.
func TestOfflineBenchmarkPvPFlag(t *testing.T) {
	gpRun(t, "pvp-flag", "Offline PvP flagging and sanctuaries", []swCase{
		{q: "How do I flag myself for PvP?", want: []string{gpFlag, "no PvP flag"}, guide: 1, data: "the dataset holds no PvP flag", game: "a player is flagged by attacking or helping a flagged player, or by a toggle in a faction's own land: a guide value", src: gpFlagSrc, before: true},
		{q: "How long does my PvP flag last after combat?", want: []string{gpFlag, "no flag timer"}, guide: 1, data: "the dataset holds no flag timer", game: "the flag drops after a timer from the last PvP action: a guide value", src: gpFlagSrc, before: true},
		{q: "Will I be flagged for PvP if I help a flagged friend?", want: []string{gpFlag, "helping or attacking a flagged player"}, guide: 1, data: "the dataset holds no flag rule", game: "helping a flagged player flags the helper: a guide value", src: gpFlagSrc, before: true},
		{q: "Can I attack players in a sanctuary?", want: []string{gpFlag, "no sanctuary"}, guide: 1, data: "the dataset holds no sanctuary", game: "a sanctuary bars combat between players: a guide value", src: gpFlagSrc, before: true},
		{q: "Which towns are safe from PvP?", want: []string{gpFlag, "safe town"}, guide: 1, data: "the dataset holds no safe town list", game: "the safe towns are a guide value", src: gpFlagSrc, before: true},
		{q: "Can I be attacked in Booty Bay?", want: []string{gpFlag, "no sanctuary"}, guide: 1, data: "the dataset holds no safe town list", game: "whether a town bars combat is a guide value", src: gpFlagSrc, before: true},
		{q: "Which zones are PvP zones?", want: []string{gpFlag, "no PvP, contested or free-for-all flag on a zone"}, guide: 1, data: "the dataset holds no PvP zone flag", game: "the PvP zones are a guide value", src: gpFlagSrc, before: true},
		{q: "Are there PvP servers and PvE servers?", want: []string{gpFlag, "no server type"}, guide: 1, data: "the dataset holds no server type", game: "realms are normal, PvP or roleplaying: a guide value", src: gpFlagSrc, before: true},
		{q: "Is Gadgetzan a neutral town?", want: []string{"Zone territory:"}, guide: 1, data: "the dataset holds no town faction", game: "a neutral town is a guide value", src: gpFlagSrc},
	})
}

// TestOfflineBenchmarkWorldPvP: the objectives fought over in the open world.
func TestOfflineBenchmarkWorldPvP(t *testing.T) {
	gpRun(t, "world-pvp", "Offline world PvP objectives", []swCase{
		{q: "What is the world PvP objective in Silithus?", want: []string{gpWorld, "no world PvP objective"}, guide: 1, data: "the dataset holds no world PvP row", game: "the objective of a zone is a guide value", src: gpWorldSrc, before: true},
		{q: "How do I capture the Eastern Plaguelands towers?", want: []string{gpWorld, "capture"}, guide: 1, data: "the dataset holds no tower or capture rule", game: "a tower is taken by standing at it: a guide value", src: gpWorldSrc, before: true},
		{q: "What do I get for holding the Eastern Plaguelands towers?", want: []string{gpWorld, "reward for holding one"}, guide: 1, data: "the dataset holds no tower reward", game: "holding a tower gives a buff to its side: a guide value", src: gpWorldSrc, before: true},
		{q: "What is Halaa?", want: []string{gpWorld}, guide: 1, data: "the dataset holds no world PvP row", game: "Halaa is a world PvP village in Nagrand: a guide value", src: gpWorldSrc, before: true},
		{q: "What are the Zangarmarsh towers for?", want: []string{gpWorld}, guide: 1, data: "the dataset holds no tower row", game: "the towers are a world PvP objective: a guide value", src: gpWorldSrc, before: true},
		{q: "Is there world PvP in Stranglethorn Vale?", want: []string{gpWorld, "as one fought over"}, guide: 1, data: "the dataset holds no world PvP row", game: "which zones have world PvP is a guide value", src: gpWorldSrc, before: true},
		{q: "How do I get the Silithus PvP buff?", want: []string{gpWorld, "buff"}, guide: 1, data: "the dataset holds no buff row", game: "the buff of holding Silithus is a guide value", src: gpWorldSrc, before: true},
		{q: "Is Tarren Mill versus Southshore a world PvP fight?", want: []string{gpWorld}, guide: 1, data: "the dataset holds no world PvP row", game: "the two towns fight in the open world: a guide value", src: gpWorldSrc, before: true},
	})
}

// TestOfflineBenchmarkTabard: what a tabard is, who wears it and what it gives.
func TestOfflineBenchmarkTabard(t *testing.T) {
	gpRun(t, "tabard", "Offline tabards", []swCase{
		{q: "Can my mage wear a tabard?", class: "MAGE", want: []string{gpShirt, "any class may wear one"}, guide: 0, game: "items slot 19: a tabard has no class limit", src: gpTabardSrc},
		{q: "Does a tabard replace my chest armor?", want: []string{gpShirt, "never replaces it"}, guide: 0, game: "a tabard has a slot of its own", src: gpTabardSrc},
		{q: "Do tabards give stats?", want: []string{gpShirt, "no stats"}, guide: 0, game: "a tabard carries no stats", src: gpTabardSrc},
		{q: "Does a tabard give reputation in dungeons?", want: []string{gpVanity, "no tabard or toy effect"}, guide: 1, data: "the dataset holds no tabard effect", game: "whether a tabard gives reputation is a guide value", src: gpTabardSrc, before: true},
		{q: "Which tabard do I wear for Ironforge rep?", want: []string{gpShirt}, guide: 1, data: "the dataset holds no tabard effect", game: "a city's tabard and its reputation is a guide value", src: gpTabardSrc, before: true},
		{q: "Where is the Stormwind tabard sold?", want: []string{gpVanity}, guide: 1, data: "the dataset holds no tabard source", game: "the vendor of a tabard is a guide value", src: gpTabardSrc, before: true},
		{q: "Is a Battle Tabard of the Defilers worth it?", want: []string{gpVanity}, guide: 1, data: "the dataset holds no tabard effect", game: "what a battle tabard gives is a guide value", src: gpTabardSrc, before: true},
		{q: "Is [Shen'dorei Tabard] bind on pickup?", dir: "usability_snapshot", want: []string{"Bind on Pickup"}, guide: 0, game: "item row bonding", src: gpTabardSrc},
		{q: "How much is the [Guild Tabard] at a vendor?", dir: "usability_snapshot", want: []string{"Guild Tabard", "1g"}, guide: 0, game: "item row buy price 10000 copper", src: gpTabardSrc},
	})
}

// TestOfflineBenchmarkSummon: how to summon the party to a dungeon.
func TestOfflineBenchmarkSummon(t *testing.T) {
	gpRun(t, "summon", "Offline summoning", []swCase{
		{q: "How do I summon a party member to Blackrock Depths?", dir: "places_snapshot", want: []string{gpSummon, "no summoning stone row", "Searing Gorge"}, guide: 1, game: "the dungeon's entrance zone is Searing Gorge; the stone is a guide value", src: gpSummonSrc},
		{q: "Where is the meeting stone for Stratholme?", dir: "places_snapshot", want: []string{gpSummon, "no stone position"}, guide: 1, data: "the dataset holds no stone row", game: "a stone stands at the entrance of some dungeons: a guide value", src: gpSummonSrc},
		{q: "How does a warlock's Ritual of Summoning work?", class: "WARLOCK", want: []string{"Class reagents, soul shards, totems and rituals:"}, guide: 1, data: "the dataset holds no ritual rule", game: "the ritual needs the warlock and helpers: a guide value", src: gpSummonSrc},
		{q: "How many people does it take to use a summoning stone?", want: []string{gpSummon}, guide: 1, data: "the dataset holds no stone rule", game: "the stone needs the group at it: a guide value", src: gpSummonSrc},
		{q: "Can a warlock summon someone from far away?", class: "WARLOCK", guide: 1, data: "the dataset holds no summon rule", game: "a warlock's ritual summons a groupmate: a guide value", src: gpSummonSrc, before: true},
	})
}

// TestOfflineBenchmarkInstanceReset: when an instance resets and how many a character may enter in an hour.
func TestOfflineBenchmarkInstanceReset(t *testing.T) {
	gpRun(t, "instance-reset", "Offline instance reset and the hourly limit", []swCase{
		{q: "When does the instance reset?", want: []string{gpReset, "no limit on instances entered per hour"}, guide: 1, data: "the dataset holds no reset period", game: "a dungeon resets when its party leaves it; a raid saves on a weekly or multi-day lockout: a guide value", src: gpResetSrc},
		{q: "How many instances can I enter per hour?", want: []string{gpReset, "no limit on instances entered per hour"}, guide: 1, data: "the dataset holds no entry limit", game: "a character may enter a few instances an hour: a guide value", src: gpResetSrc},
		{q: "I did too many dungeons, why does it say I cannot enter?", want: []string{gpReset, "no limit on instances entered per hour"}, guide: 1, data: "the dataset holds no entry limit", game: "the hourly entry limit: a guide value", src: gpResetSrc, before: true},
		{q: "Can I enter a fifth dungeon in an hour?", want: []string{gpReset}, guide: 1, data: "the dataset holds no entry limit", game: "the hourly entry limit: a guide value", src: gpResetSrc, before: true},
		{q: "What is the dungeon entry limit per hour?", want: []string{gpReset}, guide: 1, data: "the dataset holds no entry limit", game: "the hourly entry limit: a guide value", src: gpResetSrc, before: true},
		{q: "How do I reset instances manually?", want: []string{gpReset}, guide: 1, data: "the dataset holds no reset rule", game: "the leader resets a dungeon from the portrait menu once it is empty: a guide value", src: gpResetSrc},
		{q: "When does Molten Core reset?", want: []string{gpReset, "reset day or period"}, guide: 1, data: "the dataset holds no reset period", game: "the raid's lockout is a guide value", src: gpResetSrc},
		{q: "What happens to my raid lockout if I leave the group?", want: []string{gpReset}, guide: 1, data: "the dataset holds no lockout rule", game: "a saved raid stays with the character: a guide value", src: gpResetSrc},
	})
}

// TestOfflineBenchmarkPvPGroupQuiet: questions that share a word with these lines do not get them.
func TestOfflineBenchmarkPvPGroupQuiet(t *testing.T) {
	heads := []string{gpDuel, gpFlag, gpWorld}
	gpRun(t, "pvp-group-quiet", "Offline duel, PvP flag and world PvP lines: questions they must not answer", []swCase{
		{q: "Should a warrior dual wield?", not: heads, game: "a weapon question", src: gpQuietSrc},
		{q: "How do I capture the flag in Warsong Gulch?", not: []string{gpDuel, gpWorld}, game: "a battleground question", src: gpQuietSrc},
		{q: "Where is the Tower of Ilgalar?", not: heads, game: "a place question", src: gpQuietSrc},
		{q: "How do I reset my talents?", not: []string{gpReset, gpDuel, gpFlag, gpWorld}, game: "a talent question", src: gpQuietSrc},
		{q: "Which flag do I plant on the Sunken Temple quest?", not: heads, game: "a quest question", src: gpQuietSrc},
		{q: "Who gets the loot from a boss?", not: []string{gpDuel, gpFlag, gpWorld}, game: "a loot question", src: gpQuietSrc},
	})
}
