package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline quest chain order, quest reward choice, training and mount gold cost, XP per level and quest level-gap, and first aid bandage recheck: what the advisor puts in front of the model when a
// player asks what comes before or after a quest, which reward of a quest a class should pick, what riding, a mount or a class trainer costs in gold, how much XP a level takes and what out-levelling a
// quest does to its XP, and which bandage a first aid skill makes, where it is learned and at what skill, in words the earlier benchmarks did not use, beside the dataset's rows (quest_lines: the order of
// three quest lines; quests_observed; recipes: the skill a bandage is learned at, the skills it turns yellow and grey and who teaches it; profession_tiers; class_spells) and the guides and wiki pages the
// earlier benchmarks cite (the Forever leveling and wow-professions first aid guides, the Warcraft Wiki's Experience point, Quest and First Aid pages; no browser was used). The dataset holds no quest
// prerequisite, no reward, no riding or mount price, no class trainer price and no experience table: a question that asks for one checks that the advisor says the data holds none, names no figure
// from memory and lets a guide page be read, and each such gap is a data finding marked "(data)". A row marked "before" gave the model no line, a wrong or spurious one, or no guide page before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	qcChainSrc  = "dataset quest_lines (line_id, name, position, quest_id: three lines only), instance_quests (tags); no prerequisite or follow-up column; game: Warcraft Wiki, Quest (a chain's quests are taken in order); the Forever guides hold each chain's steps"
	qcLineSrc   = "dataset quest_lines (line_id, name, position, quest_id), quests_observed (title)"
	qcRewSrc    = "dataset: no quest reward row (no item, choice, gold or reputation); game: Warcraft Wiki, Quest (a quest lists fixed rewards or a choice of one of several); the Forever zone guides name the pick for a class"
	qcRideSrc   = "dataset items (a mount is an item row: required level, binding), no riding skill, trainer or price row; game: Warcraft Wiki, Riding and Mount (riding skill and mounts are paid in gold at a riding trainer and a mount vendor); the Forever mount guide"
	qcTrainSrc  = "dataset class_spells (the level a spell or rank becomes learnable); no training cost; game: Warcraft Wiki, Trainer (a class trainer charges gold per spell and rank)"
	qcXPBarSrc  = "dataset: no experience table; game: Warcraft Wiki, Experience point (the XP a level needs rises with the level); the Forever leveling guides"
	qcGapSrc    = "dataset npcs and quests_observed (a creature's and a quest's level); no XP by level difference; game: Warcraft Wiki, Experience point (quest XP is full up to 5 levels above the quest, then 80, 60, 40, 20 and 10 percent)"
	qcAidSrc    = "dataset recipes (First Aid rows: learn_skill, learn_skill_source, learned_from, yellow_skill, grey_skill), profession_tiers (Journeyman, Expert and Artisan First Aid), profession_routes (the wow-professions first aid guide); game: Forever first aid guide"
	qcAidEstSrc = "dataset recipes: learn_skill_source \"estimate\" (the skill is the data's own guess); game: the Forever first aid guide gives the skill a recipe is learned at (Heavy Mageweave Bandage 240, Runecloth Bandage 260, Heavy Runecloth Bandage 290)"
	qcQuietSrc  = "no such question: the line must not be added"

	qcPrereq    = "Quest prerequisites, follow-ups and breadcrumbs:"
	qcRewards   = "Quest rewards:"
	qcLineRew   = "Quest-line rewards and faction choices:"
	qcRiding    = "Riding and mounts:"
	qcGold      = "Gold targets:"
	qcClassCost = "Class trainer prices:"
	qcXPBar     = "Experience per level:"
	qcQuestXP   = "Quest XP rewards:"
	qcGap       = "Quest XP by level difference:"
	qcGrayHead  = "Gray level, mob colours and kill XP:"
	qcRecipe    = "Recipe skills (what each needs"
	qcBandages  = "First Aid bandages (from the recipe rows"
	qcAidLine   = "First Aid bandages: the game data holds a bandage only as an item row"
)

// qcFacts is every facts line the advisor adds for a question of these kinds, for a level 40 Horde character of the class (a warrior unless the case names one) with no profession, in the order the ask path adds them.
func qcFacts(q, class string) string {
	if class == "" {
		class = "WARRIOR"
	}
	level := 40
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: class, Level: &level}
	ds := ptxStore()
	var parts []string
	for _, f := range []string{ask.StandingFacts(c, q), ask.RecipeSkillFacts(tsStore(), q), ask.SkillColorFacts(tsStore(), q), ask.NamedTrainerFacts(ds, q), ask.LimitFacts(q), ask.NamedQuestFacts(qbStore(), q),
		ask.QuestRewardFacts(c, qbStore(), nil, q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q), ask.ProfessionTrainerFacts(c, tsStore(), q), ask.ProfessionRankFacts(c, tsStore(), q),
		ask.SpellFacts(c, ds, q), ask.XPFacts(c, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func qcRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, qcFacts, area, title, cases)
}

// ---- quest chain order and what comes before a quest ----

func TestOfflineBenchmarkQuestChainOrderNewPhrasings(t *testing.T) {
	chain := func(q string, before bool) egCase {
		return egCase{q: q, want: []string{qcPrereq}, guide: 1, game: "the dataset's quest_lines hold the order of three lines only; no prerequisite or follow-up column, so none is named from memory", src: qcChainSrc, before: before}
	}
	qcRun(t, "chain-order-new-phrasings", "Offline quest chain order in new phrasings (what comes before the quest, after it, what unlocks it)", []egCase{
		chain("What comes before the quest Rhok'delar?", true),
		chain("What quest do I do after Sharptalon's Claw?", false),
		chain("Which quest unlocks The Killing Fields?", false),
		chain("Is there a quest chain that starts with Tharil'zun?", false),
		chain("What are the steps of the Scarlet Monastery key quest chain?", false),
		chain("What is the next quest in the Onyxia attunement chain?", false),
		chain("Can I skip the first quest in the Test of Strength chain?", false),
		{q: "What is a good quest to do in Westfall?", not: []string{qcPrereq}, game: "a plain quest suggestion, no chain question: no line", src: qcQuietSrc},
	})
}

// TestOfflineBenchmarkQuestChainDatasetOrder: a quest of a dataset quest line is placed at its position in the line, with its neighbours, as the quest_lines rows hold it.
func TestOfflineBenchmarkQuestChainDatasetOrder(t *testing.T) {
	ds := qbStore()
	rows, err := ds.Filter("quest_lines", store.Range{Column: "line_id", Min: int64(6026), Max: int64(6026)})
	if err != nil || len(rows) < 4 {
		t.Fatalf("quest_lines for the Toxic Soil line: %d rows (%v)", len(rows), err)
	}
	byPos := map[int64]int64{}
	for _, r := range rows {
		byPos[num(r["position"])] = num(r["quest_id"])
	}
	var out []benchRow
	for _, pos := range []int64{0, 1, 2} {
		id := byPos[pos]
		name := quests.Name(ds, id)
		got := quests.Render(quests.Of(ds, id), name)
		next := byPos[pos+1]
		want := fmt.Sprintf("is step %d of %d in Toxic Soil (line 6026); next is", pos+1, len(rows))
		ok := strings.Contains(got, want) && strings.Contains(got, fmt.Sprintf("quest %d", next))
		if pos > 0 {
			ok = ok && strings.Contains(got, fmt.Sprintf("(quest %d)", byPos[pos-1]))
		}
		out = append(out, benchRow{fmt.Sprintf("%q", "What comes before and after "+name+"?"), firstLine(got), fmt.Sprintf("quest_lines: position %d of %d, before quest %d, after quest %d", pos, len(rows)-1, byPos[pos-1], next), qcLineSrc, resultIf(ok, "the quest is not placed at its position")})
	}
	finish(t, "chain-order-dataset-positions", "Offline quest chain order: a quest of a dataset line is placed at its row's position", out)
}

// ---- quest reward choice by class ----

func TestOfflineBenchmarkQuestRewardChoiceByClass(t *testing.T) {
	rew := func(q, class string, before bool) egCase {
		return egCase{q: q, class: class, want: []string{qcRewards}, guide: 1, game: "the dataset holds no reward row, so no choice or fixed item: none is named from memory", src: qcRewSrc, before: before, data: "no quest reward row"}
	}
	line := func(q, class string) egCase {
		return egCase{q: q, class: class, want: []string{qcLineRew}, guide: 1, game: "the dataset holds no reward for any quest line; a guide page may say which a class picks", src: qcRewSrc, data: "no quest reward row"}
	}
	qcRun(t, "reward-choice-by-class", "Offline quest reward choice by class in new phrasings", []egCase{
		rew("Which reward should a warrior pick from The Killing Fields?", "WARRIOR", true),
		rew("Which reward is best for a paladin from Tharil'zun?", "PALADIN", true),
		rew("Which reward should I pick for a priest from Sharptalon's Claw?", "PRIEST", true),
		rew("Do rogues want the dagger or the mace from this quest?", "ROGUE", true),
		line("What should a hunter choose from the quest reward options?", "HUNTER"),
		line("Which quest reward is best for a tank?", "WARRIOR"),
		{q: "Where can I buy a mace?", not: []string{qcRewards, qcLineRew}, game: "a vendor question, no quest reward line", src: qcQuietSrc},
	})
}

// ---- training, riding and mount gold cost ----

func TestOfflineBenchmarkTrainingRidingMountGoldCost(t *testing.T) {
	ride := func(q string) egCase {
		return egCase{q: q, want: []string{qcRiding, "give no trainer, training or gold price"}, guide: 1, game: "the dataset holds no riding skill, trainer or price; none is named from memory", src: qcRideSrc, data: "no riding or mount price"}
	}
	train := func(q, class string, before bool) egCase {
		return egCase{q: q, class: class, want: []string{qcClassCost, "give no price from memory"}, game: "the dataset holds no class trainer price; the level a spell is learned at is class_spells'", src: qcTrainSrc, before: before, data: "no class trainer price"}
	}
	qcRun(t, "training-riding-mount-gold-cost", "Offline training, riding and mount gold cost in new phrasings", []egCase{
		ride("How much does Apprentice riding cost?"),
		ride("How much is riding training for the Horde?"),
		ride("How much does a basic mount cost?"),
		ride("How much does an epic mount cost?"),
		ride("How much does it cost to learn Journeyman riding?"),
		ride("How much does the Swift Mistsaber cost?"),
		{q: "How much gold do I need for my first mount?", want: []string{qcGold, qcRiding}, guide: 1, game: "the dataset holds no gold target and no mount price", src: qcRideSrc, data: "no riding or mount price"},
		{q: "How much do rogue trainers charge at level 10?", class: "ROGUE", want: []string{qcClassCost, "give no price from memory"}, not: []string{"Charge: no class_spells row"}, game: "the dataset holds no class trainer price, and \"charge\" is no warrior spell here", src: qcTrainSrc, before: true, data: "no class trainer price"},
		train("How much gold do I need for warrior training at 20?", "WARRIOR", true),
		train("Do hunters pay for spell training?", "HUNTER", true),
		train("How much does it cost to learn spells at 20?", "MAGE", false),
		{q: "How much does a Heavy Linen Bandage sell for?", not: []string{qcRiding, qcClassCost}, game: "an item's price: no riding or class trainer line", src: qcQuietSrc},
	})
}

// ---- XP per level and the level-gap penalty ----

func TestOfflineBenchmarkExperiencePerLevelAndQuestLevelGap(t *testing.T) {
	bar := func(q string) egCase {
		return egCase{q: q, want: []string{qcXPBar, "give no XP figure"}, guide: 1, game: "the dataset holds no experience table; no figure is named from memory", src: qcXPBarSrc, data: "no experience table"}
	}
	gap := func(q string, before bool) egCase {
		return egCase{q: q, want: []string{qcGap, "6 levels above: 80%", "10 levels above or more: 10%"}, guide: 1, game: "quest XP is full up to 5 levels above the quest, then 80, 60, 40, 20 and 10 percent", src: qcGapSrc, before: before}
	}
	qcRun(t, "xp-per-level-and-quest-gap", "Offline XP per level and the quest level gap in new phrasings", []egCase{
		bar("How much XP do I need to reach level 20?"),
		bar("How much XP to go from level 59 to 60?"),
		bar("How much experience for level 40?"),
		bar("What is the XP for level 30 to 31?"),
		gap("Do low level quests give less XP at level 60?", true),
		gap("How many levels below me until quests give no XP?", true),
		gap("What happens to quest XP if I am too high level?", true),
		gap("How much XP do I lose doing a quest five levels below me?", true),
		gap("How far below my level can a quest be before XP shrinks?", false),
		gap("Do quests give less XP if I outlevel them?", false),
		{q: "How much XP for a level 25 quest at level 35?", want: []string{"A level 25 quest gives a level 35 character 10% of its XP"}, guide: 1, game: "a quest 10 levels below the character gives 10 percent of its XP", src: qcGapSrc},
		{q: "Which quest gives the most XP?", want: []string{qcQuestXP}, not: []string{qcGap}, guide: 0, game: "the dataset holds no quest XP: the quest XP line, no level-gap line", src: qcQuietSrc},
	})
}

// ---- first aid bandage tiers, skills and where to learn them ----

func TestOfflineBenchmarkFirstAidBandageSkillAndSource(t *testing.T) {
	skill := func(q, want string, before bool) egCase {
		return egCase{q: q, want: []string{qcRecipe, want}, game: "recipes: " + want, src: qcAidSrc, before: before}
	}
	qcRun(t, "firstaid-bandage-skill-and-source", "Offline first aid bandage skill, tier and where to learn it in new phrasings", []egCase{
		skill("What skill do I need for Silk Bandages?", "Silk Bandage (First Aid): It needs First Aid 150", true),
		skill("What first aid skill do I need for Heavy Silk Bandages?", "Heavy Silk Bandage (First Aid): It needs First Aid 180", true),
		skill("Can I make Runecloth Bandages at level 40?", "Runecloth Bandage (First Aid)", true),
		skill("What is the first aid skill for Linen Bandages?", "Linen Bandage (First Aid)", true),
		skill("How much first aid do I need to learn Anti-Venom?", "Anti-Venom (First Aid): It needs First Aid 80", false),
		skill("What do I need for Strong Anti-Venom?", "Strong Anti-Venom (First Aid): It needs First Aid 130", false),
		skill("Which first aid rank do I need for Heavy Mageweave Bandage?", "Skill above 150 needs the Expert rank", false),
		skill("Where do I learn Silk Bandage?", "Ask a First Aid trainer in a city or starter zone", true),
		{q: "Where do I learn Anti-Venom?", want: []string{qcRecipe, "Ask a First Aid trainer in a city or starter zone"}, not: []string{"Venom (rogue)"}, game: "recipes: Anti-Venom is a First Aid recipe learned from a trainer, no rogue talent: no rogue spell line", src: qcAidSrc, before: true},
		skill("Who teaches Heavy Silk Bandage?", "Buy the recipe from Deneb Walker in Arathi Highlands", true),
		skill("Is Mageweave Bandage from a trainer or a book?", "Buy the recipe from Doctor Gregory Victor in Arathi Highlands", true),
		skill("How do I get the recipe for Runecloth Bandage?", "Ask a First Aid trainer in a city or starter zone", true),
		skill("Where do I buy Manual: Heavy Silk Bandage?", "Buy the recipe from Deneb Walker in Arathi Highlands", true),
		{q: "Where is a good place to sell silk?", not: []string{qcRecipe, qcBandages}, game: "no bandage or recipe question: no line", src: qcQuietSrc},
	})
}

func TestOfflineBenchmarkFirstAidBandageForSkill(t *testing.T) {
	qcRun(t, "firstaid-bandage-for-skill", "Offline which bandage a first aid skill makes, from the recipe rows", []egCase{
		{q: "Which bandage should I make at first aid 150?", want: []string{qcBandages, "At First Aid 150 the bandages whose recipe is learned at or below that skill are:", "Silk Bandage (learned at 150, yellow 150, grey 210)"}, not: []string{"Heavy Silk Bandage, "}, game: "recipes: Silk Bandage is learned at 150 (yellow 150, grey 210), Heavy Silk Bandage at 180", src: qcAidSrc, before: true},
		{q: "What bandage should I craft with first aid 190?", want: []string{qcBandages, "At First Aid 190", "Heavy Silk Bandage (learned at 180, yellow 180, grey 240)"}, game: "recipes: Heavy Silk Bandage is learned at 180 (yellow 180, grey 240), Mageweave Bandage at 210", src: qcAidSrc, before: true},
		{q: "What is the best bandage I can make at first aid 80?", want: []string{qcBandages, "At First Aid 80", "Wool Bandage (learned at 80, yellow 80, grey 150)"}, game: "recipes: Wool Bandage is learned at 80 (yellow 80, grey 150), Heavy Wool Bandage at 115", src: qcAidSrc, before: true},
	})
}

// TestOfflineBenchmarkFirstAidBandageEstimates: a bandage whose learn skill the dataset only estimates is worded "about" and the guide's skill is a data finding: Heavy Mageweave, Runecloth and Heavy Runecloth are learned at
// 240, 260 and 290, and the recipe rows hold 200, 200 and 230 beside yellow skills of 240, 260 and 290.
func TestOfflineBenchmarkFirstAidBandageEstimates(t *testing.T) {
	est := func(q, name, learn, guide string) egCase {
		return egCase{q: q, want: []string{qcRecipe, name + " (First Aid): It needs about First Aid " + learn}, game: "guide: " + name + " is learned at " + guide + "; the row's learn skill " + learn + " is an estimate", src: qcAidEstSrc, data: "the learn skill is an estimate of " + learn + ", the guide's is " + guide}
	}
	qcRun(t, "firstaid-bandage-estimates", "Offline first aid bandages whose learn skill the dataset only estimates", []egCase{
		est("At what skill do I learn Heavy Mageweave Bandage?", "Heavy Mageweave Bandage", "200", "240"),
		est("What skill do I need for Runecloth Bandage?", "Runecloth Bandage", "200", "260"),
		est("What skill does Heavy Runecloth Bandage need?", "Heavy Runecloth Bandage", "230", "290"),
	})
}
