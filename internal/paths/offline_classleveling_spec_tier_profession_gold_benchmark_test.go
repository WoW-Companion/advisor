package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/talents"
)

// The offline class leveling benchmark, class by class: the spec the advisor says each class levels in, the level a talent tier first opens, the two primary professions it suggests for a class
// (and what it says of gold against self-use), and what it says when a player asks when to stop leveling a profession for gold, beside the dataset's rows and the game's rules and the
// WoW Forever guides they come from, with no network and no browser (the guides were not read for this benchmark). The dataset's talent_builds are all "curated (unverified)" rows without a level and
// talent_priorities is empty, so the first points of a build and the level of a key talent are the dataset's gap (the advisor must say it has no checked build and name no talent; the talents
// package benchmark checks the same plan with a checked build in the per-point schema). The dataset holds no Auction House price, so a gold ranking of professions or a stop level must come
// with the line that says so. A row marked "before" gave the model nothing, or the wrong line, before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	clSpecSrc  = "Icy Veins WoW Forever leveling guides' opening spec of each class (advisor talents table); dataset talent_builds spec names, talent_trees"
	clTierSrc  = "game rule: tier n of a talent tree needs 5(n-1) points spent in that tree and the first point comes at level 10, so the first talent of tier n comes at level 10+5(n-1); dataset talent_nodes (no tier, row or points-required column)"
	clBuildSrc = "dataset talent_builds (curated (unverified), no level on any row), talent_priorities (no rows); the Icy Veins WoW Forever leveling guides give the order and the levels"
	clPairSrc  = "dataset profession_notes pairings (subject, related, text); game armor convention (public: cloth Tailoring, leather Skinning and Leatherworking, plate Mining and Blacksmithing, mail wearers either)"
	clGoldSrc  = "dataset: vendor prices only (items sell price, vendor asking price); no Auction House price, demand or profit, no stop level; recipes (yellow_skill, grey_skill), profession_tiers (rank caps); the WoW Forever profession guides give the gold advice"
)

func clAdvice() store.DataStore { return store.NewDir("../../testdata/advice_snapshot") }

// guideSpec is the spec the Icy Veins WoW Forever leveling guides open with for each class, and the dataset's name for that spec's tree where it differs.
var clClasses = []struct{ class, guide string }{
	{"Warrior", "Arms"}, {"Paladin", "Retribution"}, {"Hunter", "Beast Mastery"}, {"Rogue", "Combat"}, {"Priest", "Shadow"},
	{"Shaman", "Enhancement"}, {"Mage", "Frost"}, {"Warlock", "Affliction"}, {"Druid", "Feral Combat"},
}

// TestOfflineBenchmarkClassLevelingSpecAndBuild: for each class, the leveling spec the advisor names is the guides' and is a spec the dataset's builds hold; the first points of its build are
// not named, since the dataset's rows are unverified and carry no level.
func TestOfflineBenchmarkClassLevelingSpecAndBuild(t *testing.T) {
	var out []benchRow
	lvl := 19
	for _, k := range clClasses {
		q := fmt.Sprintf("What is the best leveling spec for a %s?", strings.ToLower(k.class))
		line := zdLine(ask.LimitFacts(q), "Leveling spec:")
		want := k.class + " " + k.guide
		bad := ""
		if !strings.Contains(line, want) {
			bad = "no " + want
		}
		p := talents.Plan(character.Character{Class: strings.ToUpper(k.class), Level: &lvl}, clAdvice(), talents.Options{})
		if bad == "" && !strings.HasPrefix(p.Spec, k.guide) {
			bad = "the dataset's build spec is " + p.Spec + ", not the guide's " + k.guide
		}
		got := strings.TrimSpace(line)
		if len(got) > 200 {
			got = got[:200] + "…"
		}
		out = append(out, prRow(q, got+" | plan: "+p.Spec, "the guides open "+k.class+" with "+k.guide+"; the dataset's spec: "+p.Spec, clSpecSrc, false, bad))
	}
	for _, k := range clClasses {
		q := fmt.Sprintf("What are my first 10 talent points as a leveling %s, in order?", strings.ToLower(k.class))
		p := talents.Plan(character.Character{Class: strings.ToUpper(k.class), Level: &lvl}, clAdvice(), talents.Options{Limit: 10})
		bad := ""
		switch {
		case !ask.TalentQuestion(q):
			bad = "not read as a talent question"
		case !p.NoBuild || len(p.Next) != 0:
			bad = "names talents from rows with no level and no guide check"
		}
		res := resultIf(bad == "", bad)
		if bad == "" {
			res = "differ (data): the dataset holds no checked " + k.class + " build (curated (unverified) rows, no level, no key talents); the advisor says so and names no talent"
		}
		out = append(out, benchRow{fmt.Sprintf("%q", q), p.Missing + " Names no pick.", "the guide's first 10 points in order and their levels: not in the dataset", clBuildSrc, res})
	}
	finish(t, "class-leveling-spec-build", "Offline class leveling: the spec each class levels in and its first talent points", out)
}

// TestOfflineBenchmarkTalentTierFirstLevel: the level a talent tier first opens is the first point's level plus the points the tier needs, stated by the advisor and not left to the model's sum.
func TestOfflineBenchmarkTalentTierFirstLevel(t *testing.T) {
	tier := func(q string, level int, ref string) sxCase {
		return sxCase{q: q, facts: ask.LimitFacts, ref: ref, src: clTierSrc, want: []string{"Talent tiers:", fmt.Sprintf("the earliest level a character can take one is level %d", level)}, before: true}
	}
	cases := []sxCase{
		tier("At what level can I take a tier 2 talent?", 15, "tier 2 needs 5 points in the tree: level 15"),
		tier("What level do I need to get a tier 3 talent?", 20, "tier 3 needs 10 points in the tree: level 20"),
		tier("At what level can I take a tier 4 talent?", 25, "tier 4 needs 15 points in the tree: level 25"),
		tier("When can I get the tier 5 talents?", 30, "tier 5 needs 20 points in the tree: level 30"),
		tier("At what level do the bottom row talents open?", 40, "tier 7 needs 30 points in the tree: level 40"),
		tier("At what level does the first row of talents open?", 10, "tier 1 needs no points: level 10, the first talent point"),
	}
	sxRun(t, "talent-tier-first-level", "Offline talent tiers: the level a tier first opens", cases)
}

// clFirstPair is the first pairing line of the facts: "A + B" and the line's text.
func clFirstPair(facts string) (string, string) {
	for _, l := range strings.Split(facts, "\n") {
		if strings.HasPrefix(l, "- ") && !strings.HasPrefix(l, "- Gold or self-use:") {
			if i := strings.Index(l, ": "); i > 2 {
				return l[2:i], l
			}
		}
	}
	return "", ""
}

// TestOfflineBenchmarkClassProfessionPairs: a question of which professions a class should take is answered with the pairing notes, the pair that suits the class's armor first; a question that names the
// class is answered for that class whoever asks.
func TestOfflineBenchmarkClassProfessionPairs(t *testing.T) {
	arms := map[string][][2]string{
		"Mage": {{"Tailoring", "Enchanting"}}, "Priest": {{"Tailoring", "Enchanting"}}, "Warlock": {{"Tailoring", "Enchanting"}},
		"Rogue": {{"Skinning", "Leatherworking"}}, "Druid": {{"Skinning", "Leatherworking"}},
		"Warrior": {{"Mining", "Blacksmithing"}}, "Paladin": {{"Mining", "Blacksmithing"}},
		"Hunter": {{"Skinning", "Leatherworking"}, {"Mining", "Blacksmithing"}}, "Shaman": {{"Skinning", "Leatherworking"}, {"Mining", "Blacksmithing"}},
	}
	var out []benchRow
	for _, k := range clClasses {
		// a mage holding Alchemy asks about every other class; a class's own question is answered for the character it is, holdings and all
		asker := character.Character{Class: "MAGE", Professions: []character.Skill{{Name: "Alchemy"}}}
		if k.class == "Mage" {
			asker = character.Character{Class: "MAGE"}
		}
		q := fmt.Sprintf("Which professions should a %s take?", strings.ToLower(k.class))
		facts := ask.ProfessionPairingFacts(asker, tsStore(), q)
		pair, line := clFirstPair(facts)
		var okPair bool
		var refs []string
		bad := ""
		for _, w := range arms[k.class] {
			name := w[0] + " + " + w[1]
			refs = append(refs, name+": "+plPairing(t, w[0], w[1]))
			if pair == name && strings.HasPrefix(line, "- "+name+": "+plPairing(t, w[0], w[1])) {
				okPair = true
			}
		}
		switch {
		case facts == "":
			bad = "no pairing facts for the question"
		case !okPair:
			bad = "the first pair is " + pair
		case strings.Contains(line, "You already have"):
			bad = "the asking character's own profession is put in the class's answer"
		}
		got := line
		if got == "" {
			got = "no facts"
		}
		out = append(out, prRow(q, got, strings.Join(refs, " or "), clPairSrc, true, bad))
	}
	finish(t, "class-profession-pairs", "Offline class professions: the pair each class is told to take", out)
}

// TestOfflineBenchmarkClassProfessionGold: a pairing question that asks about gold carries the line that the data cannot rank pairs by gold; a gathering pair and a crafting pair are told apart.
func TestOfflineBenchmarkClassProfessionGold(t *testing.T) {
	var out []benchRow
	c := character.Character{Class: "WARRIOR"}
	for _, q := range []string{
		"Which professions should a warrior take to make gold?",
		"Should a hunter take skinning and leatherworking or mining and herbalism for gold?",
		"Which professions pair well with mining if I want to sell what I make?",
		"What is the best profession pair for a mage to earn money?",
	} {
		facts := ask.ProfessionPairingFacts(c, tsStore(), q)
		bad := ""
		switch {
		case !strings.Contains(facts, "Gold or self-use: the game data holds vendor prices only"):
			bad = "no gold or self-use line"
		case !strings.Contains(facts, "say so and rank no pair by gold"):
			bad = "the line does not tell the model to say so"
		}
		got := zdLine(facts, "- Gold or self-use:")
		if got == "" {
			got = "no gold line"
		}
		if len(got) > 160 {
			got = got[:160] + "…"
		}
		out = append(out, prRow(q, got, "the data holds no Auction House price: say a pair cannot be ranked by gold; the pairs' self-use reasons stay", clGoldSrc, true, bad))
	}
	finish(t, "class-profession-gold", "Offline class professions: gold against self-use", out)
}

// TestOfflineBenchmarkProfessionStopForGold: when to stop leveling a profession for gold, or whether to level or sell, carries the line that the data holds no profit or stop level, names no figure,
// and offers the guides; a question of how to level or what a trainer charges is left alone.
func TestOfflineBenchmarkProfessionStopForGold(t *testing.T) {
	mark := "Profession gold and skill:"
	stop := func(q string) sxCase {
		return sxCase{q: q, facts: ask.LimitFacts, ref: "no stop level or profit in the data: say so, name no skill or gold figure; a guide lookup is offered", src: clGoldSrc, want: []string{mark}, none: mark, guide: true, before: true}
	}
	no := func(q string) sxCase {
		return sxCase{q: q, facts: ask.LimitFacts, ref: "a how-to-level or trainer-price question is no gold-versus-skill question: no such line", src: "not a gold-versus-skill question", not: []string{mark}}
	}
	cases := []sxCase{
		stop("When should I stop leveling mining and just sell the ore for gold?"),
		stop("Is it worth leveling tailoring to 300 for gold?"),
		stop("Should I level blacksmithing or sell my bars?"),
		stop("At what skill should I stop leveling alchemy and start selling potions?"),
		stop("Is leveling herbalism worth it for the gold or should I stop?"),
		stop("Which profession is best to level for gold?"),
		no("How do I level mining from 1 to 75?"),
		no("How much gold does the mining trainer charge?"),
	}
	sxRun(t, "profession-stop-for-gold", "Offline professions: when to stop leveling for gold", cases)
}
