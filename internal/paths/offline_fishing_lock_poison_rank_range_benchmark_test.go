package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline fishing, cooking, first aid, lockpicking and poison range benchmark: what the advisor puts in front of the model when a player asks the skill a fishing zone or lure needs, where a
// rank of Cooking, Fishing or First Aid starts and ends and what it asks, who trains a rank, what skill a dish or bandage needs by the name of the item it makes, what skill a lock needs, when a
// rogue learns Pick Lock or a poison and which poison a level suits, beside the dataset's rows (profession_tiers, profession_notes ranks, recipes, fishing_catches) and the WoW Forever guides
// they were read from, with no network. The dataset holds no fishing skill per zone, no lure effect, no lock table, no Pick Lock or Poisons spell and no bandage heal, so those questions must carry
// the line that says so, name no figure, and let the model read a guide when the player allows it (the guides were not read for this benchmark: no browser). A row marked "before" gave the model
// nothing, the wrong line, or no guide to read before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	sxFishSrc  = "dataset: no fishing skill per zone or pool, no lure or bait effect (docs/schema.md lists none); fishing_catches holds a few zones' catches; the WoW Forever fishing guide gives the skill each zone asks"
	sxToolSrc  = "dataset items (a fishing pole is a row with a name, level and price; no skill bonus column); the WoW Forever fishing guide gives each pole's bonus"
	sxLockSrc  = "dataset: no lock table, no Pick Lock row in class_spells, no lockbox contents; the WoW Forever rogue guide gives the lockpicking skill each lock asks"
	sxPoisSrc  = "dataset recipes (Poisons rows: learn_skill, yellow_skill, grey_skill); no rogue level for Poisons, no poison effect; the WoW Forever rogue guide gives the poisons by level"
	sxAidSrc   = "dataset recipes (First Aid rows); no bandage heal, channel time or anti-venom cure; the WoW Forever first aid guide gives them"
	sxCookSrc  = "dataset recipes (Cooking rows); no cooking fire rule, food restore or Well Fed row; the WoW Forever cooking guide gives them"
	sxRankSrc  = "dataset profession_tiers (skill_required, min_level, how, trainer_name, place) and profession_notes section ranks (skill_min, skill_cap, min_level); the Forever guide named in source_url"
	sxRecipSrc = "dataset recipes (name, learn_skill, creates_item_id), items (name)"
)

// sxCase is one question: the facts the advisor gives for it, the words they must and must not carry, whether the question must offer the guides, and whether it was answered wrongly before the fix.
type sxCase struct {
	q, ref, src string
	facts       func(string) string
	want, not   []string
	none        string // the marker of the line that must say the data holds none and state no figure
	guide       bool   // a guide lookup must be offered
	before      bool
}

func sxRun(t *testing.T, area, title string, cases []sxCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := c.facts(c.q)
		bad := ""
		if facts == "" && (len(c.want) > 0 || c.none != "") {
			bad = "no facts for the question"
		}
		if bad == "" && c.none != "" {
			line := zdLine(facts, c.none)
			switch {
			case line == "":
				bad = "no " + strings.TrimSuffix(c.none, ":") + " line"
			case !strings.Contains(line, "Say so"):
				bad = "the line does not tell the model to say the data holds none"
			case trDigit.MatchString(line):
				bad = "the line states a figure"
			}
		}
		for _, w := range c.want {
			if bad == "" && !strings.Contains(facts, w) {
				bad = "no " + w
			}
		}
		for _, n := range c.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
			}
		}
		if bad == "" && c.guide && !ask.GuideLookup(c.q) {
			bad = "no guide lookup is offered"
		}
		ref := c.ref
		if c.guide {
			ref += "; a guide lookup is offered"
		}
		out = append(out, prRow(c.q, sxGot(facts, c), ref, c.src, c.before, bad))
	}
	finish(t, area, title, out)
}

// sxGot is the line of the facts that holds the first wanted words (or the none marker), else the first line.
func sxGot(facts string, c sxCase) string {
	lines := strings.Split(strings.TrimSpace(facts), "\n")
	marks := append([]string{c.none}, c.want...)
	for _, m := range marks {
		if m == "" {
			continue
		}
		for _, l := range lines {
			if strings.Contains(l, m) {
				return strings.TrimSpace(l)
			}
		}
	}
	if len(lines) > 0 && lines[0] != "" {
		return strings.TrimSpace(lines[0])
	}
	return "no facts"
}

func sxFishFacts(q string) string { return ask.GatherFacts(compStore(), q) }

// TestOfflineBenchmarkFishingZoneSkill: the skill a fishing zone, a lure or a spot asks, in the names players use, carries the line that the dataset holds none and offers the guides; a zone with
// a report keeps its catches and a zone without says there is none.
func TestOfflineBenchmarkFishingZoneSkill(t *testing.T) {
	none := "Fishing:"
	cases := []sxCase{
		{q: "What fishing skill do I need to fish in Tanaris?", want: []string{"no fishing skill needed for a zone"}, none: none, guide: true, before: true},
		{q: "Is there a minimum fishing skill for Feralas?", want: []string{"no fishing skill needed for a zone"}, none: none, guide: true, before: true},
		{q: "At what skill can I fish in Darkshore?", want: []string{"no fishing skill needed for a zone"}, none: none, guide: true, before: true},
		{q: "Where should I fish at 225 skill?", want: []string{"no fishing skill needed for a zone"}, none: none, guide: true, before: true},
		{q: "What is the best place to catch fish at level 40?", want: []string{"no fishing skill needed for a zone"}, none: none, guide: true},
		{q: "How much skill does a lure give?", want: []string{"no lure or bait effect"}, none: none, guide: true, before: true},
		{q: "Is bait better than a lure?", want: []string{"no lure or bait effect"}, none: none, guide: true, before: true},
		{q: "Do Shiny Baubles make fish bite faster?", want: []string{"no lure or bait effect"}, none: none, guide: true, before: true},
		{q: "How long until a fish bites?", want: []string{"no bite time"}, none: none, guide: true, before: true},
		{q: "What fish can I catch in Ashenvale?", want: []string{"cover only these zones"}, not: []string{"Catches reported in Ashenvale"}, none: none, guide: true, before: true},
		{q: "What fish can I catch in Stranglethorn Vale?", want: []string{"Catches reported in Stranglethorn Vale, best rate first:"}, none: none},
		{q: "Can I fish in Orgrimmar?", want: []string{"Catches reported in Orgrimmar, best rate first:"}, none: none},
		{q: "How do I lure a mob away from its pack?", not: []string{"Fishing:"}},
	}
	for i := range cases {
		cases[i].facts = sxFishFacts
		cases[i].src = sxFishSrc
		cases[i].ref = "no fishing skill, lure effect or bite time in the dataset: say so, name no figure"
	}
	cases[10].ref, cases[11].ref = "dataset fishing_catches holds the zone: its catches, best rate first", "dataset fishing_catches holds Orgrimmar: its catches, best rate first"
	cases[12].ref = "a mob lured or pulled is no fishing question: no fishing line"
	cases[12].src = "not a fishing question"
	cases[12].none = ""
	sxRun(t, "fishing-zone-skill", "Offline fishing: the skill a zone, lure or spot asks", cases)
}

// TestOfflineBenchmarkFishingPoleBonus: what a fishing pole adds carries the profession tool line (no bonus in the dataset) and offers the guides.
func TestOfflineBenchmarkFishingPoleBonus(t *testing.T) {
	tool := func(q string) string { return ask.LimitFacts(q) }
	cases := []sxCase{
		{q: "Which fishing pole is best?", want: []string{"Profession tool effects:"}, none: "Profession tool effects:", guide: true, before: true},
		{q: "Does a Strong Fishing Pole add fishing skill?", want: []string{"Profession tool effects:"}, none: "Profession tool effects:", guide: true, before: true},
		{q: "How much skill does a Big Iron Fishing Pole give?", want: []string{"Profession tool effects:"}, none: "Profession tool effects:", guide: true, before: true},
		{q: "Is the Arcanite Fishing Pole worth buying?", want: []string{"Profession tool effects:"}, none: "Profession tool effects:", guide: true, before: true},
	}
	for i := range cases {
		cases[i].facts = tool
		cases[i].src = sxToolSrc
		cases[i].ref = "no skill bonus column on a fishing pole's item row: say so, name no bonus"
	}
	sxRun(t, "fishing-pole-bonus", "Offline fishing poles: what a pole adds", cases)
}

// TestOfflineBenchmarkLockpickingSkill: the skill a lock needs, the level a rogue learns Pick Lock and how lockpicking is raised carry the lockpicking line and offer the guides.
func TestOfflineBenchmarkLockpickingSkill(t *testing.T) {
	m := "Lockpicking:"
	cases := []sxCase{
		{q: "How much lockpicking skill do I need to open a Heavy Iron Lockbox?", before: true},
		{q: "At what level does a rogue get Pick Lock?", before: true},
		{q: "How do I level lockpicking?", before: true},
		{q: "What lockpicking skill does a Solid Chest need?", before: true},
		{q: "Can a level 20 rogue pick a Strong Iron Lockbox?", before: true},
		{q: "How much does lockpicking skill go up per rogue level?", before: true},
		{q: "What is in a Battered Junkbox?", before: true},
	}
	for i := range cases {
		cases[i].facts = ask.LimitFacts
		cases[i].src = sxLockSrc
		cases[i].ref = "no lock table or Pick Lock row in the dataset: say so, name no skill or level"
		cases[i].want, cases[i].none, cases[i].guide = []string{m}, m, true
	}
	sxRun(t, "lockpicking-skill", "Offline lockpicking: lock skill, Pick Lock level and contents", cases)
}

// TestOfflineBenchmarkPoisonByLevel: which poison a rogue level suits and when a rogue learns Poisons carry the rogue poison line and offer the guides; a creature's poison and an anti-venom do not.
func TestOfflineBenchmarkPoisonByLevel(t *testing.T) {
	m := "Rogue poisons:"
	cases := []sxCase{
		{q: "At what level do rogues learn Poisons?", guide: true, before: true},
		{q: "Which poison should a level 30 rogue use?", guide: true, before: true},
		{q: "What poisons can a rogue use at level 20?", guide: true, before: true},
		{q: "Which rogue poison is best for PvP?", guide: true, before: true},
		{q: "What is the best poison for a leveling rogue?", guide: true, before: true},
		{q: "Can a level 24 rogue use Deadly Poison?", guide: true, before: true},
	}
	for i := range cases {
		cases[i].facts = ask.LimitFacts
		cases[i].src = sxPoisSrc
		cases[i].ref = "no rogue level for Poisons and no poison effect in the dataset: say so, name no level or damage"
		cases[i].want, cases[i].none = []string{m}, m
	}
	neg := func(q, ref string) sxCase {
		return sxCase{q: q, facts: ask.LimitFacts, not: []string{m}, ref: ref, src: "not a rogue poison question: no rogue poison line"}
	}
	cases = append(cases, neg("What poison does the Giant Spider use on me?", "a creature's poison is no rogue poison question"),
		neg("Does a Linen Bandage cure poison?", "a First Aid cure of a poison is the bandage line's"))
	sxRun(t, "poison-by-level", "Offline rogue poisons: availability by level", cases)
}

// TestOfflineBenchmarkBandageFoodEffects: what a bandage heals, how a bandage channels, whether a dish needs a fire and what a food restores carry their lines and offer the guides.
func TestOfflineBenchmarkBandageFoodEffects(t *testing.T) {
	aid, cook := "First Aid bandages:", "Cooking fires and food effects:"
	cases := []sxCase{
		{q: "How much does a Heavy Silk Bandage heal?", want: []string{aid}, none: aid, src: sxAidSrc, before: true},
		{q: "How long does it take to channel a Runecloth Bandage?", want: []string{aid}, none: aid, src: sxAidSrc, before: true},
		{q: "Can I use a bandage in combat?", want: []string{aid}, none: aid, src: sxAidSrc, before: true},
		{q: "Does Strong Anti-Venom cure Deadly Poison?", want: []string{aid}, not: []string{"Rogue poisons:"}, none: aid, src: sxAidSrc, before: true},
		{q: "Does cooking need a fire?", want: []string{cook}, none: cook, src: sxCookSrc, before: true},
		{q: "How much health does Smoked Bear Meat restore?", want: []string{cook}, none: cook, src: sxCookSrc, before: true},
		{q: "What does Well Fed give?", want: []string{cook}, none: cook, src: sxCookSrc, before: true},
	}
	for i := range cases {
		cases[i].facts = ask.LimitFacts
		cases[i].guide = true
		cases[i].ref = "no heal, channel, cure, fire or food effect row in the dataset: say so, name no figure"
	}
	sxRun(t, "bandage-food-effects", "Offline bandages and food: what the data does not hold", cases)
}

// sxSpan is the rank table's skill range for a rank as the advisor writes it, read from the dataset's profession_notes rows.
func sxSpan(t *testing.T, tier string) (words string, level int64) {
	t.Helper()
	rows, err := tsStore().Filter("profession_notes", store.Range{Column: "section", Min: "ranks", Max: "ranks"})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if text(r["subject"]) == tier {
			return fmt.Sprintf("%s skill %d to %d", tier, num(r["skill_min"]), num(r["skill_cap"])), num(r["min_level"])
		}
	}
	t.Fatalf("profession_notes: no %s rank", tier)
	return "", 0
}

// TestOfflineBenchmarkRankSkillRange: the skill a rank starts at and ends at, and the character level a rank asks, for Cooking, Fishing and First Aid, from the rows and the rank table.
func TestOfflineBenchmarkRankSkillRange(t *testing.T) {
	rank := ckRank(ckHorde())
	rc := func(q, prof, tier string, withLevel bool, before bool) sxCase {
		span, lvl := sxSpan(t, tier)
		r := ckTier(t, prof, tier, "Horde")
		want := []string{span}
		ref := fmt.Sprintf("dataset profession_notes: %s; profession_tiers %s %s: skill %d", span, tier, prof, r.skill)
		if tier != "Apprentice" {
			level := r.level
			if level == 0 {
				level = lvl
			}
			want = append(want, fmt.Sprintf("needs %s skill %d and character level %d", prof, r.skill, level))
			ref += fmt.Sprintf(", character level %d", level)
		}
		return sxCase{q: q, ref: ref, src: sxRankSrc, facts: rank, want: want, before: before}
	}
	cases := []sxCase{
		rc("What is the skill cap for Journeyman Cooking?", "Cooking", "Journeyman", false, true),
		rc("What skill range does Expert Fishing cover?", "Fishing", "Expert", false, true),
		rc("How high can I get Artisan First Aid?", "First Aid", "Artisan", false, true),
		rc("What do I need for Journeyman Cooking?", "Cooking", "Journeyman", true, true),
		rc("What level do I need for Journeyman First Aid?", "First Aid", "Journeyman", true, true),
		rc("At what skill can I learn Journeyman Fishing?", "Fishing", "Journeyman", true, true),
		rc("What do I need for Expert Cooking?", "Cooking", "Expert", true, true),
		{q: "What is the max skill for Apprentice First Aid?", src: sxRankSrc, facts: rank, before: true,
			ref:  "dataset profession_notes: Apprentice skill 1 to 75, no level; no profession_tiers row",
			want: []string{"Apprentice First Aid: the rank a character starts with", "Apprentice skill 1 to 75"}},
		{q: "What are the cooking ranks?", src: sxRankSrc, facts: rank, before: true,
			ref:  "dataset profession_notes ranks 1 to 75, 75 to 150, 150 to 225, 225 to 300; profession_tiers Journeyman 50, Expert 125, Artisan 225",
			want: []string{"Journeyman skill 75 to 150", "Expert skill 150 to 225", "Artisan skill 225 to 300", "Journeyman Cooking: needs Cooking skill 50 and character level 10"}},
		{q: "What do I need for Master Fishing?", src: sxRankSrc, facts: rank,
			ref:  "the guide's ranks stop at Artisan: no Master row, so no figure",
			want: []string{"no Master rank for Fishing"}, not: []string{"Master Fishing: needs"}},
	}
	sxRun(t, "rank-skill-range", "Offline secondary skill ranks: skill range and character level", cases)
}

// TestOfflineBenchmarkRankTrainerNames: who teaches a rank whose row names no trainer (Journeyman, the first rank, a rank above Artisan) says so; a named trainer is still named.
func TestOfflineBenchmarkRankTrainerNames(t *testing.T) {
	train := ckTrainer(ckHorde())
	heming := ckTier(t, "Fishing", "Expert", "Horde").who
	doc := ckTier(t, "First Aid", "Artisan", "Alliance").who
	cases := []sxCase{
		{q: "Where do I learn Journeyman Fishing?", ref: "dataset profession_tiers Journeyman Fishing: how trainer, no trainer name", want: []string{"Journeyman: a Fishing trainer teaches it, the dataset names none"}, before: true},
		{q: "Who trains Journeyman First Aid in Orgrimmar?", ref: "dataset profession_tiers Journeyman First Aid: how trainer, no trainer name", want: []string{"Journeyman: a First Aid trainer teaches it, the dataset names none"}, before: true},
		{q: "Who trains Master Fishing?", ref: "the guide's ranks stop at Artisan: no Master row", want: []string{"Master: the dataset has no Master rank for Fishing"}, before: true},
		{q: "Where do I learn Apprentice Cooking?", ref: "dataset profession_tiers: no Apprentice row; profession_notes: a fresh character can learn it", want: []string{"Apprentice: no row in the data, no trainer named"}, before: true},
		{q: "Where do I learn Expert Fishing?", ref: "dataset profession_tiers Expert Fishing: " + strings.Join(heming, "; "), want: heming, not: []string{"Expert: a Fishing trainer teaches it"}},
		{q: "Who trains Artisan First Aid for the Alliance?", ref: "dataset profession_tiers Artisan First Aid: " + strings.Join(doc, "; "), want: doc},
	}
	for i := range cases {
		cases[i].facts, cases[i].src = train, sxRankSrc
	}
	sxRun(t, "rank-trainer-names", "Offline secondary skill trainers: a rank with no named trainer", cases)
}

// TestOfflineBenchmarkRecipeByMadeItem: a dish or bandage named as the item it makes reaches its recipe row, and a recipe row's skill is said as the row has it.
func TestOfflineBenchmarkRecipeByMadeItem(t *testing.T) {
	cases := []sxCase{
		{q: "What skill do I need to cook Mithril Head Trout?", ref: "dataset recipes: Cooking Mithril Headed Trout (makes the item Mithril Head Trout): learn_skill 175",
			src: sxRecipSrc, facts: ckRecipe, want: []string{"Mithril Headed Trout (Cooking): It needs Cooking 175."}, before: true},
		{q: "How high must my cooking be to make Mithril Head Trout?", ref: "dataset recipes: Cooking Mithril Headed Trout: learn_skill 175",
			src: sxRecipSrc, facts: ckRecipe, want: []string{"Mithril Headed Trout (Cooking): It needs Cooking 175."}, before: true},
	}
	for _, c := range []ckCase{
		ckRecipeCase(t, "What skill does Powerful Anti-Venom need?", "Powerful Anti-Venom", "First Aid", false),
		ckRecipeCase(t, "What skill do I need to make Runecloth Bandage?", "Runecloth Bandage", "First Aid", false),
		ckRecipeCase(t, "What skill is needed to cook Hot Wolf Ribs?", "Hot Wolf Ribs", "Cooking", false),
		ckRecipeCase(t, "When can I make Heavy Silk Bandage?", "Heavy Silk Bandage", "First Aid", false),
	} {
		cases = append(cases, sxCase{q: c.q, ref: c.ref, src: c.src, facts: c.facts, want: c.want, not: c.not})
	}
	cases = append(cases, sxCase{q: "At what skill does Heavy Linen Bandage turn grey?", src: sxRecipSrc, facts: ckColor,
		ref:  "dataset First Aid Heavy Linen Bandage: learn_skill 40, yellow_skill 50, grey_skill 100",
		want: []string{"Heavy Linen Bandage (First Aid): orange 40 to 49, yellow 50 to 74, green 75 to 99, grey from 100."}})
	sxRun(t, "recipe-by-made-item", "Offline Cooking and First Aid recipes: the skill a recipe needs", cases)
}
