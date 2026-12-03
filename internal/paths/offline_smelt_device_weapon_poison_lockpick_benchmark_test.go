package paths_test

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline smelting, engineering device, blacksmithing weapon, rogue poison and lockpicking benchmark: what the advisor puts before the model when a player asks at what Mining skill a bar is
// smelted and from what, which Engineering device, goggles or bomb needs what, which weapon a blacksmith makes and from what, which rogue poison ranks there are and at what Poisons skill, and what
// lockpicking skill a lockbox needs, beside the dataset's rows and the recorded Forever guide steps, with no network. The recipe answers are ask.MaterialUseFacts over testdata/tradeskills_snapshot
// (recipes: learn_skill, learn_skill_source, yellow_skill, grey_skill; recipe_reagents; items; profession_routes, the Forever mining, engineering and blacksmithing guides); the rest are the limit facts
// (ask.LimitFacts) and the guide lookup (ask.GuideLookup). The dataset holds no specialization, no lock table, no Pick Lock spell, no poison effect and no skill an item needs to be used, so a case on
// those checks that the advisor says so, names nothing from memory and lets a guide page be read; a difference the dataset's own gap or estimate causes is marked "(data)". A learn skill the data
// itself calls an estimate (learn_skill_source "estimate") must be given as an estimate. A row marked "before" gave the model nothing or the wrong line before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	sgSmeltSrc  = "dataset recipes (Mining: name, learn_skill, learn_skill_source, yellow_skill, grey_skill, creates_item_id), recipe_reagents, items (name); Forever mining guide steps (profession_routes)"
	sgDevSrc    = "dataset recipes (Engineering: name, learn_skill, learn_skill_source, yellow_skill, grey_skill), recipe_reagents, items (name); Forever engineering guide steps (profession_routes)"
	sgWeapSrc   = "dataset recipes (Blacksmithing: name, learn_skill, learn_skill_source, grey_skill), recipe_reagents, items (name); Forever blacksmithing guide steps (profession_routes)"
	sgPoisonSrc = "dataset recipes (Poisons: name, learn_skill, learn_skill_source, yellow_skill, grey_skill), recipe_reagents, items (name); the dataset holds no rogue level, no Poisons spell and no poison effect"
	sgLockSrc   = "the dataset holds no lock table, no lockpicking skill, no Pick Lock spell row and no lockbox contents; game: a rogue's Pick Lock opens a lockbox by skill (Warcraft Wiki, Lockpicking)"
	sgUseSrc    = "dataset items (required_level only: no skill an item needs to be worn or used); recipes give the skill to make it; game: engineering gear lists a skill on its tooltip (Warcraft Wiki, Engineering)"
	sgSpecSrc   = "the dataset holds no specialization row; game: Armorsmith, Weaponsmith (Swordsmith, Axesmith, Hammersmith) and Gnomish or Goblin Engineering are chosen at a trainer (Warcraft Wiki, Blacksmithing and Engineering)"
)

// sgRec is the one recipe row of the profession with the name.
func sgRec(t *testing.T, name, prof string) store.Row {
	t.Helper()
	for _, r := range tsRows(t, "recipes", "name", name) {
		if text(r["skill_line_name"]) == prof {
			return r
		}
	}
	t.Fatalf("%s: no %s recipe row", name, prof)
	return nil
}

// sgMats are the "N Name" materials of a recipe the advisor can name, and how many reagent rows name an item the items table lacks (the advisor can name none of those, and must say it cannot).
func sgMats(t *testing.T, rec store.Row) (named []string, unnamed int) {
	t.Helper()
	for _, m := range tsRows(t, "recipe_reagents", "spell_id", num(rec["spell_id"])) {
		rows := tsRows(t, "items", "id", num(m["reagent_item_id"]))
		if len(rows) == 0 || text(rows[0]["name"]) == "" {
			unnamed++
			continue
		}
		named = append(named, fmt.Sprintf("%d %s", max(num(m["count"]), 1), text(rows[0]["name"])))
	}
	return named, unnamed
}

// sgGuideStep is the recorded Forever guide step for the recipe: its skill range, or ok false when the guide has none.
func sgGuideStep(t *testing.T, rec store.Row) (from, to int64, ok bool) {
	t.Helper()
	for _, s := range tsRows(t, "profession_routes", "recipe_spell_id", num(rec["spell_id"])) {
		if text(s["kind"]) == "craft" {
			return num(s["skill_from"]), num(s["skill_to"]), true
		}
	}
	return 0, 0, false
}

// sgRecLine is the advisor's text about one recipe: the line that names the recipe (as its own line or as "recipe Name").
func sgRecLine(f, name string) string {
	for _, l := range strings.Split(f, "\n") {
		if strings.HasPrefix(l, "- "+name+":") || strings.Contains(l, " recipe "+name+" ") || strings.Contains(l, " recipe "+name+";") || strings.HasSuffix(l, " recipe "+name) {
			return l
		}
	}
	return ""
}

type sgCase struct {
	q, recipe string
	before    bool
}

// sgRun checks the line the advisor gives for each recipe: the learn skill (given as an estimate when the row's learn_skill_source says estimate, and not at all for a skill of 1 or none) and every
// material, from the recipe row; and where the Forever guide has a step for it, that the guide's skill range lies in the row's orange to grey range (a difference there is the data's, marked).
func sgRun(t *testing.T, area, title, src, prof string, cases []sgCase) {
	t.Helper()
	ds := tsStore()
	var out []benchRow
	for _, tc := range cases {
		rec := sgRec(t, tc.recipe, prof)
		mats, unnamed := sgMats(t, rec)
		line := sgRecLine(ask.MaterialUseFacts(ds, tc.q), tc.recipe)
		learn := num(rec["learn_skill"])
		est := text(rec["learn_skill_source"]) == "estimate"
		ref := fmt.Sprintf("%s skill %d", prof, learn)
		if learn <= 1 {
			ref = prof + ": no learn skill in the row (1)"
		}
		if est {
			ref += " (the data's own estimate)"
		}
		ref += ", " + strings.Join(mats, ", ")
		if unnamed > 0 {
			ref += fmt.Sprintf(" and %d more reagent rows whose item the items table lacks", unnamed)
		}
		bad := ""
		switch {
		case line == "":
			bad = "no line for the recipe the question names"
		case learn > 1 && !strings.Contains(line, fmt.Sprintf("skill %d", learn)):
			bad = fmt.Sprintf("the line lacks the recipe's skill %d", learn)
		case learn <= 1 && strings.Contains(line, "(skill"):
			bad = "the line gives a skill the row does not hold"
		case est && !strings.Contains(line, "estimate"):
			bad = "the row's learn skill is the data's own estimate but the line gives it as the game's"
		case !est && strings.Contains(line, "estimate"):
			bad = "the line calls a learn skill an estimate that the row gives as the game's"
		}
		for _, m := range mats {
			if bad == "" && !strings.Contains(line, m) {
				bad = "the line lacks " + m
			}
		}
		if bad == "" && unnamed > 0 {
			if !strings.Contains(line, fmt.Sprintf("%d more", unnamed)) {
				bad = fmt.Sprintf("the line gives %d of the materials as if they were all and does not say %d more are in the rows", len(mats), unnamed)
			} else {
				bad = fmt.Sprintf("(data) %d reagent rows name an item the items table lacks: the advisor says %d more materials exist and names none", unnamed, unnamed)
			}
		}
		if from, to, ok := sgGuideStep(t, rec); ok {
			ref += fmt.Sprintf("; Forever guide step %d to %d", from, to)
			if outside := to > num(rec["grey_skill"]) || from < learn && !est; bad == "" && outside {
				bad = fmt.Sprintf("(data) the guide's step %d to %d lies outside the row's learn skill %d to grey %d: the advisor gives the row's values", from, to, learn, num(rec["grey_skill"]))
			}
		}
		out = append(out, prRow(tc.q, pcCut(line, 190), ref, src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- smelting ----

func TestOfflineBenchmarkSmeltRecipesA(t *testing.T) {
	sgRun(t, "smelt-recipes-a", "Offline smelting: the recipe, its Mining skill and what it takes (a)", sgSmeltSrc, "Mining", []sgCase{
		{"What mining skill do I need to smelt Mithril?", "Smelt Mithril", true},
		{"At what skill can I smelt Thorium?", "Smelt Thorium", true},
		{"What do I need to smelt Dark Iron?", "Smelt Dark Iron", true},
		{"What mining skill is needed to smelt Truesilver?", "Smelt Truesilver", true},
	})
}

func TestOfflineBenchmarkSmeltRecipesB(t *testing.T) {
	sgRun(t, "smelt-recipes-b", "Offline smelting: the recipe, its Mining skill and what it takes (b)", sgSmeltSrc, "Mining", []sgCase{
		{"At what skill do I learn to smelt Iron?", "Smelt Iron", true},
		{"What does Smelt Gold need?", "Smelt Gold", true},
		{"How do I smelt Silver?", "Smelt Silver", true},
		{"What skill do I need to smelt Tin?", "Smelt Tin", true},
	})
}

func TestOfflineBenchmarkSmeltBarNamesA(t *testing.T) {
	sgRun(t, "smelt-bars-a", "Offline smelting: a bar asked for by its name, singular or plural (a)", sgSmeltSrc, "Mining", []sgCase{
		{"How do I make a Steel Bar?", "Smelt Steel", true},
		{"How do I make Steel Bars?", "Smelt Steel", true},
		{"How do I make Bronze Bars?", "Smelt Bronze", true},
	})
}

func TestOfflineBenchmarkSmeltBarNamesB(t *testing.T) {
	sgRun(t, "smelt-bars-b", "Offline smelting: a bar asked for by its name, singular or plural (b)", sgSmeltSrc, "Mining", []sgCase{
		{"What do I need to make an Elementium Bar?", "Smelt Elementium", true},
		{"What do I need to make Elementium Bars?", "Smelt Elementium", true},
		{"What skill do I need to make Thorium Bars?", "Smelt Thorium", true},
	})
}

// sgListWant is the "Name (skill N)" entries of the profession's recipes whose name matches re, read from the rows, a learn skill the data calls an estimate marked with a star.
func sgListWant(t *testing.T, prof string, re *regexp.Regexp) []string {
	t.Helper()
	var out []string
	for _, r := range tsRows(t, "recipes", "skill_line_name", prof) {
		if n := text(r["name"]); re.MatchString(n) {
			star := ""
			if text(r["learn_skill_source"]) == "estimate" {
				star = "*"
			}
			out = append(out, fmt.Sprintf("%s (skill %d)%s", n, num(r["learn_skill"]), star))
		}
	}
	sort.Strings(out)
	return out
}

// sgListRun checks a list question: the advisor's list line holds every recipe the rows hold for the pattern, with its learn skill, and says which skills are the data's estimates.
func sgListRun(t *testing.T, area, title, src, prof, head string, re *regexp.Regexp, qs []string, before bool) {
	t.Helper()
	ds := tsStore()
	want := sgListWant(t, prof, re)
	estimates := false
	for _, w := range want {
		estimates = estimates || strings.HasSuffix(w, "*")
	}
	var out []benchRow
	for _, q := range qs {
		f := ask.MaterialUseFacts(ds, q)
		line := dpLine(f, "- "+head)
		bad := ""
		switch {
		case len(want) == 0:
			bad = "the dataset has no such recipe"
		case line == "":
			bad = "no list of the recipes the rows hold"
		case estimates && !strings.Contains(line, "estimate"):
			bad = "the list gives the data's estimated learn skills as the game's"
		}
		for _, w := range want {
			if bad == "" && !strings.Contains(line, strings.TrimSuffix(w, "*")) {
				bad = "the list lacks " + w
			}
		}
		out = append(out, prRow(q, pcCut(line, 170), fmt.Sprintf("%d %s recipes: %s", len(want), prof, pcCut(strings.Join(want, ", "), 90)), src, before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkSmeltList(t *testing.T) {
	sgListRun(t, "smelt-list", "Offline smelting: which bars mining smelts and at what skill", sgSmeltSrc, "Mining", "Mining smelts", regexp.MustCompile(`^Smelt `), []string{
		"What smelting recipes does mining have?",
		"Which bars can I smelt and at what skill?",
		"List the smelting recipes and their mining skill",
	}, true)
}

// ---- engineering devices ----

func TestOfflineBenchmarkEngineeringDevicesA(t *testing.T) {
	sgRun(t, "engineering-devices-a", "Offline engineering devices: the recipe, its Engineering skill and what it takes (a)", sgDevSrc, "Engineering", []sgCase{
		{"What engineering skill do I need for Goblin Mining Helmet?", "Goblin Mining Helmet", false},
		{"What do I need to make a Mechanical Dragonling?", "Mechanical Dragonling", false},
		{"How do I make Gnomish Death Ray?", "Gnomish Death Ray", true},
		{"What does a Gnomish Shrink Ray need?", "Gnomish Shrink Ray", true},
	})
}

func TestOfflineBenchmarkEngineeringDevicesB(t *testing.T) {
	sgRun(t, "engineering-devices-b", "Offline engineering devices: the recipe, its Engineering skill and what it takes (b)", sgDevSrc, "Engineering", []sgCase{
		{"What do I need for Gnomish Cloaking Device?", "Gnomish Cloaking Device", false},
		{"How do I make a Goblin Jumper Cables?", "Goblin Jumper Cables", false},
		{"What do I need for a Mithril Frag Bomb?", "Mithril Frag Bomb", false},
		{"At what skill can I make Gnomish Universal Remote?", "Gnomish Universal Remote", false},
	})
}

func TestOfflineBenchmarkEngineeringDevicesC(t *testing.T) {
	sgRun(t, "engineering-devices-c", "Offline engineering devices: the recipe, its Engineering skill and what it takes (c)", sgDevSrc, "Engineering", []sgCase{
		{"What do I need to make an Obsidian Bomb?", "Obsidian Bomb", true},
		{"What does SAF-T Teleport need?", "SAF-T Teleport", true},
	})
}

func TestOfflineBenchmarkEngineeringGogglesA(t *testing.T) {
	sgRun(t, "engineering-goggles-a", "Offline engineering goggles: the recipe, its Engineering skill and what it takes (a)", sgDevSrc, "Engineering", []sgCase{
		{"What do I need for Master Engineer's Goggles?", "Master Engineer's Goggles", false},
		{"What skill do I need to make Catseye Ultra Goggles?", "Catseye Ultra Goggles", false},
		{"How do I make Bloodvine Goggles?", "Bloodvine Goggles", false},
	})
}

func TestOfflineBenchmarkEngineeringGogglesB(t *testing.T) {
	sgRun(t, "engineering-goggles-b", "Offline engineering goggles: the recipe, its Engineering skill and what it takes (b)", sgDevSrc, "Engineering", []sgCase{
		{"What does Spellpower Goggles Xtreme need?", "Spellpower Goggles Xtreme", false},
		{"At what skill can I make Flying Tiger Goggles?", "Flying Tiger Goggles", true},
	})
}

func TestOfflineBenchmarkEngineeringLists(t *testing.T) {
	sgListRun(t, "engineering-goggles-list", "Offline engineering goggles: which goggles an engineer makes and at what skill", sgDevSrc, "Engineering", "Engineering goggles and helmets", regexp.MustCompile(`(?i)goggles|helmet|\bhelm\b`), []string{
		"What goggles can an engineer make?",
		"Which engineering goggles are there and at what skill?",
	}, true)
	sgListRun(t, "engineering-bombs-list", "Offline engineering bombs: which bombs an engineer makes and at what skill", sgDevSrc, "Engineering", "Engineering bombs", regexp.MustCompile(`(?i)bomb`), []string{
		"Which bombs can an engineer make?",
		"List the engineering bombs and their skill",
	}, true)
}

// TestOfflineBenchmarkEngineeringUse: the skill an engineering device or goggles needs to be worn or used is no column the dataset holds (items has the character level only).
func TestOfflineBenchmarkEngineeringUse(t *testing.T) {
	sgGap(t, "engineering-use", "Offline engineering devices: what is needed to use or wear one, which the data does not hold", sgUseSrc, "Engineering devices and goggles:", []sgGapCase{
		{"Do I need engineering to use Goblin Mining Helmet?", true},
		{"What engineering skill do I need to wear Bloodvine Goggles?", true},
		{"Can a non-engineer use a Gnomish Shrink Ray?", true},
		{"What does an engineer need to use the Gnomish Cloaking Device?", true},
	}, "the item row has no skill to use it; the recipe's skill is the skill to make it")
}

type sgGapCase struct {
	q      string
	before bool
}

// sgGap checks that each question gets the named limit line, which tells the answer to say the data holds nothing, and that a guide page may be read.
func sgGap(t *testing.T, area, title, src, head string, cases []sgGapCase, ref string) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		f := ask.LimitFacts(tc.q)
		bad := ""
		switch {
		case !vtSays(f, head):
			bad = "no line saying the data holds nothing, so one may be made up from memory"
		case !ask.GuideLookup(tc.q):
			bad = "no guide page may be read for what the data does not hold"
		default:
			bad = "(data) the dataset holds none: the advisor says so and names none"
		}
		out = append(out, prRow(tc.q, pcCut(dpLine(f, head), 100), ref+"; a guide page may be read", src, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkEngineeringSpecialization(t *testing.T) {
	sgGap(t, "engineering-spec", "Offline engineering and blacksmithing specializations, which the data does not hold", sgSpecSrc, "Profession specializations:", []sgGapCase{
		{"Which engineering specialization should I pick, Gnomish or Goblin?", false},
		{"What does Gnomish Engineering give an engineer?", false},
		{"Which blacksmith specialization makes swords?", false},
		{"What does Master Swordsmith need?", false},
		{"How do I become a Weaponsmith?", false},
		{"What are the Armorsmith and Weaponsmith skill requirements?", false},
	}, "the data holds no specialization, branch or trainer row")
}

// TestOfflineBenchmarkSpecializationNotOverMatched: an engineering item that is named Goblin or Gnomish is no question about the specialization.
func TestOfflineBenchmarkSpecializationNotOverMatched(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		q      string
		before bool
	}{
		{"What engineering skill do I need for Goblin Mining Helmet?", true},
		{"How many Mithril Bars does the Goblin Rocket Helmet take in engineering?", true},
		{"What engineering skill does a Gnomish Shrink Ray need?", true},
		{"At what engineering skill can I make the Gnomish Death Ray?", true},
	} {
		f := ask.LimitFacts(tc.q)
		bad := ""
		if strings.Contains(f, "Profession specializations:") {
			bad = "the specialization line was added to a question about an engineering item that is named Goblin or Gnomish"
		}
		out = append(out, prRow(tc.q, pcCut(firstLine(f), 80), "a Gnomish or Goblin device is an item, not a specialization", sgSpecSrc, tc.before, bad))
	}
	finish(t, "specialization-scope", "Offline specializations: an item named Goblin or Gnomish gets no specialization line", out)
}

// ---- blacksmithing weapons ----

func TestOfflineBenchmarkBlacksmithWeaponsA(t *testing.T) {
	sgRun(t, "blacksmith-weapons-a", "Offline blacksmithing weapons: the recipe, its Blacksmithing skill and what it takes (a)", sgWeapSrc, "Blacksmithing", []sgCase{
		{"What do I need for Arcanite Reaper?", "Arcanite Reaper", false},
		{"At what skill can I make Thorium Greatsword?", "Thorium Greatsword", true},
		{"What blacksmithing skill do I need for Ebon Hand?", "Ebon Hand", false},
		{"What skill is needed for Dark Iron Pulverizer?", "Dark Iron Pulverizer", false},
	})
}

func TestOfflineBenchmarkBlacksmithWeaponsB(t *testing.T) {
	sgRun(t, "blacksmith-weapons-b", "Offline blacksmithing weapons: the recipe, its Blacksmithing skill and what it takes (b)", sgWeapSrc, "Blacksmithing", []sgCase{
		{"What does a Bronze Warhammer need?", "Bronze Warhammer", true},
		{"What do I need to make a Heavy Mithril Axe?", "Heavy Mithril Axe", true},
		{"At what skill can I make a Dazzling Mithril Rapier?", "Dazzling Mithril Rapier", false},
		{"What do I need for a Runed Mithril Hammer?", "Runed Mithril Hammer", false},
	})
}

// ---- rogue poisons ----

func TestOfflineBenchmarkPoisonRecipesA(t *testing.T) {
	sgRun(t, "poison-recipes-a", "Offline rogue poisons: the poison, its Poisons skill and what it takes (a)", sgPoisonSrc, "Poisons", []sgCase{
		{"What skill is Instant Poison VI?", "Instant Poison VI", false},
		{"What do I need for Deadly Poison V?", "Deadly Poison V", true},
		{"At what poison skill can I learn Wound Poison II?", "Wound Poison II", false},
		{"What does Mind-numbing Poison III need?", "Mind-numbing Poison III", false},
	})
}

func TestOfflineBenchmarkPoisonRecipesB(t *testing.T) {
	sgRun(t, "poison-recipes-b", "Offline rogue poisons: the poison, its Poisons skill and what it takes (b)", sgPoisonSrc, "Poisons", []sgCase{
		{"What does Crippling Poison II need?", "Crippling Poison II", false},
		{"What does Crippling Poison need?", "Crippling Poison", false},
		{"What do I need to make Deadly Poison IV?", "Deadly Poison IV", false},
	})
}

func TestOfflineBenchmarkPoisonRanks(t *testing.T) {
	sgListRun(t, "poison-ranks", "Offline rogue poisons: every rank of a poison and its Poisons skill", sgPoisonSrc, "Poisons", "Deadly Poison ranks", regexp.MustCompile(`^Deadly Poison`), []string{
		"What ranks of Deadly Poison are there?",
		"At what skill do I learn each rank of Deadly Poison?",
	}, true)
	sgListRun(t, "poison-list", "Offline rogue poisons: which poisons a rogue makes and at what skill", sgPoisonSrc, "Poisons", "Poisons (every rank)", regexp.MustCompile(`.`), []string{
		"What poisons can a rogue make?",
		"List the rogue poisons and their skill",
	}, true)
}

func TestOfflineBenchmarkPoisonGaps(t *testing.T) {
	sgGap(t, "poison-gaps", "Offline rogue poisons: the level, effect and best poison, which the data does not hold", sgPoisonSrc, "Rogue poisons:", []sgGapCase{
		{"At what level does a rogue learn Poisons?", false},
		{"How much damage does Instant Poison VI do?", false},
		{"How do I get Poisons as a rogue?", true},
		{"What is the best poison for a rogue?", false},
		{"How long does Deadly Poison V last on a weapon?", false},
	}, "the Poisons recipe rows only: no rogue level, spell or effect")
}

// ---- lockpicking ----

func TestOfflineBenchmarkLockpicking(t *testing.T) {
	sgGap(t, "lockpicking", "Offline lockpicking: the skill a lockbox needs and the level Pick Lock is learned, which the data does not hold", sgLockSrc, "Lockpicking:", []sgGapCase{
		{"What lockpicking skill does a Sturdy Lockbox need?", false},
		{"At what rogue level do I learn Pick Lock?", false},
		{"What skill do I need to open a Heavy Junkbox?", false},
		{"How do I level lockpicking?", false},
		{"How do I open a locked chest as a rogue?", false},
		{"What does a Strong Iron Lockbox hold?", false},
		{"What lockpicking skill opens a Battered Junkbox?", false},
	}, "the data has no lock table, lockpicking skill, Pick Lock row or lockbox contents")
}

func TestOfflineBenchmarkLockpickingNotOverMatched(t *testing.T) {
	vtScopeBatch(t, "lockpicking-scope", "Offline lockpicking: a smelting, engineering or poison question gets no lockpicking line", sgLockSrc, "Lockpicking:", []string{
		"What mining skill do I need to smelt Mithril?",
		"What do I need for Gnomish Cloaking Device?",
		"What does Deadly Poison V need?",
		"What do I need for Arcanite Reaper?",
	}, "not a lockpicking question")
}

// TestOfflineBenchmarkPoisonNotOverMatched: a smelting or weapon question gets no poison line, and a bandage's anti-venom is the First Aid line's.
func TestOfflineBenchmarkPoisonNotOverMatched(t *testing.T) {
	vtScopeBatch(t, "poison-scope", "Offline rogue poisons: a smelting, device, weapon or anti-venom question gets no poison line", sgPoisonSrc, "Rogue poisons:", []string{
		"What mining skill do I need to smelt Mithril?",
		"What do I need for Gnomish Cloaking Device?",
		"What do I need for Arcanite Reaper?",
		"What does Anti-Venom cure?",
	}, "not a rogue poison question")
}
