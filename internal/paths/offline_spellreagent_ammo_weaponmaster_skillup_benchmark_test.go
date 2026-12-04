package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/inventory"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline class spell reagent, ammunition, weapon skill trainer and profession skill-up colour recheck: what the advisor puts in front of the model when a player asks what a class spell uses up
// (a mage's teleport and portal runes, a paladin's symbols, a priest's candles, a shaman's ankh, a druid's seeds, a rogue's powders, a warlock's shards and stones) and where it is bought, which ammunition a
// bow, a crossbow, a gun or a thrown weapon takes and who may fire it, where each class trains each weapon skill, and at what skill a profession recipe turns orange, yellow, green and grey, in wordings the
// earlier benchmarks did not use, beside the dataset's rows (class_spells, items class 6 ammunition, weapon_skills and weapon_masters, recipes with their learn, yellow and grey skills, vendor_sources) read at run
// time and the game's rules from the Forever guides (the wow-professions.com leveling guides' craft steps, each a recipe and the skill range it is crafted over) and the Warcraft Wiki class, ammunition and
// Weapon Master pages the earlier benchmarks cite (no browser was used). The dataset holds no spell reagent table, no reagent vendor row for a class reagent and no ammunition damage, so a question about
// one carries the line that says so and lets the model read a guide page. A row marked "before" gave the model a wrong line, an extra line or none before the fix. A difference the dataset's own rows
// cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	srsReagSrc   = "dataset class_spells (a spell's name, rank and level; no reagent column), recipe_reagents (profession recipes only); game: Rune of Teleportation and Rune of Portals (mage), Symbol of Kings and Symbol of Divinity (paladin), Holy and Sacred Candle (priest), Ankh (shaman), Maple to Ironwood Seed and Wild Berries and Thornroot (druid), Flash and Blinding Powder (rogue), Soul Shard and Infernal Stone (warlock) (Warcraft Wiki class reagents)"
	srsVendorSrc = "dataset vendor_sources (an item, a price in copper and no NPC name or place; no class reagent row in the snapshot); game: the reagent vendors of the capitals (Warcraft Wiki, Reagent vendor; Forever guides)"
	srsAmmoSrc   = "dataset items (class_id 6: subclass 2 arrow, subclass 3 bullet, with the character level each needs; no ammo damage, vendor or stack size); game: bows and crossbows fire arrows, guns bullets, only a hunter, rogue or warrior fires ammo (Warcraft Wiki, Ammunition)"
	srsMasterSrc = "dataset weapon_skills (learnable and default_known by class), weapon_masters (name, city, faction, cost and level by skill); game: Weapon Masters of each capital train weapon skills, never the class trainer (Wowhead Classic NPC pages, Forever guides)"
	srsColorSrc  = "dataset recipes (learn_skill, yellow_skill, grey_skill: green is halfway between yellow and grey); game: orange, yellow, green and grey recipe difficulty (Warcraft Wiki, Profession; wow-professions.com Forever leveling guides' craft steps)"
	srsKeepSrc   = "dataset items (class_id 15 subclass_id 1 reagent); game: a mage's Slow Fall and a priest's Levitate both use a Light Feather, a shaman's Water Breathing a Shiny Fish Scales and Water Walking a Fish Oil (Warcraft Wiki, Reagent)"

	srsReagLine = "Class reagents, soul shards, totems and rituals:"
)

// srsFactsCase is one question run through the class, weapon and ammunition facts of the ask path.
func srsRun(t *testing.T, area, title string, cases []cqCase) {
	t.Helper()
	cqRun(t, area, title, cases)
}

// TestOfflineBenchmarkSpellReagentAsks: what a class spell uses up, put by the spell's name, the reagent's name or the class, gets the line that the data holds no reagent table and lets the model read a
// guide page; a mage's teleport or portal question also carries the levels of class_spells.
func TestOfflineBenchmarkSpellReagentAsks(t *testing.T) {
	r := func(q, side, class string, level int, game string, more ...string) cqCase {
		return cqCase{q: q, side: side, class: class, level: level, want: append([]string{srsReagLine, "recipe_reagents lists profession recipes only"}, more...), guide: true, game: game, src: srsReagSrc}
	}
	srsRun(t, "advice-spellreagent-asks", "Offline class spell reagents: more wordings", []cqCase{
		r("What reagent do I need for Teleport: Stormwind?", "Alliance", "MAGE", 40, "Rune of Teleportation"),
		r("What do I need to cast Portal: Ironforge?", "Alliance", "MAGE", 50, "Rune of Portals"),
		r("Which rune does Arcane Brilliance use?", "Alliance", "MAGE", 60, "Arcane Powder (no rune)"),
		r("What is Symbol of Divinity used for?", "Alliance", "PALADIN", 60, "Divine Intervention"),
		r("Which reagent does Divine Intervention use?", "Alliance", "PALADIN", 60, "Symbol of Divinity"),
		r("What do priests need for Prayer of Fortitude?", "Alliance", "PRIEST", 60, "Holy Candle (rank 1), Sacred Candle (rank 2)"),
		r("What do I need to cast Reincarnation?", "Horde", "SHAMAN", 40, "an Ankh"),
		r("Which seed does a druid need for Gift of the Wild?", "Alliance", "DRUID", 60, "Wild Berries or Wild Thornroot, no seed"),
		r("What reagent does Vanish need?", "Alliance", "ROGUE", 30, "Flash Powder"),
		r("Which warlock spell needs Infernal Stone?", "Horde", "WARLOCK", 60, "Inferno"),
		r("Do Warlocks need a reagent for Ritual of Summoning?", "Horde", "WARLOCK", 30, "a Soul Shard"),
		r("What does Rebirth cost in seeds at level 20?", "Alliance", "DRUID", 20, "Maple Seed for rank 1", "Rebirth (druid): Rank 1 level 20; Rank 2 level 30"),
		r("Which class spells need a reagent to cast?", "Horde", "MAGE", 30, "druid, mage, paladin, priest, rogue, shaman, warlock"),
		r("What does Water Walking need?", "Horde", "SHAMAN", 30, "Fish Oil"),
	})
}

// TestOfflineBenchmarkMageTeleportLevels: the levels the advisor gives a mage's Teleport and Portal spells to a city are the class_spells rows' of the spells named for it.
func TestOfflineBenchmarkMageTeleportLevels(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, city string }{
		{"What reagent do I need for Teleport: Stormwind?", "Stormwind"},
		{"What do I need to cast Portal: Ironforge?", "Ironforge"},
		{"At what level does a mage get Portal: Orgrimmar and what does it need?", "Orgrimmar"},
		{"What rune does Teleport: Undercity use?", "Undercity"},
	} {
		level := 60
		c := character.Character{Name: "Benchtest", Faction: "Horde", Class: "MAGE", Level: &level}
		facts := ask.PortalFacts(c, cqStore(), tc.q)
		tp, pt := cqSpellAt(t, "MAGE", "Teleport: "+tc.city), cqSpellAt(t, "MAGE", "Portal: "+tc.city)
		want := fmt.Sprintf("%s: Teleport level %d, Portal level %d", tc.city, tp, pt)
		bad := ""
		if tp == 0 || pt == 0 || !strings.Contains(facts, want) {
			bad = "the levels are not the class_spells rows'"
		}
		if !strings.Contains(ask.LimitFacts(tc.q), srsReagLine) {
			bad = "no line that the data holds no reagent"
		}
		out = append(out, prRow(tc.q, ptxAround(facts, tc.city+": Teleport"), "dataset class_spells: "+want+"; the reagent (Rune of Teleportation or Portals) is the game's: a guide page may be read", srsReagSrc, false, bad))
	}
	finish(t, "advice-spellreagent-teleport", "Offline class spell reagents: the mage's teleport and portal levels", out)
}

// TestOfflineBenchmarkSpellReagentVendors: where a class reagent is bought gets the offers the dataset lists, or a line that says the data has none and no NPC (never a vendor named from memory); the
// guide lookup reads a guide page, which names the vendor.
func TestOfflineBenchmarkSpellReagentVendors(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct{ q, item string }{
		{"Where do I buy Runes of Teleportation?", "Rune of Teleportation"},
		{"Where can I buy Rune of Portals?", "Rune of Portals"},
		{"Where can a paladin buy Symbol of Kings?", "Symbol of Kings"},
		{"Where do I buy Sacred Candles?", "Sacred Candle"},
		{"Where do druids buy Wild Thornroot?", "Wild Thornroot"},
		{"Where do rogues get Blinding Powder?", "Blinding Powder"},
	} {
		res := vendors.Search(ds, nil, vendors.Query{Text: tc.item})
		bad := ""
		if len(res.Found) != 0 || !strings.Contains(res.Gap, "gap in the data, not proof") {
			bad = "a vendor was named, or the line does not say the data has a gap"
		}
		if !ask.GuideLookup(tc.q) {
			bad = "a guide page may not be read"
		}
		row := prRow(tc.q, res.Text, "the data lists no offer for it; a guide page names the vendor", srsVendorSrc, false, bad)
		if row.result == "match" {
			row.result = "differ (data): the snapshot holds no vendor_sources row for the reagent; the game's reagent vendors and the guides sell it"
		}
		out = append(out, row)
	}
	finish(t, "advice-spellreagent-vendors", "Offline class spell reagents: where they are bought", out)
}

// TestOfflineBenchmarkSpellReagentKeep: an item a class's spells use up is kept by every class that casts one, the feather of Levitate by the priest and the feather of Slow Fall by the mage, a shaman's fish
// scales and fish oil; before the fix a mage's Light Feather was no reagent of the mage's and a shaman's Water Breathing and Water Walking reagents were not listed.
func TestOfflineBenchmarkSpellReagentKeep(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		item, class, spells string
		keep, before        bool
	}{
		{"Light Feather", "PRIEST", "Levitate", true, false},
		{"Light Feather", "MAGE", "Slow Fall", true, true},
		{"Light Feather", "WARRIOR", "", false, false},
		{"Shiny Fish Scales", "SHAMAN", "Water Breathing", true, true},
		{"Fish Oil", "SHAMAN", "Water Walking", true, true},
		{"Fish Oil", "MAGE", "", false, false},
		{"Maple Seed", "DRUID", "Rebirth", true, false},
		{"Symbol of Kings", "PALADIN", "Greater Blessings", true, false},
	} {
		c := character.Character{Class: tc.class}
		why := inventory.ClassKeepReason(c, tc.item)
		bad := ""
		if tc.keep && !strings.Contains(why, tc.spells) || !tc.keep && why != "" {
			bad = "the keep line is not the class's own spells"
		}
		got := why
		if got == "" {
			got = "no class keep line"
		}
		ref := "keep: your " + tc.spells + " use it up"
		if !tc.keep {
			ref = "no keep line: no spell of the class uses it"
		}
		out = append(out, prRow(fmt.Sprintf("%s in a %s's bags", tc.item, strings.ToLower(tc.class)), got, ref, srsKeepSrc, tc.before, bad))
	}
	finish(t, "advice-spellreagent-keep", "Offline class spell reagents: which class keeps which", out)
}

// TestOfflineBenchmarkAmmoRangedWeaponWordings: which ammunition a bow, a crossbow, a gun, a thrown weapon and a wand take, who may fire it and what holds it, asked in more wordings.
func TestOfflineBenchmarkAmmoRangedWeaponWordings(t *testing.T) {
	arrows, bullets := "Arrows the data lists:", "Bullets the data lists:"
	srsRun(t, "advice-ammo-weapon", "Offline ammunition by ranged weapon: more wordings", []cqCase{
		{q: "What ammo does a bow use?", side: "Alliance", class: "HUNTER", level: 20, want: []string{"a bow or crossbow fires arrows", arrows}, not: []string{bullets}, game: "a bow fires arrows", src: srsAmmoSrc},
		{q: "Does a gun use arrows or bullets?", side: "Alliance", class: "HUNTER", level: 20, want: []string{"a gun fires bullets", arrows, bullets}, game: "a gun fires bullets", src: srsAmmoSrc},
		{q: "What ammo does a crossbow use in Classic?", side: "Horde", class: "ROGUE", level: 30, want: []string{"a bow or crossbow fires arrows", arrows}, not: []string{bullets}, game: "a crossbow fires arrows", src: srsAmmoSrc},
		{q: "Do thrown weapons need ammo?", side: "Horde", class: "ROGUE", want: []string{"a thrown weapon and a wand need none", "the data holds no ammo for them"}, not: []string{arrows, bullets}, game: "a thrown weapon needs none", src: srsAmmoSrc},
		{q: "How do I equip a quiver?", side: "Horde", class: "HUNTER", level: 30, want: []string{"Quivers, ammo pouches and class bags:", "a quiver (container subclass 2) holds arrows"}, game: "a quiver goes in a bag slot and holds arrows", src: srsAmmoSrc},
		{q: "Can a warrior use a quiver?", side: "Horde", class: "WARRIOR", want: []string{"only a hunter, rogue or warrior fires ammo"}, game: "a warrior fires thrown, bows, crossbows and guns", src: srsAmmoSrc},
		{q: "What ammo pouch should a rogue with a gun buy?", side: "Alliance", class: "ROGUE", level: 40, want: []string{"an ammo pouch (subclass 3) holds bullets", "a gun fires bullets"}, game: "an ammo pouch holds bullets", src: srsAmmoSrc},
		{q: "Which quiver holds the most arrows?", side: "Horde", class: "HUNTER", want: []string{"Bag and bank size: the game data holds no bag slot count", "a quiver (container subclass 2) holds arrows"}, guide: true, game: "the biggest quiver; the slot count is in no table", src: srsAmmoSrc},
		{q: "Where do I buy bullets in Ironforge?", side: "Alliance", class: "HUNTER", level: 20, want: []string{bullets, "no ammo damage, bonus, stack size or vendor of its own"}, guide: true, game: "an Ironforge weapon vendor sells bullets; the dataset has no ammo vendor row", src: srsAmmoSrc},
		{q: "Can a mage fire arrows?", side: "Alliance", class: "MAGE", want: []string{"only a hunter, rogue or warrior fires ammo"}, game: "a mage fires no ammo", src: srsAmmoSrc},
	})
}

// srsBest is the highest ammo of a subclass (2 arrow, 3 bullet) at a level in the items rows, as the advisor words it.
func srsBest(t *testing.T, sub, level int64) string {
	t.Helper()
	rows, err := cqStore().Filter("items", store.Range{Column: "class_id", Min: int64(6), Max: int64(6)})
	if err != nil {
		t.Fatal(err)
	}
	best, bestLv := "", int64(-1)
	for _, r := range rows {
		lv := num(r["required_level"])
		if num(r["subclass_id"]) == sub && lv <= level && (lv > bestLv || lv == bestLv && text(r["name"]) > best) {
			best, bestLv = text(r["name"]), lv
		}
	}
	return fmt.Sprintf("%s (needs level %d)", best, bestLv)
}

// TestOfflineBenchmarkAmmoBestAtLevelRows: the highest arrow and bullet the advisor names at a level is the dataset's: the item row of the highest required level at or under it.
func TestOfflineBenchmarkAmmoBestAtLevelRows(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q     string
		level int
		sub   int64
		word  string
		class string
	}{
		{"What is the best arrow at level 40 for a hunter?", 40, 2, "arrows", "HUNTER"},
		{"What arrows can a level 25 rogue use?", 25, 2, "arrows", "ROGUE"},
		{"Which arrow is best at level 55?", 55, 2, "arrows", "HUNTER"},
		{"What bullets should a level 30 warrior buy?", 30, 3, "bullets", "WARRIOR"},
		{"What bullet do I use at level 15 with a gun?", 15, 3, "bullets", "HUNTER"},
		{"Which bullet is best at level 50?", 50, 3, "bullets", "HUNTER"},
	} {
		facts := cqFacts(tc.q, "Horde", tc.class, 60, nil)
		want := fmt.Sprintf("The highest %s the data lists at level %d: %s", tc.word, tc.level, srsBest(t, tc.sub, int64(tc.level)))
		bad := ""
		if !strings.Contains(facts, want) {
			bad = "the highest ammo is not the dataset's"
		}
		out = append(out, prRow(tc.q, ptxAround(facts, "The highest "+tc.word), "dataset items class 6: "+want, srsAmmoSrc, false, bad))
	}
	finish(t, "advice-ammo-level", "Offline ammunition: the highest arrow and bullet at a level", out)
}

// TestOfflineBenchmarkWeaponMasterWordings: where each class trains each weapon skill, asked in more wordings, names the Weapon Masters of the character's faction from weapon_masters.
func TestOfflineBenchmarkWeaponMasterWordings(t *testing.T) {
	srsRun(t, "advice-weaponmaster-wordings", "Offline weapon skill trainers: more wordings", []cqCase{
		{q: "Where do I train Bows as a Night Elf hunter?", side: "Alliance", class: "HUNTER", level: 10, want: []string{"teach Bows", "Ilyenia Moonfire in Darnassus for 10s"}, game: "Ilyenia Moonfire, Darnassus", src: srsMasterSrc},
		{q: "Where do Orc warriors train two-handed maces?", side: "Horde", class: "WARRIOR", level: 10, want: []string{"teach Two-Handed Maces", "Ansekhwa in Thunder Bluff, Lower Rise for 10s"}, game: "Ansekhwa, Thunder Bluff", src: srsMasterSrc},
		{q: "Which city has a Weapon Master for gnome rogues?", side: "Alliance", class: "ROGUE", level: 10, want: []string{"Weapon Masters of the character's faction and what each teaches", "Buliwyf Stonehand in Ironforge"}, not: []string{"Not in the data"}, game: "Ironforge and Darnassus for an Alliance rogue", src: srsMasterSrc, before: true},
		{q: "Where can a mage train wands?", side: "Horde", class: "MAGE", level: 10, want: []string{"Wands: the class starts knowing it and no Weapon Master teaches it"}, game: "mages start with Wands, no master teaches them", src: srsMasterSrc, before: true},
		{q: "Where do I train unarmed combat?", side: "Alliance", class: "WARRIOR", level: 10, want: []string{"Unarmed: every class starts knowing it and no Weapon Master teaches it"}, game: "Unarmed is known from the start; no trainer", src: srsMasterSrc, before: true},
		{q: "Where do rogues train throwing weapon skill?", side: "Horde", class: "ROGUE", level: 5, want: []string{"teach Thrown", "Hanashi or Sayoc in Orgrimmar, Valley of Honor for 10s"}, game: "Hanashi or Sayoc, Orgrimmar", src: srsMasterSrc},
		{q: "What level do I need to train polearms?", side: "Horde", class: "WARRIOR", level: 10, want: []string{"teach Polearms", "Archibald in Undercity, War Quarter for 1g (level 20)"}, game: "Polearms from level 20 for 1 gold", src: srsMasterSrc},
		{q: "Can a warlock use a crossbow?", side: "Horde", class: "WARLOCK", level: 10, want: []string{"the character's class cannot learn it"}, game: "a warlock has no Crossbows", src: srsMasterSrc},
		{q: "Can a paladin train fist weapons?", side: "Alliance", class: "PALADIN", level: 5, want: []string{"the character's class cannot learn it"}, not: []string{"Fist Weapons, "}, game: "a paladin has no Fist Weapons", src: srsMasterSrc},
		{q: "Is there a weapon master in Darnassus?", side: "Alliance", class: "HUNTER", level: 10, want: []string{"Weapon Masters of the character's faction in Darnassus", "Ilyenia Moonfire in Darnassus: Staves (10s), Bows (10s)"}, game: "Ilyenia Moonfire teaches staves, bows, daggers, thrown and fist weapons", src: srsMasterSrc},
		{q: "What does the weapon master in Stormwind City teach?", side: "Alliance", class: "WARRIOR", level: 5, want: []string{"Woo Ping in Stormwind City: Polearms (1g), One-Handed Swords (10s)"}, game: "Woo Ping: swords, staves, daggers, crossbows, polearms", src: srsMasterSrc},
		{q: "Where do priests train maces?", side: "Alliance", class: "PRIEST", level: 5, want: []string{"teach One-Handed Maces", "Buliwyf Stonehand in Ironforge for 10s"}, game: "Buliwyf Stonehand, Ironforge", src: srsMasterSrc},
	})
}

// srsRecipe is a recipe's row with its three skills, read at run time, and the colour line the advisor words from it.
func srsBands(t *testing.T, name string) (line string, learn, yellow, grey int) {
	t.Helper()
	r := rowByName(t, prTrade(), "recipes", name)
	learn, yellow, grey = int(num(r["learn_skill"])), int(num(r["yellow_skill"])), int(num(r["grey_skill"]))
	green := (yellow + grey) / 2
	return fmt.Sprintf("yellow %d to %d, green %d to %d, grey from %d", yellow, green-1, green, grey-1, grey), learn, yellow, grey
}

// TestOfflineBenchmarkSkillUpWordings: the colour bands of a named recipe, asked as when it stops giving skill, up to what skill it is worth making, or whether it still gives skill at a skill, are the
// recipe row's thresholds; before the fix a question put those ways named the recipe and got no bands.
func TestOfflineBenchmarkSkillUpWordings(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q, recipe string
		at        int // the skill the question gives, 0 for none
		before    bool
	}{
		{"When do I stop getting skill ups from Smelt Tin?", "Smelt Tin", 0, true},
		{"At what skill does Smelt Tin stop giving skill-ups?", "Smelt Tin", 0, false},
		{"Until what skill can I craft Rough Copper Vest to level up?", "Rough Copper Vest", 0, true},
		{"Is Smelt Tin still worth making at skill 70?", "Smelt Tin", 70, true},
		{"Does making Rough Bronze Leggings at skill 140 give skill?", "Rough Bronze Leggings", 140, true},
		{"At what point do Minor Healing Potion crafts give no more skill?", "Minor Healing Potion", 0, true},
		{"How long can I make Linen Bandage before it stops working for skill?", "Linen Bandage", 0, false},
		{"What is the last skill level that Copper Bracers gives a skill point?", "Copper Bracers", 0, false},
		{"What skill is Linen Bandage trivial at?", "Linen Bandage", 0, false},
		{"Is Bronze Tube yellow at 120?", "Bronze Tube", 120, false},
		{"Is Cooked Crab Claw green at 150?", "Cooked Crab Claw", 150, false},
		{"At what skill does Runecloth Bag turn yellow?", "Runecloth Bag", 0, false},
		{"When does Elixir of Fortitude turn yellow?", "Elixir of Fortitude", 0, false},
		{"At what skill does Gold Power Core turn yellow?", "Gold Power Core", 0, false},
	} {
		f := ask.SkillColorFacts(prTrade(), tc.q)
		want, learn, yellow, grey := srsBands(t, tc.recipe)
		green := (yellow + grey) / 2
		bad := ""
		if !strings.Contains(f, tc.recipe+" (") || !strings.Contains(f, want) {
			bad = "the recipe's bands are not the row's"
		}
		ref := fmt.Sprintf("dataset recipes %s: learn %d, yellow %d, grey %d: %s", tc.recipe, learn, yellow, grey, want)
		if tc.at > 0 {
			col := "orange"
			switch {
			case tc.at >= grey:
				col = "grey (no skill-up)"
			case tc.at >= green:
				col = "green"
			case tc.at >= yellow:
				col = "yellow"
			}
			ref += "; at skill " + fmt.Sprint(tc.at) + " it is " + col
			if !strings.Contains(f, "At skill "+fmt.Sprint(tc.at)+" it is "+col) {
				bad = "the colour at the skill is not the row's"
			}
		}
		out = append(out, prRow(tc.q, srsNamed(f), ref, srsColorSrc, tc.before, bad))
	}
	finish(t, "advice-skillup-wordings", "Offline profession skill-up colours: more wordings and the row's bands", out)
}

// TestOfflineBenchmarkSkillUpGuideSteps: the Forever leveling guides craft a recipe over a skill range (a step of recipe, skill from, skill to): the advisor's bands for that recipe are not grey at the
// skill the step ends one below and grey by the grey skill of the row, so a step never asks for a grey craft.
func TestOfflineBenchmarkSkillUpGuideSteps(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		recipe, guide string
		from, to      int
	}{
		{"Smelt Tin", "Mining leveling guide: Smelt Tin 65 to 75", 65, 75},
		{"Bronze Tube", "Engineering leveling guide: Bronze Tube 105 to 125", 105, 125},
		{"Linen Bandage", "First Aid leveling guide: Linen Bandage 1 to 40", 1, 40},
		{"Heavy Linen Bandage", "First Aid leveling guide: Heavy Linen Bandage 40 to 75", 40, 75},
		{"Minor Healing Potion", "First Aid leveling guide: Minor Healing Potion 1 to 75", 1, 75},
	} {
		inLast := ask.SkillColorFacts(prTrade(), fmt.Sprintf("What colour is %s at skill %d?", tc.recipe, tc.to-1))
		atEnd := ask.SkillColorFacts(prTrade(), fmt.Sprintf("What colour is %s at skill %d?", tc.recipe, tc.to))
		_, learn, _, grey := srsBands(t, tc.recipe)
		bad := ""
		if strings.Contains(inLast, "(no skill-up)") {
			bad = "the last skill of the guide's step is grey"
		}
		if tc.from < learn && !strings.Contains(inLast, "(the learn skill is the data's own estimate)") {
			bad = "the step starts below the row's learn skill and the row's learn skill is no estimate"
		}
		if grey < tc.to {
			bad = fmt.Sprintf("the row's grey skill %d is under the step's end %d", grey, tc.to)
		}
		out = append(out, prRow(tc.guide+": colour at the step's last skill and at its end", fmt.Sprintf("at %d: %s | at %d: %s", tc.to-1, srsLastLine(inLast), tc.to, srsLastLine(atEnd)),
			fmt.Sprintf("the guide crafts it from %d to %d: not grey at %d; row grey skill %d", tc.from, tc.to, tc.to-1, grey), srsColorSrc, false, bad))
	}
	finish(t, "advice-skillup-guide-steps", "Offline profession skill-up colours: the guides' craft steps are not grey", out)
}

// srsNamed is the recipe lines of the colour facts, "no colour line" when the question got none.
func srsNamed(f string) string {
	if _, rest, ok := strings.Cut(f, "Recipes named:\n"); ok {
		return rest
	}
	if f == "" {
		return "no colour line"
	}
	return "the colour rule and no recipe line"
}

func srsLastLine(s string) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	return l[len(l)-1]
}

// TestOfflineBenchmarkSkillUpFlatRows: a recipe whose row gives the same yellow and grey skill (the smelting of Mithril and Thorium) has no yellow or green band; the advisor says the row may be incomplete and
// names no yellow or green band, where before it said its orange runs from 250 to 249. The game gives the smelting of Mithril and Thorium bands between the skill it is learned at and grey, so those rows are a data
// gap; a recipe that really goes from orange to grey is worded the same way and left to a guide page.
func TestOfflineBenchmarkSkillUpFlatRows(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ q, recipe string }{
		{"When is Thorium Bar grey at skill 300?", "Smelt Thorium"},
		{"When does Smelt Mithril go grey?", "Smelt Mithril"},
	} {
		f := ask.SkillColorFacts(prTrade(), tc.q)
		_, learn, yellow, grey := srsBands(t, tc.recipe)
		bad := ""
		if yellow < grey || !strings.Contains(f, tc.recipe+" (Mining): the row gives yellow at") || !strings.Contains(f, "(a data gap): name no yellow or green band") || strings.Contains(f, "orange runs from about 250 to 249") {
			bad = "the flat row is not said to be a data gap"
		}
		row := prRow(tc.q, srsNamed(f), fmt.Sprintf("dataset recipes %s: learn %d, yellow %d, grey %d (no band between yellow and grey)", tc.recipe, learn, yellow, grey), srsColorSrc, true, bad)
		if row.result == "match" {
			row.result = "differ (data): the row's yellow and grey skills are equal, so it holds no yellow or green band; the guides and the game hold them"
		}
		out = append(out, row)
	}
	finish(t, "advice-skillup-flat-rows", "Offline profession skill-up colours: a row with no band", out)
}
