package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline rogue, priest and mage class quest, tailoring and enchanting skill-up, cloth, leather, mail and plate armor tier, trinket, ring and neck slot, and faction mount recheck: what the advisor puts in
// front of the model when a player asks, in words the earlier benchmarks did not use, which quests and spells the rogue, priest and mage have at which level, which armor type a class wears and at what level it
// gains the heavier one, what to wear in the neck, finger and trinket slots, what to craft or enchant to raise tailoring and enchanting and when a recipe stops giving skill-ups, and what the racial mounts and
// the riding skill ask, beside the dataset's rows and the game's own values the earlier benchmarks cite (the Forever class and wow-professions guides, the Warcraft Wiki pages), with no network and no browser.
// The dataset holds the level of every class spell (class_spells), every recipe with its learn, yellow and grey skill (recipes), the wow-professions skill-up route (profession_routes) and a mount as an item
// row (required level, binding, buy price); it holds no rogue, priest or mage class quest (quests_observed carries the warlock, paladin and hunter only), no Pick Lock spell, no armor proficiency table, no
// best-in-slot list, no riding skill, trainer or cost and no race requirement for a mount, so a case it cannot answer checks that the advisor says so, names nothing from memory and lets the model read a
// guide page: the difference is the dataset's, marked "(data)". A row marked "before" gave the model a wrong line, no line or the wrong kind of line before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	rpmQuestSrc  = "dataset class_spells (level of each rank) and quests_observed (no Rogue, Priest or Mage heading); game: the Forever rogue, priest and mage guides (the Poisons quest at 20, Pick Lock at 16; priests and mages have racial and city spells, no class quest line)"
	rpmArmorSrc  = "advisor class armor ladder (cloth: priest, mage, warlock; leather: rogue, druid, and hunter and shaman until 40; mail: hunter and shaman from 40, warrior and paladin until 40; plate: warrior and paladin from 40); the dataset holds no armor proficiency table; game: Warcraft Wiki armor proficiency"
	rpmJewelSrc  = "dataset items (slot rows: neck 2, finger 11, trinket 12; no unique flag, no best-in-slot list); game: two finger slots and two trinket slots, any class may wear them (Warcraft Wiki, Equipment slot; Icy Veins WoW Forever gear guides)"
	rpmSkillSrc  = "dataset recipes (learn_skill, yellow_skill, grey_skill), profession_routes (the wow-professions.com route), trainer_spells; game: the wow-professions guides' tailoring and enchanting routes"
	rpmMountSrc  = "dataset items (class 15, subclass 5: required_level, bonding, buy_price), no riding skill, trainer or cost row; game: Apprentice Riding at level 40, Journeyman Riding at level 60 (Warcraft Wiki, Riding)"
	rpmQuietLine = "no such question: the line must not be added"

	rpmNoQuest  = "Class quests players reported for the "
	rpmBestLine = "Best in slot gear:"
	rpmRideLine = "Riding and mounts:"
	rpmLevelsAt = "Learned at level "
)

// rpmCase is one question put by a character of a side, class and level (with a profession and skill for a leveling question): the markers its facts must carry and must not, whether a guide page may be read
// (1 yes, -1 no, 0 not checked), and the dataset and game values it is compared with.
type rpmCase struct {
	q, side, class string
	level          int
	prof           string
	skill          int
	want, not      []string
	guide          int
	ref, src       string
	data           string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker, had a wrong one or the guide lookup was off
}

var (
	rpmOnce  sync.Once
	rpmCache store.DataStore
)

// rpmMounts is the consumables snapshot (the mount item rows), read once, beside the snapshots pcbStore holds.
func rpmMounts() store.DataStore {
	rpmOnce.Do(func() { rpmCache = store.New(ptxMix{store.DirSource("../../testdata/consumables_snapshot")}) })
	return rpmCache
}

// rpmFacts is every facts line the ask path adds for the kinds of question here, in the order it adds them, for the character that puts it.
func rpmFacts(c rpmCase) string {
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
	if c.prof != "" {
		ch = tsChar(side, lv, tsSkill{c.prof, c.skill, 300})
		ch.Class = class
	}
	fs := []string{ask.WeaponFacts(ch, ds, c.q)}
	if c.prof != "" {
		fs = append(fs, ask.ProfessionPlanFacts(ch, ds, c.q))
	}
	fs = append(fs, ask.ItemTooltipFacts(rpmMounts(), c.q), ask.ItemSlotFacts(ds, c.q), ask.SkillColorFacts(ds, c.q), ask.MaterialUseFacts(ds, c.q), ask.LimitFacts(c.q), ask.NamedQuestFacts(ds, c.q),
		ask.ClassQuestRowFacts(ch, ds, c.q), ask.GuideGapFacts(c.q), ask.TrainerWhereFacts(ch, c.q), ask.ProfessionTrainerFacts(ch, ds, c.q), ask.ProfessionRankFacts(ch, ds, c.q),
		ask.StandingFacts(ch, c.q), ask.ProficiencyFacts(ch, ds, c.q), ask.SpellFacts(ch, ds, c.q), ask.PortalFacts(ch, ds, c.q))
	var parts []string
	for _, f := range fs {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// rpmRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func rpmRun(t *testing.T, area, title string, cases []rpmCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := rpmFacts(tc)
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
		if g := pcbGuide(tc.q); bad == "" && tc.guide != 0 && (tc.guide > 0) != g {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide > 0)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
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

// rpmChunk runs the n-th group of per questions of a table, so each test stays inside the per-test time cap.
func rpmChunk(t *testing.T, area, title string, cases []rpmCase, n, per int) {
	t.Helper()
	lo, hi := n*per, n*per+per
	if hi > len(cases) {
		hi = len(cases)
	}
	rpmRun(t, area, title, cases[lo:hi])
}

// rpmClassQuestCases: the rogue, priest and mage spell levels from class_spells, and the class quests the dataset has no row for.
func rpmClassQuestCases() []rpmCase {
	spell := func(q, class, side string, lv int, want, ref string, guide int) rpmCase {
		return rpmCase{q: q, side: side, class: class, level: lv, want: []string{cqrLevelHdr, want}, guide: guide, ref: ref, src: rpmQuestSrc}
	}
	none := func(q, class, side string, lv int, c2, game string) rpmCase {
		return rpmCase{q: q, side: side, class: class, level: lv, want: []string{rpmNoQuest + c2 + " (quests_observed, heading \"" + strings.ToUpper(c2[:1]) + c2[1:] + "\"" + cqrNoRows + c2 + " class quest"}, guide: 1,
			ref: "dataset quests_observed: no " + c2 + " class quest; the line says so and names none", src: rpmQuestSrc, data: "no " + c2 + " class quest row; the game's: " + game}
	}
	return []rpmCase{
		none("What rogue class quests are there at level 10?", "ROGUE", "Alliance", 10, "rogue", "the Poisons quest at level 20"),
		{q: "At what level do rogues get the poisons quest?", side: "Horde", class: "ROGUE", level: 20, want: []string{"Rogue poisons:", rpmNoQuest + "rogue"}, guide: 1,
			ref: "dataset: the Poisons recipe rows, no rogue level for Poisons and no rogue quest row", src: rpmQuestSrc, data: "no level at which a rogue learns Poisons; the game's Poisons quest is level 20"},
		{q: "What level does a rogue learn Pick Lock?", side: "Horde", class: "ROGUE", level: 20, want: []string{"Lockpicking:"}, not: []string{"- Pick Lock (rogue)"}, guide: 1,
			ref: "dataset class_spells: no Pick Lock row; the line says so", src: rpmQuestSrc, data: "no Pick Lock row; the game teaches it at level 16"},
		spell("What level does a rogue learn Sap?", "ROGUE", "Alliance", 20, "- Sap (rogue): Rank 1 level 10; Rank 2 level 28; Rank 3 level 48.", "dataset class_spells: Sap ranks at 10, 28 and 48 (game 10, 28, 48)", -1),
		none("What priest class quests are there?", "PRIEST", "Alliance", 20, "priest", "no class quest line (the priest's racial spells are the quests of a race)"),
		spell("What is the level of the priest Desperate Prayer quest?", "PRIEST", "Alliance", 8, "- Desperate Prayer (priest): Rank 1 level 10;", "dataset class_spells: Desperate Prayer rank 1 at 10 (game 10); quests_observed: no priest row", 1),
		spell("At what level does a priest get Resurrection?", "PRIEST", "Horde", 20, "- Resurrection (priest): Rank 1 level 10; Rank 2 level 22;", "dataset class_spells: Resurrection rank 1 at 10, rank 2 at 22 (game 10, 22)", 0),
		spell("What level does a priest learn Mind Control?", "PRIEST", "Horde", 30, "- Mind Control (priest): Rank 1 level 30;", "dataset class_spells: Mind Control rank 1 at 30 (game 30)", -1),
		none("What mage class quests are there?", "MAGE", "Alliance", 20, "mage", "no class quest line; the teleport and portal spells are learned from the class trainer"),
		spell("What level can mages learn Teleport: Stormwind?", "MAGE", "Alliance", 20, "- Teleport: Stormwind (mage): level 20.", "dataset class_spells: Teleport: Stormwind at 20 (game 20)", -1),
		spell("What level does a mage get Polymorph?", "MAGE", "Horde", 20, "- Polymorph (mage): Rank 1 level 8; Rank 2 level 20;", "dataset class_spells: Polymorph rank 1 at 8, rank 2 at 20 (game 8, 20)", -1),
		{q: "Is there a mage quest at level 20 to learn teleport?", side: "Alliance", class: "MAGE", level: 20, want: []string{rpmNoQuest + "mage", "Stormwind: Teleport level 20, Portal level 40"}, guide: 1,
			ref: "dataset class_spells: Teleport at 20 and Portal at 40 for each city; quests_observed: no mage row", src: rpmQuestSrc, data: "no mage class quest row; the game's teleport spells are bought from the class trainer, with no quest"},
	}
}

// rpmArmorCases: the armor type of each class and the level a class gains the heavier one, in the wordings the earlier benchmarks did not use.
func rpmArmorCases() []rpmCase {
	a := func(q, class, side string, lv int, want, ref string, not []string, before bool) rpmCase {
		return rpmCase{q: q, side: side, class: class, level: lv, want: []string{"Weapon and armor rules by class", want}, not: not, ref: ref, src: rpmArmorSrc, before: before}
	}
	return []rpmCase{
		a("When do hunters get mail armor?", "HUNTER", "Alliance", 30, "Armor: leather until level 40, then mail.", "advisor armor ladder: hunter leather until 40, then mail (game 40)", nil, false),
		a("What level do warriors and paladins start wearing plate?", "PALADIN", "Alliance", 35, "Armor: mail until level 40, then plate.", "advisor armor ladder: warrior and paladin mail until 40, then plate (game 40)", nil, false),
		a("Can a rogue wear mail?", "ROGUE", "Horde", 50, "Armor: leather at every level.", "advisor armor ladder: rogue leather at every level (game: leather only)", nil, false),
		a("Can priests wear leather?", "PRIEST", "Horde", 30, "Armor: cloth at every level.", "advisor armor ladder: priest cloth at every level (game: cloth only)", nil, false),
		a("What armor type can a druid wear?", "DRUID", "Horde", 20, "Armor: leather at every level.", "advisor armor ladder: druid leather at every level (game: leather only)", nil, false),
		a("Can a level 30 shaman wear mail?", "SHAMAN", "Alliance", 30, "Armor: leather until level 40, then mail.", "advisor armor ladder: shaman leather until 40, then mail (game 40)", nil, false),
		a("Do hunters get mail at level 40?", "HUNTER", "Alliance", 38, "Armor: leather until level 40, then mail.", "advisor armor ladder: hunter mail from 40; the spells learned at 40 are no answer", []string{rpmLevelsAt}, true),
		a("What armor do I get at level 40 as a shaman?", "SHAMAN", "Horde", 38, "Armor: leather until level 40, then mail.", "advisor armor ladder: shaman mail from 40; the spells learned at 40 are no answer", []string{rpmLevelsAt}, true),
		a("Which armor should I switch to when I hit 40 as a hunter?", "HUNTER", "Horde", 39, "Armor: leather until level 40, then mail.", "advisor armor ladder: hunter mail from 40", nil, true),
		a("What new armor type unlocks at level 40?", "WARRIOR", "Horde", 38, "Armor: mail until level 40, then plate.", "advisor armor ladder: warrior plate from 40; the spells learned at 40 are no answer", []string{rpmLevelsAt}, true),
	}
}

// rpmJewelryCases: the neck, finger and trinket slots, and the best-of questions for them the dataset cannot rank.
func rpmJewelryCases() []rpmCase {
	best := func(q, class, side string, lv int, ref string, before bool) rpmCase {
		return rpmCase{q: q, side: side, class: class, level: lv, want: []string{rpmBestLine}, not: []string{rpmLevelsAt}, guide: 1, ref: ref, src: rpmJewelSrc, before: before,
			data: "no best-in-slot or ranking row: the item rows give stats, levels and class only, and the line says so"}
	}
	return []rpmCase{
		{q: "How many trinket slots do I have?", side: "Horde", class: "PRIEST", level: 30, want: []string{"two trinket slots"}, ref: "game: two trinket slots; the advisor's equipment slot line says two", src: rpmJewelSrc},
		{q: "Can I wear two rings?", side: "Alliance", class: "ROGUE", level: 30, want: []string{"two finger slots (rings)"}, ref: "game: two finger slots; the advisor's equipment slot line says two", src: rpmJewelSrc},
		{q: "Can I wear two of the same ring?", side: "Horde", class: "MAGE", level: 40, want: []string{"Unique items:"}, guide: 1, ref: "dataset: no unique-equipped flag; the line says so and calls no item unique", src: rpmJewelSrc,
			data: "no unique-equipped flag on an item; the game's rule is per item"},
		best("What ring should a rogue get at level 40?", "ROGUE", "Horde", 40, "no ring is named: the data holds no ranking of rings; the rogue's level 40 spells are no answer", true),
		best("Which trinket is good for a priest in Stratholme?", "PRIEST", "Alliance", 58, "no trinket is named: the data holds no ranking of trinkets", true),
		best("What neck should a priest wear at 45?", "PRIEST", "Horde", 45, "no neck piece is named: the data holds no ranking of necks", true),
		best("Is there a good trinket for a mage under level 40?", "MAGE", "Horde", 38, "no trinket is named: the data holds no ranking of trinkets", true),
		best("Where do I get a good neck piece for a priest?", "PRIEST", "Alliance", 40, "no neck piece is named: the data holds no ranking of necks", true),
		best("What is the best neck for a mage at level 30?", "MAGE", "Alliance", 30, "no neck piece is named: the data holds no ranking of necks", false),
		{q: "Which ring slot is the ring in?", side: "Alliance", class: "ROGUE", level: 40, want: []string{"a ring fits either finger slot"}, ref: "game: a ring fits either finger slot; the advisor's equipment slot line says so", src: rpmJewelSrc},
	}
}

// rpmSkillupCases: the tailoring and enchanting routes, the colours of a recipe and the trainer of a rank, from the dataset's own rows.
func rpmSkillupCases() []rpmCase {
	route := func(q, prof string, skill int, want, ref string) rpmCase {
		return rpmCase{q: q, side: "Alliance", class: "MAGE", level: 40, prof: prof, skill: skill, want: []string{prof + " skill-up ROUTE", want}, ref: ref, src: rpmSkillSrc}
	}
	colour := func(q, prof string, want, ref string) rpmCase {
		return rpmCase{q: q, side: "Alliance", class: "MAGE", level: 40, prof: prof, skill: 40, want: []string{"Recipes named:", want}, ref: ref, src: rpmSkillSrc}
	}
	return []rpmCase{
		route("What should I craft to level tailoring from 1 to 75?", "Tailoring", 1, "30 x Bolt of Linen Cloth", "dataset profession_routes: skill 1 to 30 is 30 Bolt of Linen Cloth (wow-professions.com)"),
		route("What do I make to go from 150 to 225 tailoring?", "Tailoring", 150, "20 x Crimson Silk Vest", "dataset profession_routes: skill 150 to 170 is 20 Crimson Silk Vest (wow-professions.com)"),
		route("What do I enchant to level enchanting from 1 to 75?", "Enchanting", 1, "1 x Runed Copper Rod", "dataset profession_routes: skill 1 to 2 is the Runed Copper Rod (wow-professions.com)"),
		route("What do I enchant to go from 150 to 225 enchanting?", "Enchanting", 150, "1 x Runed Golden Rod", "dataset profession_routes: skill 150 to 151 is the Runed Golden Rod (wow-professions.com)"),
		colour("At what skill does Bolt of Woolen Cloth turn yellow?", "Tailoring", "Bolt of Woolen Cloth (Tailoring): orange 55 to 69, yellow 70 to 76, green 77 to 84, grey from 85.", "dataset recipes: learn 55, yellow 70, grey 85"),
		colour("When does Bolt of Linen Cloth stop giving skill-ups?", "Tailoring", "grey from 50", "dataset recipes: grey from 50"),
		colour("When does Enchant Bracer - Minor Stamina stop giving skill-ups?", "Enchanting", "Enchant Bracer - Minor Stamina (Enchanting): orange 50 to 99, yellow 100 to 119, green 120 to 139, grey from 140.", "dataset recipes: learn 50, yellow 100, grey 140"),
		{q: "Where do I learn journeyman enchanting?", side: "Horde", class: "PRIEST", level: 20, want: []string{"Journeyman: Godan in Orgrimmar"}, guide: 1, ref: "dataset trainers and trainer_spells: Godan in Orgrimmar for the Horde", src: rpmSkillSrc},
		{q: "How much does tailoring training cost at artisan?", side: "Horde", class: "MAGE", level: 35, want: []string{"Artisan Tailoring: needs Tailoring skill 200 and character level 35"}, ref: "dataset profession ranks: Artisan needs skill 200 and level 35; the line gives no price", src: rpmSkillSrc,
			data: "no training price row for a profession rank"},
	}
}

// rpmMountCases: the mount item rows the dataset holds (level, binding, buy price) and the riding and race rows it lacks.
func rpmMountCases() []rpmCase {
	gap := func(q, class, side string, lv int, ref, game string) rpmCase {
		return rpmCase{q: q, side: side, class: class, level: lv, want: []string{rpmRideLine}, guide: 1, ref: ref, src: rpmMountSrc, data: "no riding, trainer, cost or race row; the game's: " + game}
	}
	return []rpmCase{
		{q: "What level do I need for the Brown Horse Bridle?", side: "Alliance", class: "PALADIN", level: 40, want: []string{"Brown Horse Bridle: item level 40; requires level 40; Bind on Pickup"}, ref: "dataset items: Brown Horse Bridle requires level 40, binds on pickup (game: a racial mount at level 40)", src: rpmMountSrc},
		{q: "How much gold is the Black War Steed Bridle?", side: "Alliance", class: "PALADIN", level: 60, want: []string{"Black War Steed Bridle: item level 40; requires level 40;", "charges 100g (1000000 copper)"}, ref: "dataset items: Black War Steed Bridle buy price 100g (1000000 copper)", src: rpmMountSrc},
		{q: "Is the Black War Kodo bind on pickup?", side: "Horde", class: "PRIEST", level: 60, want: []string{"Black War Kodo:", "Bind on Pickup"}, ref: "dataset items: Black War Kodo binds on pickup", src: rpmMountSrc},
		gap("What level do I need to learn Apprentice Riding?", "MAGE", "Horde", 40, "dataset: no riding row; the line says so and names no level", "Apprentice Riding is learned at level 40"),
		gap("How much does riding cost?", "ROGUE", "Horde", 40, "dataset: no riding cost row; the line says so and gives no price", "the riding trainer's price for each rank"),
		gap("Where do I buy my faction mount as an orc?", "ROGUE", "Horde", 40, "dataset: no mount vendor row; the line says so and names none", "the orc riding trainer sells the wolf mounts"),
		gap("Which mount does an Alliance gnome get?", "MAGE", "Alliance", 40, "dataset: no race requirement row for a mount; the line says so", "gnomes ride mechanostriders"),
		{q: "What reputation do I need for a night elf mount?", side: "Alliance", class: "ROGUE", level: 40, want: []string{rpmRideLine, "Reputation:"}, guide: 1, ref: "dataset: no reputation or race requirement for a mount; the lines say so", src: rpmMountSrc,
			data: "no mount reputation or race row; the game's racial mounts need no reputation"},
	}
}

var (
	rpmClassQuest = rpmClassQuestCases()
	rpmArmor      = rpmArmorCases()
	rpmJewelry    = rpmJewelryCases()
	rpmSkillup    = rpmSkillupCases()
	rpmMount      = rpmMountCases()
)

func TestOfflineBenchmarkRpmClassQuestA(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 0, 1)
}

func TestOfflineBenchmarkRpmClassQuestB(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 1, 1)
}

func TestOfflineBenchmarkRpmClassQuestC(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 2, 1)
}

func TestOfflineBenchmarkRpmClassQuestD(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 3, 1)
}

func TestOfflineBenchmarkRpmClassQuestE(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 4, 1)
}

func TestOfflineBenchmarkRpmClassQuestF(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 5, 1)
}

func TestOfflineBenchmarkRpmClassQuestG(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 6, 1)
}

func TestOfflineBenchmarkRpmClassQuestH(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 7, 1)
}

func TestOfflineBenchmarkRpmClassQuestI(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 8, 1)
}

func TestOfflineBenchmarkRpmClassQuestJ(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 9, 1)
}

func TestOfflineBenchmarkRpmClassQuestK(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 10, 1)
}

func TestOfflineBenchmarkRpmClassQuestL(t *testing.T) {
	rpmChunk(t, "advice-rogue-priest-mage-class-quest", "Offline rogue, priest and mage class quests: the spell levels the dataset holds and the quests it lacks", rpmClassQuest, 11, 1)
}

func TestOfflineBenchmarkRpmArmorA(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 0, 1)
}

func TestOfflineBenchmarkRpmArmorB(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 1, 1)
}

func TestOfflineBenchmarkRpmArmorC(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 2, 1)
}

func TestOfflineBenchmarkRpmArmorD(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 3, 1)
}

func TestOfflineBenchmarkRpmArmorE(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 4, 1)
}

func TestOfflineBenchmarkRpmArmorF(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 5, 1)
}

func TestOfflineBenchmarkRpmArmorG(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 6, 1)
}

func TestOfflineBenchmarkRpmArmorH(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 7, 1)
}

func TestOfflineBenchmarkRpmArmorI(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 8, 1)
}

func TestOfflineBenchmarkRpmArmorJ(t *testing.T) {
	rpmChunk(t, "advice-cloth-leather-mail-plate-armor-tier", "Offline armor tier: which type each class wears and the level it gains the heavier one", rpmArmor, 9, 1)
}

func TestOfflineBenchmarkRpmJewelryA(t *testing.T) {
	rpmChunk(t, "advice-trinket-ring-neck-slot", "Offline trinket, ring and neck slots: the slot rules and the best-of questions the data cannot rank", rpmJewelry, 0, 2)
}

func TestOfflineBenchmarkRpmJewelryB(t *testing.T) {
	rpmChunk(t, "advice-trinket-ring-neck-slot", "Offline trinket, ring and neck slots: the slot rules and the best-of questions the data cannot rank", rpmJewelry, 1, 2)
}

func TestOfflineBenchmarkRpmJewelryC(t *testing.T) {
	rpmChunk(t, "advice-trinket-ring-neck-slot", "Offline trinket, ring and neck slots: the slot rules and the best-of questions the data cannot rank", rpmJewelry, 2, 2)
}

func TestOfflineBenchmarkRpmJewelryD(t *testing.T) {
	rpmChunk(t, "advice-trinket-ring-neck-slot", "Offline trinket, ring and neck slots: the slot rules and the best-of questions the data cannot rank", rpmJewelry, 3, 2)
}

func TestOfflineBenchmarkRpmJewelryE(t *testing.T) {
	rpmChunk(t, "advice-trinket-ring-neck-slot", "Offline trinket, ring and neck slots: the slot rules and the best-of questions the data cannot rank", rpmJewelry, 4, 2)
}

func TestOfflineBenchmarkRpmSkillupA(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 0, 1)
}

func TestOfflineBenchmarkRpmSkillupB(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 1, 1)
}

func TestOfflineBenchmarkRpmSkillupC(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 2, 1)
}

func TestOfflineBenchmarkRpmSkillupD(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 3, 1)
}

func TestOfflineBenchmarkRpmSkillupE(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 4, 1)
}

func TestOfflineBenchmarkRpmSkillupF(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 5, 1)
}

func TestOfflineBenchmarkRpmSkillupG(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 6, 1)
}

func TestOfflineBenchmarkRpmSkillupH(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 7, 1)
}

func TestOfflineBenchmarkRpmSkillupI(t *testing.T) {
	rpmChunk(t, "advice-tailoring-enchanting-skillup", "Offline tailoring and enchanting skill-ups: the route, the colours and the trainers from the dataset", rpmSkillup, 8, 1)
}

func TestOfflineBenchmarkRpmMountA(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 0, 1)
}

func TestOfflineBenchmarkRpmMountB(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 1, 1)
}

func TestOfflineBenchmarkRpmMountC(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 2, 1)
}

func TestOfflineBenchmarkRpmMountD(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 3, 1)
}

func TestOfflineBenchmarkRpmMountE(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 4, 1)
}

func TestOfflineBenchmarkRpmMountF(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 5, 1)
}

func TestOfflineBenchmarkRpmMountG(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 6, 1)
}

func TestOfflineBenchmarkRpmMountH(t *testing.T) {
	rpmChunk(t, "advice-faction-mount-riding", "Offline faction mounts and riding: the mount item rows the dataset holds and the riding rows it lacks", rpmMount, 7, 1)
}
