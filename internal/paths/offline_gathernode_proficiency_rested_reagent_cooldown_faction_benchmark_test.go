package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline gathering node skill and zone, armor and weapon proficiency by class, rested experience, class reagent vendor, profession cooldown and faction-specific trainer recheck: what the advisor puts in
// front of the model when a player asks, in words the earlier benchmarks did not use, what skill a mining, herbalism or skinning node needs and where to gather at a skill, which class wears which armor and
// uses which weapon and when, how rested experience builds, where a class reagent is sold, how long a transmute, Mooncloth or the Salt Shaker waits, and which trainer or Weapon Master a side uses, beside the
// dataset's rows and the Forever guides' recorded values. The dataset holds the Mining and Herbalism node rows it was built with (gather nodes: Copper, Tin, Silver and Iron veins; Peacebloom, Silverleaf, Earthroot
// and Briarthorn), the wow-professions guide's gathering steps with the skills in their notes, the skinning rule, the weapon skills each class learns, the profession and Weapon Master rows by side, and
// no armor proficiency table, no rested XP rule, no crafting cooldown and no class reagent vendor row. No browser was used, so a guide value is checked as "the advisor states what the dataset or the guide
// rows hold, says what they lack, names no value from memory and offers the guide lookup"; a row whose value the data lacks is a data finding, marked "(data)". A row marked "before" gave the model a wrong
// line, no line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	gnfNodeSrc    = "dataset gather nodes (skill, zones) and the wow-professions guide's gathering steps; game: Tin Vein 65, Silver Vein 75, Iron Deposit 125, Briarthorn 70, Earthroot 15, Kingsblood 125, Liferoot 150 (the Forever mining and herbalism guides)"
	gnfSkinSrc    = "dataset skinning rule (5 a level from level 20; level 11 needs 10, then 10 more a level); game: the Forever skinning guide"
	gnfArmorSrc   = "game armor proficiency (plate and mail from level 40; shields: warrior, paladin, shaman), the advisor's class rules; the dataset holds no armor proficiency table"
	gnfWeaponSrc  = "dataset weapon_skills (learnable per class) and weapon_masters (city, skills, cost); game: the Forever class guides"
	gnfRestedSrc  = "dataset: no rested XP rule; game: rested XP builds while resting in an inn or a city and logged out (Warcraft Wiki, Rested); the capture holds the character's own points"
	gnfCooldnSrc  = "dataset recipes: no cooldown flag or length; game: a transmute waits a day, Mooncloth four days, the Salt Shaker a day (the Forever alchemy, tailoring and engineering guides)"
	gnfVendorSrc  = "dataset vendor_sources and items (a vendor offer row, price); game: each capital has a reagent vendor for its classes (the Forever class guides)"
	gnfFactionSrc = "dataset trainers and weapon_masters by faction (NPC, city, zone); game: each side has its own trainers in its own cities (the Forever profession guides)"

	gnfRestedLine   = "Rested XP: the game data holds no rested XP rule"
	gnfCooldownLine = "Crafting cooldowns: the game data holds no crafting cooldown"
	gnfNotInData    = "Not in the data:"
	gnfArmorHead    = "Weapon and armor rules by class"
	gnfNodeHead     = "Gathering nodes (the skill each needs and where it is found, from the game data; answer from these):"
	gnfNoRow        = "the node table has no row for it"
)

// gnfFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, for the character that puts it.
func gnfFacts(c mrcCase) string {
	ds := pcbStore()
	side, class, lv := c.side, c.class, c.level
	if side == "" {
		side = "Horde"
	}
	if class == "" {
		class = "MAGE"
	}
	if lv == 0 {
		lv = 40
	}
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv}
	var parts []string
	for _, f := range []string{ask.WeaponFacts(ch, ds, c.q), ask.GatherFacts(ds, c.q), ask.RecipeSkillFacts(ds, c.q), ask.ProfessionToolFacts(ds, c.q), ask.MaterialUseFacts(ds, c.q), ask.LimitFacts(c.q),
		ask.GuideGapFacts(c.q), ask.PlaceMissFacts(ds, nil, c.q), ask.TrainerWhereFacts(ch, c.q), ask.ProfessionTrainerFacts(ch, ds, c.q), ask.ProfessionRankFacts(ch, ds, c.q),
		ask.ProficiencyFacts(ch, ds, c.q), ask.XPFacts(ch, c.q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// gnfRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func gnfRun(t *testing.T, area, title string, cases []mrcCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := gnfFacts(tc)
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

// TestOfflineBenchmarkGatherNodeSkillZone: the skill a mining or herbalism node needs and where it is found, at a skill, for the nodes the dataset holds, for a node only the guide holds (its skill is the guide's
// note), and for a node neither holds (the line says so and no other node answers for it).
func TestOfflineBenchmarkGatherNodeSkillZone(t *testing.T) {
	node := func(q, side, want, ref string, guide bool) mrcCase {
		return mrcCase{q: q, side: side, want: []string{gnfNodeHead, want}, not: []string{gnfNotInData}, guide: guide, ref: ref, src: gnfNodeSrc}
	}
	cases := []mrcCase{
		node("What mining skill do I need to mine Tin Vein?", "Horde", "Tin Vein: needs Mining 65", "dataset gather node: Tin Vein, Mining 65 (game 65)", true),
		node("At what skill can I start mining Iron Deposits?", "Horde", "Iron Deposit: needs Mining 125", "dataset gather node: Iron Deposit, Mining 125 (game 125)", true),
		node("Where do I pick Briarthorn as a new herbalist?", "Alliance", "Briarthorn: needs Herbalism 70; found in Hillsbrad Foothills, The Barrens", "dataset gather node: Briarthorn, Herbalism 70 (game 70)", true),
		node("Which zone is best for Earthroot at skill 20?", "Alliance", "At Herbalism 20: can gather Earthroot.", "dataset gather node: Earthroot, Herbalism 15; the guide's zones for Herbalism 1 to 70", true),
		node("I have 150 mining, what can I mine?", "Horde", "At Mining 150: can gather Copper Vein, Tin Vein, Silver Vein, Iron Deposit.", "dataset gather nodes up to Mining 150 (game: Gold Vein needs 155)", true),
		node("I have 100 herbalism, which herbs can I pick?", "Horde", "At Herbalism 100: can gather Peacebloom, Silverleaf, Earthroot, Briarthorn.", "dataset gather nodes up to Herbalism 100 (game: Bruiseweed needs 100, no row)", true),
		node("What herbalism skill does Kingsblood need?", "Horde", "its note says it needs Herbalism 125", "guide step note: Kingsblood needs Herbalism 125 (game 125); no node row", true),
		node("Best zone to gather Liferoot?", "Horde", "its note says it needs Herbalism 150", "guide step note: Liferoot needs Herbalism 150 (game 150); no node row", true),
		node("What herbalism level for Stranglekelp?", "Horde", "its note says it needs Herbalism 85", "guide step note: Stranglekelp needs Herbalism 85 (game 85); no node row", true),
		{q: "Which zone has Silver Vein for a skill of 80?", side: "Horde", want: []string{"Silver Vein: needs Mining 75", "At Mining 80: can gather Silver Vein."}, not: []string{gnfNotInData}, guide: true,
			ref: "dataset gather node: Silver Vein, Mining 75 (game 75); a node the table holds is no place the data lacks", src: gnfNodeSrc, before: true},
		{q: "Where is the best place to mine Mithril at 175 skill?", side: "Alliance", want: []string{"Mithril Ore: " + gnfNoRow, "Mining 175 to 245 in The Hinterlands, Tanaris"}, not: []string{gnfNotInData}, guide: true,
			ref: "guide step: Mithril Ore at Mining 175 to 245 in The Hinterlands, Tanaris (game: Mithril needs 175)", src: gnfNodeSrc, before: true, data: "the node table has no Mithril Ore row and the guide's step gives no skill; the game's is 175"},
		{q: "What skill do I need to pick Sungrass?", side: "Horde", want: []string{"Sungrass: " + gnfNoRow, "Herbalism 230 to 270 in The Hinterlands"}, guide: true,
			ref: "guide step: Sungrass at Herbalism 230 to 270 (game: Sungrass needs 230)", src: gnfNodeSrc, data: "no node row and no skill in the guide's note; the game's is 230"},
		{q: "What mining level for Thorium?", side: "Horde", want: []string{"Thorium Ore: " + gnfNoRow}, guide: true,
			ref: "guide step: Thorium Ore at Mining 245 to 275 (game: Thorium needs 230)", src: gnfNodeSrc, data: "no node row and no skill in the guide's note; the game's is 230"},
		{q: "What is the lowest skill to mine Gold Vein?", side: "Horde", want: []string{"Gold Ore: " + gnfNoRow, "Mining 125 to 175"}, guide: true,
			ref: "guide step: Gold Ore at Mining 125 to 175 (game: Gold Vein needs 155)", src: gnfNodeSrc, data: "no node row and no skill in the guide's note; the game's is 155"},
		{q: "Which Mageroyal zones are best at skill 50?", side: "Horde", want: []string{"Mageroyal: " + gnfNoRow, "Herbalism 70 to 115"}, guide: true,
			ref: "guide step: Mageroyal at Herbalism 70 to 115 (game: Mageroyal needs 50)", src: gnfNodeSrc, data: "no node row and no skill in the guide's note; the game's is 50"},
		{q: "What herb skill for Grave Moss?", side: "Horde", want: []string{"grave moss: the node table and the wow-professions guide route hold no row for it"}, guide: true,
			ref: "no node row and no guide step: the line says so before the herbs the table does hold (game: Grave Moss needs 120)", src: gnfNodeSrc, before: true, data: "no node row and no guide step for Grave Moss; the game's skill is 120"},
	}
	gnfRun(t, "advice-gather-node-skill-zone", "Offline gathering nodes: the skill and zones of the node rows, the guide's notes, and a node neither holds", cases)
}

// TestOfflineBenchmarkGatherSkinningSkill: the skill a creature of a level needs to be skinned, by the dataset's rule.
func TestOfflineBenchmarkGatherSkinningSkill(t *testing.T) {
	skin := func(q, want, ref string) mrcCase {
		return mrcCase{q: q, want: []string{"Skinning (the game data's rule", want}, ref: ref, src: gnfSkinSrc}
	}
	cases := []mrcCase{
		skin("What skinning skill do I need for level 40 beasts?", "A level 40 creature needs Skinning 200.", "5 a level from level 20: level 40 needs 200 (game 200)"),
		skin("What skill to skin a level 50 raptor?", "A level 50 creature needs Skinning 250.", "5 a level from level 20: level 50 needs 250 (game 250)"),
		skin("Skinning skill needed for a level 12 wolf", "A level 12 creature needs Skinning 20.", "level 11 needs 10, then 10 more a level: level 12 needs 20 (game 20)"),
		skin("What can a level 20 skinner skin?", "A level 20 creature needs Skinning 100.", "level 20 needs 100 (game 100)"),
	}
	gnfRun(t, "advice-gather-skinning-skill", "Offline skinning: the skill a creature's level needs", cases)
}

// TestOfflineBenchmarkProficiencyByClassLevel: the armor a class wears and the level it changes at, the weapons it learns and where each side trains them, in wordings the earlier benchmarks did not use.
func TestOfflineBenchmarkProficiencyByClassLevel(t *testing.T) {
	armor := func(q, class, want string, not ...string) mrcCase {
		return mrcCase{q: q, side: "Alliance", level: 40, want: []string{gnfArmorHead, "- " + class + ":", want}, not: not, ref: "game: " + want, src: gnfArmorSrc}
	}
	cases := []mrcCase{
		armor("At what level does a paladin start wearing plate?", "Paladin", "Armor: mail until level 40, then plate."),
		armor("At what level do hunters switch to mail armor?", "Hunter", "Armor: leather until level 40, then mail."),
		armor("Do shamans ever get plate?", "Shaman", "Armor: leather until level 40, then mail.", "then plate"),
		armor("Can rogues equip mail at all?", "Rogue", "Armor: leather at every level.", "until level"),
		armor("What armor can a Paladin wear at level 20?", "Paladin", "Armor: mail until level 40, then plate. Can carry a shield."),
		{q: "Which classes get plate?", side: "Horde", level: 20, want: []string{gnfArmorHead, "- Warrior:", "- Paladin:", "Armor: mail until level 40, then plate."}, ref: "game: warrior and paladin plate at level 40, every other class less; all the classes' lines answer it",
			src: gnfArmorSrc, before: true},
		{q: "What weapons are druids allowed to equip?", side: "Horde", class: "DRUID", level: 10, want: []string{"The class can learn: Daggers, Fist Weapons, One-Handed Maces, Polearms, Staves, Two-Handed Maces."},
			ref: "dataset weapon_skills: druid learns Daggers, Fist Weapons, One-Handed Maces, Polearms, Staves, Two-Handed Maces (game: the same)", src: gnfWeaponSrc},
		{q: "What can priests wield?", side: "Horde", class: "PRIEST", level: 10, want: []string{"The class can learn: Daggers, One-Handed Maces, Staves, Wands."}, ref: "dataset weapon_skills: priest learns Daggers, One-Handed Maces, Staves, Wands (game: the same)", src: gnfWeaponSrc},
		{q: "What weapons are warriors allowed to equip?", side: "Horde", class: "WARRIOR", level: 10, want: []string{"The class can learn: Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Maces, One-Handed Swords, Polearms, Staves, Thrown, Two-Handed Axes, Two-Handed Maces, Two-Handed Swords."},
			ref: "dataset weapon_skills: the warrior's fourteen (game: the same)", src: gnfWeaponSrc},
		{q: "Where can I train bows as Horde?", side: "Horde", class: "HUNTER", level: 10, want: []string{"Hanashi or Sayoc in Orgrimmar, Valley of Honor for 10s"}, not: []string{"Woo Ping", "Ilyenia"}, ref: "dataset weapon_masters: Hanashi, Sayoc in Orgrimmar teach Bows for 10s (game: the same)", src: gnfWeaponSrc},
		{q: "Where do I train two-handed swords as a warrior?", side: "Alliance", class: "WARRIOR", level: 10, want: []string{"Woo Ping in Stormwind City for 10s"}, not: []string{"Archibald"}, ref: "dataset weapon_masters: Woo Ping in Stormwind City teaches Two-Handed Swords for 10s (game: the same)", src: gnfWeaponSrc},
		{q: "Where do I learn daggers?", side: "Alliance", class: "ROGUE", level: 10, want: []string{"Ilyenia Moonfire in Darnassus for 10s; Woo Ping in Stormwind City for 10s"}, not: []string{"Archibald", "Sayoc"}, guide: true,
			ref: "dataset weapon_masters: Ilyenia Moonfire in Darnassus, Woo Ping in Stormwind City teach Daggers for 10s (game: the same)", src: gnfWeaponSrc},
		{q: "What is the Horde equivalent of the Stormwind weapon master?", side: "Horde", level: 10, want: []string{"lists no Weapon Master of the character's faction in Stormwind", "Orgrimmar, Thunder Bluff, Undercity"}, ref: "dataset weapon_masters: Horde masters stand in Orgrimmar, Thunder Bluff, Undercity (game: the same)", src: gnfWeaponSrc},
	}
	gnfRun(t, "advice-proficiency-class-level", "Offline armor and weapon proficiency by class and level, and the Weapon Masters of each side", cases)
}

// TestOfflineBenchmarkRestedXPWordings: how long, where and whether rested experience builds, in wordings the earlier benchmarks did not use: the line says the data holds no rule and gives no figure.
func TestOfflineBenchmarkRestedXPWordings(t *testing.T) {
	rested := func(q string, before bool) mrcCase {
		return mrcCase{q: q, side: "Horde", level: 10, want: []string{gnfRestedLine}, not: []string{gnfNotInData}, guide: true, ref: "the dataset holds no rested XP rule: say so, give no rate, cap or hours", src: gnfRestedSrc, before: before}
	}
	cases := []mrcCase{
		{q: "How long to fully rest at level 30?", side: "Horde", level: 10, want: []string{gnfRestedLine}, not: []string{gnfNotInData}, guide: true, ref: "the dataset holds no rested XP rule: say so, give no hours", src: gnfRestedSrc, before: true},
		{q: "Is rested XP better in an inn or a city?", side: "Alliance", level: 10, want: []string{gnfRestedLine}, not: []string{gnfNotInData}, guide: true, ref: "the dataset holds no rested XP rule; \"XP\" is no place the data lacks", src: gnfRestedSrc, before: true},
		rested("How many hours until I am fully rested?", false),
		rested("How long does it take for rested XP to build up?", false),
		rested("Do I get rested bonus from killing mobs?", false),
		rested("What does the rested bar mean?", false),
		rested("Is it worth logging out in Orgrimmar for rested?", false),
		rested("What is the rested experience bonus percentage?", false),
		rested("Does resting in a capital give rested XP?", false),
	}
	gnfRun(t, "advice-rested-xp-wordings", "Offline rested experience: the data holds no rule, said without a figure", cases)
}

// TestOfflineBenchmarkCraftCooldownWordings: the cooldown of a transmute, Mooncloth or the Salt Shaker, asked by how often, how many a day or how soon again: the dataset holds no cooldown, so each row is a data
// finding and the line gives no length.
func TestOfflineBenchmarkCraftCooldownWordings(t *testing.T) {
	cd := func(q string, before bool, ref string) mrcCase {
		return mrcCase{q: q, side: "Horde", level: 40, want: []string{gnfCooldownLine}, not: []string{"1 day", "4 days", "24 hours", "96 hours"}, guide: true, ref: ref, src: gnfCooldnSrc, before: before,
			data: "the data holds no crafting cooldown length; the game's is " + strings.SplitN(ref, "game ", 2)[1]}
	}
	cases := []mrcCase{
		cd("How long before I can make another Mooncloth?", false, "no cooldown row; game 4 days (Mooncloth)"),
		cd("Can I craft Arcanite twice in a row?", true, "no cooldown row; game 1 day (Transmute: Arcanite)"),
		cd("When can I transmute again?", false, "no cooldown row; game 1 day (any transmute)"),
		cd("Does the Salt Shaker reset daily?", false, "no cooldown row; game 1 day (Salt Shaker)"),
		cd("Which tailoring recipe has a four day cooldown?", false, "no cooldown row; game 4 days (Mooncloth)"),
	}
	gnfRun(t, "advice-craft-cooldown-wordings", "Offline profession cooldowns: no length from memory; the data lacks it", cases)
}

// TestOfflineBenchmarkFactionTrainers: a profession trainer or Weapon Master by side: the advisor names the trainers of the character's own faction and none of the other's.
func TestOfflineBenchmarkFactionTrainers(t *testing.T) {
	cases := []mrcCase{
		{q: "Which city has the Alliance enchanting trainer?", side: "Alliance", want: []string{"Lucan Cordell in Stormwind City"}, not: []string{"Horde"}, guide: true, ref: "dataset trainers: Lucan Cordell in Stormwind City (Alliance Journeyman enchanting)", src: gnfFactionSrc},
		{q: "Where is the Alliance alchemy trainer in Stormwind?", side: "Alliance", want: []string{"Lilyssia Nightbreeze in Stormwind City"}, not: []string{"Horde"}, ref: "dataset trainers: Lilyssia Nightbreeze in Stormwind City (Alliance Journeyman alchemy)", src: gnfFactionSrc},
		{q: "Where is the leatherworking trainer for Horde?", side: "Horde", want: []string{"Karolek in Orgrimmar", "Arthur Moore in Undercity"}, not: []string{"For Alliance"}, ref: "dataset trainers: Karolek in Orgrimmar, Arthur Moore in Undercity (Horde Journeyman leatherworking)", src: gnfFactionSrc},
		{q: "Where do I learn first aid as Horde?", side: "Horde", want: []string{"Balai Lok'Wein in Dustwallow Marsh"}, not: []string{"Deneb Walker"}, guide: true, ref: "dataset trainers: Balai Lok'Wein in Dustwallow Marsh (Horde Expert first aid)", src: gnfFactionSrc},
		{q: "Where do I learn first aid as Alliance?", side: "Alliance", want: []string{"Deneb Walker in Arathi Highlands"}, not: []string{"Balai Lok'Wein"}, guide: true, ref: "dataset trainers: Deneb Walker in Arathi Highlands (Alliance Expert first aid)", src: gnfFactionSrc},
		{q: "Where do I learn tailoring in Ironforge?", side: "Alliance", want: []string{"In Ironforge the dataset places Journeyman: Jormund Stonebrow."}, guide: true, ref: "dataset trainers: Jormund Stonebrow in Ironforge (Alliance Journeyman tailoring)", src: gnfFactionSrc},
		{q: "Where do I learn engineering as Alliance?", side: "Alliance", want: []string{"Lilliam Sparkspindle in Stormwind City", "Trixie Quikswitch in Ironforge"}, guide: true, ref: "dataset trainers: Lilliam Sparkspindle in Stormwind City, Trixie Quikswitch in Ironforge (Alliance Journeyman engineering)", src: gnfFactionSrc},
	}
	gnfRun(t, "advice-faction-trainers", "Offline faction-specific trainers: the character's own side's NPCs", cases)
}

// TestOfflineBenchmarkClassReagentVendors: where a class reagent is sold: the vendor offers the dataset lists as the rows give them, and a reagent with no offer row is said to be a gap in the data, never a made-up vendor.
func TestOfflineBenchmarkClassReagentVendors(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct{ item, class, ask string }{
		{"Rune of Teleportation", "mage", "Where can I buy Rune of Teleportation?"}, {"Rune of Portals", "mage", "Where do I buy Rune of Portals?"}, {"Sacred Candle", "priest", "Which vendor sells Sacred Candles?"},
		{"Wild Thornroot", "druid", "Where to buy Wild Thornroot?"}, {"Maple Seed", "druid", "Where do I buy Maple Seed?"}, {"Infernal Stone", "warlock", "Which vendor sells Infernal Stones?"},
		{"Symbol of Divinity", "paladin", "Who sells Symbol of Divinity?"}, {"Blinding Powder", "rogue", "Where do I get blinding powder?"},
	} {
		res := vendors.Search(pcbStore(), nil, vendors.Query{Text: tc.item})
		ref := "dataset vendor_sources: an offer row for the reagent (game: a " + tc.class + " reagent vendor of each capital sells it)"
		bad, data := "", false
		switch {
		case len(res.Found) == 0 && strings.Contains(res.Gap, "gap in the data, not proof"):
			data = true // the snapshot holds no offer row: the game's reagent vendors and the guides sell it
		case len(res.Found) == 0 && !strings.Contains(res.Text, tc.item):
			bad = "neither an offer nor the gap line is given"
		case !ask.GuideLookup(tc.ask):
			bad = "no guide page offered"
		}
		if data && !ask.GuideLookup(tc.ask) {
			bad, data = "no guide page offered", false
		}
		if data {
			bad = "the snapshot holds no vendor offer row for the reagent; the game's reagent vendors and the guides sell it (data)"
		}
		got := res.Text
		if got == "" {
			got = res.Gap
		}
		out = append(out, prRow(tc.ask, got, ref, gnfVendorSrc, false, bad))
	}
	finish(t, "advice-class-reagent-vendors", "Offline class reagent vendors: the offers the dataset lists, and a gap said as a gap", out)
}
