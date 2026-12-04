package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
)

// The offline skinning skill by creature level, smelting skill-up, enchanting rod and reagent, engineering explosive, thieves' tools and herb-to-potion benchmark: what the advisor puts in front of the model
// when a player asks what Skinning a creature of a level needs, at what Mining skill a bar is smelted and until what skill that gives skill points, which rod an enchanter needs and what an enchant takes,
// what an engineer's bomb, grenade, dynamite or mine needs and who teaches it, whether a rogue needs thieves' tools and what a lockbox or a skeleton key takes, and which herb goes into which potion at what
// Alchemy and Herbalism skill, beside the dataset's rows and the wow-professions Forever guides' recorded steps. The dataset holds the skinning rule, the Mining, Engineering, Enchanting and Alchemy recipe rows
// (learn skill, with learn_skill_source "estimate" for most, the skills they turn yellow and grey, reagents), the guide's craft steps (profession_routes) and gathering steps, four Herbalism node rows, and no lock
// table, no Thieves' Tools item, no Pick Lock spell and no list of which enchant needs which rod. No browser was used, so the game values written beside the rows are the Warcraft Wiki's and the Forever
// guides' as the earlier benchmarks recorded them; a row whose value the data lacks or holds as an estimate that differs from the game's is a data finding, marked "(data)". A row marked "before" gave the model
// no line or a wrong one before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ssSkinSrc    = "dataset skinning rule (5 a level from level 20; level 11 needs 10, then 10 more a level); game: the Forever skinning guide and the Warcraft Wiki, Skinning"
	ssSmeltSrc   = "dataset recipes (Mining: learn_skill, learn_skill_source, yellow_skill, grey_skill), recipe_reagents, items; the wow-professions guide's Mining craft steps (profession_routes)"
	ssRodSrc     = "dataset recipes (Enchanting rods and formulas: learn_skill, reagents), items; the advisor's rod table; the wow-professions guide's Enchanting craft steps; the dataset lists no rod an enchant needs"
	ssBoomSrc    = "dataset recipes (Engineering: learn_skill, learn_skill_source, yellow_skill, grey_skill), recipe_reagents, items, trainers; the wow-professions guide's Engineering craft steps"
	ssThiefSrc   = "the dataset holds no lock table, no lockpicking skill, no Pick Lock spell row and no Thieves' Tools item; recipes hold the Blacksmithing skeleton keys; game: the Warcraft Wiki, Lockpicking and Thieves' Tools"
	ssHerbSrc    = "dataset recipes (Alchemy: learn_skill, reagents), items, gathering_nodes (four Herbalism rows); the wow-professions guide's Alchemy craft and Herbalism gathering steps and their notes"
	ssCraftHead  = "Crafting uses ("
	ssRecipeLine = "Recipes named:"
	ssLockLine   = "Lockpicking: the game data holds no lockpicking skill"
	ssMiningPick = "Mining Pick"
	ssSkinHead   = "Skinning (the game data's rule"
)

// ssCase is one question: the markers its facts must carry and must not, the recipe the learn finder is asked about, and the dataset, guide and game values it is compared with.
type ssCase struct {
	mrcCase
	recipe string // set for a "who teaches it" question: the recipe the app's learn finder is asked
}

// guided marks a question a guide page may be read for.
func (c ssCase) guided() ssCase {
	c.guide = true
	return c
}

// was marks a question whose facts lacked a marker or had a wrong one before the fix.
func (c ssCase) was() ssCase {
	c.before = true
	return c
}

// ssFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, and the learn finder's text for a recipe the question asks the teacher of.
func ssFacts(c ssCase) string {
	ds := pcbStore()
	side, class, lv := c.side, c.class, c.level
	if side == "" {
		side = "Horde"
	}
	if class == "" {
		class = "ROGUE"
	}
	if lv == 0 {
		lv = 40
	}
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	var parts []string
	for _, f := range []string{ask.GatherFacts(ds, c.q), ask.SkillColorFacts(ds, c.q), ask.ProfessionToolFacts(ds, c.q), ask.MaterialUseFacts(ds, c.q), ask.ConsumableFacts(ds, c.q), ask.LimitFacts(c.q),
		ask.ProfessionTrainerFacts(ch, ds, c.q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	if c.recipe != "" {
		if res, err := learn.Find(ch, ds, nil, c.recipe); err == nil {
			parts = append(parts, res.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// ssRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset, guide and game value.
func ssRun(t *testing.T, area, title string, cases []ssCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := ssFacts(tc)
		bad, got := "", ""
		for _, w := range tc.want {
			switch {
			case !strings.Contains(facts, w):
				if bad == "" {
					bad = "no " + w
				}
			default:
				got = mrcAround(facts, w) // the last marker is the most specific
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = mrcAround(facts, n)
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

// TestOfflineBenchmarkSkinningSkillByLevel: the Skinning a creature of a level needs, by the dataset's rule: 5 a level from level 20, 10 for level 11 and 10 more a level to 19, none below level 11.
func TestOfflineBenchmarkSkinningSkillByLevel(t *testing.T) {
	skin := func(q, want, ref string) ssCase {
		return ssCase{mrcCase: mrcCase{q: q, want: []string{ssSkinHead, want}, ref: ref, src: ssSkinSrc}}
	}
	cases := []ssCase{
		skin("What skinning skill do I need for a level 60 mob?", "A level 60 creature needs Skinning 300.", "5 a level from level 20: level 60 needs 300 (game 300)"),
		skin("Can I skin a level 35 boar with 100 skinning?", "A level 35 creature needs Skinning 175.", "level 35 needs 175 (game 175): 100 is not enough"),
		skin("What skill do I need to skin a level 25 bear?", "A level 25 creature needs Skinning 125.", "level 25 needs 125 (game 125)"),
		skin("What skinning skill for a level 44 raptor?", "A level 44 creature needs Skinning 220.", "level 44 needs 220 (game 220)"),
		skin("How much skinning skill to skin a level 19 hyena?", "A level 19 creature needs Skinning 90.", "level 19 needs 90 (game 90)"),
		skin("How much skinning skill to skin level 8 creatures?", "A level 8 creature: the rule gives no skill below level 11, so state none", "no skill below level 11 (game: the first skill point skins them)"),
		skin("My skinning is 150, what level of mob can I skin?", "a level 30 creature needs 150", "the rule gives 5 a level from level 20: skill 150 skins up to level 30 (game 30)"),
		skin("Do I need 275 skinning for a level 55 rare?", "A level 55 creature needs Skinning 275.", "level 55 needs 275 (game 275)"),
	}
	ssRun(t, "advice-skinning-skill-by-level", "Offline skinning: the skill a creature's level needs", cases)
}

// TestOfflineBenchmarkSmeltingSkillUp: the Mining skill a bar is smelted at (an estimate the row says so, and the guide's range beside it), what it is smelted from, and until what skill it gives skill points.
func TestOfflineBenchmarkSmeltingSkillUp(t *testing.T) {
	smelt := func(q, want, ref string, guide bool) ssCase {
		return ssCase{mrcCase: mrcCase{q: q, want: []string{ssCraftHead, want}, guide: guide, ref: ref, src: ssSmeltSrc}}
	}
	cases := []ssCase{
		smelt("At what skill do I learn to smelt tin bars?", "Smelt Tin: Mining recipe (skill 25, the data's own estimate); it makes Tin Bar from 1 Tin Ore; the wow-professions guide smelts it at Mining 65 to 75",
			"dataset estimate 25; the guide smelts it at Mining 65 to 75 (game 65)", false),
		smelt("What skill can I smelt copper bars at?", "Smelt Copper: Mining recipe; it makes Copper Bar from 1 Copper Ore; the wow-professions guide smelts it at Mining 1 to 65", "dataset: learned at the start; guide Mining 1 to 65 (game 1)", false),
		smelt("What skill to smelt Truesilver?", "Smelt Truesilver: Mining recipe (skill 230, the data's own estimate); it makes Truesilver Bar from 1 Truesilver Ore", "dataset estimate 230 (game 230)", false),
		smelt("What is the skill to smelt Steel Bars?", "Smelt Steel: Mining recipe (skill 165, the data's own estimate); it makes Steel Bar from 1 Coal, 1 Iron Bar", "dataset estimate 165 from 1 Iron Bar, 1 Coal (game 165)", false),
		smelt("What do I need to smelt Dark Iron?", "Smelt Dark Iron: Mining recipe (skill 230, the data's own estimate); it makes Dark Iron Bar from 8 Dark Iron Ore", "dataset estimate 230 from 8 Dark Iron Ore (game 230)", false),
		smelt("When do I start smelting Thorium Bars?", "Smelt Thorium: Mining recipe (skill 250, the data's own estimate); it makes Thorium Bar from 1 Thorium Ore", "dataset estimate 250 (game 250)", false).was(),
		smelt("What ore makes Bronze?", "Smelt Bronze: Mining recipe (skill 15, the data's own estimate); it makes Bronze Bar from 1 Copper Bar, 1 Tin Bar", "dataset: 1 Copper Bar, 1 Tin Bar", false).was(),
		smelt("At what mining skill do I get Mithril Bars?", "it is made by Mining recipe Smelt Mithril (skill 175, the data's own estimate) from 1 Mithril Ore", "dataset estimate 175 (game 175)", true),
		{mrcCase: mrcCase{q: "Until what skill does smelting copper give skill-ups?", want: []string{ssRecipeLine, "Smelt Copper (Mining): orange about 1 to 24, yellow 25 to 46, green 47 to 69, grey from 70"}, ref: "dataset row: yellow 25, grey 70 (game: copper bars 1, 25, 47, 70)", src: ssSmeltSrc, before: true}},
		{mrcCase: mrcCase{q: "When does smelting Iron stop giving skill points?", want: []string{ssRecipeLine, "Smelt Iron (Mining): orange about 120 to 129, yellow 130 to 134, green 135 to 139, grey from 140"}, ref: "dataset row: yellow 130, grey 140 (an estimate; the game's learn skill is 125)", src: ssSmeltSrc, before: true,
			data: "the dataset's Smelt Iron learn skill 120 is an estimate and the game's is 125; no guide step for it"}},
		{mrcCase: mrcCase{q: "Up to what mining skill can I level by smelting tin bars?", want: []string{ssRecipeLine, "Smelt Tin (Mining): orange about 25 to 49, yellow 50 to 61, green 62 to 74, grey from 75", "Mining 65 to 75"}, ref: "dataset row: grey 75; the guide smelts it at Mining 65 to 75", src: ssSmeltSrc, before: true, guide: true}},
		{mrcCase: mrcCase{q: "How do I smelt bronze bars?", want: []string{ssCraftHead, "the wow-professions guide smelts it at Mining 75 to 105"}, ref: "guide step: Smelt Bronze at Mining 75 to 105 (game: the recipe is learned at 65)", src: ssSmeltSrc,
			data: "the dataset's Smelt Bronze learn skill 15 is an estimate and the game's is 65; the guide's step starts at 75"}},
	}
	ssRun(t, "advice-smelting-skill-up", "Offline smelting: the skill a bar is smelted at, from what, and until what skill it gives skill points", cases)
}

// TestOfflineBenchmarkEnchantingRodReagent: the rods an enchanter crafts and the skill each needs, what a rod and an enchant take, and that the data names no rod for an enchant.
func TestOfflineBenchmarkEnchantingRodReagent(t *testing.T) {
	tool := "Better rods are Enchanting recipes too: Runed Silver Rod at skill 100, Runed Golden Rod at skill 150, Runed Truesilver Rod at skill 200, Runed Arcanite Rod at skill 290. The data holds no list of which enchant needs which rod, so name none from memory."
	rod := func(q, want, ref string, before bool) ssCase {
		return ssCase{mrcCase: mrcCase{q: q, want: []string{want}, ref: ref, src: ssRodSrc, before: before}}
	}
	cases := []ssCase{
		rod("What rod do I need for enchanting at skill 150?", tool, "advisor rod table: Silver 100, Golden 150, Truesilver 200, Arcanite 290 (game: the same)", false),
		rod("Do I need a rod to enchant?", "Enchanting: needs the Runed Copper Rod (item); make it yourself", "dataset item: Runed Copper Rod, made by the enchanter (game: the same)", false),
		rod("Which rod do I need for Enchant Cloak - Lesser Agility?", "The data holds no list of which enchant needs which rod, so name none from memory.", "dataset: no rod per enchant (game: the rod an enchant needs is on its recipe)", false),
		rod("What do I need to make a Runed Silver Rod?", "Runed Silver Rod (skill 100) from 1 Shadowgem, 1 Silver Rod, 3 Strange Dust, 4 Lesser Magic Essence; the wow-professions guide crafts it at Enchanting 109 to 110",
			"dataset recipe: skill 100, 1 Shadowgem, 1 Silver Rod, 3 Strange Dust, 4 Lesser Magic Essence; the guide crafts it at Enchanting 109 to 110", true),
		rod("When can I make a Runed Arcanite Rod?", "Runed Arcanite Rod (skill 290) from 1 Arcanite Rod, 1 Golden Pearl, 10 Illusion Dust, 2 Large Brilliant Shard, 4 Greater Eternal Essence, 4 Small Brilliant Shard; the wow-professions guide crafts it at Enchanting 299 to 300",
			"dataset recipe: skill 290 and the ten reagents; the guide crafts it at Enchanting 299 to 300 (game 290)", true),
		rod("What do I need to craft a Runed Golden Rod?", "Runed Golden Rod (skill 150) from 1 Golden Rod, 1 Greater Astral Essence, 1 Iridescent Pearl, 1 Soul Dust; the wow-professions guide crafts it at Enchanting 150 to 151", "dataset recipe: skill 150 and four reagents (game 150)", true),
		rod("What are the reagents for Enchant Bracer - Minor Strength?", "Enchant Bracer - Minor Strength: an Enchanting recipe (skill 80) from 3 Strange Dust", "dataset recipe: skill 80, 3 Strange Dust", false),
		rod("Shopping list for Enchant Weapon - Fiery Weapon", "Enchant Weapon - Fiery Weapon: an Enchanting recipe (skill 265) from 1 Essence of Fire, 2 Small Radiant Shard", "dataset recipe: skill 265, 1 Essence of Fire, 2 Small Radiant Shard (game 265)", false),
		rod("What does Enchant Boots - Minor Speed need?", "Enchant Boots - Minor Speed: an Enchanting recipe (skill 225) from 1 Aquamarine, 1 Lesser Nether Essence, 1 Small Radiant Shard", "dataset recipe: skill 225 and three reagents", false),
		rod("How do I make a Runed Copper Rod?", "Runed Copper Rod from 1 Copper Rod, 1 Mote of Magic; the wow-professions guide crafts it at Enchanting 1 to 2", "dataset recipe: 1 Copper Rod, 1 Mote of Magic; the guide crafts it at Enchanting 1 to 2 (game: the first rod)", true),
	}
	ssRun(t, "advice-enchanting-rod-reagent", "Offline enchanting rods and reagents: the rods' skills and materials, the enchants' reagents, and no rod named for an enchant", cases)
}

// TestOfflineBenchmarkEngineeringExplosives: the skill, materials and teacher of an engineer's bomb, grenade, dynamite or mine, and the guide's step beside a learn skill the data holds as an estimate.
func TestOfflineBenchmarkEngineeringExplosives(t *testing.T) {
	boom := func(q, want, ref string, before bool) ssCase {
		return ssCase{mrcCase: mrcCase{q: q, want: []string{ssCraftHead, want}, ref: ref, src: ssBoomSrc, before: before}}
	}
	teach := func(q, recipe, want, ref string) ssCase {
		return ssCase{mrcCase: mrcCase{q: q, want: []string{want}, ref: ref, src: ssBoomSrc}, recipe: recipe}
	}
	cases := []ssCase{
		boom("What do I need to make Big Iron Bombs?", "Engineering recipe Big Iron Bomb (skill 190) from 1 Silver Contact, 3 Heavy Blasting Powder, 3 Iron Bar", "dataset recipe: skill 190 (trainer), 3 Iron Bar, 3 Heavy Blasting Powder, 1 Silver Contact (game 190)", false),
		boom("At what engineering skill can I make Thorium Grenades?", "Engineering recipe Thorium Grenade (skill 260) from 1 Thorium Widget, 3 Dense Blasting Powder, 3 Runecloth, 3 Thorium Bar; the wow-professions guide crafts it at Engineering 260 to 280",
			"dataset recipe: skill 260 and four reagents; guide step Engineering 260 to 280 (game 260)", true),
		boom("What engineering skill do I need for Mithril Frag Bomb", "Engineering recipe Mithril Frag Bomb (skill 215) from 1 Mithril Casing, 1 Solid Blasting Powder, 1 Unstable Trigger", "dataset recipe: skill 215 (trainer) and three reagents (game 215)", false),
		boom("What do I need to make a Goblin Land Mine?", "Engineering recipe Goblin Land Mine (skill 195) from 1 Gyrochronatom, 2 Iron Bar, 3 Heavy Blasting Powder", "dataset recipe: skill 195 (recipe item), 1 Gyrochronatom, 2 Iron Bar, 3 Heavy Blasting Powder (game 195)", false),
		boom("How do I make Hi-Explosive Bomb?", "Engineering recipe Hi-Explosive Bomb (skill 200, the data's own estimate) from 1 Unstable Trigger, 2 Mithril Casing, 2 Solid Blasting Powder; the wow-professions guide crafts it at Engineering 238 to 250",
			"dataset estimate 200; the guide crafts it at Engineering 238 to 250 (game 235)", true),
		boom("How do I make Coarse Dynamite?", "Engineering recipe Coarse Dynamite (skill 75, the data's own estimate) from 1 Linen Cloth, 3 Coarse Blasting Powder; the wow-professions guide crafts it at Engineering 90 to 100", "dataset estimate 75 (game 75); the guide crafts it at Engineering 90 to 100", true),
		boom("What skill for Explosive Sheep?", "Engineering recipe Explosive Sheep (skill 150, the data's own estimate) from 1 Bronze Framework, 1 Whirring Bronze Gizmo, 2 Heavy Blasting Powder, 2 Wool Cloth; the wow-professions guide crafts it at Engineering 160 to 175",
			"dataset estimate 150 (game 150); the guide crafts it at Engineering 160 to 175", true).guided(),
		{mrcCase: mrcCase{q: "What are the materials for Dense Dynamite?", want: []string{ssCraftHead, "Engineering recipe Dense Dynamite (skill 230, the data's own estimate) from 2 Dense Blasting Powder, 3 Runecloth"}, ref: "dataset estimate 230 and its reagents (game: skill 250)", src: ssBoomSrc,
			data: "the dataset's Dense Dynamite learn skill 230 is an estimate and the game's is 250; the guide has no step for it"}},
		teach("Who teaches Big Iron Bomb?", "Big Iron Bomb", "Ask an Engineering trainer in a city or starter zone.", "dataset recipe: learned_from trainer, skill 190 (game: an Engineering trainer)"),
		teach("Where do I learn to make Goblin Land Mines?", "Goblin Land Mine", "It is learned from a recipe item, but the game data you have names no place that sells or drops it.", "dataset recipe: learned_from a recipe item; no vendor or creature named").guided(),
		teach("Who teaches the Small Seaforium Charge?", "Small Seaforium Charge", "It is learned from a recipe item", "dataset recipe: learned_from a recipe item; no place named"),
	}
	ssRun(t, "advice-engineering-explosives", "Offline engineering explosives: skill, materials and teacher of bombs, grenades, dynamite and mines", cases)
}

// TestOfflineBenchmarkThievesToolsLockpicking: whether a rogue needs thieves' tools, what a lockbox, a junkbox or a skeleton key takes, and when Pick Lock is learned: the data holds none of it, so the line says so, names
// no number and no Mining Pick, and a guide page may be read.
func TestOfflineBenchmarkThievesToolsLockpicking(t *testing.T) {
	lock := func(q, ref string, before bool, data string, not ...string) ssCase {
		return ssCase{mrcCase: mrcCase{q: q, want: []string{ssLockLine}, not: append(not, ssMiningPick), guide: true, ref: ref, src: ssThiefSrc, before: before, data: data}}
	}
	cases := []ssCase{
		lock("Do rogues need thieves' tools to pick locks?", "the dataset holds no Thieves' Tools item and no rule that a rogue needs one (game: Thieves' Tools are a rogue's lockpicking tool)", true, "the dataset holds no Thieves' Tools item and no tool rule for Pick Lock"),
		lock("Where do I get Thieves' Tools?", "the dataset holds no Thieves' Tools item or vendor row (game: a rogue gets them from a rogue trainer or a vendor)", false, "the dataset holds no Thieves' Tools item or vendor row"),
		lock("What skill do I need to pick a Junkbox?", "the dataset holds no lock table (game: each junkbox lists a lockpicking skill)", true, "the dataset holds no lock table, so no skill a junkbox needs"),
		lock("How do I raise my lockpicking skill?", "the dataset holds no lockpicking skill-up (game: lockpicking rises by picking locks)", false, "the dataset holds no lockpicking skill-up rule"),
		lock("When does a rogue learn Pick Lock?", "the dataset holds no Pick Lock spell row for the rogue (game: level 16)", false, "the dataset holds no Pick Lock spell row, so no level the rogue learns it"),
		lock("What lockpicking skill does a Thorium Lockbox need?", "the dataset holds no lock table (game: each lockbox lists a lockpicking skill)", false, "the dataset holds no lock table, so no skill a lockbox needs"),
		lock("What does a Golden Skeleton Key open?", "the dataset holds no row linking a skeleton key to a lock (game: a blacksmith's skeleton key opens lockboxes and locked chests)", true, "the dataset holds no lock table or key-to-lock row", "Dungeon keys and attunements"),
		{mrcCase: mrcCase{q: "How do I make a Silver Skeleton Key?", want: []string{ssCraftHead, "Blacksmithing recipe Silver Skeleton Key (skill 55, the data's own estimate) from 1 Rough Grinding Stone, 1 Silver Bar"}, not: []string{"Dungeon keys and attunements"}, ref: "dataset recipe: Blacksmithing skill 55 (an estimate; game 100), 1 Silver Bar, 1 Rough Grinding Stone", src: ssThiefSrc, before: true,
			data: "the dataset's Silver Skeleton Key learn skill 55 is an estimate and the game's is 100; the guide has no step for it"}},
		{mrcCase: mrcCase{q: "What does the Skeleton Key open in Scholomance?", want: []string{"Dungeon keys and attunements"}, not: []string{ssLockLine}, guide: true, ref: "the Scholomance Skeleton Key is a dungeon key: the dungeon key line answers it, the dataset holds no key row", src: ssThiefSrc}},
	}
	ssRun(t, "advice-thieves-tools-lockpicking", "Offline thieves' tools, lockboxes and skeleton keys: said to be outside the data, no Mining Pick, no number from memory", cases)
}

// TestOfflineBenchmarkHerbToPotionChain: which herbs a potion or elixir is made from, which potions a herb goes into, and the Alchemy and Herbalism skill each step needs, from the recipe rows, the node rows and the guide's notes.
func TestOfflineBenchmarkHerbToPotionChain(t *testing.T) {
	herb := func(q, ref string, before bool, want ...string) ssCase {
		return ssCase{mrcCase: mrcCase{q: q, want: want, ref: ref, src: ssHerbSrc, before: before}}
	}
	cases := []ssCase{
		herb("What herbs do I need for Elixir of Wisdom?", "dataset recipe: Alchemy 80 (an estimate), 1 Mageroyal, 2 Briarthorn, 1 Empty Vial; the guide crafts it at Alchemy 90 to 120 (game 90)", true,
			"Briarthorn: needs Herbalism 70", "Alchemy recipe Elixir of Wisdom (skill 80, the data's own estimate) from 1 Empty Vial, 1 Mageroyal, 2 Briarthorn; the wow-professions guide crafts it at Alchemy 90 to 120").guided(),
		herb("What do I need to make a Swiftness Potion?", "dataset recipe: Alchemy 60, 1 Briarthorn, 1 Swiftthistle, 1 Empty Vial (game 60)", false, "Alchemy recipe Swiftness Potion (skill 60) from 1 Briarthorn, 1 Empty Vial, 1 Swiftthistle"),
		herb("Which herbs make a Great Rage Potion?", "dataset recipe: Alchemy 175, 1 Kingsblood, 1 Large Fang, 1 Leaded Vial (game 175)", true, "Alchemy recipe Great Rage Potion (skill 175) from 1 Kingsblood, 1 Large Fang, 1 Leaded Vial"),
		herb("What herb do I need for Lesser Mana Potion?", "dataset recipe: Alchemy 105 (an estimate), 1 Mageroyal, 1 Stranglekelp, 1 Empty Vial; the guide crafts it at Alchemy 120 to 130 (game 105)", true,
			"Alchemy recipe Lesser Mana Potion (skill 105, the data's own estimate) from 1 Empty Vial, 1 Mageroyal, 1 Stranglekelp; the wow-professions guide crafts it at Alchemy 120 to 130").guided(),
		herb("What alchemy skill for Minor Mana Potion?", "dataset recipe: Alchemy 25, 1 Mageroyal, 1 Peacebloom (game 25)", false, "Alchemy recipe Minor Mana Potion (skill 25) from 1 Empty Vial, 1 Mageroyal, 1 Peacebloom", "made with Alchemy at skill 25"),
		herb("What does Mageroyal go into?", "dataset recipes: Alchemy 11 recipes take Mageroyal (Minor Mana Potion, Minor Mageblood Elixir); node: no Mageroyal row", true, "Mageroyal: a reagent of 12 recipes: Alchemy 11"),
		herb("I have Kingsblood and Stranglekelp, what can I brew?", "dataset recipes: Kingsblood goes into 15 Alchemy recipes, Stranglekelp into 8; guide notes: Kingsblood needs Herbalism 125, Stranglekelp 85 (game 125, 85)", true,
			"Kingsblood: a reagent of 17 recipes: Alchemy 15", "Stranglekelp: a reagent of 8 recipes: Alchemy 8", "its note says it needs Herbalism 125", "its note says it needs Herbalism 85"),
		herb("Which potions use Briarthorn?", "dataset recipes: Alchemy 7 recipes take Briarthorn (Rage Potion, Swiftness Potion); node: Briarthorn Herbalism 70 (game 70)", false, "Briarthorn: a reagent of 8 recipes: Alchemy 7", "Briarthorn: needs Herbalism 70; found in Hillsbrad Foothills, The Barrens"),
		herb("What can I make with Earthroot?", "dataset recipes: Alchemy 9 recipes take Earthroot; node: Earthroot Herbalism 15 (game 15)", false, "Earthroot: a reagent of 9 recipes: Alchemy 9", "Earthroot: needs Herbalism 15"),
		herb("What herb do I need for Elixir of Minor Fortitude?", "dataset recipe: Alchemy 50, 1 Peacebloom, 2 Earthroot, 1 Empty Vial; the guide crafts it at Alchemy 65 to 90 (game 50)", true,
			"Alchemy recipe Elixir of Minor Fortitude (skill 50) from 1 Empty Vial, 1 Peacebloom, 2 Earthroot; the wow-professions guide crafts it at Alchemy 65 to 90").guided(),
		{mrcCase: mrcCase{q: "What herb skill for Mageroyal?", want: []string{"Mageroyal: the node table has no row for it", "gives no skill for it, so state none"}, guide: true, ref: "dataset: no Mageroyal node row, and the guide's step gives no skill for it (game: Mageroyal needs Herbalism 50)", src: ssHerbSrc,
			data: "the node table has no Mageroyal row and the guide's step gives no skill; the game's is 50"}},
	}
	ssRun(t, "advice-herb-potion-chain", "Offline herb-to-potion chain: the herbs of each potion, the potions of each herb, and the skill of each step", cases)
}
