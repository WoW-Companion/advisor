package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline Cooking, Fishing, First Aid, Lockpicking and Poisons benchmark: what the advisor puts in front of the model when a player asks where a secondary skill is
// trained, what each rank of it needs (the skill, the character level, how it is gained, who gives it), what a recipe or a poison needs, what the data does not hold about
// lockpicking and rogue poisons, beside the dataset's rows (profession_tiers, recipes, fishing_catches) and the Forever guides they were read from (wow-professions.com
// cooking, fishing and first aid leveling guides, named in each profession_tiers row's source_url), with no network. The dataset holds no lock table, no Pick Lock spell, no Poisons
// spell or poison effect, no cooking fire rule and no fishing skill per zone, so those cases check that the advisor says so and gives no figure. A row marked "before" gave the
// model nothing, or the wrong line, before the fix. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ckTierSrc   = "dataset profession_tiers (tier, skill_required, min_level, how, trainer_name, place, faction, cost_copper); the Forever guide named in source_url"
	ckRecipeSrc = "dataset recipes (skill_line_name, learn_skill, learn_skill_source, yellow_skill, grey_skill)"
	ckNoneSrc   = "the dataset holds no such row, column or table (no lock table, Pick Lock or Poisons spell, poison effect, cooking fire rule or fishing skill per zone)"
	ckCatchSrc  = "dataset fishing_catches (zone_name, item_id, casts, rate), items (name)"
)

// ckTierRef is what profession_tiers holds for a rank on a side: the skill and character level it asks and the trainers it names, written "name in place".
type ckTierRef struct {
	skill, level int64
	who          []string
	how          string
}

func ckTier(t *testing.T, prof, tier, faction string) ckTierRef {
	t.Helper()
	var ref ckTierRef
	for _, r := range tsRows(t, "profession_tiers", "profession", prof) {
		if text(r["tier"]) != tier {
			continue
		}
		if f := text(r["faction"]); f != "" && !strings.EqualFold(f, "both") && !strings.EqualFold(f, faction) {
			continue
		}
		ref.skill, ref.how = num(r["skill_required"]), text(r["how"])
		if l := num(r["min_level"]); l > 0 {
			ref.level = l
		}
		if n := text(r["trainer_name"]); n != "" {
			ref.who = append(ref.who, n+" in "+text(r["place"]))
		}
	}
	if ref.skill == 0 {
		t.Fatalf("profession_tiers: no %s %s row for %s", tier, prof, faction)
	}
	return ref
}

// ckCase is one question: the facts the advisor gives for it, the words they must have and must not have; none is true for a line that must say the data holds none and name no figure.
type ckCase struct {
	q, ref, src string
	facts       func(q string) string
	want, not   []string
	none        bool
	before      bool
	dataNote    string // a difference the dataset's own row causes, reported as "(data)"
}

func ckRun(t *testing.T, area, title string, cases []ckCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := c.facts(c.q)
		bad := ""
		if facts == "" {
			bad = "no facts for the question"
		}
		if bad == "" && c.none && (!strings.Contains(facts, "Say so") || trDigit.MatchString(facts)) {
			bad = "the facts do not tell the model to say the data holds none, or state a figure"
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
		got := ckGot(facts, c.want)
		row := prRow(c.q, got, c.ref, c.src, c.before, bad)
		if bad == "" && c.dataNote != "" {
			row.result = "differ (data): " + c.dataNote
		}
		out = append(out, row)
	}
	finish(t, area, title, out)
}

// ckGot is the line of the facts that holds the first wanted words, else the first line.
func ckGot(facts string, want []string) string {
	lines := strings.Split(strings.TrimSpace(facts), "\n")
	for _, w := range want {
		for _, l := range lines {
			if strings.Contains(l, w) {
				return strings.TrimSpace(l)
			}
		}
	}
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0])
	}
	return ""
}

func ckHorde() character.Character    { return tsChar("Horde", 40) }
func ckAlliance() character.Character { return tsChar("Alliance", 40) }

func ckRank(c character.Character) func(string) string {
	return func(q string) string { return ask.ProfessionRankFacts(c, tsStore(), q) }
}

func ckTrainer(c character.Character) func(string) string {
	return func(q string) string { return ask.ProfessionTrainerFacts(c, tsStore(), q) }
}

func ckRecipe(q string) string { return ask.RecipeSkillFacts(tsStore(), q) }
func ckLimit(q string) string  { return ask.LimitFacts(q) }
func ckQuest(q string) string  { return ask.ProfessionQuestFacts(tsStore(), q) }
func ckColor(q string) string  { return ask.SkillColorFacts(tsStore(), q) }

// ckNeeds is the rank line the advisor writes for a tier, built from the dataset's row: "Expert Cooking: needs Cooking skill 125 and character level 20".
func ckNeeds(prof, tier string, r ckTierRef) string {
	level := "the data gives no character level for it"
	if r.level > 0 {
		level = fmt.Sprintf("character level %d", r.level)
	}
	return fmt.Sprintf("%s %s: needs %s skill %d and %s", tier, prof, prof, r.skill, level)
}

// TestOfflineBenchmarkSecondaryRanks: what a rank of Cooking, Fishing or First Aid needs, for a character who may not have the skill.
func TestOfflineBenchmarkSecondaryRanks(t *testing.T) {
	cc := func(q, prof, tier string, before bool) ckCase {
		r := ckTier(t, prof, tier, "Horde")
		want := []string{ckNeeds(prof, tier, r)}
		want = append(want, r.who...)
		ref := fmt.Sprintf("dataset %s %s: skill %d, character level %d, how %s", tier, prof, r.skill, r.level, r.how)
		return ckCase{q: q, ref: ref, src: ckTierSrc, facts: ckRank(ckHorde()), want: want, before: before}
	}
	cases := []ckCase{
		cc("What level do I need for Expert Cooking?", "Cooking", "Expert", true),
		cc("How do I get Artisan Cooking?", "Cooking", "Artisan", true),
		cc("What skill do I need to learn Expert Fishing?", "Fishing", "Expert", true),
		cc("What do I need for Artisan Fishing?", "Fishing", "Artisan", true),
		cc("What level do I need for Expert First Aid?", "First Aid", "Expert", true),
		cc("What do I need for Artisan First Aid?", "First Aid", "Artisan", true),
		cc("How high must my Fishing be for Journeyman?", "Fishing", "Journeyman", true),
	}
	jc := cc("How much does Journeyman Cooking cost?", "Cooking", "Journeyman", true)
	jc.want = []string{"Journeyman Cooking: needs Cooking skill 50 and character level 10 (from the dataset's rank table", "no price in the data"}
	jc.ref += "; Journeyman Cooking has no character level and no price in the row: the level is the rank table's"
	jc.dataNote = "the Cooking and First Aid Journeyman rows hold no character level, trainer or price (Fishing's holds level 10); the level comes from the rank table"
	cases = append(cases, jc)
	cases = append(cases, ckCase{q: "What are the fishing ranks?", ref: "dataset: Journeyman 50, Expert 125, Artisan 225 and no Master row", src: ckTierSrc, facts: ckRank(ckHorde()), before: true,
		want: []string{"Journeyman Fishing: needs Fishing skill 50", "Expert Fishing: needs Fishing skill 125", "Artisan Fishing: needs Fishing skill 225"}, not: []string{"Master Fishing: needs"}})
	cases = append(cases, ckCase{q: "What do I need for Master Cooking?", ref: "the guide's ranks stop at Artisan: no Master row, so no figure", src: ckTierSrc, facts: ckRank(ckHorde()), before: true,
		want: []string{"no Master rank for Cooking"}, not: []string{"Master Cooking: needs"}})
	ckRun(t, "advice-secondary-ranks", "Offline secondary skills: what a rank needs", cases)
}

// TestOfflineBenchmarkSecondaryTrainers: who gives a rank of Cooking, Fishing or First Aid and where, on each side.
func TestOfflineBenchmarkSecondaryTrainers(t *testing.T) {
	ref := func(prof, tier, faction string) string {
		r := ckTier(t, prof, tier, faction)
		return fmt.Sprintf("dataset %s %s for %s: %s (%s)", tier, prof, faction, strings.Join(r.who, "; "), r.how)
	}
	ex := ckTier(t, "Cooking", "Expert", "Alliance")
	cases := []ckCase{
		{q: "Who trains Artisan Cooking?", ref: ref("Cooking", "Artisan", "Horde"), src: ckTierSrc, facts: ckTrainer(ckHorde()), before: true,
			want: append([]string{"Artisan:"}, ckTier(t, "Cooking", "Artisan", "Horde").who...)},
		{q: "Who trains Expert First Aid?", ref: ref("First Aid", "Expert", "Horde"), src: ckTierSrc, facts: ckTrainer(ckHorde()), before: true,
			want: ckTier(t, "First Aid", "Expert", "Horde").who},
		{q: "Where do I learn Cooking?", ref: ref("Cooking", "Expert", "Horde"), src: ckTierSrc, facts: ckTrainer(ckHorde()),
			want: append([]string{"Cooking trainers"}, ckTier(t, "Cooking", "Expert", "Horde").who...), not: ex.who},
		{q: "Where is the Expert Cooking trainer in Stormwind?", ref: ref("Cooking", "Expert", "Alliance"), src: ckTierSrc, facts: ckTrainer(ckAlliance()),
			want: ex.who, not: ckTier(t, "Cooking", "Expert", "Horde").who},
		{q: "Where do I learn Expert First Aid as Alliance?", ref: ref("First Aid", "Expert", "Alliance"), src: ckTierSrc, facts: ckTrainer(ckHorde()),
			want: ckTier(t, "First Aid", "Expert", "Alliance").who, not: ckTier(t, "First Aid", "Expert", "Horde").who},
		{q: "Who teaches Expert Fishing?", ref: ref("Fishing", "Expert", "Horde"), src: ckTierSrc, facts: ckTrainer(ckHorde()),
			want: ckTier(t, "Fishing", "Expert", "Horde").who},
		{q: "Where do I learn Fishing?", ref: ref("Fishing", "Artisan", "Horde"), src: ckTierSrc, facts: ckTrainer(ckHorde()),
			want: ckTier(t, "Fishing", "Artisan", "Horde").who},
		{q: "Where do I do the Clamlette Surprise quest?", ref: "dataset Artisan Cooking: quest from Dirge Quikcleave at Gadgetzan, Tanaris (skill 225, level 35)", src: ckTierSrc, facts: ckQuest,
			want: []string{"Cooking, Artisan rank (skill 225, character level 35)", "Dirge Quikcleave"}},
		{q: "How do I start the Angler Extreme quest?", ref: "dataset Artisan Fishing: quest from Nat Pagle at Dustwallow Marsh (skill 225, level 35)", src: ckTierSrc, facts: ckQuest,
			want: []string{"Fishing, Artisan rank (skill 225, character level 35)", "Nat Pagle"}},
		{q: "What is the Triage quest?", ref: "dataset Artisan First Aid: quest from Doctor Gregory Victor at Hammerfall (skill 225, level 35)", src: ckTierSrc, facts: ckQuest,
			want: []string{"First Aid, Artisan rank (skill 225, character level 35)", "Doctor Gregory Victor"}},
	}
	ckRun(t, "advice-secondary-trainers", "Offline secondary skills: who trains each rank", cases)
}

// ckRecipeRow is the dataset row of a recipe of a profession.
func ckRecipeCase(t *testing.T, q, name, prof string, before bool) ckCase {
	row := ssRecipeRow(t, name, prof)
	need := num(row["learn_skill"])
	about := map[bool]string{true: "about ", false: ""}[text(row["learn_skill_source"]) == "estimate"]
	c := ckCase{q: q, src: ckRecipeSrc, facts: ckRecipe, before: before,
		ref:  fmt.Sprintf("dataset %s %s: learn_skill %d (%s)", prof, name, need, text(row["learn_skill_source"])),
		want: []string{fmt.Sprintf("%s (%s): It needs %s%s %d.", name, prof, about, prof, need)}}
	if need <= 1 { // a client minimum of 1 is no gate: the answer states no number
		c.want, c.not = []string{name + " (" + prof + "): The trainer will show whether you can learn it yet."}, []string{"It needs"}
		c.ref += "; a minimum of 1 states no number"
	}
	return c
}

// TestOfflineBenchmarkSecondaryRecipesAndPoisons: the skill a recipe or a poison needs, and the colour a poison turns.
func TestOfflineBenchmarkSecondaryRecipesAndPoisons(t *testing.T) {
	cases := []ckCase{
		ckRecipeCase(t, "What skill do I need to cook Spiced Wolf Meat?", "Spiced Wolf Meat", "Cooking", false),
		ckRecipeCase(t, "What skill is required for Heavy Wool Bandage?", "Heavy Wool Bandage", "First Aid", false),
		ckRecipeCase(t, "What skill do I need to make Deadly Poison?", "Deadly Poison", "Poisons", true),
		ckRecipeCase(t, "When do I learn Wound Poison?", "Wound Poison", "Poisons", true),
		ckRecipeCase(t, "What skill does Crippling Poison need?", "Crippling Poison", "Poisons", true),
		ckRecipeCase(t, "How high must my skill be for Mind-numbing Poison?", "Mind-numbing Poison", "Poisons", true),
	}
	ip := ckRecipeCase(t, "What skill do I need to make Instant Poison?", "Instant Poison", "Poisons", true)
	ip.dataNote = "the row's learn_skill 75 is the dataset's own estimate (learn_skill_source estimate) while Crippling Poison, learned at the same trainer, is 1; no guide figure to check it against"
	cases = append(cases, ip)
	cases = append(cases, ckCase{q: "At what skill does Instant Poison II go grey?", src: ckRecipeSrc, facts: ckColor,
		ref:  "dataset Instant Poison II: learn_skill 120, yellow_skill 165, grey_skill 215",
		want: []string{"Instant Poison II (Poisons): orange 120 to 164, yellow 165 to 189, green 190 to 214, grey from 215."}})
	// a poison has no rank: the answer carries no Journeyman or Expert rank sentence
	cases = append(cases, ckCase{q: "What skill do I need to make Wound Poison II?", src: ckRecipeSrc, facts: ckRecipe,
		ref: "Poisons is a rogue class skill: no Journeyman or Expert rank gates a poison", want: []string{"Wound Poison II (Poisons): It needs Poisons 180."}, not: []string{"Journeyman"}, before: true})
	ckRun(t, "advice-secondary-recipes-poisons", "Offline recipes and Poisons: the skill a recipe or poison needs", cases)
}

// TestOfflineBenchmarkSecondaryLimits: lockpicking, rogue poisons, cooking fires and bandage effects, which the data holds no figure for.
func TestOfflineBenchmarkSecondaryLimits(t *testing.T) {
	lock, poison, fire, aid := "Lockpicking:", "Rogue poisons:", "Cooking fires and food effects:", "First Aid bandages:"
	cases := []ckCase{
		{q: "At what level does a rogue learn Pick Lock?", ref: "no Pick Lock row in class_spells: say so, name no level", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{lock}},
		{q: "Where do I learn Lockpicking?", ref: "no lockpicking trainer or skill row: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{lock}},
		{q: "How much lockpicking skill do I need for a Battered Junkbox?", ref: "no lock table: say so, name no skill", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{lock}},
		{q: "What level can a rogue pick a Mysterious Lockbox?", ref: "no lock table: say so, name no level", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{lock}},
		{q: "Where do I learn Poisons?", ref: "the data holds no level a rogue learns Poisons and no Poisons spell: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{poison}, before: true},
		{q: "How long do poisons last on a weapon?", ref: "no poison duration or charge row: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{poison}, before: true},
		{q: "How much damage does Deadly Poison do?", ref: "no poison effect row: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{poison}, before: true},
		{q: "How do I apply poison to my weapon?", ref: "no poison application rule: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{poison}, before: true},
		{q: "What reagents does Deadly Poison need?", ref: "Poisons recipe reagents are recipe rows: no \"no reagent table\" line", src: ckRecipeSrc, facts: ckLimit, not: []string{"Class reagents"}, before: true,
			want: []string{poison}},
		{q: "Does cooking need a fire?", ref: "no cooking fire rule: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{fire}, before: true},
		{q: "How much health does Smoked Bear Meat restore?", ref: "no food effect row: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{fire}},
		{q: "How much does a Heavy Silk Bandage heal?", ref: "no heal amount row: say so", src: ckNoneSrc, facts: ckLimit, none: true, want: []string{aid}},
		{q: "Does a bandage cure poison?", ref: "a First Aid cure question: the bandage line, no rogue poison line", src: ckNoneSrc, facts: ckLimit, want: []string{aid}, not: []string{poison}},
	}
	ckRun(t, "advice-secondary-limits", "Offline lockpicking, poisons and cooking: what the data does not hold", cases)
}

// TestOfflineBenchmarkSecondaryFishing: the catches a zone reports, the zones with no report, and what fishing the data does not hold.
func TestOfflineBenchmarkSecondaryFishing(t *testing.T) {
	ds := compStore()
	rows := compRows(t, "fishing_catches", "zone_id", num(rowByCol(t, "fishing_catches", "zone_name", "The Barrens")["zone_id"]))
	best, bestName := 0.0, ""
	for _, r := range rows {
		if x, _ := r["rate"].(float64); x > best {
			it, _ := ds.Get("items", num(r["item_id"]))
			best, bestName = x, text(it["name"])
		}
	}
	gather := func(q string) string { return ask.GatherFacts(ds, q) }
	cases := []ckCase{
		{q: "Where is the best fishing in the Barrens?", src: ckCatchSrc, facts: gather, ref: fmt.Sprintf("best rate %.0f%%: %s (%d rows)", 100*best, bestName, len(rows)),
			want: []string{fmt.Sprintf("Catches reported in The Barrens, best rate first: %s (%.0f%%", bestName, 100*best)}},
		{q: "Where can I fish in Durotar?", src: ckCatchSrc, facts: gather, ref: "no fishing report for Durotar: say there is none",
			want: []string{"cover only these zones"}, not: []string{"Catches reported in Durotar"}},
		{q: "What fishing skill does Stranglethorn Vale need?", src: ckNoneSrc, facts: gather, ref: "no fishing skill per zone: say so, name no skill number", want: []string{"no fishing skill needed for a zone"}},
		{q: "What bait should I use to fish in the Barrens?", src: ckNoneSrc, facts: gather, ref: "no lure or bait row: say so", want: []string{"no lure or bait effect"}},
		{q: "How many skill points does each fishing catch give?", src: ckNoneSrc, facts: gather, ref: "no skill gain per catch row: say so", want: []string{"no skill gained per cast or catch"}},
	}
	ckRun(t, "advice-secondary-fishing", "Offline fishing: catches and what the data does not hold", cases)
}
