package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline special bag, thrown weapon and fishing pole, hearthstone cooldown, instance entry limit and lockout, walking time and skill book recheck: what the advisor puts in front of the model when a
// player asks in words the earlier benchmarks did not use which bag holds what, which fishing pole or pick to carry, how often the hearthstone may be used, how long until another dungeon may be entered,
// how long a walk between two zones takes and which book teaches a profession rank, beside the dataset's rows (items: class 1 container subclasses 1 soul, 2 herb and 3 enchanting, class 11 quivers and pouches,
// subclass 20 fishing poles with required_level and buy_price; weapon_skills and weapon_masters; profession_tiers: skill, character level and book per rank; recipes) and the game's own rules the earlier
// benchmarks cite (the Forever profession and class guides, read live earlier: no browser was used here, so a guide value is checked only as "the advisor states the dataset's value, says what the dataset
// lacks and offers the guide lookup"). The dataset holds no bag slot count, no mining or gem bag, no hearthstone cooldown, no hourly entry limit or lockout length and no walking time; a row for such a value
// is a data finding, marked "(data)". A row marked "before" gave the model no line, a wrong line or a line for the wrong kind of travel before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	xbBagSrc    = "dataset items (class 1 container subclasses 1 soul, 2 herb, 3 enchanting; class 11 quivers and ammo pouches: required_level, allowable_class_mask); game: Warcraft Wiki, Container; Forever profession guides"
	xbToolSrc   = "dataset items (Fishing Pole, Mining Pick, Skinning Knife: buy_price, vendor_sources; weapon subclass 20 fishing poles: required_level, buy_price); thrown: weapon_skills and weapon_masters; game: Forever profession and class guides"
	xbHearthSrc = "dataset: no Hearthstone row, cooldown or bind rule; the capture holds the place the hearthstone is bound to; game: Warcraft Wiki, Hearthstone; Forever guides"
	xbLimitSrc  = "dataset instances (level range, group size, entrance); no lockout, reset period or per-hour entry limit; game: Warcraft Wiki, Instance and Raid; Forever dungeon guides"
	xbWalkSrc   = "advisor travel graph (hand-written zone borders: 8 minutes across a zone border, 2 between a city and its zone; transports); the dataset holds no walking time; game: Forever zone guides"
	xbBookSrc   = "dataset profession_tiers (skill and character level each rank asks, trainer, book or quest), recipes (learn_skill, learned_from); game: Forever profession guides"
)

// xbChar is the character a question is put by: side, class, level 40, bound to Orgrimmar.
func xbChar(side, class string) character.Character {
	lv := 40
	return character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv, Hearth: "Orgrimmar"}
}

// xbFacts is every facts line the ask path adds for the question, in the order it adds them (the profession tool, the item and the bag lines, the limit lines, the hearthstone and the travel route).
func xbFacts(q string, c character.Character) string {
	ds := pcbStore()
	var parts []string
	for _, f := range []string{
		ask.WeaponFacts(c, ds, q), ask.ProfessionToolFacts(ds, q), ask.LimitFacts(q), ask.ProfessionTrainerFacts(c, ds, q), ask.ProfessionRankFacts(c, ds, q), ask.RecipeSkillFacts(ds, q),
		ask.HearthstoneFacts(c, q, 0), ask.TravelRouteFacts(c, zpQx(), ds, q), ask.AmmoBagFacts(ds, q), ask.AmmoFacts(c, ds, q),
	} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// xbCase is one question: the markers its facts must carry and must not, whether a guide page may be read, and the dataset and game values it is compared with.
type xbCase struct {
	q, side, class string
	want, not      []string
	guide          bool
	ref, src       string
	data           string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker or carried a wrong one
}

// xbRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the reference.
func xbRun(t *testing.T, area, title string, cases []xbCase) {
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
		facts := xbFacts(tc.q, xbChar(side, class))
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
		if g := ask.GuideLookup(tc.q); bad == "" && tc.guide != g {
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

// xbBagNames is the names of the container items of one special bag subclass the dataset lists, sorted.
func xbBagNames(t *testing.T, sub int64) []string {
	t.Helper()
	rows, err := pcbStore().Filter("items", store.Range{Column: "slot", Min: int64(18), Max: int64(18)})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range rows {
		if num(r["class_id"]) == 1 && num(r["subclass_id"]) == sub {
			names = append(names, text(r["name"]))
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		t.Fatalf("no container of subclass %d in the snapshot", sub)
	}
	return names
}

// TestOfflineBenchmarkSpecialBagWordings: which bag holds what, asked by the thing carried ("a bag for arrows", "an herb bag", "a gem bag") or the carrier ("what does a miner want"): the quiver, the ammo pouch
// and the class bags the dataset lists by container subclass, and the kind of item each holds by the game's rule; a mining or gem bag is no row of the dataset and a slot count is none either.
func TestOfflineBenchmarkSpecialBagWordings(t *testing.T) {
	soul, herb, ench := xbBagNames(t, 1), xbBagNames(t, 2), xbBagNames(t, 3)
	pouches := "dataset items: quiver (class 11 subclass 2) holds arrows, ammo pouch (subclass 3) holds bullets; none of the quivers and pouches carries a class limit"
	xbRun(t, "special-bag-wordings", "Offline special bags: what each holds and who carries it", []xbCase{
		{q: "Which bag should a hunter carry for arrows?", side: "Alliance", class: "HUNTER", want: []string{"Quivers, ammo pouches and class bags:", "a quiver holds only arrows"}, before: true, src: xbBagSrc,
			ref: pouches + "; a quiver holds arrows only"},
		{q: "What can I put in an herb bag?", want: []string{"an herb bag holds only herbs", "herb bags: " + strings.Join(herb, ", ")}, before: true, src: xbBagSrc,
			ref: "dataset items, container subclass 2 (herb bag): " + strings.Join(herb, ", ") + "; game: an herb bag holds herbs only"},
		{q: "Can a warlock use a soul bag for anything but shards?", class: "WARLOCK", want: []string{"a soul bag holds only soul shards", "soul bags: " + strings.Join(soul, ", "), "Soul Pouch (warlocks only)"}, before: true, src: xbBagSrc,
			ref: "dataset items, container subclass 1 (soul bag): " + strings.Join(soul, ", ") + ", each with a warlock class limit; game: a soul bag holds soul shards only"},
		{q: "Is there an enchanting bag and what does it hold?", class: "MAGE", guide: true, want: []string{"an enchanting bag holds only enchanting materials", "enchanting bags: " + strings.Join(ench, ", ")}, before: true, src: xbBagSrc,
			ref: "dataset items, container subclass 3 (enchanting bag): " + strings.Join(ench, ", ") + "; game: an enchanting bag holds enchanting materials only"},
		{q: "Which special bag does a miner want?", want: []string{"a mining bag holds only ore, bars and stones", "no mining bag"}, before: true, src: xbBagSrc,
			ref: "dataset items: no container of subclass 6 (mining bag); game: a mining bag holds ore, bars and stones", data: "game: a mining bag exists; the items rows hold none"},
		{q: "Which bag holds gems?", class: "ROGUE", want: []string{"a gem bag holds only gems", "no gem bag"}, before: true, src: xbBagSrc, guide: true,
			ref: "dataset items: no container of subclass 5 (gem bag); game: a gem bag holds gems", data: "game: a gem bag exists; the items rows hold none"},
		{q: "Should my rogue carry an ammo pouch?", class: "ROGUE", want: []string{"only a hunter, rogue or warrior fires ammo", "ammo pouch (subclass 3) holds bullets", "a thrown weapon neither"}, src: xbBagSrc,
			ref: pouches + "; a thrown weapon takes no ammo, so only a rogue with a gun wants a pouch"},
		{q: "Can a priest use an ammo pouch?", class: "PRIEST", want: []string{"for any other class one has no use"}, src: xbBagSrc, ref: pouches + "; only a hunter, rogue or warrior fires ammo"},
		{q: "How many slots does the Hunter's quiver have?", class: "HUNTER", want: []string{"Bag and bank size:", "no slot count"}, guide: true, src: xbBagSrc,
			ref: "dataset items: a quiver row holds a name, level and class mask, no slot count", data: "game: a quiver has a slot count; the items rows hold none"},
	})
}

// xbPole is the pole's row: its required level and the price a vendor asks, as the advisor words them.
func xbPole(t *testing.T, name string) string {
	t.Helper()
	rows, err := pcbStore().Filter("items", store.Range{Column: "name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		t.Fatalf("pole %q: not in the snapshot (%v)", name, err)
	}
	return fmt.Sprintf("%s (needs level %d, price %s)", name, num(rows[0]["required_level"]), vendors.Money(num(rows[0]["buy_price"])))
}

// TestOfflineBenchmarkPoleThrownToolWordings: the fishing pole, mining pick and skinning knife a player carries, and the thrown weapon a rogue or warrior uses: the poles the dataset lists with their level and
// price (and no skill bonus), the vendor of a pick or knife, the weapon master of thrown weapons and the rule that a thrown weapon takes no ammo.
func TestOfflineBenchmarkPoleThrownToolWordings(t *testing.T) {
	strong, bigIron := xbPole(t, "Strong Fishing Pole"), xbPole(t, "Big Iron Fishing Pole")
	poleRef := "dataset items, weapon subclass 20: Fishing Pole 23c, " + strong + ", " + bigIron + "; no skill bonus column"
	xbRun(t, "pole-thrown-tool-wordings", "Offline fishing poles, mining picks and thrown weapons: asked by the choice", []xbCase{
		{q: "Which fishing pole should I buy?", guide: true, want: []string{"Fishing poles the data lists:", strong}, before: true, src: xbToolSrc, ref: poleRef, data: "game: the guides give each pole's fishing skill bonus; the items rows hold none"},
		{q: "What's the best fishing pole for a level 30?", class: "MAGE", guide: true, want: []string{bigIron}, before: true, src: xbToolSrc, ref: poleRef, data: "game: the guides give each pole's fishing skill bonus; the items rows hold none"},
		{q: "Is a better fishing pole worth the gold?", guide: true, want: []string{"Fishing poles the data lists:"}, before: true, src: xbToolSrc, ref: poleRef, data: "game: the guides give each pole's fishing skill bonus; the items rows hold none"},
		{q: "Do I need a skinning knife to skin?", want: []string{"Skinning: needs the Skinning Knife (item); buy Skinning Knife from a vendor"}, src: xbToolSrc, ref: "dataset items: Skinning Knife, sold by a vendor (vendor_sources)"},
		{q: "Which mining pick should I carry?", guide: true, want: []string{"Mining: needs the Mining Pick (item); buy Mining Pick from a vendor"}, src: xbToolSrc, ref: "dataset items: Mining Pick, sold by a vendor (vendor_sources)"},
		{q: "What is the best thrown weapon for a rogue at 40?", class: "ROGUE", want: []string{"Weapon choice by class and spec:", "Thrown"}, guide: true, src: xbToolSrc,
			ref: "dataset weapon_skills: a rogue can learn Thrown; no ranking of thrown weapons", data: "game: the class guides name the best thrown weapon; the items rows hold no ranking"},
		{q: "Where does a rogue learn throwing weapons?", class: "ROGUE", want: []string{"Weapon Masters of the character's faction who teach Thrown", "Hanashi or Sayoc in Orgrimmar"}, guide: true, src: xbToolSrc,
			ref: "dataset weapon_masters: Hanashi and Sayoc in Orgrimmar teach Thrown to the Horde"},
		{q: "Do thrown weapons use ammo?", class: "ROGUE", want: []string{"a thrown weapon and a wand need none"}, src: xbToolSrc, ref: "game: a thrown weapon is its own ammunition, so no quiver or pouch; the dataset links no ammo to a weapon"},
	})
}

// TestOfflineBenchmarkHearthstoneCooldownWordings: how often the hearthstone may be used and where it is bound, asked by the minutes between uses, "every hour", "again" and the bind when a player moves on: the data
// holds no cooldown or bind rule, so the facts say so and carry the place the capture holds.
func TestOfflineBenchmarkHearthstoneCooldownWordings(t *testing.T) {
	noRule := []string{"no cooldown length", "no bind rule"}
	bound := "the capture: the hearthstone is bound to Orgrimmar; the dataset holds no cooldown or bind rule"
	xbRun(t, "hearthstone-cooldown-wordings", "Offline hearthstone cooldown and bind: asked by the minutes, the hour or the move", []xbCase{
		{q: "How many minutes between hearthstone uses?", want: noRule, guide: true, before: true, src: xbHearthSrc, ref: bound, data: "game: the hearthstone has a cooldown; no row holds it"},
		{q: "Can I use my hearthstone every hour?", want: noRule, guide: true, before: true, src: xbHearthSrc, ref: bound, data: "game: the hearthstone has a cooldown; no row holds it"},
		{q: "How long is the cooldown on my hearthstone?", want: []string{"Travel times:", "no hearthstone cooldown", "bound to Orgrimmar"}, guide: true, src: xbHearthSrc, ref: bound, data: "game: the hearthstone has a cooldown; no row holds it"},
		{q: "When can I hearth home again?", want: []string{"The character's own hearthstone", "bound to Orgrimmar", "whether it is ready was not captured"}, guide: true, src: xbHearthSrc, ref: bound},
		{q: "Should I change my hearthstone bind when I move to Ashenvale?", want: []string{"no bind rule", "bound to Orgrimmar"}, guide: true, src: xbHearthSrc, ref: bound, data: "game: a bind changes at any inn; no row holds the rule"},
		{q: "Does binding at an inn cost gold?", want: []string{"no bind rule"}, guide: true, src: xbHearthSrc, ref: bound, data: "game: a bind is free at an innkeeper; no row holds the rule"},
	})
}

// TestOfflineBenchmarkInstanceLimitLockoutWordings: how many instances may be entered in an hour and when a saved raid resets, asked by the dungeon waited for, the save that expires or the weekly or three-day period:
// the dataset holds no lockout or entry limit, so the facts say so and the guide lookup is on.
func TestOfflineBenchmarkInstanceLimitLockoutWordings(t *testing.T) {
	lock := []string{"Raid lockouts and resets:", "no limit on instances entered per hour"}
	ref := "dataset instances: a level range, a group size and an entrance; no lockout, reset period or per-hour limit"
	data := "game: the guides give the entry limit and the reset period; the instances rows hold none"
	xbRun(t, "instance-limit-lockout-wordings", "Offline instance entry limit and lockout: asked by the wait, the save and the period", []xbCase{
		{q: "How many dungeons can I enter in an hour?", want: lock, guide: true, src: xbLimitSrc, ref: ref, data: data},
		{q: "Why am I told I've entered too many instances recently?", want: lock, guide: true, src: xbLimitSrc, ref: ref, data: data},
		{q: "How many instance runs per hour am I allowed?", want: lock, guide: true, src: xbLimitSrc, ref: ref, data: data},
		{q: "How long until I can enter another dungeon?", want: lock, guide: true, before: true, src: xbLimitSrc, ref: ref, data: data},
		{q: "When does my Molten Core save expire?", want: lock, guide: true, before: true, src: xbLimitSrc, ref: ref, data: data},
		{q: "Is the raid lockout weekly or every few days?", want: lock, guide: true, src: xbLimitSrc, ref: ref, data: data},
		{q: "Can I be saved to Zul'Gurub twice?", want: lock, guide: true, src: xbLimitSrc, ref: ref, data: data},
	})
}

// xbWalk is a walking time question: the route line the advisor's graph gives and the legs it must not use.
func xbWalk(q, side, line string, not []string, ref string, before bool) xbCase {
	return xbCase{q: q, side: side, class: "MAGE", want: []string{line}, not: not, ref: ref, src: xbWalkSrc, before: before}
}

// TestOfflineBenchmarkWalkingTimeWordings: how long a walk between two zones takes, asked by the minutes, the walking time, "how far" or the run, and on foot: the travel graph's minutes (8 across a zone border,
// 2 between a city and its zone) with no flight, boat, zeppelin or tram in a walk, and no walking time between continents.
func TestOfflineBenchmarkWalkingTimeWordings(t *testing.T) {
	boats := []string{"Zeppelin", "Boat", "Deeprun Tram", "Fly "}
	xbRun(t, "walking-time-wordings", "Offline walking time between zones: asked by the minutes, the time, the distance or the run", []xbCase{
		xbWalk("How many minutes does it take to walk from Elwynn Forest to Westfall?", "Alliance", "Route from Elwynn Forest to Westfall, about 8 min:", boats, "travel graph: Elwynn Forest borders Westfall, 1 border x 8 min = 8 min", true),
		xbWalk("Walking time from Orgrimmar to Thunder Bluff?", "Horde", "Route from Orgrimmar to Thunder Bluff, about 20 min:", boats, "travel graph: Orgrimmar-Durotar 2, Durotar-The Barrens 8, The Barrens-Mulgore 8, Mulgore-Thunder Bluff 2 = 20 min", true),
		xbWalk("How far is Westfall from Elwynn Forest?", "Alliance", "Route from Elwynn Forest to Westfall, about 8 min:", boats, "travel graph: 1 border x 8 min = 8 min", true),
		xbWalk("How long does it take to run to Westfall from Elwynn Forest?", "Alliance", "Route from Elwynn Forest to Westfall, about 8 min:", boats, "travel graph: 1 border x 8 min = 8 min", true),
		xbWalk("How long does it take to walk from Stormwind City to Ironforge?", "Alliance", "Route from Stormwind City to Ironforge, about 44 min:", boats,
			"travel graph on foot: Stormwind City-Elwynn Forest 2, then 5 borders x 8 (Redridge Mountains, Riverglades, Badlands, Loch Modan, Dun Morogh), Dun Morogh-Ironforge 2 = 44 min; the Deeprun Tram is no walk", true),
		xbWalk("How long to walk from Orgrimmar to Undercity on foot?", "Horde", "No way on foot joins Orgrimmar and Undercity", boats, "travel graph: the two cities are on different continents, so a boat or zeppelin is the only way and no walking time exists", true),
		xbWalk("How do I get from Stormwind City to Ironforge?", "Alliance", "Deeprun Tram from Stormwind to Ironforge", []string{"Walk or ride"}, "travel graph: the Deeprun Tram, about 5 min; a question that does not ask for the walk keeps the fastest way", false),
		xbWalk("Fastest way from Orgrimmar to Undercity?", "Horde", "Zeppelin from Orgrimmar to Undercity", []string{"No way on foot"}, "travel graph: the Orgrimmar-Undercity zeppelin, about 10 min", false),
	})
}

// TestOfflineBenchmarkSkillBookWordings: which book or manual teaches a profession rank or recipe and at what skill, asked by the book's own name ("the Artisan Cookbook") or the rank and the book: the rank rows' skill
// and character level and the book the trainer rows name.
func TestOfflineBenchmarkSkillBookWordings(t *testing.T) {
	xbRun(t, "skill-book-wordings", "Offline skill books: asked by the book's name or the rank", []xbCase{
		{q: "What skill do I need for the Artisan Cookbook?", want: []string{"Artisan Cooking: needs Cooking skill 225 and character level 35"}, before: true, src: xbBookSrc,
			ref: "dataset profession_tiers: Artisan Cooking needs skill 225 and character level 35, gained by a quest"},
		{q: "At what level can I get the Artisan Cookbook?", want: []string{"character level 35"}, before: true, src: xbBookSrc, ref: "dataset profession_tiers: Artisan Cooking needs character level 35"},
		{q: "Which book teaches Expert First Aid?", want: []string{"Expert First Aid - Under Wraps book", "needs First Aid skill 125 and character level 20"}, src: xbBookSrc,
			ref: "dataset profession_tiers: Expert First Aid needs skill 125 and character level 20, book Expert First Aid - Under Wraps"},
		{q: "Where do I learn Expert Fishing?", want: []string{"Expert Fishing - The Bass and You book", "Old Man Heming in Booty Bay"}, guide: true, src: xbBookSrc,
			ref: "dataset profession_tiers: Expert Fishing is taught by Old Man Heming in Booty Bay from the book The Bass and You"},
		{q: "Which manual teaches Heavy Silk Bandage and at what skill?", want: []string{"Heavy Silk Bandage (First Aid)", "It needs First Aid 180"}, src: xbBookSrc,
			ref: "dataset recipes: Heavy Silk Bandage, First Aid learn_skill 180"},
		{q: "What teaches a hunter to use a gun?", class: "HUNTER", want: []string{"Weapon Masters of the character's faction who teach Guns", "Ansekhwa in Thunder Bluff"}, guide: true, src: xbBookSrc,
			ref: "dataset weapon_masters: Ansekhwa in Thunder Bluff teaches Guns to the Horde (a weapon skill is taught by a Weapon Master, no book)"},
	})
}
