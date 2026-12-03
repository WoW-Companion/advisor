package paths_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/learn"
)

// The offline fishing, cooking recipe source, first aid, riding skill and flight path recheck: what the advisor puts in front of the model, or what the learn tool says, to
// questions about where a cooking or first aid recipe is learned, who trains a secondary skill, what a fish catch zone holds, what a rank asks, how a riding skill or a flight
// path is asked, in wordings the earlier benchmarks did not use, beside the dataset's rows (recipes, trainer_spells, recipe_items, profession_tiers, fishing_catches) and the
// Forever guides' rows they were read from, with no network. The dataset holds no riding skill, riding cost, flight path, flight master or fare, and no fishing skill per zone, so
// a question about one must carry the line that says so and give no figure. A word that two topics share (a dish named Hot Wolf Ribs, a spell named Wyvern Sting, a fishing
// "level") must not bring the other topic's line. A row marked "before" gave the model the wrong line, or none, before the fix. A difference the dataset's own rows cause is marked
// "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rkSrcRecipe = "dataset recipes (learn_skill, learn_skill_source, learned_from), trainer_spells, trainers, recipe_items, items (name)"
	rkSrcFish   = "dataset fishing_catches (zone_name, item_id, casts, rate); no fishing skill, pool or lure column"
	rkSrcRiding = "dataset: no riding skill, trainer, cost or level row; the Forever riding guide holds them"
	rkSrcFlight = "dataset: no flight path, flight master or fare row; the Forever flight path guides hold them"
	rkSrcNoMix  = "no such question: the other topic's line must not be added"
)

// rkFacts is every facts line the advisor adds for a question of these kinds, for a character of the side, in the order the ask path adds them, and a note when a guide page may be read.
func rkFacts(side string) func(q string) string {
	return func(q string) string {
		c := tsChar(side, 40)
		c.Class = "MAGE"
		ds := tsStore()
		var parts []string
		for _, f := range []string{ask.LimitFacts(q), ask.GatherFacts(compStore(), q), ask.RecipeSkillFacts(ds, q), ask.SkillColorFacts(ds, q), ask.MaterialUseFacts(ds, q), ask.ProfessionToolFacts(ds, q),
			ask.ConsumableFacts(consStore(), q), ask.GuideGapFacts(q), ask.ProfessionTrainerFacts(c, ds, q), ask.ProfessionRankFacts(c, ds, q), ask.TrainerWhereFacts(c, q), ask.TransportListFacts(q)} {
			if f != "" {
				parts = append(parts, f)
			}
		}
		if ask.GuideLookup(q) {
			parts = append(parts, "[a guide page may be read]")
		}
		if len(parts) == 0 {
			return "[no facts line]"
		}
		return strings.Join(parts, "\n")
	}
}

// ---- where a cooking or first aid recipe is learned ----

// TestOfflineBenchmarkRecheckRecipeSources: where a cooking or first aid recipe is learned is the rows': a trainer the dataset names, else the recipe item that teaches it; the skill it
// needs is the trainer's or item's own, "about" where the dataset estimates it.
func TestOfflineBenchmarkRecheckRecipeSources(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, name := range []string{"Spiced Wolf Meat", "Charred Wolf Meat", "Barbecued Buzzard Wing", "Smoked Bear Meat", "Goretusk Liver Pie", "Heavy Kodo Stew",
		"Mithril Headed Trout", "Heavy Wool Bandage", "Anti-Venom", "Strong Anti-Venom", "Heavy Silk Bandage", "Runecloth Bandage"} {
		rec := rmRecipe(t, name)
		prof := text(rec["skill_line_name"])
		need, est := rmNeed(t, rec)
		names, byProf := rmNamedTrainers(t, rec)
		var items []string
		for _, ri := range rmRows(t, "recipe_items", "teaches_spell_id", num(rec["spell_id"])) {
			for _, it := range rmRows(t, "items", "id", num(ri["item_id"])) {
				items = append(items, text(it["name"]))
			}
		}
		res, err := learn.Find(rmChar("Alliance", 60), ds, nil, name)
		wantNeed := fmt.Sprintf("It needs %s%s %d.", map[bool]string{true: "about ", false: ""}[est], prof, need)
		ok := err == nil && strings.Contains(res.Text, wantNeed)
		var ref string
		switch {
		case len(names) > 0 && !byProf:
			ok = ok && strings.Contains(res.Text, "Learn it from ")
			named := false
			for _, n := range names {
				named = named || strings.Contains(res.Text, n)
			}
			ok = ok && named
			ref = fmt.Sprintf("a trainer the rows name (%s); %s", strings.Join(names, ", "), wantNeed)
		case len(items) > 0:
			ok = ok && strings.Contains(res.Text, "learned from the recipe item "+items[0])
			ref = fmt.Sprintf("recipe item %q teaches it; %s", items[0], wantNeed)
		case len(names) > 0:
			named := false
			for _, n := range names {
				named = named || strings.Contains(res.Text, n)
			}
			ok = ok && strings.Contains(res.Text, "Learn it from ") && named
			ref = fmt.Sprintf("no trainer_spells row and no recipe item: a named trainer of the profession (%s); %s", strings.Join(names, ", "), wantNeed)
		default:
			ref = "no trainer row and no recipe item: " + wantNeed
		}
		row := benchRow{fmt.Sprintf("Where do I learn %s (%s)?", name, prof), strings.ReplaceAll(firstLine(res.Text), "\n", " "), ref, rkSrcRecipe, resultIf(ok, "a source or a skill other than the rows give")}
		if ok && est {
			row.result = "differ (data): the skill is the dataset's own estimate (learn_skill_source estimate); the guides hold the game's skill"
		}
		out = append(out, row)
	}
	finish(t, "advice-recheck-recipe-sources", "Offline cooking and first aid recipes: where each is learned", out)
}

// ---- a word two topics share ----

// TestOfflineBenchmarkRecheckSharedWords: a dish named for a beast is no mount, a hunter spell named for a wyvern is no flight, a fishing or cooking skill "level" is no zone level, and a
// question that asks which race rides a mount gets the riding line.
func TestOfflineBenchmarkRecheckSharedWords(t *testing.T) {
	riding, flight, zone := "Riding and mounts:", "Flight paths:", "Zone levels:"
	f := rkFacts("Alliance")
	ckRun(t, "advice-recheck-shared-words", "Offline: words two topics share (a dish, a spell, a skill level)", []ckCase{
		{q: "Can I buy the Hot Wolf Ribs recipe?", ref: "a dish recipe, no mount: no riding line", src: rkSrcNoMix, facts: f, not: []string{riding}, before: true},
		{q: "How much does Tender Wolf Steak cost?", ref: "a dish's price: no riding line", src: rkSrcNoMix, facts: f, not: []string{riding}, before: true},
		{q: "Where can I sell Lean Wolf Steak?", ref: "a dish sold to a vendor: no riding line", src: rkSrcNoMix, facts: f, not: []string{riding}, before: true},
		{q: "How much does Roast Raptor sell for?", ref: "a dish's price: no riding line", src: rkSrcNoMix, facts: f, not: []string{riding}, before: true},
		{q: "Can I buy Heavy Kodo Stew from a vendor?", ref: "a dish, no kodo mount: no riding line", src: rkSrcNoMix, facts: f, not: []string{riding}, before: true},
		{q: "What does Spiced Wolf Meat cost to buy?", ref: "a dish's price: no riding line", src: rkSrcNoMix, facts: f, not: []string{riding}, before: true},
		{q: "How much does a wolf mount cost?", ref: "a mount's cost: the dataset holds none, say so", src: rkSrcRiding, facts: ask.LimitFacts, want: []string{riding, "Say so"}},
		{q: "Can I buy a ram?", ref: "a mount: the dataset holds no mount vendor, say so", src: rkSrcRiding, facts: ask.LimitFacts, want: []string{riding, "Say so"}},
		{q: "Which races get the Kodo?", ref: "a mount's race: the dataset holds no race requirement for a mount, say so", src: rkSrcRiding, facts: ask.LimitFacts, want: []string{riding, "Say so"}, before: true},
		{q: "At what level do I learn Wyvern Sting?", ref: "a hunter spell: the spell rows give its level, no flight line", src: rkSrcNoMix, facts: f, not: []string{flight}, before: true},
		{q: "Where is the wyvern master in Orgrimmar?", ref: "a flight master: the dataset holds none, say so", src: rkSrcFlight, facts: ask.LimitFacts, want: []string{flight, "Say so"}},
		{q: "What fishing level do I need to fish in Tanaris?", ref: "a fishing skill, no zone level: the fishing line says the data holds none per zone", src: rkSrcFish, facts: f,
			want: []string{"Fishing: the game data holds no fishing skill needed for a zone"}, not: []string{zone}, before: true},
		{q: "What level is Tanaris for?", ref: "a zone's level: the dataset holds none, say so", src: rkSrcNoMix, facts: ask.LimitFacts, want: []string{zone, "Say so"}},
		{q: "What mining level do I need for Thorium?", ref: "a mining skill, no zone level", src: rkSrcNoMix, facts: f, not: []string{zone}},
	})
}

// ---- who trains a secondary skill ----

// TestOfflineBenchmarkRecheckTrainerWords: who trains Cooking, First Aid or Fishing, asked as "how can I learn" or "can I learn" with a city, gets the guide's trainers for the side.
func TestOfflineBenchmarkRecheckTrainerWords(t *testing.T) {
	tr := func(q, prof, tier, side string, before bool) ckCase {
		r := ckTier(t, prof, tier, side)
		return ckCase{q: q, ref: fmt.Sprintf("dataset %s %s for %s: %s", tier, prof, side, strings.Join(r.who, "; ")), src: ckTierSrc, facts: rkFacts(side),
			want: append([]string{prof + " trainers (from the game data"}, r.who...), before: before}
	}
	ckRun(t, "advice-recheck-trainer-words", "Offline Cooking, First Aid and Fishing trainers: more ways to ask", []ckCase{
		tr("How can I learn First Aid in Thunder Bluff?", "First Aid", "Expert", "Horde", true),
		tr("Can I learn Cooking in Darnassus?", "Cooking", "Expert", "Alliance", true),
		tr("How do I learn fishing?", "Fishing", "Expert", "Alliance", true),
		tr("How would I learn Cooking as a Horde?", "Cooking", "Expert", "Horde", true),
		tr("Who trains Artisan First Aid in Orgrimmar?", "First Aid", "Artisan", "Horde", false),
		tr("Where can I train Cooking in Stormwind?", "Cooking", "Expert", "Alliance", false),
		{q: "How do I learn Cooking recipes?", ref: "a recipe question, not a trainer one: no trainer line", src: rkSrcNoMix, facts: rkFacts("Alliance"), not: []string{"Cooking trainers (from the game data"}},
	})
}

// ---- fishing zones, catches and ranks ----

func rkCatchLine(t *testing.T, fish string) string {
	t.Helper()
	item := rowByName(t, compStore(), "items", fish)
	type zr struct {
		zone  string
		rate  float64
		casts int64
	}
	var zs []zr
	for _, r := range compRows(t, "fishing_catches", "item_id", num(item["id"])) {
		rate, _ := r["rate"].(float64)
		zs = append(zs, zr{text(r["zone_name"]), rate, num(r["casts"])})
	}
	sort.SliceStable(zs, func(i, j int) bool { return zs[i].rate > zs[j].rate })
	var parts []string
	for _, z := range zs {
		parts = append(parts, fmt.Sprintf("%s (%.0f%% of %d casts)", z.zone, 100*z.rate, z.casts))
	}
	return fmt.Sprintf("%s is caught in these zones, best rate first: %s.", fish, strings.Join(parts, ", "))
}

// TestOfflineBenchmarkRecheckFishing: where a fish is caught and what a zone holds are the dataset's catch rows; the skill a zone needs, a pool, a lure or a trainer's place is never named.
func TestOfflineBenchmarkRecheckFishing(t *testing.T) {
	f := rkFacts("Alliance")
	none := "Fishing: the game data holds no fishing skill needed for a zone, a pool or a catch and no fishing pool locations."
	cases := []ckCase{
		{q: "Where is the best place to fish for Oily Blackmouth?", ref: rkCatchLine(t, "Oily Blackmouth"), src: rkSrcFish, facts: f, want: []string{none, rkCatchLine(t, "Oily Blackmouth")}},
		{q: "Where can I fish up Firefin Snapper?", ref: rkCatchLine(t, "Firefin Snapper"), src: rkSrcFish, facts: f, want: []string{rkCatchLine(t, "Firefin Snapper")}},
		{q: "Where do I fish for Deviate Fish?", ref: rkCatchLine(t, "Deviate Fish"), src: rkSrcFish, facts: f, want: []string{rkCatchLine(t, "Deviate Fish")}},
		{q: "Can I fish in Barrens?", ref: "dataset: catches reported in The Barrens", src: rkSrcFish, facts: f, want: []string{none, "Catches reported in The Barrens, best rate first: Deviate Fish"}},
		{q: "What fish can I catch in Elwynn Forest?", ref: "dataset: catches reported in Elwynn Forest", src: rkSrcFish, facts: f, want: []string{"Catches reported in Elwynn Forest, best rate first: Raw Brilliant Smallfish"}},
		{q: "Where are the fishing pools in Feralas?", ref: "the dataset holds no pool and no report for Feralas: say so", src: rkSrcFish, facts: f, want: []string{none, "cover only these zones"}, not: []string{"Catches reported in Feralas"}},
		{q: "What skill do I need to fish in Feralas?", ref: "the dataset holds no fishing skill per zone: say so", src: rkSrcFish, facts: f, want: []string{none, "[a guide page may be read]"}},
		{q: "What bait gives the best fishing bonus?", ref: "the dataset holds no lure or bait effect: say so", src: rkSrcFish, facts: f, want: []string{"no lure or bait effect", "[a guide page may be read]"}},
	}
	for _, c := range []struct{ q, prof, tier string }{
		{"What is the level requirement for Artisan Fishing?", "Fishing", "Artisan"}, {"Do I need to be level 20 for Expert Fishing?", "Fishing", "Expert"},
		{"What do I need for Journeyman First Aid?", "First Aid", "Journeyman"}, {"What first aid skill do I need to learn Expert?", "First Aid", "Expert"},
	} {
		r := ckTier(t, c.prof, c.tier, "Alliance")
		cs := ckCase{q: c.q, ref: fmt.Sprintf("dataset %s %s: skill %d, character level %d", c.tier, c.prof, r.skill, r.level), src: ckTierSrc, facts: f, want: []string{ckNeeds(c.prof, c.tier, r)}}
		if r.level == 0 {
			cs.want = []string{fmt.Sprintf("%s %s: needs %s skill %d and character level", c.tier, c.prof, c.prof, r.skill)}
			cs.ref += "; the guide row gives no level, the rank table does"
		}
		cases = append(cases, cs)
	}
	ckRun(t, "advice-recheck-fishing-ranks", "Offline fishing and first aid: catches, zones and ranks", cases)
}

// ---- riding and flight paths ----

// TestOfflineBenchmarkRecheckRidingFlight: a riding skill, its cost, a flight path and a fare are asked in more wordings; the dataset holds none of them, so each carries the line that says so.
func TestOfflineBenchmarkRecheckRidingFlight(t *testing.T) {
	var cases []ckCase
	for _, q := range []string{
		"Can a level 30 learn Apprentice Riding?", "How much does riding training cost for a level 40 gnome?", "Where is the riding trainer for the Alliance?",
		"Is riding trainable before level 40?", "Does riding need a quest?", "How many gold for the epic mount?",
	} {
		cases = append(cases, ckCase{q: q, ref: "no riding skill, trainer, cost or level row: say so, name none", src: rkSrcRiding, facts: ask.LimitFacts, want: []string{"Riding and mounts:"}, none: true})
	}
	for _, q := range []string{
		"How do I unlock the Astranaar flight path?", "Does Booty Bay have a flight master?", "Do I keep flight paths after death?",
		"Which gryphon master takes me to Stranglethorn Vale?", "Can I fly from Menethil Harbor to Ironforge?", "Where are the taxi nodes in Hillsbrad?",
	} {
		cases = append(cases, ckCase{q: q, ref: "no flight path, flight master or link row: say so, name no node or order", src: rkSrcFlight, facts: ask.LimitFacts, want: []string{"Flight paths:"}, none: true})
	}
	cases = append(cases, ckCase{q: "How much does a flight from Orgrimmar to Thunder Bluff cost?", ref: "no fare or flight time in the data: say so", src: rkSrcFlight, facts: ask.LimitFacts, want: []string{"Travel times:"}, none: true})
	cases = append(cases, ckCase{q: "How do I get the flight path in Stonetalon Mountains?", ref: "the character's opened flight masters are the only flight data", src: rkSrcFlight,
		facts: func(q string) string { return ask.LimitFacts(q) }, want: []string{"flight masters the character opened"}})
	ckRun(t, "advice-recheck-riding-flight", "Offline riding skill and flight paths: more wordings", cases)
}
