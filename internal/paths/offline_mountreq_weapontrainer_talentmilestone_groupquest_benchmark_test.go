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

// The offline mount and riding requirement, weapon skill trainer, talent point milestone and group-quest recommendation recheck: what the advisor puts in front of the model when a player asks at what level a
// race or class may ride and what the riding skill and a mount cost, where each class trains a weapon skill in each capital, how many talent points a level has and at which level a talent row opens, and which
// quests are tagged for a group and for how many players, beside the dataset's rows (items class 15 subclass 5 for the mounts, weapon_masters and weapon_skills, quests_observed, instances: no browser was used)
// and the Forever leveling guides and Warcraft Wiki pages the earlier benchmarks cite. The dataset holds no riding skill, no riding trainer and no riding cost, no talent tier or points-per-level column, no quest
// group size and no elite flag, so a question whose answer is one of those checks that the advisor says the data holds none, names no figure from memory and lets a guide page be read: the difference is the
// dataset's, marked "(data)". A row marked "before" gave the model no line, a wrong line or less than the dataset holds before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rqRideSrc   = "dataset: no riding skill, riding trainer or riding cost row (docs/schema.md lists none); game: Apprentice Riding is learned at level 40 and Journeyman Riding at level 60 from the riding trainer of the race (Warcraft Wiki, Riding; Forever leveling guides)"
	rqMountSrc  = "dataset items (class 15, subclass 5: required_level, bonding); game: a mount is soulbound and the level it needs is the one its riding skill is learned at (Warcraft Wiki, Mount)"
	rqWeaponSrc = "dataset weapon_masters (name, city, place, faction, cost and min_level by skill), weapon_skills (learnable by class); game: Weapon Masters of the capitals, never the class trainer (Warcraft Wiki, Weapon Master; Wowhead Classic NPC pages)"
	rqPointSrc  = "game rule: one talent point per level from level 10 (level L has L-9, 51 at level 60); dataset: no per-level count (talent_builds and talent_nodes hold a build's points and a tree's nodes)"
	rqTierSrc   = "game rule: a talent tree has 7 tiers and tier n needs 5(n-1) points spent in that tree, so the earliest level for tier n is 10+5(n-1): the points it asks for are already spent; dataset talent_nodes (prerequisite_node_ids, max_rank; no tier or row column)"
	rqQuestSrc  = "dataset quests_observed (title, level, category heading, faction, tag \"group\" or \"dungeon\" on some quests; group_size column empty), instances (max_players); game: group quests are tagged (Group 5) or Elite in the quest log (Warcraft Wiki, Quest; Forever leveling guides)"
	rqQuietSrc  = "no such question: the line must not be added"

	rqRide  = "Riding and mounts:"
	rqPoint = "Talent points:"
	rqTier  = "Talent tiers:"
	rqSize  = "Party and raid sizes"
	rqGroup = "Elite and group quests:"
)

var (
	rqOnce  sync.Once
	rqCache store.DataStore
)

// rqStore serves the mount items of the consumables snapshot first, then the usability snapshot's weapon masters and the places snapshot's instances and observed quests.
func rqStore() store.DataStore {
	rqOnce.Do(func() {
		rqCache = store.New(ptxMix{store.DirSource(consDir), store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/advice_snapshot"), store.DirSource("../../testdata/world_snapshot")})
	})
	return rqCache
}

// rqFacts is the facts lines the advisor adds for a question of the case's kind, in the order the ask path adds them: only the lines that kind of question can get, as the item and limit lines each read
// the whole question.
func rqFacts(tc rqCase, side, class string) string {
	ds := rqStore()
	lv := 40
	c := character.Character{Name: "Rqtest", Faction: side, Class: class, Level: &lv}
	if tc.skills != nil {
		c.SkillsCaptured = true
		for _, s := range tc.skills {
			c.Skills = append(c.Skills, character.Skill{Name: s, Group: "Weapon Skills"})
		}
	}
	var lines []string
	switch tc.kind {
	case "ride":
		lines = []string{ask.LimitFacts(tc.q)}
	case "item":
		lines = []string{ask.ItemTooltipFacts(ds, tc.q)}
	case "weapon":
		lines = []string{ask.WeaponFacts(c, ds, tc.q)}
	case "talent":
		lines = []string{ask.LimitFacts(tc.q)}
	default:
		lines = []string{ask.GroupSizeFacts(ds, tc.q), ask.LimitFacts(tc.q), ask.NamedQuestFacts(ds, tc.q)}
	}
	var parts []string
	for _, f := range lines {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// rqHalf is one half of a test's cases: a test of a dozen questions is two, to keep each under the CPU cap.
func rqHalf(cases []rqCase, part int) []rqCase {
	if part == 0 {
		return cases[:(len(cases)+1)/2]
	}
	return cases[(len(cases)+1)/2:]
}

// rqCase is one question: the markers its facts must carry and must not, whether a guide page may be read (1 yes, -1 no, 0 unchecked), the game's value and the dataset's.
type rqCase struct {
	kind           string // which facts the question puts through: ride, item, weapon, talent or group
	q, side, class string
	skills         []string // weapon skills the capture holds; nil is not captured
	want, not      []string
	guide          int
	ref, src       string
	data           string // set when the dataset's own gap leaves the game's value unanswered: the row is a data finding
	before         bool
}

func rqRun(t *testing.T, area, title string, cases []rqCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		side, class := tc.side, tc.class
		if side == "" {
			side = "Alliance"
		}
		if class == "" {
			class = "WARRIOR"
		}
		facts := rqFacts(tc, side, class)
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
		if bad == "" && tc.guide != 0 && ask.GuideLookup(tc.q) != (tc.guide > 0) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", tc.guide < 0, tc.guide > 0)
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

const (
	rqNoRide  = "the dataset holds no riding skill, trainer or cost row"
	rqNoCost  = "the dataset holds no riding training cost"
	rqNoLevel = "the dataset holds no riding skill level"
)

// ---- mount and riding requirements by race and class ----

// TestOfflineBenchmarkMountRidingByRaceClass: the level a race or class may ride at and what riding costs: the dataset holds none, and the answer says so for every way of asking.
func rqMountRidingByRaceClassCases() []rqCase {
	return []rqCase{
		{kind: "ride", q: "What level do gnomes learn riding?", side: "Alliance", class: "MAGE", want: []string{rqRide}, guide: 1, ref: "Apprentice Riding at level 40 from the gnome riding trainer in Dun Morogh", src: rqRideSrc, data: rqNoLevel},
		{kind: "ride", q: "How much does mechanostrider training cost for a gnome?", side: "Alliance", class: "MAGE", want: []string{rqRide}, guide: 1, ref: "the gnome mechanostrider trainer's riding training price", src: rqRideSrc, data: rqNoCost},
		{kind: "ride", q: "Can a dwarf paladin ride at level 40?", side: "Alliance", class: "PALADIN", want: []string{rqRide}, guide: 1, ref: "yes: Apprentice Riding is learned at level 40", src: rqRideSrc, data: rqNoLevel, before: true},
		{kind: "ride", q: "What is the earliest level to ride?", side: "Alliance", class: "PRIEST", want: []string{rqRide}, guide: 1, ref: "level 40 for Apprentice Riding", src: rqRideSrc, data: rqNoLevel, before: true},
		{kind: "ride", q: "At what level can a tauren hunter ride a kodo?", side: "Horde", class: "HUNTER", want: []string{rqRide}, guide: 1, ref: "level 40 for Apprentice Riding from the tauren riding trainer", src: rqRideSrc, data: rqNoLevel},
		{kind: "ride", q: "Where do I learn riding as an undead?", side: "Horde", class: "ROGUE", want: []string{rqRide}, guide: 1, ref: "the undead riding trainer in Undercity's surroundings (Brill)", src: rqRideSrc, data: rqNoRide},
		{kind: "ride", q: "Does a night elf druid need riding skill for the nightsaber?", side: "Alliance", class: "DRUID", want: []string{rqRide}, guide: 1, ref: "yes: the nightsaber needs Apprentice Riding", src: rqRideSrc, data: rqNoRide},
		{kind: "ride", q: "How many gold do I need for riding and the mount at 40?", side: "Alliance", class: "WARRIOR", want: []string{rqRide}, guide: 1, ref: "the riding skill and the mount are each bought with gold at the racial trainer", src: rqRideSrc, data: rqNoCost},
		{kind: "ride", q: "What level can I ride a mount at?", side: "Horde", class: "SHAMAN", want: []string{rqRide}, guide: 1, ref: "level 40", src: rqRideSrc, data: rqNoLevel},
		{kind: "ride", q: "Is there a mount I can use before level 40?", side: "Alliance", class: "WARRIOR", want: []string{rqRide}, guide: 1, ref: "no racial mount before the riding skill at level 40", src: rqRideSrc, data: rqNoLevel},
		{kind: "ride", q: "How long is the zeppelin ride to Undercity?", side: "Horde", class: "MAGE", not: []string{rqRide}, ref: "a zeppelin ride is no riding skill", src: rqQuietSrc},
		{kind: "ride", q: "Can I ride the boat to Darkshore at level 12?", side: "Alliance", class: "MAGE", not: []string{rqRide}, ref: "a boat ride is no riding skill", src: rqQuietSrc},
	}
}

func TestOfflineBenchmarkMountRidingByRaceClassA(t *testing.T) {
	rqRun(t, "mount-riding-race-class-a", "Offline mount and riding requirement by race and class (a)", rqHalf(rqMountRidingByRaceClassCases(), 0))
}

func TestOfflineBenchmarkMountRidingByRaceClassB(t *testing.T) {
	rqRun(t, "mount-riding-race-class-b", "Offline mount and riding requirement by race and class (b)", rqHalf(rqMountRidingByRaceClassCases(), 1))
}

// TestOfflineBenchmarkMountItemsInPlainWords: a mount named in plain words gets the dataset's required level and binding, as a linked one does.
func rqMountItemsInPlainWordsCases() []rqCase {
	return []rqCase{
		{kind: "item", q: "What level do I need for the Brown Horse Bridle?", side: "Alliance", class: "PALADIN", want: []string{"Brown Horse Bridle:", "requires level 40", "soulbound when picked up"}, ref: "Brown Horse Bridle: required_level 40, bonding 1 (game: level 40, soulbound)", src: rqMountSrc, before: true},
		{kind: "item", q: "Is the Gray Kodo soulbound?", side: "Horde", class: "WARRIOR", want: []string{"Gray Kodo:", "soulbound when picked up"}, ref: "Gray Kodo: required_level 40, bonding 1 (game: soulbound)", src: rqMountSrc, before: true},
		{kind: "item", q: "What level does the Swift Razzashi Raptor need?", side: "Horde", class: "ROGUE", want: []string{"Swift Razzashi Raptor:", "requires level 60"}, ref: "Swift Razzashi Raptor: required_level 60 (game: level 60)", src: rqMountSrc, before: true},
		{kind: "item", q: "What level is the Red Mechanostrider?", side: "Alliance", class: "MAGE", want: []string{"Red Mechanostrider:", "requires level 40"}, ref: "Red Mechanostrider: required_level 40 (game: level 40)", src: rqMountSrc, before: true},
		{kind: "item", q: "Required level for the Reins of the Black War Tiger?", side: "Alliance", class: "DRUID", want: []string{"Reins of the Black War Tiger:", "requires level 40"}, ref: "Reins of the Black War Tiger: dataset required_level 40; game level 60", src: rqMountSrc, data: "the dataset's required level for the Black War Tiger is 40, the game's 60", before: true},
		{kind: "item", q: "How do I tame a Gray Kodo for my hunter pet?", side: "Horde", class: "HUNTER", not: []string{"Item tooltips"}, ref: "a hunter's pet is no mount item: no tooltip", src: rqQuietSrc},
	}
}

func TestOfflineBenchmarkMountItemsInPlainWordsA(t *testing.T) {
	rqRun(t, "mount-items-plain-a", "Offline mount items named in plain words (a)", rqHalf(rqMountItemsInPlainWordsCases(), 0))
}

func TestOfflineBenchmarkMountItemsInPlainWordsB(t *testing.T) {
	rqRun(t, "mount-items-plain-b", "Offline mount items named in plain words (b)", rqHalf(rqMountItemsInPlainWordsCases(), 1))
}

// ---- weapon skill trainers by class and city ----

// TestOfflineBenchmarkWeaponTrainersByCity: where a class trains a weapon skill in each capital, and the answer when the capital named teaches none of it.
func rqWeaponTrainersByCityCases() []rqCase {
	return []rqCase{
		{kind: "weapon", q: "Where do I go to learn swords in Orgrimmar?", side: "Horde", class: "WARRIOR", want: []string{"No Weapon Master of the character's faction in Orgrimmar teaches", "Archibald in Undercity, War Quarter for 10s"}, ref: "Orgrimmar's Hanashi and Sayoc teach no sword skill; Archibald, Undercity, teaches both for 10s", src: rqWeaponSrc, before: true},
		{kind: "weapon", q: "Where do priests learn staves in Undercity?", side: "Horde", class: "PRIEST", want: []string{"No Weapon Master of the character's faction in Undercity teaches Staves", "Hanashi in Orgrimmar, Valley of Honor for 10s"}, ref: "Archibald, Undercity, teaches no staves; Hanashi (Orgrimmar) and Ansekhwa (Thunder Bluff) do", src: rqWeaponSrc, before: true},
		{kind: "weapon", q: "Where is the weapon master in Darnassus?", side: "Alliance", class: "HUNTER", want: []string{"Ilyenia Moonfire in Darnassus: Staves (10s), Bows (10s), Daggers (10s), Thrown (10s), Fist Weapons (10s)"}, ref: "Ilyenia Moonfire, Darnassus: staves, bows, daggers, thrown, fist weapons, 10s each", src: rqWeaponSrc},
		{kind: "weapon", q: "Where do I learn two-handed axes in Ironforge?", side: "Alliance", class: "WARRIOR", want: []string{"Buliwyf Stonehand in Ironforge for 10s"}, not: []string{"No Weapon Master of the character's faction in Ironforge teaches"}, ref: "Buliwyf Stonehand, Ironforge, 10s", src: rqWeaponSrc},
		{kind: "weapon", q: "Where do Horde hunters learn guns?", side: "Horde", class: "HUNTER", want: []string{"Ansekhwa in Thunder Bluff, Lower Rise for 10s"}, ref: "Ansekhwa, Thunder Bluff, Lower Rise, 10s", src: rqWeaponSrc},
		{kind: "weapon", q: "Where can a night elf druid train staves?", side: "Alliance", class: "DRUID", want: []string{"Ilyenia Moonfire in Darnassus for 10s", "Woo Ping in Stormwind City for 10s"}, ref: "Ilyenia Moonfire, Darnassus; Woo Ping, Stormwind; 10s each", src: rqWeaponSrc},
		{kind: "weapon", q: "Where do I train polearms?", side: "Alliance", class: "PALADIN", want: []string{"Woo Ping in Stormwind City for 1g (level 20)"}, ref: "Woo Ping, Stormwind City: Polearms 1g, from level 20", src: rqWeaponSrc},
		{kind: "weapon", q: "Can a warlock train wands anywhere?", side: "Horde", class: "WARLOCK", want: []string{"no Weapon Master teaches it"}, ref: "wands are known from the start and no master teaches them", src: rqWeaponSrc, before: true},
		{kind: "weapon", q: "Where can a Horde rogue learn thrown weapons?", side: "Horde", class: "ROGUE", want: []string{"Hanashi or Sayoc in Orgrimmar, Valley of Honor for 10s"}, ref: "Hanashi and Sayoc, Orgrimmar, 10s", src: rqWeaponSrc},
		{kind: "weapon", q: "Where do I learn fist weapons in Stormwind?", side: "Alliance", class: "ROGUE", skills: []string{"Daggers"}, want: []string{"No Weapon Master of the character's faction in Stormwind teaches Fist Weapons", "Buliwyf Stonehand in Ironforge for 10s"}, ref: "Woo Ping, Stormwind, teaches no fist weapons; Buliwyf (Ironforge) and Ilyenia (Darnassus) do", src: rqWeaponSrc, before: true},
	}
}

func TestOfflineBenchmarkWeaponTrainersByCity(t *testing.T) {
	rqRun(t, "weapon-trainer-city", "Offline weapon skill trainers by class and city", rqWeaponTrainersByCityCases())
}

// TestOfflineBenchmarkWeaponTrainerLevelAndCost: the level and the price of weapon skill training, and that the class trainer teaches none.
func rqWeaponTrainerLevelAndCostCases() []rqCase {
	return []rqCase{
		{kind: "weapon", q: "At what level can I train weapon skills?", side: "Alliance", class: "WARRIOR", want: []string{"Woo Ping in Stormwind City: Polearms (1g)", "character level needed: Polearms from level 20", "Buliwyf Stonehand in Ironforge: One-Handed Axes (10s)"}, ref: "weapon_masters min_level 1 for every skill but Polearms (level 20, 1g)", src: rqWeaponSrc, before: true},
		{kind: "weapon", q: "Does the class trainer teach weapon skills?", side: "Alliance", class: "WARRIOR", want: []string{"never the class trainer", "Buliwyf Stonehand in Ironforge"}, ref: "a Weapon Master teaches weapon skills, never the class trainer", src: rqWeaponSrc, before: true},
		{kind: "weapon", q: "What is the cheapest weapon skill training?", side: "Alliance", class: "ROGUE", want: []string{"Buliwyf Stonehand in Ironforge: One-Handed Axes (10s)", "Woo Ping in Stormwind City: Polearms (1g)"}, ref: "10s for every skill but Polearms (1g)", src: rqWeaponSrc, before: true},
		{kind: "weapon", q: "How much do weapon skills cost at the trainer?", side: "Horde", class: "SHAMAN", want: []string{"Ansekhwa in Thunder Bluff, Lower Rise: One-Handed Maces (10s)"}, ref: "10s each at Ansekhwa", src: rqWeaponSrc},
		{kind: "weapon", q: "Which weapon skills can a rogue learn?", side: "Alliance", class: "ROGUE", want: []string{"The class can learn: Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Maces, One-Handed Swords, Thrown"}, ref: "weapon_skills learnable by the rogue class", src: rqWeaponSrc},
		{kind: "weapon", q: "Can a mage learn swords?", side: "Alliance", class: "MAGE", want: []string{"The class can learn: Daggers, One-Handed Swords, Staves, Wands", "Two-Handed Swords (the character's class cannot learn it"}, ref: "a mage learns one-handed swords, not two-handed swords", src: rqWeaponSrc},
	}
}

func TestOfflineBenchmarkWeaponTrainerLevelAndCost(t *testing.T) {
	rqRun(t, "weapon-trainer-level-cost", "Offline weapon skill training level and cost", rqWeaponTrainerLevelAndCostCases())
}

// ---- talent point milestones ----

// TestOfflineBenchmarkTalentMilestones: how many talent points a level has, when the first comes and at which level a talent row opens.
func rqTalentMilestonesCases() []rqCase {
	return []rqCase{
		{kind: "talent", q: "How many talent points will I have at level 52?", class: "MAGE", want: []string{rqPoint, "A level 52 character has 43 talent points in all"}, ref: "52 - 9 = 43 talent points", src: rqPointSrc},
		{kind: "talent", q: "How many talent points does a level 60 character have?", class: "MAGE", want: []string{rqPoint, "A level 60 character has 51 talent points in all"}, ref: "51 talent points at level 60", src: rqPointSrc},
		{kind: "talent", q: "How many talent points can I have at level 9?", class: "MAGE", want: []string{rqPoint, "A level 9 character has no talent points yet: the first comes at level 10"}, ref: "none before level 10", src: rqPointSrc},
		{kind: "talent", q: "When do talents unlock?", class: "MAGE", want: []string{rqPoint, "one talent point per level from level 10"}, ref: "the first talent point comes at level 10", src: rqPointSrc, before: true},
		{kind: "talent", q: "Do I get a talent point every level?", class: "MAGE", want: []string{rqPoint, "one talent point per level"}, ref: "one point per level from 10 to 60", src: rqPointSrc},
		{kind: "talent", q: "How many points do I need to reach the second tier?", side: "Alliance", class: "PALADIN", want: []string{rqTier, "tier 2: 5", "A tier 2 talent needs 5 points spent in its tree"}, ref: "5 points in the tree for tier 2", src: rqTierSrc, before: true},
		{kind: "talent", q: "When do I get the capstone talent?", class: "MAGE", want: []string{rqTier, "A tier 7 talent needs 30 points spent in its tree", "level 40"}, ref: "tier 7 needs 30 points spent first: the earliest level is 40", src: rqTierSrc, before: true},
		{kind: "talent", q: "What level is the 31-point talent available?", class: "MAGE", want: []string{rqTier, "A tier 7 talent needs 30 points spent in its tree", "level 40"}, ref: "the 31-point talent is tier 7: 30 points, level 40", src: rqTierSrc, before: true},
		{kind: "talent", q: "What level can I take a tier 3 talent?", class: "MAGE", want: []string{rqTier, "A tier 3 talent needs 10 points spent in its tree", "level 20"}, ref: "10 points spent first: level 20", src: rqTierSrc},
		{kind: "talent", q: "How many points are needed for the bottom row?", class: "MAGE", want: []string{rqTier, "the bottom talent needs 30 points in its tree"}, ref: "30 points for tier 7", src: rqTierSrc},
		{kind: "talent", q: "How many talent points does my pet have?", class: "HUNTER", not: []string{rqPoint}, ref: "a pet's points are no character rule: no line", src: rqQuietSrc},
	}
}

func TestOfflineBenchmarkTalentMilestonesA(t *testing.T) {
	rqRun(t, "talent-milestones-a", "Offline talent point and talent row milestones (a)", rqHalf(rqTalentMilestonesCases(), 0))
}

func TestOfflineBenchmarkTalentMilestonesB(t *testing.T) {
	rqRun(t, "talent-milestones-b", "Offline talent point and talent row milestones (b)", rqHalf(rqTalentMilestonesCases(), 1))
}

// ---- group and elite quests ----

// TestOfflineBenchmarkGroupQuestsByZone: the quests players tagged for a group under a zone's heading, named the way players say the zone, and the party size of a dungeon.
func rqGroupQuestsByZoneCases() []rqCase {
	return []rqCase{
		{kind: "group", q: "Which Stranglethorn quests need a group of 3?", want: []string{rqGroup, "The Vile Reef (level 37, group tag, horde)", "Panther Mastery (level 40, group tag, horde)", "the data holds no suggested group size"}, guide: 1, ref: "Stranglethorn Vale: Panther Mastery 40, Raptor Mastery 43, Excelsior 38, The Vile Reef 37, The Captain's Chest 47 tagged group; no size", src: rqQuestSrc, data: "the dataset holds no group size for any quest", before: true},
		{kind: "group", q: "Which quests in Hillsbrad are elite?", want: []string{rqGroup, "The Crown of Will (level 39, group tag, horde)"}, guide: 1, ref: "Hillsbrad Foothills: The Crown of Will 39, Preserving Knowledge 38, Humbert's Sword 30 tagged group; no elite flag", src: rqQuestSrc, data: "the dataset holds no elite flag", before: true},
		{kind: "group", q: "Which Redridge quests are group quests?", want: []string{rqGroup, "Tharil'zun (level 25, group tag, alliance)"}, guide: 1, ref: "Redridge Mountains: Tharil'zun 25, Shadow Magic 23 tagged group", src: rqQuestSrc, before: true},
		{kind: "group", q: "Are there group quests in Thousand Needles?", want: []string{rqGroup, "Test of Strength (level 30, group tag, horde)"}, guide: 1, ref: "Thousand Needles: Test of Strength 30, Arikara 28, Hypercapacitor Gizmo 30, Lonebrow's Journal 34 tagged group", src: rqQuestSrc},
		{kind: "group", q: "Is Arikara a group quest?", want: []string{rqGroup, "Arikara: level 28, faction horde, heading \"Thousand Needles\", tag group"}, guide: 1, ref: "Arikara: level 28, group tag, Thousand Needles, horde", src: rqQuestSrc, before: true},
		{kind: "group", q: "Can I solo Vorrel's Revenge?", want: []string{rqGroup, "Vorrel's Revenge: level 33, faction horde, heading \"Scarlet Monastery\", tag group"}, ref: "Vorrel's Revenge: level 33, group tag, Scarlet Monastery", src: rqQuestSrc},
		{kind: "group", q: "Is Crime and Punishment in the Stockade a dungeon quest?", want: []string{"Crime and Punishment"}, ref: "Crime and Punishment: level 26, dungeon tag, The Stockade, alliance", src: rqQuestSrc},
		{kind: "group", q: "How many people do I need for the Deadmines?", want: []string{rqSize, "a dungeon takes a party of 5 players"}, ref: "instances: a dungeon takes a party of 5", src: rqQuestSrc, before: true},
		{kind: "group", q: "How many players for Shadowfang Keep?", want: []string{rqSize, "a dungeon takes a party of 5 players", "Deathstalkers in Shadowfang (level 25, dungeon tag, horde)"}, ref: "instances: a dungeon takes a party of 5; Shadowfang Keep quests tagged dungeon", src: rqQuestSrc, before: true},
		{kind: "group", q: "How many players does the Wailing Caverns need?", side: "Horde", want: []string{rqSize, "a dungeon takes a party of 5 players"}, ref: "instances: a dungeon takes a party of 5", src: rqQuestSrc, before: true},
		{kind: "group", q: "What level is the Hillsbrad stone soup recipe?", not: []string{rqGroup}, ref: "a recipe question, no group quest line", src: rqQuietSrc},
	}
}

func TestOfflineBenchmarkGroupQuestsByZoneA(t *testing.T) {
	rqRun(t, "group-quest-zone-a", "Offline group quests by zone and the party size of a dungeon (a)", rqHalf(rqGroupQuestsByZoneCases(), 0))
}

func TestOfflineBenchmarkGroupQuestsByZoneB(t *testing.T) {
	rqRun(t, "group-quest-zone-b", "Offline group quests by zone and the party size of a dungeon (b)", rqHalf(rqGroupQuestsByZoneCases(), 1))
}
