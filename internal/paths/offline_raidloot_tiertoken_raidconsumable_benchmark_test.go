package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/dungeons"
)

// The offline raid boss loot, tier set token, raid attunement, raid consumable and raid size benchmark: what the advisor puts before the model when a player asks what a raid boss drops, which boss drops a tier set
// token and who takes it in, what a raid needs before it can be entered, which consumables and how much resistance a raid or a boss wants, and how many players a raid takes, beside the dataset's rows (instances holds
// a raid's level, entrance and group size; instance_bosses holds a boss's name and order and links none to a creature, so no raid boss has a loot table; item_sets holds a set's member items with no tier number or
// bonus; items holds an item's name, binding and level, in the snapshot no raid token, tier piece or protection potion; the dataset holds no token exchange, no attunement or key link, no list of the consumables a raid
// expects and no boss resistance) and the game's rules and the Forever guides they come from (the raid, tier set and consumable pages; no browser was used). The dataset holds none of those rules, so a question it
// cannot answer must carry the line that says so, and let the model read a guide page; a value the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, a wrong line
// (a tier token's turn-in answered as a quest turn-in) or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rdLootSrc   = "dataset instance_bosses (name, order; creature_id empty on all 372 rows), loot_sources (no raid boss among its creatures); game: the Forever raid guides"
	rdTierSrc   = "dataset item_sets (set id, name, member item; no tier number or bonus), items (a token only as an item row, none in the snapshot), no exchange or turn-in row; game: the Forever raid and tier set guides"
	rdAttSrc    = "dataset instances (level, entrance zone, group size); no key, attunement or reputation link to an instance; game: the Forever raid attunement guides"
	rdConsSrc   = "dataset items (name, level, binding, price; no effect text), recipes; no list of what a raid expects; game: the Forever raid consumable guides"
	rdResistSrc = "dataset items (resistance stat types 51 to 56 with an amount); no boss resistance or immunity; game: the Forever raid resistance guides"
	rdSizeSrc   = "dataset instances (max_players, min_level, max_level, entrance_zone_name); game: the Forever raid pages"
	rdQuietSrc  = "no such question: the line must not be added"

	rdLootMark  = "Boss and raid loot:"
	rdTierMark  = "Tier set tokens:"
	rdKeyMark   = "Dungeon keys and attunements:"
	rdConsMark  = "Raid consumables:"
	rdResMark   = "Resistance gear (items class 4"
	rdBossMark  = "Boss abilities and strategy:"
	rdSetMark   = "Item set bonuses:"
	rdQuestMark = "Quest turn-in:"
)

// rdFacts is every facts line the advisor adds for a question of this benchmark's kinds, for a level 60 character of the class (a warrior when none is named), in the order the ask path adds them.
func rdFacts(q, class string) string {
	ds := instStore()
	c := usabChar("WARRIOR", 60, "Horde")
	if class != "" {
		c.Class = class
	}
	var parts []string
	add := func(f string) {
		if f != "" {
			parts = append(parts, f)
		}
	}
	add(ask.ConsumableFacts(ds, q))
	add(ask.SetFacts(itemsStore(), q))
	add(ask.BossLootFacts(ds, q))
	add(ask.LimitFacts(q))
	add(ask.GroupSizeFacts(ds, q))
	add(ask.WorldBossFacts(ds, q))
	add(ask.ResistanceGearFacts(c, ds, q))
	add(ask.ResistanceTopicFacts(ds, q))
	if cl := ask.Classify(q, ds, &c); cl.Topic == ask.TopicDungeon {
		if p, togo, err := dungeons.Named(c, ds, nil, cl.Subject); err == nil && p != nil {
			add(dungeons.RenderNamed(c, *p, togo))
		}
	}
	return strings.Join(parts, "\n")
}

func rdRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, rdFacts, area, title, cases)
}

const rdNoLoot = "the dataset links no raid boss to a creature, so it holds no raid loot table"

// TestOfflineBenchmarkRaidBossLoot: what a raid boss drops, asked of the boss by name (with or without its raid) or of the raid: the line says the data holds no loot and a guide page may be read.
func TestOfflineBenchmarkRaidBossLoot(t *testing.T) {
	l := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{rdLootMark}, want...), guide: 1, game: game, src: rdLootSrc, data: rdNoLoot, before: before}
	}
	rdRun(t, "raidgear-boss-loot", "Offline raid boss loot", []egCase{
		l("What does Ragnaros drop in Molten Core?", "Ragnaros drops the Eye of Sulfuras pieces, Perdition's Blade and tier 1 gear", true, "Molten Core"),
		l("What does Nefarian drop?", "Nefarian drops the Blackwing Lair tier 2 pieces and Dragon's Claw", true, "Blackwing Lair"),
		l("What does Chromaggus drop?", "Chromaggus drops the Blackwing Lair weapons and the tier 2 shoulder tokens", true, "Blackwing Lair"),
		l("What does Razorgore the Untamed drop?", "Razorgore drops Blackwing Lair gear", true, "Blackwing Lair"),
		l("What does Hakkar drop?", "Hakkar drops Zul'Gurub gear", true),
		l("What does Kel'Thuzad drop?", "Kel'Thuzad drops Naxxramas gear", true, "Naxxramas"),
		l("What does Sapphiron drop?", "Sapphiron drops Naxxramas gear", true, "Naxxramas"),
		l("What does C'Thun drop?", "C'Thun drops Ahn'Qiraj Temple gear", true, "Ahn'Qiraj Temple"),
		l("What loot does Majordomo Executus give?", "Majordomo Executus drops Molten Core gear", false, "Molten Core"),
		l("Which boss gives the Onyxia Scale Cloak?", "Onyxia drops the Onyxia Scale Cloak", true, "Onyxia's Lair"),
		l("Which raid has the best loot?", "the guides rank the raids", true),
		l("Which Molten Core boss drops the best weapon?", "the guides name the boss", false, "Molten Core"),
	})
}

// TestOfflineBenchmarkTierSetTokens: which boss drops a tier set token, who takes it in and what it turns into: the dataset holds a set's members only, no token link and no exchange, so the line says so.
func TestOfflineBenchmarkTierSetTokens(t *testing.T) {
	k := func(q, game string, before bool, not ...string) egCase {
		return egCase{q: q, want: []string{rdTierMark, "name no token, boss, NPC, tier number or piece pairing from memory"}, not: not, guide: 1, game: game, src: rdTierSrc, data: "the dataset holds no token, no token-to-boss link and no exchange or turn-in row", before: before}
	}
	rdRun(t, "raidgear-tier-tokens", "Offline tier set tokens", []egCase{
		k("Which boss drops the Tier 1 tokens?", "tier 1 pieces come from Molten Core bosses", true),
		k("What boss drops Giantstalker tokens?", "a Giantstalker piece comes from a Molten Core boss", true),
		k("Which boss drops the Onyxia tier token?", "Onyxia drops a tier 2 token", true),
		k("Which boss drops the Tier 2 shoulder token?", "a Blackwing Lair boss drops the shoulder token", true),
		k("What are the tier 3 tokens in Naxxramas?", "the Naxxramas bosses drop the tier 3 tokens", true),
		k("Where do I turn in tier set tokens?", "a token is turned in to an NPC the guides name", true, rdQuestMark),
		k("Who do I turn in my Desecrated tokens to?", "a Desecrated token is turned in to an NPC the guides name", true, rdQuestMark),
		k("Which NPC exchanges Qiraji tokens for gear?", "a Qiraji token is traded to an NPC in Ahn'Qiraj", true),
		{q: "What boss drops Cenarion tier pieces in AQ?", want: []string{rdLootMark}, guide: 1, game: "the Ahn'Qiraj bosses drop the Cenarion tokens", src: rdLootSrc, data: rdNoLoot, before: true},
		{q: "Which Naxxramas boss drops the Dreadnaught set?", want: []string{rdLootMark, "Naxxramas (level 60"}, guide: 1, game: "the Naxxramas bosses drop the Dreadnaught tokens", src: rdLootSrc, data: rdNoLoot, before: true},
		{q: "Does Magmadar drop a tier set piece?", want: []string{rdLootMark}, guide: 1, game: "Magmadar drops a tier 1 piece", src: rdLootSrc, data: rdNoLoot, before: true},
		{q: "Where does the Dragonstalker set come from?", want: []string{rdSetMark}, guide: 1, game: "the Dragonstalker set drops in Blackwing Lair", src: rdTierSrc, data: "item_sets holds no source of a set"},
		{q: "Which boss in Blackwing Lair drops the Tier 2 helm?", want: []string{rdSetMark, rdLootMark, "Blackwing Lair (level 60"}, guide: 1, game: "a Blackwing Lair boss drops the tier 2 helm", src: rdTierSrc, data: rdNoLoot},
	})
}

// TestOfflineBenchmarkRaidEntryGates: what gates a raid or its gear: the attunement, the key or the reputation. The dataset holds none of them, so the line says so, with the raid's own level and size.
func TestOfflineBenchmarkRaidEntryGates(t *testing.T) {
	a := func(q, game string, want ...string) egCase {
		return egCase{q: q, want: append([]string{rdKeyMark}, want...), guide: 1, game: game, src: rdAttSrc, data: "the dataset links no key, attunement quest or reputation to an instance"}
	}
	rdRun(t, "raidgear-entry-gates", "Offline raid attunement and entry", []egCase{
		a("What do I need to be attuned for Molten Core?", "the Molten Core attunement chain starts in Blackrock Depths", "Molten Core (level 60; entrance in Searing Gorge; 40 players)"),
		a("How do I get attuned to Blackwing Lair?", "the Blackwing Lair attunement is a quest chain in Upper Blackrock Spire", "Blackwing Lair (level 60; entrance in Burning Steppes; 40 players)"),
		a("What is the Naxxramas attunement?", "Naxxramas needs reputation with the Argent Dawn", "Naxxramas (level 60; entrance in Eastern Plaguelands; 40 players)"),
		a("How do I attune to Onyxia's Lair?", "Onyxia's Lair has an attunement quest chain", "Onyxia's Lair (level 60; entrance in Dustwallow Marsh; 40 players)"),
		a("Do I need to be attuned to loot Onyxia?", "the attunement gates the entry, not the loot", rdLootMark, "Onyxia's Lair (level 60"),
		a("Does Zul'Gurub need attunement?", "Zul'Gurub needs no attunement", "Zul'Gurub (level 60; entrance in Stranglethorn Vale; 20 players)"),
		a("Which raid gear needs attunement?", "attunement gates entry to a raid, not a piece of its gear", rdLootMark),
		a("What reputation do I need to enter Naxxramas?", "Naxxramas wants standing with the Argent Dawn", "Naxxramas (level 60"),
		{q: "How do I get to the Molten Core entrance?", want: []string{"Molten Core (level 60; entrance in Searing Gorge; 40 players)"}, game: "the entrance is in Searing Gorge", src: rdAttSrc},
	})
}

// TestOfflineBenchmarkRaidConsumablesResistance: which consumables a raid or a boss wants and how much resistance it needs. The consumable line gains the raid line; the resistance lines already said the data holds no boss resistance.
func TestOfflineBenchmarkRaidConsumablesResistance(t *testing.T) {
	c := func(q, game string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{rdConsMark, "name no raid consumable, resistance figure or amount from memory"}, want...), guide: 1, game: game, src: rdConsSrc, data: "the dataset holds no effect of a consumable and no list of what a raid expects", before: before}
	}
	r := func(q, game string, want ...string) egCase {
		return egCase{q: q, want: append([]string{rdResMark}, want...), guide: 1, game: game, src: rdResistSrc, data: "the dataset holds no resistance a boss needs or deals"}
	}
	rdRun(t, "raidgear-consumables-resistance", "Offline raid consumables and resistance", []egCase{
		c("What consumables should a raid tank bring?", "a raid tank brings flasks, elixirs and potions the guides name", true),
		c("Which potions do I need for Molten Core?", "Molten Core wants Fire Protection and healing potions", true, "Molten Core (level 60; entrance in Searing Gorge; 40 players)"),
		c("Do I need Greater Fire Protection Potion for Ragnaros?", "a fire protection potion helps against Ragnaros", true),
		c("What consumables do I need for raiding as a priest?", "a priest raider brings mana potions and food", true),
		c("What food do raiders eat?", "raiders eat well fed food the guides name", true),
		c("Which flask do I need for Blackwing Lair?", "a flask the guides name", true, "Blackwing Lair (level 60; entrance in Burning Steppes; 40 players)"),
		c("What flasks should I bring to Naxxramas?", "a flask the guides name", true, "Naxxramas (level 60"),
		c("Which elixirs are recommended for Ahn'Qiraj?", "elixirs the guides name", true),
		r("What fire resistance do I need for Molten Core?", "a fire resistance figure the guides give", "Molten Core (level 60"),
		r("How much frost resistance for Sapphiron?", "a frost resistance figure the guides give", rdBossMark),
		r("How much nature resistance do I need for Ahn'Qiraj?", "a nature resistance figure the guides give"),
		r("What should I use for fire resistance in Molten Core?", "resistance gear and fire protection potions the guides name"),
		r("Do I need Frost resistance for Sapphiron?", "frost resistance gear for Sapphiron", rdBossMark),
	})
}

// TestOfflineBenchmarkRaidSize: how many players a raid takes and what level it needs, from the instances rows.
func TestOfflineBenchmarkRaidSize(t *testing.T) {
	s := func(q, game string, want ...string) egCase {
		return egCase{q: q, want: want, game: game, src: rdSizeSrc}
	}
	rdRun(t, "raidgear-size", "Offline raid size and level", []egCase{
		s("How many players does Molten Core take?", "Molten Core is a 40-player raid", "Molten Core (level 60; entrance in Searing Gorge; 40 players)"),
		s("How many people do I need for Zul'Gurub?", "Zul'Gurub is a 20-player raid", "Zul'Gurub (level 60; entrance in Stranglethorn Vale; 20 players)"),
		s("How big is the Ruins of Ahn'Qiraj raid?", "Ruins of Ahn'Qiraj is a 20-player raid", "Ruins of Ahn'Qiraj (level 60; entrance in Silithus; 20 players)"),
		s("How many players does Ahn'Qiraj Temple take?", "Ahn'Qiraj Temple is a 40-player raid", "Ahn'Qiraj Temple (level 60; entrance in Silithus; 40 players)"),
		s("Is Onyxia 10 man?", "Onyxia's Lair is a 40-player raid", "Onyxia's Lair (level 60; entrance in Dustwallow Marsh; 40 players)"),
		s("What level do I need to raid Naxxramas?", "Naxxramas is a level 60 raid", "Naxxramas (level 60"),
		s("Which raids are 20 man?", "Zul'Gurub and Ruins of Ahn'Qiraj take 20 players", "20 players: Ruins of Ahn'Qiraj, Zul'Gurub"),
		s("How many raid groups does Molten Core need?", "a 40-player raid is eight groups of five", "eight groups of 5", "Molten Core (level 60"),
	})
}

// TestOfflineBenchmarkRaidControls: a question that is none of these must not get their lines.
func TestOfflineBenchmarkRaidControls(t *testing.T) {
	no := func(q, game string, not ...string) egCase {
		return egCase{q: q, not: not, game: game, src: rdQuietSrc}
	}
	rdRun(t, "raidgear-controls", "Offline raid lines: no line for other questions", []egCase{
		no("Where can I buy Refreshing Spring Water?", "a vendor question, no raid consumable line", rdConsMark),
		no("How much does Flask of Supreme Power cost at a vendor?", "a price question, no raid consumable line", rdConsMark),
		no("What is the best food for my hunter's pet?", "a pet food question", rdConsMark),
		no("What tier is Improved Charge in the talent tree?", "a talent tier, no tier set token line", rdTierMark),
		no("How do I turn in a quest?", "a quest turn-in, no tier set token line", rdTierMark),
		{q: "Who turns in the Head of Onyxia?", want: []string{"World buffs:"}, not: []string{rdTierMark}, guide: 1, game: "the Head of Onyxia starts a world buff: the world buff line", src: rdQuietSrc},
		no("What does a Defias Pillager drop?", "a dungeon creature, no tier token line", rdTierMark),
		no("How many players does Blackrock Spire take?", "a dungeon, no raid loot line", rdLootMark),
	})
}
