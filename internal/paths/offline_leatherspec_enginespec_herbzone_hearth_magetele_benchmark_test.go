package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline leatherworking and engineering specialization, herb node by zone and skill, hearthstone and innkeeper binding, and mage teleport and portal recheck: what the advisor puts in front of the model
// when a player asks, in words the earlier benchmarks did not use, what opens Dragonscale, Elemental or Tribal Leatherworking and Gnomish or Goblin Engineering, which herbs grow in a zone and what skill each
// needs, where to bind the hearthstone and how to change it, and at which level a mage learns the teleport or portal to a city, beside the dataset's rows and the Forever guides' recorded values. The dataset
// holds no specialization, branch or specialization trainer; its herb node table holds Peacebloom, Silverleaf, Earthroot and Briarthorn with their skill and zones, and the wow-professions Herbalism route holds
// every other herb by skill band and zone (with a skill in a step's note for some); it holds no Hearthstone row, cooldown or bind rule (the capture holds the bound place); and its class_spells rows give each
// mage Teleport and Portal spell its level. No browser was used, so a guide value is checked as "the advisor states what the dataset or the guide rows hold, says what they lack, names no value from memory and
// offers the guide lookup"; a row whose value the data lacks is a data finding, marked "(data)". A row marked "before" gave the model a wrong line, no line or no guide page before the fix. make
// offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	lsSpecSrc   = "dataset: no specialization, branch or specialization trainer row (recipes hold a learn skill and where it is learned only); game: Dragonscale, Elemental and Tribal Leatherworking, Gnomish and Goblin Engineering are chosen at a trainer (the Forever leatherworking and engineering guides, Warcraft Wiki Profession specializations)"
	lsHerbSrc   = "dataset gathering_nodes (Peacebloom, Silverleaf, Earthroot, Briarthorn: skill, zones) and the wow-professions Herbalism route (every step's skill band, zones, herbs and note); game: the Forever herbalism guide"
	lsHearthSrc = "dataset: no Hearthstone row, cooldown or bind rule; the capture holds the place the hearthstone is bound to; game: the hearthstone binds at an innkeeper and may be used about once an hour (Warcraft Wiki, Hearthstone; the Forever guides)"
	lsMageSrc   = "dataset class_spells (mage Teleport: and Portal: spells by city: level); no side, reagent, cost or trainer; game: Teleport at level 20 (Stormwind, Ironforge, Orgrimmar, Undercity) and 30 (Darnassus, Thunder Bluff), Portal at 40 and 50 (Warcraft Wiki, Teleport and Portal pages)"

	lsSpecMark   = "Profession specializations:"
	lsHerbHead   = "Gathering nodes (the skill each needs and where it is found, from the game data; answer from these):"
	lsHearthMark = "Hearthstone: the game data holds no row for the Hearthstone item"
	lsMageMark   = "Mage teleports and portals (class_spells, class mage"
	lsNotInData  = "Not in the data:"
)

// lsFacts is the facts lines the ask path adds for the kinds of question here, in the order it adds them, for a character of the side and class that holds a hearthstone bound to Orgrimmar. kinds names the
// lines the area's questions can get: g gathering nodes and the place lookup, m crafting uses, l the limit lines, p the profession trainers, s the spell and class trainer lines, h the hearthstone and the
// route home, t the mage teleport and portal line. A line a question cannot get is left out, so each test stays within its time cap.
func lsFacts(c mrcCase, kinds string) string {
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
	ch := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &lv, Hearth: "Orgrimmar"}
	var parts []string
	for _, k := range []struct {
		kind byte
		f    func() string
	}{{'g', func() string { return ask.GatherFacts(ds, c.q) }}, {'m', func() string { return ask.MaterialUseFacts(ds, c.q) }}, {'l', func() string { return ask.LimitFacts(c.q) }},
		{'g', func() string { return ask.PlaceMissFacts(ds, nil, c.q) }}, {'h', func() string { return ask.TravelRouteFacts(ch, nil, ds, c.q) }}, {'s', func() string { return ask.TrainerWhereFacts(ch, c.q) }},
		{'p', func() string { return ask.ProfessionTrainerFacts(ch, ds, c.q) }}, {'s', func() string { return ask.SpellFacts(ch, ds, c.q) }}, {'h', func() string { return ask.HearthstoneFacts(ch, c.q, 0) }},
		{'t', func() string { return ask.PortalFacts(ch, ds, c.q) }}} {
		if strings.IndexByte(kinds, k.kind) < 0 {
			continue
		}
		if f := k.f(); f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// lsRun checks each question's facts for the markers and the guide lookup, and sets the line the last marker came from beside the dataset and game value.
func lsRun(t *testing.T, area, title, kinds string, cases []mrcCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := lsFacts(tc, kinds)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else {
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

// lsLeatherCases is the cases of TestOfflineBenchmarkLeatherworkingSpecializationWordings (split into tests of a few questions each so every test stays within its time cap): what opens Dragonscale, Elemental and Tribal Leatherworking, who teaches it and what a branch makes: the data holds no specialization, so the line says so, names
// no skill, level or trainer from memory, and a guide page may be read.
func lsLeatherCases() []mrcCase {
	s := func(q, class, game string, before bool, more ...string) mrcCase {
		return mrcCase{q: q, side: "Horde", class: class, want: append([]string{lsSpecMark}, more...), guide: true, ref: game, src: lsSpecSrc, before: before}
	}
	return []mrcCase{
		s("What skill do I need to learn Dragonscale Leatherworking?", "HUNTER", "the guides give the Leatherworking skill and level that open Dragonscale", false),
		s("Which leatherworking specialisation should I choose at 40?", "HUNTER", "the guides compare the three branches", false),
		s("How do I become an Elemental Leatherworker?", "SHAMAN", "the guides name the Elemental trainer and its requirement", false),
		s("Can I switch from Dragonscale to Tribal later?", "HUNTER", "a leatherworker holds one branch (guides)", false),
		s("Which leatherworking branch makes Wolfshead Helm?", "DRUID", "the guides say which branch makes the helm", true),
		s("Which leatherworking trainer teaches Tribal?", "HUNTER", "the guides name the Tribal Leatherworking trainer; the trainers table places the profession's own trainers", true, "Leatherworking trainers (from the game data; answer from these):"),
		s("Can I make Nightscape Armor without a specialisation?", "HUNTER", "the guides say which branch makes it", false),
		s("Can leatherworkers respec their specialization?", "HUNTER", "the guides say whether a branch can be unlearned and what it costs", false),
		s("How much does Dragonscale Leatherworking cost to learn?", "HUNTER", "the guides give the training cost", false),
	}
}

func TestOfflineBenchmarkLeatherworkingSpecializationWordingsA(t *testing.T) {
	lsRun(t, "advice-leatherworking-specialization-a", "Offline leatherworking specialization: skill, level, trainer and what a branch makes (a)", "lmp", lsLeatherCases()[0:2])
}

func TestOfflineBenchmarkLeatherworkingSpecializationWordingsB(t *testing.T) {
	lsRun(t, "advice-leatherworking-specialization-b", "Offline leatherworking specialization: skill, level, trainer and what a branch makes (b)", "lmp", lsLeatherCases()[2:4])
}

func TestOfflineBenchmarkLeatherworkingSpecializationWordingsC(t *testing.T) {
	lsRun(t, "advice-leatherworking-specialization-c", "Offline leatherworking specialization: skill, level, trainer and what a branch makes (c)", "lmp", lsLeatherCases()[4:6])
}

func TestOfflineBenchmarkLeatherworkingSpecializationWordingsD(t *testing.T) {
	lsRun(t, "advice-leatherworking-specialization-d", "Offline leatherworking specialization: skill, level, trainer and what a branch makes (d)", "lmp", lsLeatherCases()[6:8])
}

func TestOfflineBenchmarkLeatherworkingSpecializationWordingsE(t *testing.T) {
	lsRun(t, "advice-leatherworking-specialization-e", "Offline leatherworking specialization: skill, level, trainer and what a branch makes (e)", "lmp", lsLeatherCases()[8:9])
}

// lsEngineerCases is the cases of TestOfflineBenchmarkEngineeringSpecializationWordings (split into tests of a few questions each so every test stays within its time cap): what opens Gnomish and Goblin Engineering, where it is learned and what it makes, in words the earlier benchmarks did not use; the gnome racial named alike is no
// specialization line.
func lsEngineerCases() []mrcCase {
	s := func(q, game string, before bool, more ...string) mrcCase {
		return mrcCase{q: q, side: "Alliance", class: "MAGE", want: append([]string{lsSpecMark}, more...), guide: true, ref: game, src: lsSpecSrc, before: before}
	}
	return []mrcCase{
		s("Goblin or Gnomish engineering, which should I pick?", "the guides compare the branches", false),
		s("What skill level do I need for Goblin Engineering?", "the guides give the Engineering skill that opens the branch", false),
		s("Where do I learn Gnomish Engineering?", "the guides name the Gnomish Engineering trainer", false),
		s("Engineering skill 200 specialization requirement", "the guides give the skill that opens a branch", true),
		s("At what engineering skill does the specialization open?", "the guides give the skill that opens a branch", true),
		s("Where do I go to specialise in engineering?", "the guides name the branch trainers", true),
		s("Can I make Goblin Land Mine if I took Gnomish?", "a Gnomish engineer makes the Gnomish devices only (guides)", true),
		s("Can a Horde engineer become Gnomish?", "either branch may be chosen by either side (guides)", false),
		{q: "What does the gnome engineering specialization racial do?", side: "Alliance", class: "MAGE", want: []string{"Racial traits:"}, not: []string{lsSpecMark}, guide: true,
			ref: "a gnome racial, no profession specialization line", src: "no such question: the specialization line must not be added"},
	}
}

func TestOfflineBenchmarkEngineeringSpecializationWordingsA(t *testing.T) {
	lsRun(t, "advice-engineering-specialization-a", "Offline engineering specialization: skill, trainer, branch rules and devices (a)", "lmp", lsEngineerCases()[0:2])
}

func TestOfflineBenchmarkEngineeringSpecializationWordingsB(t *testing.T) {
	lsRun(t, "advice-engineering-specialization-b", "Offline engineering specialization: skill, trainer, branch rules and devices (b)", "lmp", lsEngineerCases()[2:4])
}

func TestOfflineBenchmarkEngineeringSpecializationWordingsC(t *testing.T) {
	lsRun(t, "advice-engineering-specialization-c", "Offline engineering specialization: skill, trainer, branch rules and devices (c)", "lmp", lsEngineerCases()[4:6])
}

func TestOfflineBenchmarkEngineeringSpecializationWordingsD(t *testing.T) {
	lsRun(t, "advice-engineering-specialization-d", "Offline engineering specialization: skill, trainer, branch rules and devices (d)", "lmp", lsEngineerCases()[6:8])
}

func TestOfflineBenchmarkEngineeringSpecializationWordingsE(t *testing.T) {
	lsRun(t, "advice-engineering-specialization-e", "Offline engineering specialization: skill, trainer, branch rules and devices (e)", "lmp", lsEngineerCases()[8:9])
}

// lsHerbCases is the cases of TestOfflineBenchmarkHerbZoneSkillWordings (split into tests of a few questions each so every test stays within its time cap): which herbs grow in a zone and which skill a herb needs, asked by herb, zone, skill and "found in", for the four nodes the table holds, the herbs the guide's route holds (with a
// skill in the step's note for some) and herbs neither holds.
func lsHerbCases() []mrcCase {
	h := func(q, side, ref string, before bool, more ...string) mrcCase {
		return mrcCase{q: q, side: side, class: "DRUID", want: append([]string{lsHerbHead}, more...), not: []string{lsNotInData}, guide: true, ref: ref, src: lsHerbSrc, before: before}
	}
	return []mrcCase{
		h("What level can I pick Briarthorn at skill 70?", "Alliance", "dataset gather node: Briarthorn, Herbalism 70 (game 70)", false, "Briarthorn: needs Herbalism 70; found in Hillsbrad Foothills, The Barrens"),
		h("Where can I find Kingsblood in the Barrens?", "Horde", "guide step: Kingsblood at Herbalism 115 to 170 in Hillsbrad Foothills, Stonetalon Mountains, Arathi Highlands, note: needs skill 125 (game 125)", true,
			"Kingsblood: the node table has no row for it; the wow-professions guide gathers it at Herbalism 115 to 170 in Hillsbrad Foothills, Stonetalon Mountains, Arathi Highlands", "its note says it needs Herbalism 125"),
		h("What herbalism skill is needed for Khadgar's Whisker?", "Alliance", "guide step note: Khadgar's Whisker needs skill 185 (game 185)", false, "its note says it needs Herbalism 185"),
		h("Where is Ghost Mushroom found?", "Horde", "guide step: Ghost Mushroom at Herbalism 230 to 270 in The Hinterlands, note: needs skill 245 (game 245)", false,
			"Ghost Mushroom: the node table has no row for it; the wow-professions guide gathers it at Herbalism 230 to 270 in The Hinterlands", "its note says it needs Herbalism 245"),
		h("Where do I pick Stranglekelp?", "Alliance", "guide steps: Stranglekelp at Herbalism 70 to 115 in Silverpine Forest, Loch Modan, Darkshore, note: needs skill 85 (game 85)", false, "its note says it needs Herbalism 85"),
		h("What herbs grow in Stonetalon Mountains?", "Horde", "guide step: Herbalism 115 to 170 gathers Bruiseweed, Wild Steelbloom, Stranglekelp, Kingsblood, Liferoot in Stonetalon Mountains", true,
			"In Stonetalon Mountains the wow-professions guide gathers at Herbalism 115 to 170: Bruiseweed, Wild Steelbloom, Stranglekelp, Kingsblood, Liferoot"),
		h("What herbs are found in Arathi Highlands?", "Alliance", "guide steps: Herbalism 115 to 170 and 170 to 205 gather in Arathi Highlands", true,
			"In Arathi Highlands the wow-professions guide gathers at Herbalism 115 to 170: Bruiseweed, Wild Steelbloom, Stranglekelp, Kingsblood, Liferoot; then at Herbalism 170 to 205: Kingsblood, Liferoot, Fadeleaf, Goldthorn, Khadgar's Whisker"),
		h("Which herb is found in Felwood?", "Horde", "guide step: Herbalism 270 to 300 gathers Sungrass, Gromsblood, Golden Sansam, Dreamfoil, Mountain Silversage, Plaguebloom in Felwood", true,
			"In Felwood the wow-professions guide gathers at Herbalism 270 to 300: Sungrass, Gromsblood, Golden Sansam, Dreamfoil, Mountain Silversage, Plaguebloom"),
		h("Which herbs can I pick at herbalism 175?", "Horde", "guide step Herbalism 170 to 205 (Kingsblood, Liferoot, Fadeleaf, Goldthorn, Khadgar's Whisker) in Stranglethorn Vale, Arathi Highlands", true,
			"At Herbalism 175 the wow-professions guide gathers in Stranglethorn Vale, Arathi Highlands (its step for Herbalism 170 to 205: Kingsblood, Liferoot, Fadeleaf, Goldthorn, Khadgar's Whisker"),
		h("Where do I go for herbs at skill 250?", "Horde", "guide step Herbalism 230 to 270 in The Hinterlands", false, "At Herbalism 250 the wow-professions guide gathers in The Hinterlands"),
		h("Where should I herb at skill 100?", "Alliance", "guide step Herbalism 70 to 115 in Silverpine Forest, Loch Modan, Darkshore", false, "At Herbalism 100 the wow-professions guide gathers in Silverpine Forest, Loch Modan, Darkshore"),
		{q: "Is Arthas' Tears in Western Plaguelands?", side: "Alliance", class: "DRUID", want: []string{lsHerbHead, "arthas' tears: the node table and the wow-professions guide route hold no row for it"}, guide: true,
			ref: "no node row and no guide step: the line says so and gives no zone (game: Arthas' Tears needs 220)", src: lsHerbSrc, before: true, data: "no node row and no guide step for Arthas' Tears; the game's skill is 220"},
		{q: "Where is Gromsblood found?", side: "Horde", class: "DRUID", want: []string{lsHerbHead, "Gromsblood: the node table has no row for it; the wow-professions guide gathers it at Herbalism 270 to 300 in Felwood, and gives no skill for it"}, guide: true,
			ref: "guide step: Gromsblood at Herbalism 270 to 300 in Felwood (game: Gromsblood needs 230)", src: lsHerbSrc, data: "no node row and no skill in the guide's note; the game's is 230"},
		{q: "What skill do I need for Golden Sansam?", side: "Horde", class: "DRUID", want: []string{lsHerbHead, "Golden Sansam: the node table has no row for it; the wow-professions guide gathers it at Herbalism 230 to 270 in The Hinterlands"}, guide: true,
			ref: "guide step: Golden Sansam at Herbalism 230 to 270 in The Hinterlands (game: Golden Sansam needs 260)", src: lsHerbSrc, data: "no node row and no skill in the guide's note; the game's is 260"},
	}
}

func TestOfflineBenchmarkHerbZoneSkillWordingsA(t *testing.T) {
	lsRun(t, "advice-herb-zone-skill-a", "Offline herbs by zone and skill: the node table, the guide's steps and notes, and a herb neither holds (a)", "g", lsHerbCases()[0:5])
}

func TestOfflineBenchmarkHerbZoneSkillWordingsB(t *testing.T) {
	lsRun(t, "advice-herb-zone-skill-b", "Offline herbs by zone and skill: the node table, the guide's steps and notes, and a herb neither holds (b)", "g", lsHerbCases()[5:10])
}

func TestOfflineBenchmarkHerbZoneSkillWordingsC(t *testing.T) {
	lsRun(t, "advice-herb-zone-skill-c", "Offline herbs by zone and skill: the node table, the guide's steps and notes, and a herb neither holds (c)", "g", lsHerbCases()[10:14])
}

// lsHearthCases is the cases of TestOfflineBenchmarkHearthstoneBindingWordings (split into tests of a few questions each so every test stays within its time cap): where to bind, how to change the bind, who binds and how often it may be used, asked with and without the word hearthstone: the line says the data holds no rule, names no inn,
// cooldown or cost from memory, gives the place the capture holds, and a guide page may be read.
func lsHearthCases() []mrcCase {
	b := func(q, side, ref string, before bool, more ...string) mrcCase {
		return mrcCase{q: q, side: side, class: "MAGE", want: append([]string{lsHearthMark}, more...), guide: true, ref: ref, src: lsHearthSrc, before: before}
	}
	return []mrcCase{
		b("Where should I bind in the Barrens?", "Horde", "no inn list: the line says the data holds no bind rule and gives the capture's bound place", true),
		b("Is there a free way back to my bind spot?", "Alliance", "the hearthstone is the way back to the bind place (game); the data holds none of its rules", true),
		b("How do I change my hearthstone bind location?", "Horde", "talk to an innkeeper and choose to make the inn home (game)", false),
		b("How long is the hearthstone cooldown?", "Alliance", "no cooldown row; game: about an hour", false),
		b("Where do I rebind my hearth in Stormwind?", "Alliance", "the Stormwind innkeeper (game); the data holds no innkeeper position", false),
		b("I lost my hearthstone, how do I get a new one?", "Alliance", "no replacement rule in the data; game: an innkeeper sells it (guides)", false),
		b("Should I bind my hearth at Booty Bay?", "Horde", "no bind advice in the data", false),
		b("Can I bind my hearthstone in a capital city?", "Horde", "no bind rule in the data", false),
		b("Where is my home bound?", "Alliance", "the capture's bound place", false),
		{q: "Where is the Orgrimmar innkeeper?", side: "Horde", class: "MAGE", want: []string{"Capital city services: the game data holds no bank, auction house, mailbox, innkeeper"}, guide: true,
			ref: "no innkeeper row or position in the data (the vendor lookup reads the innkeeper); game: the innkeeper stands in the Valley of Strength", src: lsHearthSrc, data: "the data holds no innkeeper position"},
	}
}

func TestOfflineBenchmarkHearthstoneBindingWordingsA(t *testing.T) {
	lsRun(t, "advice-hearthstone-binding-a", "Offline hearthstone and innkeeper binding: where, how, how often, and the capture's bound place (a)", "lh", lsHearthCases()[0:5])
}

func TestOfflineBenchmarkHearthstoneBindingWordingsB(t *testing.T) {
	lsRun(t, "advice-hearthstone-binding-b", "Offline hearthstone and innkeeper binding: where, how, how often, and the capture's bound place (b)", "lh", lsHearthCases()[5:10])
}

// lsMageCases is the cases of TestOfflineBenchmarkMageTeleportPortalWordings (split into tests of a few questions each so every test stays within its time cap): the level a mage learns the Teleport and the Portal of each city, which side's cities a mage uses, and who can port the player, asked by city, level and "port": the line gives
// the class_spells levels, names no reagent, cost or trainer from memory.
func lsMageCases() []mrcCase {
	// a guide page may be read for the questions that ask a spell's learning or name a Portal: (the capital city services line names the mage's portal); the others the class_spells levels answer whole
	guide := map[string]bool{"At what level do I learn Teleport: Ironforge?": true, "What level is Portal: Stormwind?": true, "Which level do I get Portal: Undercity?": true,
		"Can a Horde mage portal to Darnassus?": true, "Does Portal: Stormwind work for the whole raid?": true}
	m := func(q, side, class, ref string, before bool, more ...string) mrcCase {
		c := mrcCase{q: q, side: side, class: class, want: append([]string{lsMageMark}, more...), ref: ref, src: lsMageSrc, before: before}
		c.guide = guide[q]
		return c
	}
	return []mrcCase{
		m("At what level do I learn Teleport: Ironforge?", "Alliance", "MAGE", "dataset class_spells: Teleport: Ironforge 20, Portal 40 (game: the same)", false, "Ironforge: Teleport level 20, Portal level 40 (Alliance city)"),
		m("What level is Portal: Stormwind?", "Alliance", "MAGE", "dataset class_spells: Portal: Stormwind 40 (game 40)", false, "Stormwind: Teleport level 20, Portal level 40 (Alliance city)"),
		m("Which level do I get Portal: Undercity?", "Horde", "MAGE", "dataset class_spells: Portal: Undercity 40 (game 40)", false, "Undercity: Teleport level 20, Portal level 40 (Horde city)"),
		m("Can I teleport to Darnassus at level 25?", "Alliance", "MAGE", "dataset class_spells: Teleport: Darnassus 30 (game 30), so not at 25", false, "Darnassus: Teleport level 30, Portal level 50 (Alliance city)"),
		m("Can a Horde mage portal to Darnassus?", "Horde", "MAGE", "the Darnassus spells are an Alliance mage's (game)", false, "This character is Horde: the Horde cities above are its own; an Alliance city's spell is an Alliance mage's."),
		m("Which mage teleport is the first I learn?", "Alliance", "MAGE", "dataset class_spells: the first Teleports are level 20 (game 20)", false, "Teleport level 20"),
		m("Which mage can port me to Ironforge?", "Alliance", "WARRIOR", "a mage of level 40 opens the Portal: Ironforge (dataset class_spells 40, game 40)", true, "Ironforge: Teleport level 20, Portal level 40 (Alliance city)"),
		m("can i port to ironforge at 20", "Alliance", "MAGE", "dataset class_spells: Teleport: Ironforge 20 (game 20), Portal 40", true, "Ironforge: Teleport level 20, Portal level 40 (Alliance city)"),
		m("Does Portal: Stormwind work for the whole raid?", "Alliance", "MAGE", "a Portal opens a gate for the group (class_spells line; game: yes)", false, "a Portal opens a gate for the group"),
		m("Can a mage teleport to Shattrath?", "Alliance", "MAGE", "no Shattrath row: the line tells the model to say so", false, "Say so when a destination asked about has no row above"),
		{q: "What reagents do I need for Teleport: Orgrimmar?", side: "Horde", class: "MAGE", want: []string{lsMageMark, "Class reagents, soul shards, totems and rituals:"}, guide: true, ref: "dataset: no spell reagent table; game: a Teleport takes a Rune of Teleportation",
			src: lsMageSrc, data: "the data holds no spell reagent table; the game's is the Rune of Teleportation"},
		{q: "Where do mages learn Teleport: Undercity?", side: "Horde", class: "MAGE", want: []string{lsMageMark, "Class trainer location: the game data holds no class trainer NPC, name or position", "Teleport: Undercity (mage): level 20."}, guide: true,
			ref: "dataset class_spells: Teleport: Undercity 20; the advisor's own city list holds the capitals with a mage trainer", src: lsMageSrc, data: "the data holds no mage trainer NPC; the game's is in the Undercity's Magic Quarter"},
	}
}

func TestOfflineBenchmarkMageTeleportPortalWordingsA(t *testing.T) {
	lsRun(t, "advice-mage-teleport-portal-a", "Offline mage teleports and portals: levels by city, side and the wordings of a port (a)", "lst", lsMageCases()[0:4])
}

func TestOfflineBenchmarkMageTeleportPortalWordingsB(t *testing.T) {
	lsRun(t, "advice-mage-teleport-portal-b", "Offline mage teleports and portals: levels by city, side and the wordings of a port (b)", "lst", lsMageCases()[4:8])
}

func TestOfflineBenchmarkMageTeleportPortalWordingsC(t *testing.T) {
	lsRun(t, "advice-mage-teleport-portal-c", "Offline mage teleports and portals: levels by city, side and the wordings of a port (c)", "lst", lsMageCases()[8:12])
}
