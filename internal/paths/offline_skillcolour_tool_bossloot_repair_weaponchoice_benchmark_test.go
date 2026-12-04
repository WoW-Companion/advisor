package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline crafting skill-up colour, profession tool and reagent, dungeon boss loot, vendor and repair, and weapon type choice recheck: what the advisor puts in front of the model when a player asks
// in words the earlier benchmarks did not use at what skill a recipe stops raising skill, what a profession needs before it can be practised, which rod an enchanter makes next, what a dungeon boss
// holds for a class, where a broken robe is mended and which weapon type a spec should carry, beside the dataset's rows (recipes: learn_skill, yellow_skill, grey_skill; recipe_reagents; items: buy_price;
// vendor_sources; instance_bosses and instances; weapon_skills: class, name, learnable) and the game's own rules the earlier benchmarks cite (the Forever profession, dungeon and class guides, read live: no
// browser was used, so a guide value is checked only as "the advisor states the dataset's value, says what the dataset lacks and offers the guide lookup"). The dataset links no boss to a creature, holds no
// tool requirement of an enchant, no repair or service flag of a vendor and no weapon preference of a spec; a row for such a value is a data finding, marked "(data)". A row marked "before" gave the model
// no line, a wrong line or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	pcbColourSrc = "dataset recipes (learn_skill, yellow_skill, grey_skill: orange from the learn skill, yellow, green halfway to grey, grey); game: Forever profession guides, the skill-up colours"
	pcbToolSrc   = "dataset items (Mining Pick, Skinning Knife, Fishing Pole, Blacksmith Hammer, Arclight Spanner, the Runed rods: buy_price), vendor_sources, recipes (learn_skill), recipe_reagents; game: Forever profession guides"
	pcbRodSrc    = "dataset recipes (Runed Copper, Silver, Golden, Truesilver and Arcanite Rod: learn_skill), recipe_reagents; the dataset holds no enchant-to-rod requirement; game: Forever enchanting guide"
	pcbBossSrc   = "dataset instance_bosses (name, map_id; creature_id empty on every row), instances (name); game: Forever dungeon guides list each boss's notable drops by class"
	pcbRepairSrc = "dataset: no repair flag or repair vendor row (npcs hold a name and a zone); game: Warcraft Wiki, Repair; the Forever town guides name each town's armorer"
	pcbWeaponSrc = "dataset weapon_skills (class_name, skill_name, learnable); the dataset holds no spec weapon preference; game: Forever class guides"

	pcbBossHead   = "Boss and raid loot:"
	pcbRepairLine = "Repair and durability:"
	pcbChoiceLine = "Weapon choice by class and spec:"
	pcbLadderLine = "Better rods are Enchanting recipes too:"
)

var (
	pcbOnce  sync.Once
	pcbCache store.DataStore
)

// pcbStore is the tradeskills snapshot (every recipe with its colour skills and reagents), the places snapshot (instances and their bosses) and the usability snapshot (weapon skills), read once.
func pcbStore() store.DataStore {
	pcbOnce.Do(func() {
		var srcs ptxMix
		for _, d := range []string{"tradeskills_snapshot", "places_snapshot", "usability_snapshot", "advice_snapshot", "world_snapshot"} {
			srcs = append(srcs, store.DirSource("../../testdata/"+d))
		}
		pcbCache = store.New(srcs)
	})
	return pcbCache
}

// pcbRecipe is the recipe row named, of the profession given when two professions hold the name.
func pcbRecipe(t *testing.T, name string) store.Row {
	t.Helper()
	rows, err := pcbStore().Filter("recipes", store.Range{Column: "name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		t.Fatalf("recipe %q: not in the snapshot (%v)", name, err)
	}
	return rows[0]
}

// pcbBands is the colour bands the recipe row gives, as the game's rule reads them: orange from the learn skill, yellow, green halfway between yellow and grey, grey.
func pcbBands(r store.Row) (learn, yellow, green, grey int64) {
	learn, yellow, grey = num(r["learn_skill"]), num(r["yellow_skill"]), num(r["grey_skill"])
	return learn, yellow, (yellow + grey) / 2, grey
}

// pcbColourAt is the colour of the recipe at a skill by the game's rule.
func pcbColourAt(r store.Row, skill int64) string {
	_, yellow, green, grey := pcbBands(r)
	switch {
	case skill >= grey:
		return "grey (no skill-up)"
	case skill >= green:
		return "green"
	case skill >= yellow:
		return "yellow"
	}
	return "orange"
}

// pcbPlayer is the character of the side and class a question is put by, at level 40.
func pcbPlayer(side, class string) character.Character {
	lv := 40
	return character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
}

// pcbFacts is every facts line of the kinds named (w weapon, c colour, m crafting uses, t tool, b boss loot) and the limit lines that the advisor adds for the question, in the order the ask path adds them.
func pcbFacts(q, side, class, kinds string) string {
	ds := pcbStore()
	var parts []string
	for _, k := range []struct {
		kind byte
		f    func() string
	}{{'w', func() string { return ask.WeaponFacts(pcbPlayer(side, class), ds, q) }}, {'c', func() string { return ask.SkillColorFacts(ds, q) }}, {'m', func() string { return ask.MaterialUseFacts(ds, q) }},
		{'t', func() string { return ask.ProfessionToolFacts(ds, q) }}, {'b', func() string { return ask.BossLootFacts(ds, q) }}} {
		if strings.IndexByte(kinds, k.kind) < 0 {
			continue
		}
		if f := k.f(); f != "" {
			parts = append(parts, f)
		}
	}
	if f := ask.LimitFacts(q); f != "" {
		parts = append(parts, f)
	}
	return strings.Join(parts, "\n")
}

// pcbGuide is true when the model may read a guide page for the question: the text rules, and a dungeon boss the dataset names.
func pcbGuide(q string) bool { return ask.GuideLookup(q) || ask.BossLootGuide(pcbStore(), q) }

// pcbCase is one question: the markers its facts must carry and must not, whether a guide page may be read, and the dataset and game values it is compared with.
type pcbCase struct {
	q, side, class string
	want, not      []string
	guide          bool
	ref, src       string
	data           string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker or the guide lookup was off
}

// pcbRun checks each question's facts for the markers, and the guide lookup, and sets the line they came from beside the dataset value.
func pcbRun(t *testing.T, area, title, kinds string, cases []pcbCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		side, class := tc.side, tc.class
		if side == "" {
			side = "Horde"
		}
		if class == "" {
			class = "WARRIOR"
		}
		facts := pcbFacts(tc.q, side, class, kinds)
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

// scCase is a recipe colour question: the recipe, and the skill the question gives (0: none).
func scCase(t *testing.T, q, recipe string, skill int64, before bool) pcbCase {
	r := pcbRecipe(t, recipe)
	learn, yellow, green, grey := pcbBands(r)
	want := []string{fmt.Sprintf("%s (%s): ", recipe, text(r["skill_line_name"])), fmt.Sprintf("yellow %d to %d, green %d to %d, grey from %d", yellow, green-1, green, grey-1, grey)}
	ref := fmt.Sprintf("dataset %s (%s): learn %d, yellow %d, green %d, grey %d", recipe, text(r["skill_line_name"]), learn, yellow, green, grey)
	if skill > 0 {
		c := pcbColourAt(r, skill)
		want = append(want, fmt.Sprintf("At skill %d it is %s.", skill, c))
		ref += fmt.Sprintf("; at skill %d: %s", skill, c)
	}
	return pcbCase{q: q, side: "Horde", class: "MAGE", want: want, ref: ref, src: pcbColourSrc, before: before}
}

// TestOfflineBenchmarkSkillUpColourWordings: when a recipe stops raising skill, asked as "stop counting", "worth crafting", "still a skill-up" or "show at skill N": the recipe's own yellow, green and grey skill, and
// the colour at the skill the question gives.
func TestOfflineBenchmarkSkillUpColourWordings(t *testing.T) {
	pcbRun(t, "skillup-colour-wordings", "Offline crafting skill-up colours: asked by when a recipe stops counting", "c", []pcbCase{
		scCase(t, "How high can I keep making Copper Bracers before they stop counting?", "Copper Bracers", 0, true),
		scCase(t, "At what skill do Copper Bracers stop being worth crafting?", "Copper Bracers", 0, true),
		scCase(t, "Is Copper Bracers still a skill-up at 30?", "Copper Bracers", 30, false),
		scCase(t, "What colour does Heavy Linen Bandage show at skill 60?", "Heavy Linen Bandage", 60, false),
		scCase(t, "Will Linen Bandage still raise first aid at 70?", "Linen Bandage", 70, false),
		scCase(t, "Is Runed Copper Rod yellow at enchanting 8?", "Runed Copper Rod", 8, true),
		scCase(t, "When does Smelt Iron turn yellow?", "Smelt Iron", 0, false),
		scCase(t, "What are the skill-up colours for Goblin Rocket Boots?", "Goblin Rocket Boots", 0, false),
		scCase(t, "Is Spiced Wolf Meat still worth cooking at skill 80?", "Spiced Wolf Meat", 80, false),
		scCase(t, "Does Bolt of Linen Cloth still give skill at 60 tailoring?", "Bolt of Linen Cloth", 60, false),
		scCase(t, "What difficulty is Rough Copper Vest at skill 30?", "Rough Copper Vest", 30, false),
		scCase(t, "When is Elixir of Giant Growth no longer a skill-up?", "Elixir of Giant Growth", 0, false),
	})
}

// pcbTool is a profession tool question: the tool item's dataset buy price when a vendor row sells it, else the recipe that makes it.
func pcbTool(t *testing.T, q, prof, tool string, before bool) pcbCase {
	ds := pcbStore()
	rows, _ := ds.Filter("items", store.Range{Column: "name", Min: tool, Max: tool})
	var it store.Row
	for _, r := range rows {
		if !strings.HasPrefix(text(r["name"]), "Monster") {
			it = r
		}
	}
	if it == nil {
		t.Fatalf("tool %q: not in the snapshot", tool)
	}
	want := []string{prof + ": needs the " + tool + " (item); "}
	ref := fmt.Sprintf("dataset item %s (buy price %s)", tool, vendors.Money(num(it["buy_price"])))
	if vs, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: num(it["id"]), Max: num(it["id"])}); len(vs) > 0 {
		want = append(want, "buy "+tool+" from a vendor ("+vendors.Money(num(it["buy_price"]))+")")
		ref += "; vendor_sources: sold"
	} else {
		r := pcbRecipe(t, tool)
		want = append(want, fmt.Sprintf("teaches the %s recipe at about skill %d", tool, num(r["learn_skill"])))
		ref += fmt.Sprintf("; made by the %s recipe (skill %d)", prof, num(r["learn_skill"]))
	}
	return pcbCase{q: q, side: "Horde", class: "WARRIOR", want: want, ref: ref, src: pcbToolSrc, before: before}
}

// TestOfflineBenchmarkProfessionToolWordings: the tool a profession needs, asked as the verb ("before I can mine"), the gear ("needed to fish") or the carrier ("what does a skinner carry").
func TestOfflineBenchmarkProfessionToolWordings(t *testing.T) {
	mining := pcbTool(t, "What do I need before I can mine?", "Mining", "Mining Pick", true)
	mining.guide = true
	pcbRun(t, "profession-tool-wordings", "Offline profession tools: asked by the verb, the gear or the carrier", "t", []pcbCase{
		mining,
		pcbTool(t, "What do I need to start skinning?", "Skinning", "Skinning Knife", false),
		pcbTool(t, "What gear is needed to fish?", "Fishing", "Fishing Pole", false),
		pcbTool(t, "What does a skinner carry?", "Skinning", "Skinning Knife", false),
		pcbTool(t, "Is there a tool I need for blacksmithing?", "Blacksmithing", "Blacksmith Hammer", false),
		pcbTool(t, "Do I need a spanner to craft engineering items?", "Engineering", "Arclight Spanner", false),
		pcbTool(t, "What equipment does a miner require?", "Mining", "Mining Pick", false),
	})
}

// pcbRods is the Enchanting rod ladder the recipe rows hold: each rod's recipe and the skill it is learned at.
func pcbRods(t *testing.T) []string {
	var want []string
	for _, rod := range []string{"Runed Silver Rod", "Runed Golden Rod", "Runed Truesilver Rod", "Runed Arcanite Rod"} {
		want = append(want, fmt.Sprintf("%s at ", rod))
		_ = pcbRecipe(t, rod)
	}
	return want
}

// pcbReagents is "N Name" for each reagent row of the recipe.
func pcbReagents(t *testing.T, recipe string) []string {
	r := pcbRecipe(t, recipe)
	rows, err := pcbStore().Filter("recipe_reagents", store.Range{Column: "spell_id", Min: num(r["spell_id"]), Max: num(r["spell_id"])})
	if err != nil || len(rows) == 0 {
		t.Fatalf("%s: no reagent rows (%v)", recipe, err)
	}
	var out []string
	for _, rr := range rows {
		it, err := pcbStore().Get("items", num(rr["reagent_item_id"]))
		if err != nil || it == nil {
			t.Fatalf("%s: reagent item %d not in the snapshot", recipe, num(rr["reagent_item_id"]))
		}
		out = append(out, fmt.Sprintf("%d %s", num(rr["count"]), text(it["name"])))
	}
	sort.Strings(out)
	return out
}

// TestOfflineBenchmarkEnchantRodWordings: the rod an enchanter makes next and how many rods an enchanter needs; the enchant that needs each rod is no row of the dataset.
func TestOfflineBenchmarkEnchantRodWordings(t *testing.T) {
	ladder := append([]string{pcbLadderLine}, pcbRods(t)...)
	rodRef := "dataset recipes: Runed Silver Rod learn 100, Runed Golden Rod 150, Runed Truesilver Rod 200, Runed Arcanite Rod 290"
	pcbRun(t, "enchant-rod-wordings", "Offline enchanting rods: the ladder the recipe rows hold", "t", []pcbCase{
		{q: "Which rod does an enchanter use first?", want: append([]string{"Enchanting: needs the Runed Copper Rod (item)"}, ladder...), ref: rodRef, src: pcbRodSrc, before: true},
		{q: "Can an enchanter use one rod for every enchant?", want: ladder, ref: rodRef + "; the dataset holds no enchant-to-rod requirement", src: pcbRodSrc, before: true,
			data: "game: each enchant formula names the rod it needs; recipes hold no tool column"},
		{q: "How many rods does an enchanter need?", want: ladder, ref: rodRef, src: pcbRodSrc, before: true},
		{q: "Do I need the Runed Silver Rod for Enchant Bracer - Lesser Strength?", want: ladder, ref: rodRef + "; the dataset holds no enchant-to-rod requirement", src: pcbRodSrc, before: true,
			data: "game: Enchant Bracer - Lesser Strength names the rod it needs; recipes hold no tool column"},
	})
}

// TestOfflineBenchmarkToolReagentWordings: the reagents of a tool's recipe and what it takes to make the next rod: the recipe rows' own counts.
func TestOfflineBenchmarkToolReagentWordings(t *testing.T) {
	reag := func(q, recipe string, before bool) pcbCase {
		got := pcbReagents(t, recipe)
		return pcbCase{q: q, want: got, ref: "dataset recipe_reagents of " + recipe + ": " + strings.Join(got, ", "), src: pcbToolSrc, before: before}
	}
	silver := pcbReagents(t, "Runed Silver Rod")
	pcbRun(t, "tool-reagent-wordings", "Offline tool reagents: the recipe rows of a rod, a spanner and a bracer", "tm", []pcbCase{
		{q: "What do I need to make a Runed Silver Rod?", want: append(silver, pcbLadderLine), ref: "dataset recipe_reagents of Runed Silver Rod: " + strings.Join(silver, ", "), src: pcbRodSrc, before: true},
		reag("What materials do I need for Runed Copper Rod?", "Runed Copper Rod", false),
		reag("What reagents does Arclight Spanner need?", "Arclight Spanner", true),
		reag("What are the reagents of Copper Bracers?", "Copper Bracers", false),
	})
}

// pcbBoss is a boss question: the dungeon the dataset's instance_bosses and instances rows put the boss in, the head line that says the data holds no boss loot, and a guide page.
func pcbBoss(t *testing.T, q, side, class, boss string, before bool) pcbCase {
	rows, err := pcbStore().Filter("instance_bosses", store.Range{Column: "name", Min: boss, Max: boss})
	if err != nil || len(rows) == 0 {
		t.Fatalf("boss %q: not in the snapshot (%v)", boss, err)
	}
	if rows[0]["creature_id"] != nil {
		t.Fatalf("%s: the snapshot links the boss to a creature; the case must change", boss)
	}
	in, err := pcbStore().Filter("instances", store.Range{Column: "map_id", Min: num(rows[0]["map_id"]), Max: num(rows[0]["map_id"])})
	if err != nil || len(in) == 0 {
		t.Fatalf("%s: no instance row", boss)
	}
	dungeon := text(in[0]["name"])
	return pcbCase{q: q, side: side, class: class, want: []string{pcbBossHead, fmt.Sprintf("- %s: an encounter of %s (dungeon)", boss, dungeon)}, guide: true,
		ref: fmt.Sprintf("%s is an encounter of %s; its row links no creature, so the dataset holds no loot for it", boss, dungeon), src: pcbBossSrc, before: before,
		data: "game: the dungeon guides list the boss's drops; no instance_bosses row links a creature, so no loot is held"}
}

// TestOfflineBenchmarkDungeonBossLootWordings: what a leveling dungeon's boss holds for a class, asked by the kind of item ("a dagger", "a wand", "a bow"), the boss's possessive name or the drop alone: the advisor
// says the dataset holds no boss loot, names the dungeon, and lets a guide page be read.
func TestOfflineBenchmarkDungeonBossLootWordings(t *testing.T) {
	generic := func(q, side, class, ref string) pcbCase {
		return pcbCase{q: q, side: side, class: class, want: []string{pcbBossHead}, guide: true, ref: ref, src: pcbBossSrc, before: true,
			data: "game: the dungeon guides list the notable drops by class; no instance_bosses row links a creature, so no loot is held"}
	}
	pcbRun(t, "dungeon-boss-loot-wordings", "Offline leveling dungeon boss loot by class: asked by the kind of item", "b", []pcbCase{
		pcbBoss(t, "Does Edwin VanCleef have a dagger a rogue can use?", "Alliance", "ROGUE", "Edwin VanCleef", true),
		pcbBoss(t, "Is Lord Cobrahn's loot good for casters?", "Horde", "MAGE", "Lord Cobrahn", true),
		pcbBoss(t, "What does Edwin VanCleef drop?", "Alliance", "ROGUE", "Edwin VanCleef", true),
		pcbBoss(t, "What does Taragaman the Hungerer drop for warriors?", "Horde", "WARRIOR", "Taragaman the Hungerer", false),
		pcbBoss(t, "Can a shaman use the gear that Mutanus the Devourer drops?", "Horde", "SHAMAN", "Mutanus the Devourer", false),
		generic("Is there a good wand from Scarlet Monastery bosses?", "Horde", "PRIEST", "no boss of Scarlet Monastery is linked to a creature, so the dataset holds no wand drop"),
		generic("Which bow comes from a Razorfen Kraul boss?", "Horde", "HUNTER", "no boss of Razorfen Kraul is linked to a creature, so the dataset holds no bow drop"),
		generic("Best dungeon for a rogue to find a sword?", "Horde", "ROGUE", "no dungeon boss is linked to a creature, so the dataset holds no sword drop"),
	})
}

// pcbRepair is a repair question for find_vendor: the service NPC a town's repair flag names in the player's QuestieDB, with the repair line and the guide lookup.
func pcbRepair(q, zone, side, want string, before bool) snCase {
	return snCase{q: q, kind: "repair", zone: zone, side: side, want: want, lines: []string{pcbRepairLine}, ref: want + " has a repair vendor in the QuestieDB; the dataset holds no repair flag", src: pcbRepairSrc, before: before}
}

// TestOfflineBenchmarkRepairVendorWordings: where gear is fixed or mended, asked by the piece broken ("my robe") or by the verb fixed: the repair line sends the model to find_vendor, which names the repair NPC of the
// town for the side asked, and a Horde question is offered no Alliance-only vendor.
func TestOfflineBenchmarkRepairVendorWordings(t *testing.T) {
	snRun(t, "repair-vendor-wordings", "Offline repair and vendor locations: asked by the piece or the verb", []snCase{
		pcbRepair("Closest place to fix my robe in Hillsbrad Foothills?", "Hillsbrad Foothills", "Alliance", "Southshore", true),
		pcbRepair("Where can I get my boots mended in Darkshire?", "Duskwood", "Alliance", "Darkshire", true),
		pcbRepair("My armor is broken, where can I get it fixed in Darkshire?", "Duskwood", "Alliance", "Darkshire", false),
		pcbRepair("Is there someone to mend my gear in Crossroads?", "The Barrens", "Horde", "The Crossroads", false),
		pcbRepair("Where do I fix my durability in Ironforge?", "Ironforge", "Alliance", "Ironforge", false),
		pcbRepair("Do repair vendors exist in Booty Bay for Alliance?", "Stranglethorn Vale", "Alliance", "Booty Bay", false),
		pcbRepair("Who can repair in Stranglethorn Vale as Horde?", "Stranglethorn Vale", "Horde", "Booty Bay", false),
		{q: "Closest place to fix my cloak in Westfall as a Horde player?", kind: "repair", zone: "Westfall", side: "Horde", not: "Sentinel Hill", lines: []string{pcbRepairLine}, src: pcbRepairSrc,
			ref: "a Horde player is offered no Alliance-only repair vendor", before: true},
	})
}

// pcbLearn is the weapon skills the dataset's weapon_skills rows list as learnable for the class.
func pcbLearn(t *testing.T, class string) map[string]bool {
	t.Helper()
	rows, err := pcbStore().Filter("weapon_skills", store.Range{Column: "skill_line_id"})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, r := range rows {
		if strings.EqualFold(text(r["class_name"]), class) && r["learnable"] == true {
			out[text(r["skill_name"])] = true
		}
	}
	return out
}

// TestOfflineBenchmarkWeaponTypeChoiceWordings: which weapon type a spec should carry: the dataset holds the weapon skills a class can learn and no spec's preference, so the facts carry the class's list, say the
// preference is a guide's, and a guide page may be read; a question of whether a class can use a weapon is no choice question and gets no choice line.
func TestOfflineBenchmarkWeaponTypeChoiceWordings(t *testing.T) {
	choice := func(q, side, class string, kinds ...string) pcbCase {
		learn := pcbLearn(t, class)
		for _, k := range kinds {
			if !learn[k] {
				t.Fatalf("%s: the snapshot does not list %s as learnable", class, k)
			}
		}
		return pcbCase{q: q, side: side, class: class, want: append([]string{pcbChoiceLine, "The class can learn: "}, kinds...), guide: true, src: pcbWeaponSrc, before: true,
			ref:  fmt.Sprintf("dataset weapon_skills: a %s can learn %s", strings.ToLower(class), strings.Join(kinds, ", ")),
			data: "game: the class guides name the weapon type each spec prefers; weapon_skills holds no spec preference"}
	}
	pcbRun(t, "weapon-type-choice-wordings", "Offline weapon type choice per class and spec", "w", []pcbCase{
		choice("Which melee weapon type should a fury warrior use at level 40?", "Alliance", "WARRIOR", "Two-Handed Axes", "One-Handed Axes"),
		choice("Dagger or sword for an assassination rogue?", "Horde", "ROGUE", "Daggers", "One-Handed Swords"),
		choice("Is a two-hand mace right for a retribution paladin?", "Alliance", "PALADIN", "Two-Handed Maces"),
		choice("Should a hunter use a bow or a gun in leveling?", "Alliance", "HUNTER", "Bows", "Guns"),
		choice("Should a shadow priest use a staff or a mace?", "Alliance", "PRIEST", "Staves", "One-Handed Maces"),
		choice("Is a staff or a wand better for a mage?", "Alliance", "MAGE", "Staves", "Wands"),
		choice("Do restoration shamans want a mace and shield?", "Alliance", "SHAMAN", "One-Handed Maces"),
		choice("Which weapon should a feral druid use?", "Horde", "DRUID", "Staves", "Two-Handed Maces"),
		{q: "Can a priest use a mace?", side: "Alliance", class: "PRIEST", want: []string{"The class can learn: ", "One-Handed Maces"}, not: []string{pcbChoiceLine}, ref: "dataset weapon_skills: a priest can learn One-Handed Maces", src: pcbWeaponSrc},
		{q: "Where do I train two-handed axes?", side: "Horde", class: "WARRIOR", want: []string{"Two-Handed Axes"}, not: []string{pcbChoiceLine}, ref: "dataset weapon_masters: the weapon master teaches Two-Handed Axes", src: pcbWeaponSrc},
	})
}
