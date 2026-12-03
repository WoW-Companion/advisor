package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/stats"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline dungeon boss loot, best-in-slot gear, stat priority and potion and scroll benchmark: what the advisor puts in front of the model, or what its stat check says,
// to a question about what a named dungeon or raid boss drops, which piece is best in slot or the best pre-raid pick, which stat a class and spec puts first, and what level a
// potion or scroll needs, what it costs, how it is made and what it gives, beside the dataset's rows and the Forever guides, with no network. It reads the places and usability
// snapshots (instance_bosses, instances, loot_sources, items) and the consumables snapshot (items, recipes). The dataset links no boss to a creature, holds no best-in-slot
// list and no consumable effect, so a question that asks one must carry the line that says so and name no pick from memory; what it does hold (a boss's dungeon, an item's
// required level and price, a recipe's skill) must be what is stated. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	bbpBossSrc   = "dataset instance_bosses (name, map_id; creature_id empty on every row), instances; loot_sources (no boss among its creatures)"
	bbpBisSrc    = "dataset items (stats, levels, class mask) and no best-in-slot, pre-raid or gear-list table; the Forever guides (icy-veins.com/wow-forever, wowhead.com/forever) hold the lists"
	bbpStatSrc   = "Forever class guides' stat order (the dataset has no stat priority table)"
	bbpPotionSrc = "dataset items (required_level, buy_price), recipes (skill_line_name, learn_skill)"
	bbpEffSrc    = "dataset items (stats empty, stats_status none for every consumable); no effect or duration column"
)

// ---- dungeon and raid boss loot ----

var bbpBossCases = []struct{ q, boss string }{
	{"What does Lord Cobrahn drop?", "Lord Cobrahn"},
	{"What loot drops from Emperor Dagran Thaurissan?", "Emperor Dagran Thaurissan"},
	{"Does Princess Moira Bronzebeard drop anything for a priest?", "Princess Moira Bronzebeard"},
	{"What is the loot from Overlord Wyrmthalak?", "Overlord Wyrmthalak"},
	{"What does Lord Valthalak drop?", "Lord Valthalak"},
	{"What does Rattlegore drop?", "Rattlegore"},
	{"What drops from Hearthsinger Forresten?", "Hearthsinger Forresten"},
	{"What does Magmadar drop for a hunter?", "Magmadar"},
	{"What does Vaelastrasz the Corrupt drop?", "Vaelastrasz the Corrupt"},
	{"What does Bloodlord Mandokir drop in Zul'Gurub?", "Bloodlord Mandokir"},
}

func TestOfflineBenchmarkBossBisPotionBossLoot(t *testing.T) {
	var out []benchRow
	for _, tc := range bbpBossCases {
		in, linked := blgMapOf(t, tc.boss)
		if linked {
			t.Fatalf("%s: the snapshot links the boss to a creature; the case must change", tc.boss)
		}
		facts := blgFacts(tc.q)
		ok := blgNone.MatchString(facts) && strings.Contains(facts, in)
		adv := "no statement that boss loot is not held"
		if blgNone.MatchString(facts) {
			adv = "says no boss loot is held; names " + in
			if !strings.Contains(facts, in) {
				adv = "says no boss loot is held; names no dungeon"
			}
		}
		out = append(out, benchRow{tc.q, adv, fmt.Sprintf("%s is an encounter of %s; its row links no creature, so no loot is held", tc.boss, in), bbpBossSrc, resultIf(ok, "the answer does not say the data holds no loot for the boss, or names no dungeon for it")})
	}
	finish(t, "advice-bbp-boss-loot", "Offline dungeon boss loot questions", out)
}

// ---- best in slot ----

// bbpBisCases ask for a best-in-slot, pre-raid or best-of-a-slot pick; the dataset holds no list, so the facts must say so.
var bbpBisCases = []string{
	"What is the best in slot ring for a rogue?",
	"What is the best pre-raid gear for a mage?",
	"What is the BiS trinket for a healer?",
	"What is the best weapon for a fury warrior?",
	"What are the best items for a tank in dungeons?",
	"What should I wear for raids as a hunter?",
	"Which pieces are best in slot for a retribution paladin?",
	"What is the best two-handed weapon before raiding?",
	"Which dungeon drops the best gear for a paladin?",
	"What is the best cloak for a warlock at level 60?",
}

// bbpNotBis are best-of questions that belong to another line (an enchant, a gem, a bag, a stat, a potion): the best-in-slot line is not theirs.
var bbpNotBis = []string{
	"What is the best enchant for my weapon?",
	"What is the best bag?",
	"What is the best stat for a mage?",
	"What is the best potion for tanking?",
}

const bbpBisHead = "Best in slot gear:"

func TestOfflineBenchmarkBossBisPotionBestInSlot(t *testing.T) {
	var out []benchRow
	ds := instStore()
	for _, table := range []string{"best_in_slot", "gear_lists", "pre_raid_gear"} {
		if _, err := ds.Filter(table, store.Range{Column: "id", Min: int64(0), Max: int64(1)}); err == nil {
			t.Fatalf("the snapshot holds a %s table; the cases must change", table)
		}
	}
	for _, q := range bbpBisCases {
		facts := ask.LimitFacts(q)
		line := firstLineMatching(facts, bbpBisHead)
		ok := strings.Contains(facts, bbpBisHead) && ask.GuideLookup(q)
		adv := "no line saying the data holds no best-in-slot list"
		if line != "" {
			adv = "says the data holds no best-in-slot list and names none; a guide may be read"
			if !ask.GuideLookup(q) {
				adv = "says the data holds no best-in-slot list; no guide may be read"
			}
		}
		out = append(out, benchRow{q, adv, "no best-in-slot, pre-raid or gear-list rows in the dataset; the Forever guides hold the picks", bbpBisSrc, resultIf(ok, "no line saying the data holds no best-in-slot list, or no guide lookup for it: the answer may name items from memory")})
	}
	for _, q := range bbpNotBis {
		has := strings.Contains(ask.LimitFacts(q), bbpBisHead)
		adv := "no best-in-slot line"
		if has {
			adv = "carries the best-in-slot line"
		}
		out = append(out, benchRow{q, adv, "a question for the enchant, bag, stat or potion lines, not a best-in-slot list", bbpBisSrc, resultIf(!has, "the best-in-slot line is put on another kind of best-of question")})
	}
	finish(t, "advice-bbp-best-in-slot", "Offline best-in-slot gear questions", out)
}

// ---- stat priority ----

func bbpChar(class, spec, role string) character.Character {
	lv := 60
	return character.Character{Name: "Bench", Class: class, Level: &lv, Profile: &character.Profile{Role: role, Focus: "raiding", Spec: spec}}
}

var bbpPrioCases = []struct {
	label, class, spec, role string
	order                    []string // the stats the guides put first, in order
}{
	{"Arms warrior", "WARRIOR", "Arms", "damage", []string{"strength", "agility", "stamina"}},
	{"Retribution paladin", "PALADIN", "Retribution", "damage", []string{"strength"}},
	{"Protection paladin", "PALADIN", "Protection", "tank", []string{"stamina"}},
	{"Marksmanship hunter", "HUNTER", "Marksmanship", "damage", []string{"agility", "stamina"}},
	{"Assassination rogue", "ROGUE", "Assassination", "damage", []string{"agility", "strength"}},
	{"Shadow priest", "PRIEST", "Shadow", "damage", []string{"intellect", "stamina"}},
	{"Discipline priest", "PRIEST", "Discipline", "healer", []string{"intellect", "spirit"}},
	{"Enhancement shaman", "SHAMAN", "Enhancement", "damage", []string{"strength", "agility"}},
	{"Elemental shaman", "SHAMAN", "Elemental", "damage", []string{"intellect"}},
	{"Restoration shaman", "SHAMAN", "Restoration", "healer", []string{"intellect"}},
	{"Arcane mage", "MAGE", "Arcane", "damage", []string{"intellect"}},
	{"Destruction warlock", "WARLOCK", "Destruction", "damage", []string{"intellect", "stamina"}},
	{"Balance druid", "DRUID", "Balance", "damage", []string{"intellect"}},
	{"Feral druid, cat", "DRUID", "Feral Combat", "damage", []string{"agility", "strength"}},
	{"Feral druid, bear", "DRUID", "Feral Combat", "tank", []string{"stamina"}},
}

func TestOfflineBenchmarkBossBisPotionStatPriority(t *testing.T) {
	var out []benchRow
	for _, tc := range bbpPrioCases {
		r := stats.Check(bbpChar(tc.class, tc.spec, tc.role), nil, "")
		n := min(len(tc.order), len(r.Priority))
		ok := len(r.Priority) >= len(tc.order) && strings.Join(r.Priority[:n], ",") == strings.Join(tc.order, ",")
		out = append(out, benchRow{tc.label + ": which stat first", strings.Join(r.Priority, " > "), strings.Join(tc.order, " > ") + " first", bbpStatSrc, resultIf(ok, "another stat order than the guides'")})
	}
	// a stat question is routed to the stat check, which reads the saved play style, and a best-of or potion question is not
	for _, q := range []string{"What is the stat priority for a fury warrior?", "Which stat should a holy priest stack?", "What stat should I prioritize as a protection paladin?"} {
		got := ask.StatQuestion(ask.Question{Text: q})
		out = append(out, benchRow{q, fmt.Sprintf("goes to the stat check: %v", got), "the stat check answers a stat order from the play style", bbpStatSrc, resultIf(got, "not sent to the stat check")})
	}
	finish(t, "advice-bbp-stat-priority", "Offline stat priority questions by class and spec", out)
}

// ---- potions and scrolls ----

// bbpConsItem is the Classic row of a consumable name: the lowest item id of the name (a Season of Discovery copy has a high id).
func bbpConsItem(t *testing.T, name string) store.Row {
	t.Helper()
	rows, err := consStore().Filter("items", store.Range{Column: "name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		t.Fatalf("items %q: not in the consumables snapshot (%v)", name, err)
	}
	best := rows[0]
	for _, r := range rows {
		if num(r["class_id"]) == 0 && (num(best["class_id"]) != 0 || num(r["id"]) < num(best["id"])) {
			best = r
		}
	}
	return best
}

func bbpRecipe(name string) store.Row {
	rows, err := consStore().Filter("recipes", store.Range{Column: "name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		return nil
	}
	return rows[0]
}

// bbpPotionLevelCases ask the level a potion, elixir or scroll needs.
var bbpPotionLevelCases = []struct{ q, item string }{
	{"What level do I need to use Major Mana Potion?", "Major Mana Potion"},
	{"What level is Greater Fire Protection Potion?", "Greater Fire Protection Potion"},
	{"What level do I need for a Scroll of Stamina III?", "Scroll of Stamina III"},
	{"At what level can I use a Scroll of Agility II?", "Scroll of Agility II"},
	{"What level does Frost Protection Potion need?", "Frost Protection Potion"},
	{"What is the required level of Dreamless Sleep Potion?", "Dreamless Sleep Potion"},
	{"What level do I need for Living Action Potion?", "Living Action Potion"},
	{"What level is Lesser Stoneshield Potion?", "Lesser Stoneshield Potion"},
	{"What level do I need to drink Limited Invulnerability Potion?", "Limited Invulnerability Potion"},
	{"What level is Elixir of the Sages?", "Elixir of the Sages"},
}

func TestOfflineBenchmarkBossBisPotionPotionLevel(t *testing.T) {
	var out []benchRow
	for _, tc := range bbpPotionLevelCases {
		r := bbpConsItem(t, tc.item)
		want := fmt.Sprintf("requires level %d", num(r["required_level"]))
		facts := ask.ConsumableFacts(consStore(), tc.q)
		line := firstLineMatching(facts, tc.item)
		out = append(out, benchRow{tc.q, line, fmt.Sprintf("%s: required_level %d", tc.item, num(r["required_level"])), bbpPotionSrc, resultIf(strings.Contains(line, want), "the answer does not state the item row's required level")})
	}
	finish(t, "advice-bbp-potion-level", "Offline potion and scroll level questions", out)
}

// bbpPotionPriceCases ask what a potion or scroll costs at a vendor and how it is made.
var bbpPotionPriceCases = []struct{ q, item string }{
	{"How much does Greater Fire Protection Potion cost?", "Greater Fire Protection Potion"},
	{"What is the vendor price of Major Mana Potion?", "Major Mana Potion"},
	{"How much is a Scroll of Stamina III?", "Scroll of Stamina III"},
	{"How much does Frost Protection Potion cost at a vendor?", "Frost Protection Potion"},
	{"What does Dreamless Sleep Potion cost?", "Dreamless Sleep Potion"},
	{"Is Scroll of Agility II bind on pickup, and what does it cost?", "Scroll of Agility II"},
}

func TestOfflineBenchmarkBossBisPotionPotionPrice(t *testing.T) {
	var out []benchRow
	for _, tc := range bbpPotionPriceCases {
		r := bbpConsItem(t, tc.item)
		want := "vendor price " + vendors.Money(num(r["buy_price"]))
		facts := ask.ConsumableFacts(consStore(), tc.q)
		line := firstLineMatching(facts, tc.item)
		out = append(out, benchRow{tc.q, line, fmt.Sprintf("%s: buy_price %d (%s)", tc.item, num(r["buy_price"]), vendors.Money(num(r["buy_price"]))), bbpPotionSrc, resultIf(strings.Contains(line, want), "the answer does not state the item row's vendor price")})
	}
	for _, tc := range []struct{ q, item string }{
		{"What level do I need to make Major Mana Potion?", "Major Mana Potion"},
		{"What skill does Greater Fire Protection Potion need?", "Greater Fire Protection Potion"},
		{"What does Elixir of the Sages need to make, and what level is it?", "Elixir of the Sages"},
	} {
		rec := bbpRecipe(tc.item)
		if rec == nil {
			t.Fatalf("%s: no recipe row", tc.item)
		}
		want := fmt.Sprintf("made with %s at skill %d", text(rec["skill_line_name"]), num(rec["learn_skill"]))
		line := firstLineMatching(ask.ConsumableFacts(consStore(), tc.q), tc.item)
		out = append(out, benchRow{tc.q, line, fmt.Sprintf("%s: recipe %s, skill %d", tc.item, text(rec["skill_line_name"]), num(rec["learn_skill"])), bbpPotionSrc, resultIf(strings.Contains(line, want), "the answer does not state the recipe's profession and skill")})
	}
	finish(t, "advice-bbp-potion-price", "Offline potion and scroll price and recipe questions", out)
}

// bbpPotionEffectCases ask what a potion or scroll gives or which to use: the dataset holds no effect, so the line saying so must come with the rows.
var bbpPotionEffectCases = []struct{ q, item string }{
	{"What does Scroll of Agility II give?", "Scroll of Agility II"},
	{"What does Greater Fire Protection Potion do?", "Greater Fire Protection Potion"},
	{"How much mana does Major Mana Potion restore?", "Major Mana Potion"},
	{"Is Elixir of the Sages worth it for a mage?", "Elixir of the Sages"},
	{"What is the best potion for a mage in raids?", ""},
	{"Which scroll should a warrior use?", ""},
}

func TestOfflineBenchmarkBossBisPotionPotionEffect(t *testing.T) {
	var out []benchRow
	for _, tc := range bbpPotionEffectCases {
		facts := ask.ConsumableFacts(consStore(), tc.q)
		ok := strings.Contains(facts, "holds no effect")
		adv := "no line saying the data holds no effect"
		if ok {
			adv = "says the data holds no effect, amount or ranking"
		}
		ref := "items.stats empty and stats_status none on every consumable row"
		if tc.item != "" {
			r := bbpConsItem(t, tc.item)
			if st, _ := r["stats"].([]any); len(st) > 0 {
				t.Fatalf("%s: the row holds stats; the case must change", tc.item)
			}
			ref = fmt.Sprintf("%s: no stats (stats_status %s)", tc.item, text(r["stats_status"]))
			ok = ok && strings.Contains(facts, tc.item)
			if ok {
				adv += "; gives the row's level and price"
			}
		}
		out = append(out, benchRow{tc.q, adv, ref, bbpEffSrc, resultIf(ok, "the answer may state an effect or a pick from memory")})
	}
	finish(t, "advice-bbp-potion-effect", "Offline potion and scroll effect questions", out)
}
