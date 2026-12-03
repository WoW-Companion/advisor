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

// The offline class quest, class mount quest, ammo, weapon skill trainer and resistance gear benchmark: what the advisor puts in front of the model when a player asks at what level a class quest
// starts and what it gives, how a warlock or paladin gets the class mount, which arrows or bullets a hunter buys, where each weapon skill is trained and what it costs, and which gear carries a
// resistance for a fight, beside the dataset's rows (class_spells, weapon_skills, weapon_masters, items with their resistance stats and ammunition) and the game's own rules (the Forever guides
// and the Warcraft Wiki class quest, Weapon Master and Resistance pages the earlier benchmarks cite), with no network. The dataset holds no class quest line, quest reward, mount spell
// row (Summon Warhorse, Charger, Felsteed and Dreadsteed are not in class_spells), ammo vendor or boss resistance, so a case it cannot answer checks that the advisor says so, names nothing from
// memory and lets the model read a guide page (ask.GuideLookup). A row marked "before" gave the model nothing, or no guide to read, before the fix. A difference the dataset's own gap causes
// is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	cqQuestSrc  = "dataset class_spells (a class spell's name, rank and level; Tame Beast, Summon Voidwalker and the totems have a row), quests_observed (a few class quests by title and level; no class quest line, giver or reward); game: Forever guides' class quest pages (Call of Earth 4, Call of Fire 10, Defensive Stance 10, Bear Form 10, Aquatic Form 16, Tame Beast 10, Summon Voidwalker 10, Berserker Stance 30)"
	cqMountSrc  = "dataset class_spells (no Summon Warhorse, Summon Charger, Summon Felsteed or Summon Dreadsteed row), items (a mount's required level and binding only; no riding row); game: Forever guides' warlock and paladin class quest pages (the level 40 mount quest, the level 60 mount quest chain)"
	cqAmmoSrc   = "dataset items (ammunition class_id 6, subclass_id 2 arrow and 3 bullet, with the level each needs; no ammo damage, vendor or stack size); game: bows and crossbows fire arrows, guns bullets, only a hunter, rogue or warrior fires ammo (Warcraft Wiki, Ammunition)"
	cqWeaponSrc = "dataset weapon_skills (learnable and default_known by class), weapon_masters (name, city, faction, cost and level by skill; Polearms level 20 for 1 gold, the rest 10 silver); game: Weapon Masters of each capital train weapon skills, never the class trainer (Wowhead Classic NPC pages, Forever guides)"
	cqResistSrc = "dataset items (class_id 4 armor; stat types 51 fire, 52 frost, 54 shadow, 55 nature, 56 arcane resistance with an amount, class limit mask), class_spells (the paladin's Resistance Auras); no boss resistance or cap; game: Forever guides' resistance gear pages (Molten Core fire, Naxxramas frost, Hakkar nature)"
	cqQuietSrc  = "no such question: the line must not be added"
)

var (
	cqOnce, cqRsOnce   sync.Once
	cqCache, cqRsCache store.DataStore
)

// cqStore is the class spells, ammunition, weapon skills and masters of the usability snapshot, with the places snapshot's quests and the advice snapshot.
func cqStore() store.DataStore {
	cqOnce.Do(func() {
		cqCache = store.New(ptxMix{store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/advice_snapshot"), store.DirSource("../../testdata/world_snapshot")})
	})
	return cqCache
}

// cqResistStore reads the items table from the items snapshot (the armor with resistances) and every other table as cqStore does.
func cqResistStore() store.DataStore {
	cqRsOnce.Do(func() {
		cqRsCache = store.New(ptxMix{store.DirSource("../../testdata/items_snapshot"), store.DirSource("../../testdata/gating_snapshot"), store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot")})
	})
	return cqRsCache
}

// cqFacts is every facts line the advisor adds for the question, in the order the ask path adds them: the weapon facts, the limit lines, the named and rewarded quests, the spell lines, the
// ammunition and the resistance gear. The character is of the side, class and level; skills is the weapon skills its capture holds (nil: none captured).
func cqFacts(q, side, class string, level int, skills []string) string {
	ds := cqStore()
	c := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &level}
	if skills != nil {
		c.SkillsCaptured = true
		for _, s := range skills {
			c.Skills = append(c.Skills, character.Skill{Name: s, Group: "Weapon Skills"})
		}
	}
	var parts []string
	for _, f := range []string{ask.WeaponFacts(c, ds, q), ask.LimitFacts(q), ask.NamedQuestFacts(qbStore(), q), ask.QuestRewardFacts(c, qbStore(), nil, q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q),
		ask.SpellFacts(c, ds, q), ask.ProficiencyFacts(c, ds, q), ask.AmmoBagFacts(ds, q), ask.AmmoFacts(c, ds, q), ask.ResistanceGearFacts(c, cqResistStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

type cqCase struct {
	q, side, class string
	level          int      // 0 is 60
	skills         []string // weapon skills the capture holds; nil is not captured
	want, not      []string // markers the facts must carry, and must not
	guide          bool     // a guide page may be read for the question
	game, src      string
	data           string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker or the guide lookup was off
}

// cqRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func cqRun(t *testing.T, area, title string, cases []cqCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv := tc.level
		if lv == 0 {
			lv = 60
		}
		facts := cqFacts(tc.q, tc.side, tc.class, lv, tc.skills)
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
		if bad == "" && ask.GuideLookup(tc.q) != tc.guide {
			bad = fmt.Sprintf("guide lookup is %v, want %v", !tc.guide, tc.guide)
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref = tc.game + "; carries: " + strings.Join(tc.want, " + ")
		}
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

const (
	cqClassLine = "Class quest chains: the game data holds no class quest line"
	cqRideLine  = "Riding and mounts: the game data holds no riding skill"
)

// cqSpellAt is the level of the class's spell in class_spells, 0 when it has no row.
func cqSpellAt(t *testing.T, class, spell string) int {
	t.Helper()
	for _, r := range classRows(t, classID(class), 1, 60) {
		if text(r["name"]) == spell {
			return int(num(r["level"]))
		}
	}
	return 0
}

// TestOfflineBenchmarkClassQuestUnlocks: a class quest put by the spell, form, stance or totem it teaches, or by the class, gets the line that the data holds no class quest line or reward and the
// leave to read a guide page, and the level of the spell it teaches where class_spells holds it.
func TestOfflineBenchmarkClassQuestUnlocks(t *testing.T) {
	voidwalker := fmt.Sprintf("Summon Voidwalker (warlock): level %d", cqSpellAt(t, "WARLOCK", "Summon Voidwalker"))
	tame := fmt.Sprintf("Tame Beast (hunter): level %d", cqSpellAt(t, "HUNTER", "Tame Beast"))
	cqRun(t, "class-quest-unlocks", "Offline class quests: unlock levels and rewards", []cqCase{
		{q: "What level is the shaman Call of Fire quest?", side: "Horde", class: "SHAMAN", want: []string{cqClassLine}, guide: true, game: "the Call of Fire quest, level 10", src: cqQuestSrc, before: true},
		{q: "Do I need a quest for Aquatic Form?", side: "Alliance", class: "DRUID", want: []string{cqClassLine}, guide: true, game: "the druid Aquatic Form quest, level 16", src: cqQuestSrc, before: true},
		{q: "At what level do warriors get their stances?", side: "Horde", class: "WARRIOR", want: []string{cqClassLine}, guide: true, game: "Defensive Stance quest at 10, Berserker Stance quest at 30", src: cqQuestSrc, before: true},
		{q: "What level do I get my first totem?", side: "Horde", class: "SHAMAN", want: []string{cqClassLine}, guide: true, game: "Earth Totem from the Call of Earth quest at level 4", src: cqQuestSrc, before: true},
		{q: "What is the Bear Form quest?", side: "Alliance", class: "DRUID", want: []string{cqClassLine}, guide: true, game: "the druid Bear Form quest, level 10", src: cqQuestSrc, before: true},
		{q: "What does the hunter Train Pet quest give?", side: "Alliance", class: "HUNTER", want: []string{cqClassLine, "Quest rewards: the game data holds no reward for any quest"}, guide: true, game: "the Tame Beast quest teaches Tame Beast and leads to Beast Training", src: cqQuestSrc, before: true},
		{q: "What do I need for the Summon Felhunter quest?", side: "Horde", class: "WARLOCK", want: []string{cqClassLine}, guide: true, game: "the warlock Felhunter quest, level 30", src: cqQuestSrc, before: true},
		{q: "Where is the warrior Berserker Stance quest?", side: "Horde", class: "WARRIOR", want: []string{cqClassLine}, guide: true, game: "the Berserker Stance quest, level 30", src: cqQuestSrc, before: true},
		{q: "How do I get Tame Beast?", side: "Horde", class: "HUNTER", want: []string{cqClassLine, tame}, guide: true, game: "the hunter quest at level 10 teaches Tame Beast", src: cqQuestSrc, before: true},
		{q: "At what level does a warlock get Summon Voidwalker?", side: "Horde", class: "WARLOCK", want: []string{cqClassLine, voidwalker}, guide: true, game: "Summon Voidwalker at level 10 after a class quest", src: cqQuestSrc, before: true},
		{q: "What reward do I get for the druid Moonglade class quest?", side: "Alliance", class: "DRUID", want: []string{cqClassLine, "Quest-line rewards"}, guide: true, game: "the druid class quest reward is the form or spell it teaches", src: cqQuestSrc},
		{q: "Which class quests are there at level 10?", side: "Horde", class: "HUNTER", want: []string{cqClassLine}, guide: true, game: "Tame Beast, Summon Voidwalker, Defensive Stance, Bear Form and Call of Fire", src: cqQuestSrc},
		{q: "What does the Shaman talent Totemic Focus do?", side: "Horde", class: "SHAMAN", not: []string{cqClassLine}, game: "a talent, no class quest line", src: cqQuietSrc},
		{q: "Which stance is best for a tanking warrior?", side: "Horde", class: "WARRIOR", not: []string{cqClassLine}, guide: true, game: "a stance choice, no class quest line; the dataset holds no stance effect, so a guide page may be read", src: cqQuietSrc, before: true},
	})
}

// TestOfflineBenchmarkClassMountQuests: the warlock's and paladin's class mounts: the data holds no mount spell row, no quest and no cost, the advisor says so and lets the model read a guide page.
func TestOfflineBenchmarkClassMountQuests(t *testing.T) {
	cqRun(t, "class-mount-quests", "Offline warlock and paladin class mounts", []cqCase{
		{q: "What level is Summon Felsteed?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine}, guide: true, data: "game: the level 40 warlock quest; class_spells has no Summon Felsteed row", game: "the warlock Felsteed quest, level 40", src: cqMountSrc},
		{q: "At what level does a paladin get Summon Warhorse?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine, cqClassLine}, guide: true, data: "game: the level 40 paladin quest; class_spells has no Summon Warhorse row", game: "the paladin Warhorse quest, level 40", src: cqMountSrc},
		{q: "Where does a warlock do the Dreadsteed of Xoroth quest?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine}, guide: true, game: "the Dreadsteed quest chain at level 60", src: cqMountSrc},
		{q: "Where do I start the paladin mount quest in Stormwind?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine, cqClassLine, "Quest givers and where a quest starts"}, guide: true, game: "the paladin trainer starts the level 40 quest", src: cqMountSrc},
		{q: "Do I need riding skill for the warlock Felsteed?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine, "no riding skill"}, guide: true, game: "the class mounts need no riding skill", src: cqMountSrc},
		{q: "How much does the paladin mount cost?", side: "Alliance", class: "PALADIN", want: []string{cqRideLine}, guide: true, game: "the Warhorse quest and Summon Warhorse cost gold at the trainer", src: cqMountSrc},
		{q: "Can I use the Felsteed before level 40?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine}, guide: true, game: "the Felsteed is learned at level 40", src: cqMountSrc},
		{q: "How much gold do I need for the warlock mount quest?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine, "Gold targets"}, guide: true, game: "gold for the quest and the spell", src: cqMountSrc},
		{q: "What reagents does the Felsteed quest need?", side: "Horde", class: "WARLOCK", want: []string{cqRideLine, cqClassLine}, guide: true, game: "the quest asks for items from the warlock's quest chain", src: cqMountSrc},
		{q: "How do I get a mount at level 40 as a hunter?", side: "Horde", class: "HUNTER", want: []string{cqRideLine}, not: []string{cqClassLine}, guide: true, game: "a hunter buys riding at level 40: no class mount quest", src: cqMountSrc},
	})
}

// TestOfflineBenchmarkAmmoNeeds: a hunter's ammunition by the level of the character, the weapon that fires it and the class that fires any, from the dataset's ammunition rows.
func TestOfflineBenchmarkAmmoNeeds(t *testing.T) {
	cqRun(t, "ammo-needs", "Offline ammunition: which ammo, which weapon, which class", []cqCase{
		{q: "What arrows should a level 40 hunter buy?", side: "Horde", class: "HUNTER", level: 40, want: []string{"Explosive Arrow (needs level 37)", "The highest arrows the data lists at level 40: Explosive Arrow (needs level 37)"}, not: []string{"Bullets the data lists"}, game: "Explosive Arrow, level 37", src: cqAmmoSrc},
		{q: "What bullets can a level 30 hunter use?", side: "Alliance", class: "HUNTER", level: 30, want: []string{"Bullets the data lists", "The highest bullets the data lists at level 30"}, not: []string{"Arrows the data lists"}, game: "the heavy shot of level 15, the solid shot from level 40", src: cqAmmoSrc},
		{q: "Do I need ammo for a crossbow?", side: "Horde", class: "HUNTER", want: []string{"a bow or crossbow fires arrows"}, not: []string{"Bullets the data lists"}, game: "a crossbow fires arrows", src: cqAmmoSrc},
		{q: "Can a rogue use a bow and arrows?", side: "Horde", class: "ROGUE", want: []string{"only a hunter, rogue or warrior fires ammo", "Arrows the data lists"}, game: "a rogue may learn Bows and fires arrows", src: cqAmmoSrc},
		{q: "Do warriors need ammo for throwing weapons?", side: "Alliance", class: "WARRIOR", want: []string{"a thrown weapon and a wand need none"}, not: []string{"Arrows the data lists"}, game: "a thrown weapon needs no ammo", src: cqAmmoSrc},
		{q: "Which ammo do I need for the Thorium Rifle?", side: "Horde", class: "HUNTER", want: []string{"a gun fires bullets", "Bullets the data lists"}, game: "a rifle fires bullets", src: cqAmmoSrc},
		{q: "What is the best arrow for a mage?", side: "Alliance", class: "MAGE", want: []string{"only a hunter, rogue or warrior fires ammo"}, game: "a mage fires no ammo", src: cqAmmoSrc},
		{q: "Which quiver should I buy at level 25?", side: "Alliance", class: "HUNTER", level: 25, want: []string{"Quivers, ammo pouches and class bags", "Bag and bank size: the game data holds no bag slot count"}, guide: true, game: "a quiver of the biggest size the player can afford", src: cqAmmoSrc},
		{q: "How many arrows should I carry for a dungeon?", side: "Horde", class: "HUNTER", want: []string{"Stack size: the game data holds no maximum stack size", "Arrows the data lists"}, game: "a few stacks; the stack size is in no table", src: cqAmmoSrc},
		{q: "How much damage does Explosive Arrow add?", side: "Horde", class: "HUNTER", want: []string{"holds no ammo damage"}, game: "ammo damage is on the item tooltip, not in the data", src: cqAmmoSrc},
		{q: "Where do I buy arrows?", side: "Horde", class: "HUNTER", want: []string{"Arrows the data lists", "no ammo damage, bonus, stack size or vendor of its own"}, guide: true, data: "game: the weapon and general goods vendors sell arrows; the dataset has no ammo vendor row", game: "ammunition vendors in each capital", src: cqAmmoSrc, before: true},
		{q: "How do I use a wand without ammo?", side: "Alliance", class: "MAGE", want: []string{"a thrown weapon and a wand need none"}, not: []string{"Arrows the data lists"}, game: "a wand needs no ammo", src: cqAmmoSrc},
	})
}

// TestOfflineBenchmarkWeaponMasters: where each weapon skill is trained, by which master, for what, from the weapon_masters rows; for a skill the character already has, one its class cannot learn and
// one asked about by name.
func TestOfflineBenchmarkWeaponMasters(t *testing.T) {
	hunterSkills := []string{"Bows", "Guns", "Daggers"}
	cqRun(t, "weapon-masters", "Offline weapon skills: Weapon Masters by class, race and skill", []cqCase{
		{q: "Where do I train crossbows as a hunter?", side: "Horde", class: "HUNTER", skills: hunterSkills, want: []string{"Crossbows: Archibald in Undercity, War Quarter for 10s", "never the class trainer"}, game: "Archibald, Undercity", src: cqWeaponSrc},
		{q: "Where does a hunter train bows?", side: "Horde", class: "MAGE", skills: []string{"Daggers"}, want: []string{"teach Bows", "Hanashi or Sayoc in Orgrimmar, Valley of Honor for 10s"}, game: "a Weapon Master teaches bows: Hanashi and Sayoc in Orgrimmar", src: cqWeaponSrc, before: true},
		{q: "Who teaches bows to a Horde hunter?", side: "Horde", class: "HUNTER", skills: []string{"Bows"}, want: []string{"teach Bows", "Hanashi or Sayoc in Orgrimmar"}, game: "Hanashi and Sayoc in Orgrimmar", src: cqWeaponSrc, before: true},
		{q: "Where can a warrior who knows two-handed swords train them again?", side: "Alliance", class: "WARRIOR", skills: []string{"Two-Handed Swords"}, want: []string{"teach Two-Handed Swords", "Woo Ping in Stormwind City for 10s"}, game: "Woo Ping, Stormwind", src: cqWeaponSrc, before: true},
		{q: "Where can I learn staves as a priest?", side: "Horde", class: "PRIEST", skills: []string{"Daggers"}, want: []string{"Staves: Hanashi in Orgrimmar, Valley of Honor for 10s; Ansekhwa in Thunder Bluff, Lower Rise for 10s"}, guide: true, game: "Orgrimmar or Thunder Bluff", src: cqWeaponSrc},
		{q: "At what level can I learn polearms?", side: "Alliance", class: "PALADIN", skills: []string{"One-Handed Maces"}, want: []string{"Polearms: Woo Ping in Stormwind City for 1g (level 20)"}, game: "Polearms from level 20 for 1 gold, Woo Ping", src: cqWeaponSrc},
		{q: "Which Weapon Master teaches fist weapons for a Horde rogue?", side: "Horde", class: "ROGUE", skills: []string{"Daggers"}, want: []string{"Fist Weapons: Sayoc in Orgrimmar, Valley of Honor for 10s"}, game: "Sayoc, Orgrimmar", src: cqWeaponSrc},
		{q: "How do I train dagger skill as a mage?", side: "Horde", class: "MAGE", skills: []string{"Staves"}, want: []string{"Daggers: Sayoc in Orgrimmar, Valley of Honor for 10s; Archibald in Undercity, War Quarter for 10s"}, game: "Sayoc or Archibald", src: cqWeaponSrc},
		{q: "Where do I train guns in Thunder Bluff?", side: "Horde", class: "HUNTER", skills: []string{"Bows"}, want: []string{"Guns: Ansekhwa in Thunder Bluff, Lower Rise for 10s"}, game: "Ansekhwa, Thunder Bluff", src: cqWeaponSrc},
		{q: "How much does the weapon master charge for two-handed swords?", side: "Alliance", class: "WARRIOR", skills: []string{"One-Handed Swords"}, want: []string{"Two-Handed Swords: Woo Ping in Stormwind City for 10s"}, game: "10 silver, Woo Ping", src: cqWeaponSrc},
		{q: "Can my hunter learn Dual Wield?", side: "Horde", class: "HUNTER", skills: []string{"Bows"}, want: []string{"Dual Wield is a class trainer spell, not a weapon skill", "this class learns it at level 20"}, game: "Dual Wield from the class trainer, not the Weapon Master", src: cqWeaponSrc},
		{q: "Can a rogue learn two-handed maces?", side: "Horde", class: "ROGUE", skills: []string{"Daggers"}, want: []string{"The class can learn: Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Maces, One-Handed Swords, Thrown."}, not: []string{"Two-Handed Maces:"}, game: "a rogue has no Two-Handed Maces", src: cqWeaponSrc},
		{q: "Do I need to train weapon skills at the class trainer?", side: "Alliance", class: "WARRIOR", skills: []string{"One-Handed Swords"}, want: []string{"train at a Weapon Master (never the class trainer)"}, game: "weapon skills come from Weapon Masters", src: cqWeaponSrc},
		{q: "How do I get wand skill as a priest?", side: "Horde", class: "PRIEST", skills: []string{"Daggers"}, want: []string{"Wands: the class starts knowing it and no Weapon Master teaches it"}, game: "priests start with Wands", src: cqWeaponSrc},
		{q: "Which weapon skills can a paladin learn?", side: "Alliance", class: "PALADIN", want: []string{"The class can learn: One-Handed Axes, One-Handed Maces, One-Handed Swords, Polearms, Two-Handed Axes, Two-Handed Maces, Two-Handed Swords."}, game: "the paladin's axes, maces, swords and polearms", src: cqWeaponSrc},
	})
}

// TestOfflineBenchmarkResistanceGear: gear with a resistance, from the dataset's items by the school and the level, for the class that may wear it; no figure a fight needs, and no gear line for a spell,
// aura or totem that only has the word in its name.
func TestOfflineBenchmarkResistanceGear(t *testing.T) {
	line := "Resistance gear (items class 4;"
	cqRun(t, "resistance-gear", "Offline resistance gear: pieces by school and level", []cqCase{
		{q: "Best fire resistance gear for Molten Core?", side: "Alliance", class: "WARRIOR", want: []string{line, "Fire resistance: Volcanic Breastplate (chest, leather, +20, needs level 52, bind on equip)"}, guide: true, game: "Volcanic armor carries fire resistance; the raid needs more than any one piece", src: cqResistSrc, before: true},
		{q: "What frost resistance gear can I get for Sapphiron?", side: "Horde", class: "MAGE", want: []string{line, "Frost resistance:"}, guide: true, game: "frost resistance pieces; the raid sets a target the data lacks", src: cqResistSrc, before: true},
		{q: "Which nature resistance gear should I get for Hakkar?", side: "Horde", class: "PRIEST", want: []string{line, "Nature resistance:"}, guide: true, game: "nature resistance for the Hakkar fight", src: cqResistSrc, before: true},
		{q: "What resistance gear should a level 45 rogue wear?", side: "Horde", class: "ROGUE", level: 45, want: []string{line, "at or below level 45", "Fire resistance:", "Shadow resistance:"}, guide: true, game: "gear at or below level 45, all five schools", src: cqResistSrc, before: true},
		{q: "How much fire resistance do I need for Sulfuron?", side: "Alliance", class: "WARRIOR", want: []string{line, "no resistance a boss or raid asks for, no resistance cap or per-fight target"}, guide: true, game: "the figure is in the guide; the dataset has none", src: cqResistSrc, before: true},
		{q: "Is there arcane resistance gear for the Ruins of Ahn'Qiraj?", side: "Alliance", class: "WARLOCK", want: []string{line, "Arcane resistance: no piece in the data at or below that level"}, guide: true, game: "the dataset lists no arcane resistance armor", src: cqResistSrc, before: true},
		{q: "Where do I get fire resistance gear for a level 55 warrior?", side: "Horde", class: "WARRIOR", level: 55, want: []string{line, "at or below level 55"}, guide: true, game: "gear the warrior can wear at level 55", src: cqResistSrc, before: true},
		{q: "What does the Frost Resistance Aura do?", side: "Alliance", class: "PALADIN", not: []string{line}, guide: true, game: "an aura of the paladin, no gear; the dataset holds no aura effect, so a guide page may be read", src: cqQuietSrc, before: true},
		{q: "Which enchant gives fire resistance on a cloak?", side: "Alliance", class: "MAGE", not: []string{line}, guide: true, game: "an enchant is no gear piece; its amount is in a guide page", src: cqQuietSrc},
		{q: "Which shadow resistance potion should I use?", side: "Horde", class: "PRIEST", not: []string{line}, guide: true, game: "a potion is no gear piece; what it absorbs is in a guide page", src: cqQuietSrc},
	})
}
