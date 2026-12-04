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

// The offline weapon proficiency, secondary skill-up, food, water and bandage tier, flight path, lockpicking and poison recheck: what the advisor puts in front of the model when a player asks, in wordings the
// earlier benchmarks did not use, which weapons a class can use and where each is trained, how to raise Cooking, First Aid and Fishing across a skill range, which bandage, food and water a skill or level suits,
// how flight masters and fares are answered, and what lockpicking and rogue poisons hold, beside the dataset's rows (weapon_skills, weapon_masters, class_spells; recipes, profession_tiers, profession_routes from the
// wow-professions Forever guides; items subclass 5 and vendor_sources) and the values the Forever guides record. The dataset holds no flight master, flight node or fare, no Pick Lock spell, no lock table, no Poisons
// spell or poison effect, so those rows check that the advisor says so and gives no figure, and are data findings, marked "(data)". A row marked "before" gave the model a wrong line or none before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	wcWeaponSrc = "dataset weapon_skills (class_name, skill_name, learnable, default_known, min_level), weapon_masters (city, skills, cost_copper, min_level), class_spells (Dual Wield: level); game: the Forever class guides"
	wcSkillSrc  = "dataset profession_routes (the wow-professions Forever Cooking, First Aid and Fishing guides: skill_from, skill_to, recipe, crafts), profession_tiers (rank skill, character level, trainer, book or quest), recipes (learn, yellow and grey skill)"
	wcTierSrc   = "dataset items (class 0 subclass 5 food and drink: required_level, vendor_sources), class_spells (Conjure Water and Conjure Food: rank, level), recipes (First Aid: learn, yellow and grey skill); game: Warcraft Wiki Food and Drink, the Forever First Aid guide"
	wcFlightSrc = "dataset: no flight master, flight node or fare row (the advisor's hand-written list gives the direct flights to each class trainer city and the opened flight points come from the capture); game: the Forever leveling guides"
	wcLockSrc   = "dataset recipes (Poisons: learn, yellow and grey skill, reagents), trainers (two Poisons trainer ids); no lock table, no Pick Lock spell, no poison effect; game: the Forever rogue guide"
)

// wcProfessions are the three secondary skills the character of these rows holds, at skill 60 of 75.
func wcProfessions(c character.Character) character.Character {
	for _, p := range []string{"Cooking", "First Aid", "Fishing"} {
		r, m := 60, 75
		c.Professions = append(c.Professions, character.Skill{Name: p, Rank: &r, Max: &m})
	}
	return c
}

// wcMemo answers a table read once and hands the same rows to every later row of the benchmark, so each table is decoded once for all the questions (the ask path reads the same tables for every one).
type wcMemo struct {
	store.DataStore
	mu   sync.Mutex
	seen map[string][]store.Row
}

func newWcMemo(ds store.DataStore) *wcMemo {
	return &wcMemo{DataStore: ds, seen: map[string][]store.Row{}}
}

func (m *wcMemo) Filter(table string, ranges ...store.Range) ([]store.Row, error) {
	key := fmt.Sprintf("F|%s|%v", table, ranges)
	m.mu.Lock()
	defer m.mu.Unlock()
	if rows, ok := m.seen[key]; ok {
		return append([]store.Row(nil), rows...), nil
	}
	rows, err := m.DataStore.Filter(table, ranges...)
	if err == nil {
		m.seen[key] = append([]store.Row(nil), rows...)
	}
	return rows, err
}

func (m *wcMemo) Get(table string, id int64) (store.Row, error) {
	key := fmt.Sprintf("G|%s|%d", table, id)
	m.mu.Lock()
	defer m.mu.Unlock()
	if rows, ok := m.seen[key]; ok {
		return rows[0], nil
	}
	row, err := m.DataStore.Get(table, id)
	if err == nil {
		m.seen[key] = []store.Row{row}
	}
	return row, err
}

func (m *wcMemo) SearchName(table, text string, limit int) ([]store.Row, error) {
	key := fmt.Sprintf("S|%s|%s|%d", table, text, limit)
	m.mu.Lock()
	defer m.mu.Unlock()
	if rows, ok := m.seen[key]; ok {
		return append([]store.Row(nil), rows...), nil
	}
	rows, err := m.DataStore.SearchName(table, text, limit)
	if err == nil {
		m.seen[key] = append([]store.Row(nil), rows...)
	}
	return rows, err
}

var (
	wcOnce                 sync.Once
	wcTS, wcRZ, wcUS, wcCS *wcMemo
)

// wcStores are the tradeskills, resistance and consumables, usability and companions snapshots, each behind a memo, built once for the package.
func wcStores() {
	wcOnce.Do(func() {
		wcTS, wcRZ, wcUS, wcCS = newWcMemo(tsStore()), newWcMemo(rzStoreOnce()), newWcMemo(usabStore()), newWcMemo(compStore())
	})
}

// wcWeaponFacts is the weapon-skill line the ask path adds for a weapon question.
func wcWeaponFacts(q string, c character.Character) string {
	wcStores()
	return wcJoin(ask.WeaponFacts(c, wcUS, q))
}

// wcSkillFacts is the recipe, rank, trainer, plan, fishing guide and travel lines the ask path adds for a skill-up question of a character who holds Cooking, First Aid and Fishing.
func wcSkillFacts(q string, c character.Character) string {
	wcStores()
	c = wcProfessions(c)
	return wcJoin(ask.RecipeSkillFacts(wcTS, q), ask.GatherFacts(wcCS, q), ask.TravelRouteFacts(c, nil, wcTS, q), ask.TransportListFacts(q),
		ask.ProfessionTrainerFacts(c, wcTS, q), ask.ProfessionRankFacts(c, wcTS, q), ask.ProfessionPlanFacts(c, wcTS, q))
}

// wcBandageFacts is the bandage ladder the ask path adds for a bandage question.
func wcBandageFacts(q string, c character.Character) string {
	wcStores()
	return wcJoin(ask.RecipeSkillFacts(wcTS, q))
}

// wcTierFacts is the food and water tier and the conjure lines the ask path adds for a tier question.
func wcTierFacts(q string, c character.Character) string {
	wcStores()
	return wcJoin(ask.ConsumableFacts(wcRZ, q), ask.ConsumableTierFacts(c, wcRZ, q), ask.SpellFacts(c, wcRZ, q))
}

// wcFlightFacts is the flight, travel and limit lines the ask path adds for a flight question.
func wcFlightFacts(q string, c character.Character) string {
	wcStores()
	return wcJoin(ask.LimitFacts(q), ask.GuideGapFacts(q), ask.TravelRouteFacts(c, nil, wcTS, q), ask.TransportListFacts(q))
}

// wcLockFacts is the lockpicking, poison, recipe and limit lines the ask path adds for those questions.
func wcLockFacts(q string, c character.Character) string {
	wcStores()
	return wcJoin(ask.LimitFacts(q), ask.GuideGapFacts(q), ask.RecipeSkillFacts(wcTS, q), ask.MaterialUseFacts(wcTS, q))
}

func wcJoin(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

// The weapon rows: the weapons a class can learn, the masters that teach them and Dual Wield, asked by class, weapon and city: the weapon_skills and weapon_masters rows.
func wcWeaponProficiencyClassWordingsCases() []fqCase {
	learn := "- The class can learn: "
	return []fqCase{
		{q: "Which weapons can a hunter use?", class: "HUNTER", want: []string{learn + "Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Swords, Polearms, Staves, Thrown, Two-Handed Axes, Two-Handed Swords."}, src: wcWeaponSrc,
			ref: "weapon_skills: a hunter learns bows, crossbows, daggers, fist weapons, guns, one-handed axes and swords, polearms, staves, thrown, two-handed axes and swords (game: the Forever hunter guide)"},
		{q: "Can paladins use daggers?", side: "Alliance", class: "PALADIN", want: []string{learn + "One-Handed Axes, One-Handed Maces, One-Handed Swords, Polearms, Two-Handed Axes, Two-Handed Maces, Two-Handed Swords.", "teach Daggers (the character's class cannot learn it"}, src: wcWeaponSrc,
			ref: "weapon_skills: Daggers is not learnable by a paladin (game: the Forever paladin guide)"},
		{q: "Can a priest equip a sword?", side: "Alliance", class: "PRIEST", want: []string{learn + "Daggers, One-Handed Maces, Staves, Wands.", "teach One-Handed Swords (the character's class cannot learn it"}, src: wcWeaponSrc,
			ref: "weapon_skills: a priest learns daggers, one-handed maces, staves and wands, no sword (game: the Forever priest guide)"},
		{q: "Can a rogue use two-handed swords?", class: "ROGUE", want: []string{learn + "Bows, Crossbows, Daggers, Fist Weapons, Guns, One-Handed Axes, One-Handed Maces, One-Handed Swords, Thrown.", "teach Two-Handed Swords (the character's class cannot learn it"}, src: wcWeaponSrc,
			ref: "weapon_skills: a rogue learns no two-handed weapon (game: the Forever rogue guide)"},
		{q: "Do shamans get to use two-handed maces?", class: "SHAMAN", want: []string{"teach Two-Handed Maces (the character's class can learn it; never the class trainer): Ansekhwa in Thunder Bluff, Lower Rise for 10s"}, guide: true, src: wcWeaponSrc,
			ref: "weapon_skills: a shaman learns Two-Handed Maces; weapon_masters: Ansekhwa in Thunder Bluff teaches it for 10s (game: the Forever shaman guide)"},
		{q: "What does it cost to train polearms?", side: "Alliance", class: "WARRIOR", want: []string{"teach Polearms (the character's class can learn it; never the class trainer): Woo Ping in Stormwind City for 1g (level 20)"}, src: wcWeaponSrc,
			ref: "weapon_masters: Woo Ping in Stormwind City teaches Polearms for 1g from level 20"},
		{q: "Where do I learn maces as a dwarf warrior?", side: "Alliance", class: "WARRIOR", want: []string{"teach One-Handed Maces (the character's class can learn it; never the class trainer): Buliwyf Stonehand in Ironforge for 10s", "teach Two-Handed Maces"}, guide: true, src: wcWeaponSrc,
			ref: "weapon_masters: Buliwyf Stonehand in Ironforge teaches one-handed and two-handed maces for 10s"},
		{q: "At what level can a warrior dual wield?", class: "WARRIOR", level: 10, want: []string{"this class learns it at level 20", "a Weapon Master does not teach it"}, src: wcWeaponSrc, ref: "class_spells: Dual Wield at level 20 for a warrior (game: the Forever warrior guide)"},
		{q: "When do shamans get dual wield?", class: "SHAMAN", level: 20, want: []string{"this class learns it at level 40"}, src: wcWeaponSrc, ref: "class_spells: Dual Wield at level 40 for a shaman (game: the Forever shaman guide)"},
		{q: "Can a paladin dual wield?", side: "Alliance", class: "PALADIN", want: []string{"this class cannot dual wield"}, src: wcWeaponSrc, ref: "class_spells: no Dual Wield row for a paladin"},
		{q: "Where is the Orgrimmar weapon master?", class: "ROGUE", want: []string{"Sayoc in Orgrimmar, Valley of Honor: One-Handed Axes (10s)", "Daggers (10s)"}, src: wcWeaponSrc,
			ref: "weapon_masters: Hanashi and Sayoc stand in Orgrimmar, Valley of Honor; a rogue is taught axes, bows, thrown, daggers and fist weapons there"},
	}
}

// The skill-up rows: how to raise Cooking, First Aid and Fishing across a skill range, asked as "get ... to" a skill, "from ... to" a skill or as the dish to cook at a skill: the guide
// route steps scaled to the range, with no travel route for a skill number.
func wcSecondarySkillUpRangeWordingsCases() []fqCase {
	noTravel := []string{"Travel route (from the advisor's travel engine)"}
	return []fqCase{
		{q: "How do I get first aid to 150?", want: []string{"First Aid route from skill 60 to 150", "skill 115 to 150: 51 x Heavy Wool Bandage"}, not: noTravel, before: true, src: wcSkillSrc,
			ref: "profession_routes: First Aid 115 to 150 is 51 Heavy Wool Bandages (the guide); no place is named, so no travel route"},
		{q: "What is the best way to skill up cooking from 150 to 225?", want: []string{"Cooking route from skill 150 to 225", "skill 175 to 225: 55 x Roast Raptor"}, not: noTravel, before: true, src: wcSkillSrc,
			ref: "profession_routes: Cooking 150 to 175 Goblin Deviled Clams (28), 175 to 225 Roast Raptor (55) (the guide)"},
		{q: "How do I get from cooking 100 to 150?", want: []string{"Cooking route from skill 100 to 150", "skill 100 to 150: 53 x Bristle Whisker Catfish"}, not: noTravel, before: true, src: wcSkillSrc,
			ref: "profession_routes: Cooking 100 to 150 is 53 Bristle Whisker Catfish (the guide)"},
		{q: "What is the fastest way to get cooking to 225?", want: []string{"Cooking route from skill 60 to 225", "skill 175 to 225: 55 x Roast Raptor"}, not: noTravel, before: true, src: wcSkillSrc,
			ref: "profession_routes: Cooking to 225 ends with 55 Roast Raptor (the guide)"},
		{q: "What should I cook at cooking 150?", want: []string{"The character HAS Cooking", "skill 150 to 175: 28 x Goblin Deviled Clams"}, before: true, src: wcSkillSrc,
			ref: "profession_routes: Cooking 150 to 175 is 28 Goblin Deviled Clams (the guide)"},
		{q: "How can I get my fishing skill to 300?", want: []string{"Fishing 225 to 300 in Felwood, Feralas, The Hinterlands, Tanaris, Un'Goro Crater, Western Plaguelands"}, not: noTravel, guide: true, src: wcSkillSrc,
			ref: "profession_routes: Fishing 225 to 300 in Felwood, Feralas, The Hinterlands, Tanaris, Un'Goro Crater, Western Plaguelands (the guide)"},
		{q: "What do I need to become an Expert fisherman?", want: []string{"Expert Fishing: needs Fishing skill 125 and character level 20", "Old Man Heming in Booty Bay, Stranglethorn Vale"}, before: true, src: wcSkillSrc,
			ref: "profession_tiers: Expert Fishing needs skill 125 and character level 20, the book from Old Man Heming in Booty Bay (the guide)"},
		{q: "Where do I get the Expert Cookbook?", want: []string{"Expert: Wulan in Shadowprey Village, Desolace (book: Expert Cookbook)", "Expert Cooking: needs Cooking skill 125 and character level 20"}, guide: true, src: wcSkillSrc,
			ref: "profession_tiers: the Expert Cookbook from Wulan in Shadowprey Village, Desolace for the Horde; skill 125, character level 20 (the guide)"},
		{q: "When can I learn artisan fishing?", want: []string{"Artisan Fishing: needs Fishing skill 225 and character level 35", "Nat Pagle in Dustwallow Marsh"}, src: wcSkillSrc,
			ref: "profession_tiers: Artisan Fishing needs skill 225 and character level 35, Nat Pagle's quest in Dustwallow Marsh (the guide)"},
		{q: "At what skill can I learn expert first aid?", want: []string{"Expert First Aid: needs First Aid skill 125 and character level 20", "Balai Lok'Wein in Dustwallow Marsh"}, src: wcSkillSrc,
			ref: "profession_tiers: Expert First Aid needs skill 125 and character level 20, the book from Balai Lok'Wein in Dustwallow Marsh (the Horde guide row)"},
		{q: "Where do I train journeyman cooking?", side: "Alliance", want: []string{"Journeyman: a Cooking trainer teaches it, the dataset names none"}, src: wcSkillSrc,
			ref: "profession_tiers: the Journeyman Cooking row names no trainer; game: a Cooking trainer in each capital city teaches it", data: "the dataset's Journeyman Cooking row names no trainer; the guide says a trainer"},
	}
}

// The bandage, food and water rows: which bandage a First Aid skill makes and which food and water a level may use, in wordings with none of the make, skill or learn words the bandage ladder waited for.
func wcBandageFoodWaterTierWordingsCases() []fqCase {
	ladder := "First Aid bandages (from the recipe rows"
	tier := "highest food and drink tier the character may use needs level "
	return []fqCase{
		{q: "Which bandage is best at first aid 200?", want: []string{ladder, "the highest is Heavy Silk Bandage"}, before: true, guide: true, src: wcTierSrc, ref: "recipes: Heavy Silk Bandage is learned at 180, Mageweave at 210: at 200 the highest open bandage is Heavy Silk Bandage (the guide: 180 to 210)"},
		{q: "Which bandage do I use at 150 first aid?", want: []string{ladder, "the highest is Silk Bandage"}, before: true, guide: true, src: wcTierSrc, ref: "recipes: Silk Bandage is learned at 150, Heavy Silk at 180: at 150 the highest open bandage is Silk Bandage (the guide: 150 to 180)"},
		{q: "What bandage should I make at skill 100?", want: []string{ladder, "the highest is Wool Bandage"}, src: wcTierSrc, ref: "recipes: Wool Bandage is learned at 80, Heavy Wool at 115: at 100 the highest open bandage is Wool Bandage"},
		{q: "What water should a level 25 mage drink?", class: "MAGE", level: 25, want: []string{tier + "25", "Sweet Nectar", "highest Conjure Water rank a mage has learned is Rank 3 (level 20); Rank 4 comes at level 30"}, src: wcTierSrc,
			ref: "items subclass 5: Sweet Nectar needs level 25; class_spells: Conjure Water Rank 3 at level 20, Rank 4 at 30"},
		{q: "Which food should a level 20 warrior eat?", class: "WARRIOR", level: 20, want: []string{tier + "15", "Moist Cornbread"}, src: wcTierSrc, ref: "items subclass 5: Moist Cornbread and Melon Juice need level 15, the next tier needs 25"},
		{q: "What is the best conjured food for level 45?", class: "MAGE", level: 45, want: []string{"highest Conjure Food rank a mage has learned is Rank 5 (level 42); Rank 6 comes at level 52", "Conjured Sweet Roll (level 45)"}, src: wcTierSrc,
			ref: "class_spells: Conjure Food Rank 5 at level 42, Rank 6 at 52; items: Conjured Sweet Roll needs level 45"},
		{q: "Which bread should I buy at level 10?", class: "WARRIOR", level: 10, want: []string{tier + "5", "Freshly Baked Bread"}, src: wcTierSrc, ref: "items subclass 5: Freshly Baked Bread needs level 5, the next tier needs 15"},
		{q: "What drink should a level 50 priest buy?", class: "PRIEST", level: 50, want: []string{tier + "45", "Morning Glory Dew", "no higher tier is sold"}, src: wcTierSrc, ref: "items subclass 5: Morning Glory Dew needs level 45, the top vendor tier"},
	}
}

// The flight, lockpicking and poison rows: flight masters, fares and the discovery of flight paths, lockpicking and rogue poisons, none of which the dataset holds a row for: each line says so and gives no figure.
func wcFlightPathLockpickPoisonWordingsCases() []fqCase {
	noFlight := "the game data holds no flight path, flight master or flight node row"
	noLock := "the game data holds no lockpicking skill"
	noPoison := "no character level at which a rogue learns Poisons"
	return []fqCase{
		{q: "Where is the flight master in Orgrimmar?", want: []string{"Flight paths:", noFlight, "find_vendor"}, guide: true, src: wcFlightSrc, ref: "dataset: no flight master row; QuestieDB holds where one stands", data: "the dataset holds no flight master or node; the game has one in each capital"},
		{q: "How do I discover flight paths?", side: "Alliance", want: []string{"Flight paths:", noFlight}, guide: true, src: wcFlightSrc, ref: "dataset: no flight node row", data: "the dataset holds no flight node or discovery order; the game opens a node by talking to its flight master"},
		{q: "How much does a flight from Stormwind to Ironforge cost?", side: "Alliance", want: []string{"no flight path fare or flight time", "Flight paths:"}, guide: true, src: wcFlightSrc, ref: "dataset: no fare row", data: "the dataset holds no fare; the game charges by the distance"},
		{q: "Do I need to talk to the flight master to unlock the flight path?", want: []string{"Flight paths:", noFlight}, guide: true, src: wcFlightSrc, ref: "dataset: no flight node row", data: "the dataset holds no flight node; the game opens a node by speaking to its flight master"},
		{q: "At what level does a rogue learn Pick Lock?", class: "ROGUE", level: 10, want: []string{"Lockpicking:", noLock, "no Pick Lock spell row"}, guide: true, src: wcLockSrc, ref: "class_spells: no Pick Lock row for a rogue", data: "class_spells holds no Pick Lock spell; the game teaches it to a rogue at level 16"},
		{q: "What lockpicking skill do I need to open a Large Iron Lockbox?", class: "ROGUE", level: 25, want: []string{"Lockpicking:", "no lock table"}, guide: true, src: wcLockSrc, ref: "dataset: no lock table", data: "the dataset holds no lock table; the game ties each lockbox to a lockpicking skill"},
		{q: "What do I need to craft Instant Poison?", side: "Alliance", class: "ROGUE", level: 30, want: []string{"Instant Poison (Poisons): It needs about Poisons 75", "1 Dust of Decay, 1 Empty Vial"}, guide: true, src: wcLockSrc,
			ref: "recipes: Instant Poison is learned at Poisons 75 (the dataset's own estimate) from 1 Dust of Decay and 1 Empty Vial", data: "the Instant Poison learn skill is the dataset's estimate"},
		{q: "Where do I train poisons?", side: "Alliance", class: "ROGUE", level: 30, want: []string{"Rogue poisons:", "two Poisons trainer NPC ids with no name or zone"}, guide: true, src: wcLockSrc, ref: "trainers: two Poisons trainer ids, no name", data: "the dataset's Poisons trainers have no name or zone"},
		{q: "Which poisons does a rogue get at level 30?", class: "ROGUE", level: 30, want: []string{"Rogue poisons:", noPoison}, guide: true, src: wcLockSrc, ref: "class_spells: no Poisons row for a rogue", data: "class_spells holds no Poisons spell; the game teaches Poisons at level 20"},
	}
}

// Each test below runs a few rows against the stores the rows share, so no test spends more than its share of the one decode of each table.

func TestOfflineBenchmarkClassWeaponUseWordings(t *testing.T) {
	fqRunWith(t, "wc-weapon-class-wordings", "Offline weapons: what a class can use", wcWeaponProficiencyClassWordingsCases()[:4], wcWeaponFacts)
}

func TestOfflineBenchmarkWeaponTrainingCostWordings(t *testing.T) {
	fqRunWith(t, "wc-weapon-master-wordings", "Offline weapons: where each skill is trained and what it costs", wcWeaponProficiencyClassWordingsCases()[4:7], wcWeaponFacts)
}

func TestOfflineBenchmarkDualWieldOrgrimmarWordings(t *testing.T) {
	fqRunWith(t, "wc-weapon-dualwield-wordings", "Offline weapons: Dual Wield and the Orgrimmar masters", wcWeaponProficiencyClassWordingsCases()[7:], wcWeaponFacts)
}

func TestOfflineBenchmarkSkillNumberNoTravelWordings(t *testing.T) {
	fqRunWith(t, "wc-skillup-no-travel-wordings", "Offline Cooking, First Aid and Fishing: a skill number is no place", wcSecondarySkillUpRangeWordingsCases()[:4], wcSkillFacts)
}

func TestOfflineBenchmarkSkillUpCookRouteWordings(t *testing.T) {
	fqRunWith(t, "wc-skillup-route-wordings", "Offline Cooking, First Aid and Fishing: the route for a skill", wcSecondarySkillUpRangeWordingsCases()[4:7], wcSkillFacts)
}

func TestOfflineBenchmarkSecondaryRankTrainerWordings(t *testing.T) {
	fqRunWith(t, "wc-skillup-rank-wordings", "Offline Cooking, First Aid and Fishing: what a rank asks and who gives it", wcSecondarySkillUpRangeWordingsCases()[7:], wcSkillFacts)
}

func TestOfflineBenchmarkBandageOpenAtSkillWordings(t *testing.T) {
	fqRunWith(t, "wc-bandage-skill-wordings", "Offline bandages: which one a First Aid skill opens", wcBandageFoodWaterTierWordingsCases()[:3], wcBandageFacts)
}

func TestOfflineBenchmarkFoodWaterTierLevelWordings(t *testing.T) {
	fqRunWith(t, "wc-food-water-level-wordings", "Offline food and water: which tier a level may use", wcBandageFoodWaterTierWordingsCases()[3:], wcTierFacts)
}

func TestOfflineBenchmarkFlightMasterFareWordings(t *testing.T) {
	fqRunWith(t, "wc-flightpath-wordings", "Offline flight paths: masters, fares and discovery", wcFlightPathLockpickPoisonWordingsCases()[:4], wcFlightFacts)
}

func TestOfflineBenchmarkLockpickTierWordings(t *testing.T) {
	fqRunWith(t, "wc-lockpick-wordings", "Offline lockpicking", wcFlightPathLockpickPoisonWordingsCases()[4:6], wcLockFacts)
}

func TestOfflineBenchmarkPoisonTierWordings(t *testing.T) {
	fqRunWith(t, "wc-poison-wordings", "Offline rogue poisons", wcFlightPathLockpickPoisonWordingsCases()[6:], wcLockFacts)
}
