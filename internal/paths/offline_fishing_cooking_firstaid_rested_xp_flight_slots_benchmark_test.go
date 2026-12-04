package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline fishing, cooking, first aid, rested XP, experience per level, flight path and slot recheck: what the advisor puts in front of the model when a player asks where to fish at a skill
// and what a lure or a pole adds, when a cooking or first aid recipe turns grey and where its rank is trained, how rested XP builds, how much experience a level needs, where a flight path is
// discovered, and how many professions or characters a player may hold, in wordings the earlier benchmarks did not use, beside the dataset's rows (recipes with their yellow and grey skills,
// profession_tiers, profession_routes' Fishing steps, profession_notes' slots rule, fishing_catches) and the Forever guides they were read from (the wow-professions.com cooking, fishing and first
// aid leveling guides, named in each row's source_url), with no network and no browser. The dataset holds no rested XP rule, no experience table, no flight path or flight master row, no lure or
// pole effect and no character slot limit, so a question about one must carry the line that says so and give no figure. A row marked "before" gave the model a wrong line, an extra line or none
// before the fix. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	frRouteSrc  = "dataset profession_routes (Fishing gather steps: skill_from, skill_to, where, notes; the Forever fishing guide named in source_url); no fishing skill per zone, pool or lure column"
	frNoFishSrc = "dataset: no lure, bait, pole or bite row (a fishing pole is only an item row); the Forever fishing guide holds them"
	frColourSrc = "dataset recipes (learn_skill, learn_skill_source, yellow_skill, grey_skill: green is halfway between yellow and grey); the Forever cooking and first aid guides' craft steps"
	frRestedSrc = "dataset: no rested XP rule (rate, bonus, cap or place); the Forever leveling guides and the Warcraft Wiki's Rest page hold it"
	frXPSrc     = "dataset: no experience table (points a level needs, total to a level, XP per kill); the Forever leveling guides hold it"
	frFlightSrc = "dataset: no flight path, flight master or node row (the character's opened flight masters are the capture's); the Forever flight path guides hold them"
	frSlotSrc   = "dataset profession_notes (rules: slots; professions: primary or secondary); no character slot or characters per realm row"
	frTierSrc   = ckTierSrc
)

// frFacts is every facts line the advisor adds for a question of these kinds, for a character of the side, in the order the ask path adds them, and a note when a guide page may be read.
func frFacts(side string) func(q string) string {
	return func(q string) string {
		c := tsChar(side, 40)
		c.Class = "MAGE"
		ds := tsStore()
		var parts []string
		for _, f := range []string{ask.GatherFacts(compStore(), q), ask.RecipeSkillFacts(ds, q), ask.SkillColorFacts(ds, q), ask.MaterialUseFacts(ds, q), ask.ProfessionToolFacts(ds, q),
			ask.ConsumableFacts(consStore(), q), ask.LimitFacts(q), ask.GuideGapFacts(q), ask.PlaceMissFacts(cqStore(), nil, q), ask.TransportListFacts(q), ask.TrainerWhereFacts(c, q),
			ask.ProfessionTrainerFacts(c, ds, q), ask.ProfessionRankFacts(c, ds, q), ask.ProfessionSlotFacts(ds, q), ask.HearthstoneFacts(c, q, 0), ask.XPFacts(c, q)} {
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

// frColour is the colour line the recipe rows give for a recipe: the yellow, green and grey ranges worked out from yellow_skill and grey_skill, and the data note when the learn skill is the dataset's
// own estimate.
func frColour(t *testing.T, name string) (want, ref, dataNote string) {
	t.Helper()
	r := rowByName(t, tsStore(), "recipes", name)
	y, g := num(r["yellow_skill"]), num(r["grey_skill"])
	mid := (y + g) / 2
	want = fmt.Sprintf("yellow %d to %d, green %d to %d, grey from %d", y, mid-1, mid, g-1, g)
	ref = fmt.Sprintf("dataset recipes: %s yellow %d, grey %d (learn skill %d, %s): %s", name, y, g, num(r["learn_skill"]), text(r["learn_skill_source"]), want)
	if text(r["learn_skill_source"]) == "estimate" {
		dataNote = "the orange start is the dataset's own estimate (learn_skill_source estimate); the guide and the trainer hold the game's skill"
	}
	return want, ref, dataNote
}

// TestOfflineBenchmarkRecheckFishingRoute: where to fish at a skill, which zones the guide fishes a band in and what a rank asks are the dataset's Fishing route steps; before the fix the fishing line
// held none of the route, so the model had to read a guide page for the zone of every band.
func TestOfflineBenchmarkRecheckFishingRoute(t *testing.T) {
	f := frFacts("Alliance")
	guide := "The wow-professions guide's Fishing route"
	ckRun(t, "advice-fishing-route", "Offline fishing: where to fish at a skill, from the guide route", []ckCase{
		{q: "Where do I fish at skill 200 in Dustwallow Marsh?", ref: "dataset Fishing step 150 to 225: Dustwallow Marsh, then Alterac Mountains, Arathi Highlands, Desolace, Stranglethorn Vale, Swamp of Sorrows, Thousand Needles", src: frRouteSrc, facts: f,
			want: []string{guide, "Fishing 150 to 225 in Dustwallow Marsh", "also Alterac Mountains, Arathi Highlands, Desolace, Stranglethorn Vale, Swamp of Sorrows, Thousand Needles"}, before: true},
		{q: "Which zone is best for Fishing 100 to 150?", ref: "dataset Fishing step 75 to 150: a capital city, or The Barrens, Darkshore, Ironforge, Loch Modan, Silverpine Forest, Westfall", src: frRouteSrc, facts: f,
			want: []string{"Fishing 75 to 150 in Darnassus, Stormwind City, Orgrimmar, Undercity, Thunder Bluff", "The Barrens, Darkshore, Ironforge, Loch Modan, Silverpine Forest, Westfall"}, before: true},
		{q: "I am at fishing 250: which zones should I use?", ref: "dataset Fishing step 225 to 300: Felwood, Feralas, The Hinterlands, Tanaris, Un'Goro Crater, Western Plaguelands", src: frRouteSrc, facts: f,
			want: []string{"Fishing 225 to 300 in Felwood, Feralas, The Hinterlands, Tanaris, Un'Goro Crater, Western Plaguelands", "needs the Nat Pagle Artisan quest first"}, before: true},
		{q: "Can I fish with a Shiny Bauble before skill 75?", ref: "dataset Fishing step 1 to 75: any starting zone lake, pond or river, with a Fishing Pole and Shiny Baubles from a Fishing Supply vendor; the bauble's own bonus is not in the data", src: frRouteSrc, facts: f,
			want: []string{"Fishing 1 to 75 in any starting zone lake, pond or river", "Shiny Baubles at a Fishing Supply vendor", "no lure or bait effect"}, before: true},
		{q: "What skill do I need to fish in Tanaris?", ref: "the dataset holds no fishing skill a zone needs: say so; the guide route fishes Tanaris at 225 to 300", src: frRouteSrc, facts: f,
			want: []string{"Fishing: the game data holds no fishing skill needed for a zone", "Fishing 225 to 300 in Felwood, Feralas, The Hinterlands, Tanaris"}, before: true},
		{q: "Where should a level 20 start to raise Fishing past 150?", ref: "dataset Fishing step 150 to 225: needs Expert, level 20", src: frRouteSrc, facts: f,
			want: []string{"Fishing 150 to 225 in Dustwallow Marsh", "needs Expert, level 20"}, before: true},
		{q: "Which fish are caught in Stranglethorn Vale?", ref: "dataset fishing_catches: the catches reported in Stranglethorn Vale, best rate first", src: ckCatchSrc, facts: f,
			want: []string{"Catches reported in Stranglethorn Vale, best rate first:"}},
		{q: "Where are the fishing pools in Tanaris?", ref: "no pool, no report for Tanaris: say so", src: ckCatchSrc, facts: f,
			want: []string{"no fishing pool locations", "For any other zone, say there is no report"}, not: []string{"Catches reported in Tanaris"}},
	})
}

// TestOfflineBenchmarkRecheckFishingGear: what a pole, a lure or bait adds to the skill, how long a bite takes and what a cast gives are not in the data; each question carries the fishing line that says so
// and gives no bonus.
func TestOfflineBenchmarkRecheckFishingGear(t *testing.T) {
	f := frFacts("Horde")
	no := "no lure or bait effect, no bite time and no skill gained per cast or catch"
	ckRun(t, "advice-fishing-gear", "Offline fishing: pole, lure and bite", []ckCase{
		{q: "How much fishing skill does a Strong Fishing Pole add?", ref: "a pole is only an item row: no skill bonus in the data, say so", src: frNoFishSrc, facts: f, want: []string{"Profession tool effects:", no, "Say so"}},
		{q: "Which lure gives the biggest fishing bonus?", ref: "no lure effect in the data, say so", src: frNoFishSrc, facts: f, want: []string{no, "[a guide page may be read]"}},
		{q: "Do Nightcrawlers add skill to my fishing line?", ref: "no bait effect in the data, say so", src: frNoFishSrc, facts: f, want: []string{no, "[a guide page may be read]"}},
		{q: "How long does a fish take to bite at skill 300?", ref: "no bite time in the data, say so", src: frNoFishSrc, facts: f, want: []string{"no bite time"}},
		{q: "How many fishing skill points does one successful cast give?", ref: "no skill per cast in the data, say so", src: frNoFishSrc, facts: f, want: []string{"no skill gained per cast or catch"}},
		{q: "Does the Aquadynamic Fish Attractor work in Orgrimmar?", ref: "an engineering item: its effect is not in the data", src: frNoFishSrc, facts: f, want: []string{no}},
	})
}

// TestOfflineBenchmarkRecheckRecipeColours: when a cooking or first aid recipe turns orange, yellow, green and grey is the recipe rows' yellow and grey skill, green halfway; a recipe whose learn skill is the
// dataset's estimate keeps that note.
func TestOfflineBenchmarkRecheckRecipeColours(t *testing.T) {
	var cases []ckCase
	for _, c := range []struct {
		q, name string
		before  bool
	}{
		{"At what skill does Spiced Wolf Meat turn grey?", "Spiced Wolf Meat", false},
		{"When does Smoked Bear Meat stop giving skill points?", "Smoked Bear Meat", false},
		{"Is Heavy Linen Bandage still yellow at first aid 120?", "Heavy Linen Bandage", false},
		{"When does Linen Bandage turn green?", "Linen Bandage", false},
		{"Until what skill is Charred Wolf Meat orange?", "Charred Wolf Meat", false},
		{"At what cooking skill does Goretusk Liver Pie become green?", "Goretusk Liver Pie", false},
		{"When do Heavy Silk Bandages go grey for first aid?", "Heavy Silk Bandage", true}, // the recipe named in the plural
		{"Will Barbecued Buzzard Wing still give me skill points at 150?", "Barbecued Buzzard Wing", false},
	} {
		want, ref, note := frColour(t, c.name)
		cases = append(cases, ckCase{q: c.q, ref: ref, src: frColourSrc, facts: frFacts("Alliance"), want: []string{c.name + " (", want}, dataNote: note, before: c.before})
	}
	ckRun(t, "advice-recipe-colours", "Offline cooking and first aid recipes: when each turns grey", cases)
}

// TestOfflineBenchmarkRecheckRankTrainers: asked for the Journeyman, Expert or Artisan trainer of a secondary skill, with the rank as the capitalised word of the question, the advisor gives the guide's trainers and
// never says the rank is a place or an NPC the data lacks; before the fix it said both.
func TestOfflineBenchmarkRecheckRankTrainers(t *testing.T) {
	notIn := "Not in the data:"
	tr := func(q, prof, tier, side string, before bool) ckCase {
		r := ckTier(t, prof, tier, side)
		want := []string{prof + " trainers (from the game data"}
		want = append(want, r.who...)
		return ckCase{q: q, ref: fmt.Sprintf("dataset %s %s for %s: %s; the rank is no place the data lacks", tier, prof, side, strings.Join(r.who, "; ")), src: frTierSrc, facts: frFacts(side), want: want, not: []string{notIn}, before: before}
	}
	ckRun(t, "advice-rank-trainers", "Offline secondary skill ranks: trainers asked for by rank", []ckCase{
		tr("Where is the Expert cooking trainer for the Alliance?", "Cooking", "Expert", "Alliance", true),
		tr("Where is the Artisan fishing trainer?", "Fishing", "Artisan", "Alliance", true),
		tr("Where is the Expert First Aid trainer?", "First Aid", "Expert", "Horde", true),
		tr("Who is the Artisan Cooking trainer for the Horde?", "Cooking", "Artisan", "Horde", true),
		{q: "Which city has a Journeyman first aid trainer for the Horde?", ref: "the Journeyman rank is no place the data lacks: no Not in the data line, the First Aid trainers line instead", src: frTierSrc, facts: frFacts("Horde"),
			want: []string{"First Aid trainers (from the game data"}, not: []string{notIn}, before: true},
		{q: "Where is Foobar Trainer?", ref: "a name no table holds is still a miss: the Not in the data line", src: frTierSrc, facts: frFacts("Horde"), want: []string{notIn}},
	})
}

// TestOfflineBenchmarkRecheckRankNeeds: what a rank of Cooking, Fishing or First Aid needs is the rank row's skill and character level.
func TestOfflineBenchmarkRecheckRankNeeds(t *testing.T) {
	cc := func(q, prof, tier, side string) ckCase {
		r := ckTier(t, prof, tier, side)
		return ckCase{q: q, ref: fmt.Sprintf("dataset %s %s: skill %d, character level %d, how %s", tier, prof, r.skill, r.level, r.how), src: frTierSrc, facts: frFacts(side), want: []string{ckNeeds(prof, tier, r)}}
	}
	ckRun(t, "advice-rank-needs", "Offline secondary skill ranks: what each needs", []ckCase{
		cc("What level do I need to learn Expert Cooking?", "Cooking", "Expert", "Alliance"),
		cc("Do I need the Master's Cookbook for Artisan Cooking?", "Cooking", "Artisan", "Alliance"),
		cc("How much First Aid skill is needed for Artisan?", "First Aid", "Artisan", "Horde"),
		cc("Can I learn Expert Fishing at level 20?", "Fishing", "Expert", "Alliance"),
	})
}

// TestOfflineBenchmarkRecheckRestedXP: how rested XP builds, what it gives, its cap and where it builds are not in the data; each carries the rested line, which says so and names no rate, and lets the model read
// a guide page. A creature's colour or a quest's XP asked beside it never brings the rested line.
func TestOfflineBenchmarkRecheckRestedXP(t *testing.T) {
	f := frFacts("Alliance")
	rested := "Rested XP: the game data holds no rested XP rule"
	var cases []ckCase
	for _, q := range []string{
		"How fast does rested XP build up while I am logged out in an inn?", "What is the maximum rested bonus I can store?", "Do I get rested XP when I log out in Orgrimmar?",
		"Does rested XP double the XP from quests?", "How many hours offline until I am fully rested?", "Does rested XP apply to gathering and exploration?",
	} {
		cases = append(cases, ckCase{q: q, ref: "no rested XP rate, bonus, cap or place in the data: say so, name none", src: frRestedSrc, facts: f, want: []string{rested, "[a guide page may be read]"}})
	}
	cases = append(cases, ckCase{q: "What colour is a level 45 mob for a level 40 character?", ref: "a creature's colour is the gray level line's, no rested line", src: frRestedSrc, facts: f, want: []string{"orange"}, not: []string{rested}})
	ckRun(t, "advice-rested-xp", "Offline rested XP: rate, cap and place", cases)
}

// TestOfflineBenchmarkRecheckExperiencePerLevel: the experience a level needs, the total to a level, kills to a level and the time a level takes are not in the data; each carries the experience line that says so.
func TestOfflineBenchmarkRecheckExperiencePerLevel(t *testing.T) {
	f := frFacts("Horde")
	xp := "Experience per level: the game data holds no experience table"
	var cases []ckCase
	for _, q := range []string{
		"How much XP do I need to go from level 20 to 21?", "What is the total XP to reach level 60?", "How much experience does level 59 to 60 take?",
		"How many kills until I ding level 30?", "How long does it take to level from 1 to 60?",
	} {
		cases = append(cases, ckCase{q: q, ref: "no experience table in the data: say so, name no figure", src: frXPSrc, facts: f, want: []string{xp, "[a guide page may be read]"}})
	}
	cases = append(cases, ckCase{q: "Does rested XP change how much XP level 20 needs?", ref: "a rested question: the rested line, no experience table line", src: frXPSrc, facts: f, want: []string{"Rested XP:"}, not: []string{xp}})
	ckRun(t, "advice-xp-per-level", "Offline experience per level: points, totals and time", cases)
}

// TestOfflineBenchmarkRecheckFlightDiscovery: which flight paths a zone holds, where its flight master stands and how a node is discovered are not in the data; each carries the flight line that says so, and a
// zone named in the question is never reported as missing from the data.
func TestOfflineBenchmarkRecheckFlightDiscovery(t *testing.T) {
	f := frFacts("Alliance")
	flight := "Flight paths: the game data holds no flight path, flight master or flight node row"
	var cases []ckCase
	for _, q := range []string{
		"How do I discover the flight path in Ironforge?", "Which flight paths should I pick up first in Westfall?", "Do I need to unlock a gryphon node before I can fly to it?",
		"Which flight points does the Barrens have for the Horde?", "Do I learn a zone's flight path just by entering it?",
	} {
		cases = append(cases, ckCase{q: q, ref: "no flight path, master or node row: say so, name none", src: frFlightSrc, facts: f, want: []string{flight, "[a guide page may be read]"}})
	}
	cases = append(cases, ckCase{q: "Where do I find the flight master in Darkshore?", ref: "Darkshore is a zone the data holds: no Not in the data line; the flight line says the data holds no flight master", src: frFlightSrc, facts: f,
		want: []string{flight}, not: []string{"Not in the data:"}})
	ckRun(t, "advice-flight-discovery", "Offline flight paths: discovery by zone", cases)
}

// TestOfflineBenchmarkRecheckSlots: how many professions a character holds is the dataset's slots rule (two primary, the three secondary free), and how many characters a realm holds is not in the data; before the fix
// the first had no line and the second none.
func TestOfflineBenchmarkRecheckSlots(t *testing.T) {
	f := frFacts("Alliance")
	slots := "Profession slots (the game data's rule; answer from it): A character holds two primary professions; the three secondary professions do not count against that."
	char := "Character slots: the game data holds no limit on characters per realm or per account"
	var cases []ckCase
	for _, q := range []string{
		"How many professions can one character learn?", "Can I have two primary professions and all three secondary skills?", "Does Cooking take a profession slot?",
	} {
		cases = append(cases, ckCase{q: q, ref: "dataset profession_notes slots rule: two primary professions, Cooking, Fishing and First Aid free", src: frSlotSrc, facts: f,
			want: []string{slots, "Secondary professions (no slot): Cooking, Fishing, First Aid"}, before: true})
	}
	for _, q := range []string{
		"How many character slots do I get?", "How many characters can I have per realm?", "How many alts can I create on my account?", "Can I make another character on this server?",
	} {
		cases = append(cases, ckCase{q: q, ref: "no character slot or per-realm limit in the data: say so, name none", src: frSlotSrc, facts: f, want: []string{char, "[a guide page may be read]"}, before: true})
	}
	cases = append(cases, ckCase{q: "Which professions pair well with Mining?", ref: "a pairing question: no slot line", src: frSlotSrc, facts: f, not: []string{"Profession slots", "Character slots"}})
	ckRun(t, "advice-slots", "Offline slots: professions and characters", cases)
}
