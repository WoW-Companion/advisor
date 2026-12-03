package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline ranged weapon, ammo, shield, off-hand, two-hander, relic slot and gathering tool benchmark: what the advisor puts before the model when a player asks which class may use a bow, gun, crossbow, thrown
// weapon or wand, what ammo and which quiver or pouch they take, who may carry a shield, who may dual wield and from what level, what an off hand or a two-hand weapon leaves free, which class holds a libram, an idol
// or a totem in the ranged slot, and which slot a gathering tool or a fishing pole takes, beside the dataset's rows and the game, with no network. The dataset holds the weapon skills each class may learn (weapon_skills),
// each item's slot and subclass (items), and the ammunition, quiver and pouch rows; it holds no armor proficiency table (the shield rule is the advisor's own class table), no relic effect, no lure or pole skill
// bonus, no ammo damage and no bag size, so a case on those checks the advisor says so and lets the model read a guide page. The game column is general game knowledge, qualitative only. A difference the
// dataset's gap causes is a data finding, marked "(data)". A row marked "before" gave the model nothing, a wrong line or no item row before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rsWeaponSrc = "dataset weapon_skills (learnable by class), weapon_masters; game class weapon proficiencies (Icy Veins WoW Forever class guides, Warcraft Wiki Weapon skills)"
	rsAmmoSrc   = "dataset items (class 6 ammunition, class 11 quivers and pouches: class limit, required level; no ammo damage, vendor or size); game: bows and crossbows fire arrows, guns bullets, thrown weapons and wands none (Warcraft Wiki, Ammunition)"
	rsShieldSrc = "advisor class armor table (gear.ArmorLadder: shield or none); the dataset holds no armor proficiency table or proficiency level; game: warriors, paladins and shamans carry shields (Icy Veins WoW Forever class guides)"
	rsHandSrc   = "dataset weapon_skills, class_spells (Dual Wield by class level), items (slot: two-hand, off hand, held); game: Dual Wield, off hand and two-hand rules (Warcraft Wiki, Dual wield)"
	rsRelicSrc  = "dataset items (class 4, subclass 7 libram, 8 idol, 9 totem, slot 28 relic; no relic effect); game: the relic slot is the ranged slot, for a paladin's libram, a druid's idol and a shaman's totem (Warcraft Wiki, Relic)"
	rsToolSrc   = "dataset items (Mining Pick slot 21, Skinning Knife slot 13, Fishing Pole slot 17: slot and binding, no skill bonus), vendor_sources; advisor tool table; game: a gathering tool or a fishing pole is worn as a weapon (Warcraft Wiki, Fishing Pole)"

	rsLearn = "The class can learn: "
)

// rsFacts is every facts line the advisor adds for the question: the bundle the class benchmarks use, with the item slot lines, the profession tool lines, the gathering lines and the item tooltips.
func rsFacts(q, class string) string {
	ds := cqStore()
	parts := []string{cqFacts(q, "Alliance", class, 60, nil)}
	for _, f := range []string{ask.ItemSlotFacts(ds, q), ask.ProfessionToolFacts(ds, q), ask.GatherFacts(ds, q), ask.ItemTooltipFacts(ds, q), ask.KitBagFacts(ds, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

type rsCase struct {
	q, class  string
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

func rsRun(t *testing.T, area, title string, cases []rsCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := rsFacts(tc.q, tc.class)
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
		if g := ask.GuideLookup(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = "guide lookup is " + map[bool]string{true: "on", false: "off"}[g] + ", want " + map[bool]string{true: "on", false: "off"}[tc.guide == 1]
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow("["+tc.class+"] "+tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkRangedWeaponsByClass(t *testing.T) {
	rsRun(t, "ranged-weapons-by-class", "Offline ranged weapons: which class may use a bow, gun, crossbow, thrown weapon or wand", []rsCase{
		{q: "Can a warrior use a bow?", class: "WARRIOR", want: []string{rsLearn + "Bows, Crossbows, Daggers, Fist Weapons, Guns,"}, game: "a warrior may learn bows, crossbows, guns and thrown weapons", src: rsWeaponSrc},
		{q: "Can a mage use a thrown weapon?", class: "MAGE", want: []string{rsLearn + "Daggers, One-Handed Swords, Staves, Wands.", "the character's class cannot learn it"}, game: "a mage may use a wand in the ranged slot, no thrown weapon", src: rsWeaponSrc},
		{q: "Can a paladin use a bow?", class: "PALADIN", want: []string{rsLearn + "One-Handed Axes,", "the character's class cannot learn it"}, not: []string{"Bows, Crossbows"}, game: "a paladin has no ranged weapon", src: rsWeaponSrc},
		{q: "Can a rogue equip a gun?", class: "ROGUE", want: []string{rsLearn + "Bows, Crossbows, Daggers, Fist Weapons, Guns,"}, game: "a rogue may learn bows, crossbows, guns and thrown weapons", src: rsWeaponSrc},
		{q: "Can hunters use thrown weapons?", class: "HUNTER", want: []string{"Staves, Thrown, Two-Handed Axes"}, game: "a hunter may learn thrown weapons", src: rsWeaponSrc},
		{q: "Can a hunter use a wand?", class: "HUNTER", want: []string{rsLearn + "Bows, Crossbows,"}, not: []string{"Staves, Wands"}, game: "a hunter has no wand skill", src: rsWeaponSrc},
		{q: "Can a priest use a wand?", class: "PRIEST", want: []string{rsLearn + "Daggers, One-Handed Maces, Staves, Wands."}, game: "a priest, mage and warlock use wands", src: rsWeaponSrc},
		{q: "Can a warlock use a wand?", class: "WARLOCK", want: []string{rsLearn + "Daggers, One-Handed Swords, Staves, Wands."}, game: "a priest, mage and warlock use wands", src: rsWeaponSrc},
		{q: "Can mages use bows?", class: "MAGE", want: []string{rsLearn + "Daggers, One-Handed Swords, Staves, Wands."}, not: []string{"Bows, Crossbows,"}, game: "a mage has no bow skill", src: rsWeaponSrc},
		{q: "Which classes can use crossbows?", class: "WARRIOR", want: []string{"- Hunter: can learn these weapon skills: Bows, Crossbows,", "- Rogue: can learn these weapon skills: Bows, Crossbows,", "- Mage: can learn these weapon skills: Daggers,"}, game: "warriors, hunters and rogues use crossbows", src: rsWeaponSrc},
		{q: "Which classes can use wands?", class: "PRIEST", want: []string{"- Mage: can learn these weapon skills: Daggers, One-Handed Swords, Staves, Wands", "- Warlock: can learn these weapon skills: Daggers, One-Handed Swords, Staves, Wands"}, game: "priests, mages and warlocks use wands", src: rsWeaponSrc},
		{q: "Can a shaman use a wand?", class: "SHAMAN", want: []string{rsLearn + "Daggers, Fist Weapons, One-Handed Axes,"}, not: []string{"Staves, Wands"}, game: "a shaman has no wand skill", src: rsWeaponSrc},
	})
}

func TestOfflineBenchmarkAmmoAndQuiver(t *testing.T) {
	rsRun(t, "ammo-and-quiver", "Offline ammo: what a weapon fires, who fires it, and where it is kept", []rsCase{
		{q: "What ammo does a crossbow use?", class: "HUNTER", want: []string{"a bow or crossbow fires arrows, a gun fires bullets"}, game: "a crossbow fires arrows", src: rsAmmoSrc},
		{q: "Does a wand need ammo?", class: "MAGE", want: []string{"a thrown weapon and a wand need none"}, game: "a wand needs no ammo", src: rsAmmoSrc},
		{q: "Do throwing knives need ammo?", class: "WARRIOR", want: []string{"a thrown weapon and a wand need none"}, game: "a thrown weapon is its own ammo", src: rsAmmoSrc},
		{q: "Which classes use ammo?", class: "WARRIOR", want: []string{"only a hunter, rogue or warrior"}, game: "a hunter, rogue and warrior fire ammo", src: rsAmmoSrc},
		{q: "Can I use arrows with a gun?", class: "HUNTER", want: []string{"a gun fires bullets"}, game: "a gun fires bullets, not arrows", src: rsAmmoSrc},
		{q: "Can a mage use a quiver?", class: "MAGE", want: []string{"0 of the 8 quivers and pouches in the data carry a class limit"}, game: "a quiver is a bag that holds arrows; it is no use to a mage", src: rsAmmoSrc},
		{q: "Can I put arrows in a bullet pouch?", class: "HUNTER", want: []string{"a quiver (container subclass 2) holds arrows and an ammo pouch (subclass 3) holds bullets"}, game: "a quiver holds arrows, a pouch bullets", src: rsAmmoSrc, before: true},
		{q: "Do I need to equip a quiver for arrows to work?", class: "HUNTER", want: []string{"a quiver (container subclass 2) holds arrows"}, game: "a quiver is a bag, not a worn slot", src: rsAmmoSrc},
		{q: "What level do I need for the [Heavy Quiver]?", class: "HUNTER", want: []string{"Heavy Quiver", "requires level 30"}, game: "a bag has a level to carry it", src: rsAmmoSrc},
		{q: "How many slots does a quiver have?", class: "HUNTER", want: []string{"Bag and bank size:"}, guide: 1, game: "a quiver has a slot count", src: rsAmmoSrc, data: "the dataset holds no bag slot count"},
		{q: "Can I store ammo in the bank?", class: "HUNTER", want: []string{"Bank rules:"}, guide: 1, game: "ammo may be kept in the bank", src: rsAmmoSrc, data: "the dataset holds no bank rule"},
		{q: "How many arrows can I carry?", class: "HUNTER", want: []string{"Stack size:"}, game: "arrows stack to a set number", src: rsAmmoSrc, data: "the dataset holds no stack size"},
	})
}

func TestOfflineBenchmarkShieldsAndOffHand(t *testing.T) {
	rsRun(t, "shields", "Offline shields: which class may carry one, and the level the data holds none for", []rsCase{
		{q: "Which classes can use shields?", class: "WARRIOR", want: []string{"Armor: cloth at every level. Cannot use a shield.", "Armor: mail until level 40, then plate. Can carry a shield.", "Armor: leather until level 40, then mail. Can carry a shield."}, game: "warriors, paladins and shamans carry shields", src: rsShieldSrc},
		{q: "Can a rogue use a shield?", class: "ROGUE", want: []string{"Cannot use a shield."}, game: "a rogue cannot use a shield", src: rsShieldSrc},
		{q: "Can a hunter use a shield?", class: "HUNTER", want: []string{"Cannot use a shield."}, game: "a hunter cannot use a shield", src: rsShieldSrc},
		{q: "Can a shaman use a shield?", class: "SHAMAN", want: []string{"Can carry a shield."}, game: "a shaman carries a shield", src: rsShieldSrc},
		{q: "Can a druid use a shield?", class: "DRUID", want: []string{"Cannot use a shield."}, game: "a druid cannot use a shield", src: rsShieldSrc},
		{q: "Can I use an off hand shield with a one handed weapon?", class: "WARRIOR", want: []string{"Can carry a shield."}, game: "a warrior holds a shield in the off hand beside a one-hand weapon", src: rsShieldSrc, before: true},
		{q: "At what level does a shaman get shield?", class: "SHAMAN", want: []string{"Can carry a shield."}, game: "a shaman carries a shield; the level it is trained is a proficiency the data does not hold", src: rsShieldSrc, data: "the dataset holds no shield proficiency level", before: true},
	})
}

func TestOfflineBenchmarkOffHandAndTwoHanders(t *testing.T) {
	rsRun(t, "off-hand-and-two-handers", "Offline off hands and two-handers: dual wield levels, held items and what a two-hand weapon takes", []rsCase{
		{q: "Can a warrior use a shield with a two-handed weapon?", class: "WARRIOR", want: []string{"a two-hand weapon takes the main hand and the off hand together"}, game: "a two-hand weapon leaves no hand for a shield", src: rsHandSrc},
		{q: "Can I dual wield two-handed weapons?", class: "ROGUE", want: []string{"learns it at level 10", "a two-hand weapon, a shield or a held item takes the off hand"}, game: "dual wield takes two one-hand weapons", src: rsHandSrc},
		{q: "At what level can a hunter dual wield?", class: "HUNTER", want: []string{"learns it at level 20"}, game: "a hunter learns Dual Wield at level 20", src: rsHandSrc},
		{q: "Does a shaman need dual wield to use an off-hand weapon?", class: "SHAMAN", want: []string{"learns it at level 40"}, game: "a shaman learns Dual Wield at level 40", src: rsHandSrc},
		{q: "Can a paladin dual wield?", class: "PALADIN", want: []string{"this class cannot dual wield"}, game: "a paladin cannot dual wield", src: rsHandSrc},
		{q: "Can a mage use a held in off hand item?", class: "MAGE", want: []string{"an item held in the off hand goes in the off hand"}, game: "a held item sits in the off hand", src: rsHandSrc, before: true},
		{q: "What is a held in off-hand item?", class: "PALADIN", want: []string{"an item held in the off hand goes in the off hand"}, game: "a held item sits in the off hand", src: rsHandSrc, before: true},
		{q: "Can rogues use two-handed weapons?", class: "ROGUE", want: []string{rsLearn + "Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Maces, One-Handed Swords, Thrown."}, not: []string{"Two-Handed"}, game: "a rogue learns no two-hand weapon", src: rsWeaponSrc},
		{q: "Can shamans use two-handed maces?", class: "SHAMAN", want: []string{"Two-Handed Axes, Two-Handed Maces."}, game: "a shaman may use a two-hand axe or mace", src: rsWeaponSrc},
		{q: "Can a priest use a two-handed staff?", class: "PRIEST", want: []string{"Staves, Wands."}, game: "a priest may use a staff", src: rsWeaponSrc},
		{q: "Should I use a two-hander or dual wield?", class: "WARRIOR", want: []string{"learns it at level 20"}, game: "a warrior may do either from level 20", src: rsHandSrc},
	})
}

func TestOfflineBenchmarkRelicSlot(t *testing.T) {
	rsRun(t, "relic-slot", "Offline relic slot: libram, idol and totem", []rsCase{
		{q: "Can a paladin use an idol?", class: "PALADIN", want: []string{"takes a libram and no other relic"}, game: "a paladin holds a libram only", src: rsRelicSrc},
		{q: "Can a shaman use a libram?", class: "SHAMAN", want: []string{"takes a totem and no other relic"}, game: "a shaman holds a totem only", src: rsRelicSrc},
		{q: "Can a hunter use a libram?", class: "HUNTER", want: []string{"Has no relic slot"}, game: "a hunter has no relic slot", src: rsRelicSrc},
		{q: "Can a druid equip a totem?", class: "DRUID", want: []string{"takes an idol and no other relic"}, game: "a druid holds an idol, not a totem", src: rsRelicSrc, before: true},
		{q: "Which classes can equip a totem?", class: "WARRIOR", want: []string{"takes a totem and no other relic", "takes a libram and no other relic", "takes an idol and no other relic"}, game: "the relic slot is the shaman's, paladin's and druid's", src: rsRelicSrc, before: true},
		{q: "Do shamans use totems as ranged weapons?", class: "SHAMAN", want: []string{"takes a totem and no other relic"}, game: "a totem goes in the ranged slot", src: rsRelicSrc, before: true},
		{q: "What ranged item can a druid carry?", class: "DRUID", want: []string{"takes an idol and no other relic"}, game: "a druid's ranged slot takes an idol", src: rsRelicSrc, before: true},
		{q: "What goes in the ranged slot for a druid?", class: "DRUID", want: []string{"takes an idol and no other relic"}, game: "a druid's ranged slot takes an idol", src: rsRelicSrc},
		{q: "Which classes have a relic slot?", class: "WARRIOR", want: []string{"Has no relic slot", "takes a libram and no other relic"}, game: "paladin, druid and shaman", src: rsRelicSrc},
		{q: "Which slot does a [Libram of Grace] go in?", class: "PALADIN", want: []string{"Libram of Grace: relic: the ranged slot"}, game: "a libram goes in the relic slot, the ranged slot", src: rsRelicSrc},
		{q: "Which slot does a [Totem of Life] use?", class: "SHAMAN", want: []string{"Totem of Life: relic: the ranged slot"}, game: "a totem goes in the relic slot, the ranged slot", src: rsRelicSrc},
		{q: "What is the best libram for a retribution paladin?", class: "PALADIN", want: []string{"Best in slot gear:"}, guide: 1, game: "a libram is picked for its effect", src: rsRelicSrc, data: "the dataset holds no relic effect"},
	})
}

func TestOfflineBenchmarkGatheringToolsAndPole(t *testing.T) {
	rsRun(t, "gathering-tools-and-pole", "Offline gathering tools and the fishing pole: which tool, which hand, what the data lacks", []rsCase{
		{q: "Which tool does a skinner need?", class: "WARRIOR", want: []string{"Skinning: needs the Skinning Knife"}, game: "a skinner needs a skinning knife", src: rsToolSrc},
		{q: "Do I need a mining pick equipped to mine?", class: "WARRIOR", want: []string{"Mining: needs the Mining Pick"}, game: "a miner needs a mining pick", src: rsToolSrc},
		{q: "Does a herbalist need a tool?", class: "WARRIOR", want: []string{"Herbalism: the advisor's tool table and the game data name no tool item"}, game: "an herbalist needs no tool", src: rsToolSrc},
		{q: "Does a fishing pole go in the main hand?", class: "WARRIOR", want: []string{"Fishing Pole: two-hand weapon: the main hand, and it takes the off hand too"}, game: "a fishing pole is a two-hand weapon", src: rsToolSrc, before: true},
		{q: "Can a fishing pole go in the ranged slot?", class: "WARRIOR", want: []string{"Fishing Pole: two-hand weapon"}, game: "a fishing pole is a two-hand weapon, no ranged item", src: rsToolSrc, before: true},
		{q: "Does a mining pick go in the main hand?", class: "WARRIOR", want: []string{"Mining Pick: main hand weapon"}, game: "a mining pick is a main-hand weapon", src: rsToolSrc, before: true},
		{q: "Which slot does a skinning knife use?", class: "ROGUE", want: []string{"Skinning Knife: one-hand weapon"}, game: "a skinning knife is a one-hand weapon", src: rsToolSrc, before: true},
		{q: "Which hand does a [Fishing Pole] go in?", class: "WARRIOR", want: []string{"Fishing Pole: two-hand weapon: the main hand, and it takes the off hand too"}, game: "a fishing pole is a two-hand weapon", src: rsToolSrc},
		{q: "Which hand does a [Mining Pick] go in?", class: "WARRIOR", want: []string{"Mining Pick: main hand weapon"}, game: "a mining pick is a main-hand weapon", src: rsToolSrc},
		{q: "What fishing skill does a Strong Fishing Pole need?", class: "WARRIOR", want: []string{"Profession tool effects:"}, guide: 1, game: "a pole has a fishing skill to use it", src: rsToolSrc, data: "the dataset holds no pole skill need"},
		{q: "Which lure gives the most fishing skill?", class: "WARRIOR", want: []string{"Fishing:"}, guide: 1, game: "a lure adds fishing skill for a time", src: rsToolSrc, data: "the dataset holds no lure effect"},
		{q: "Do I need a lure to fish?", class: "WARRIOR", want: []string{"Fishing:"}, guide: 1, game: "a lure is optional", src: rsToolSrc, data: "the dataset holds no lure rule"},
	})
}
