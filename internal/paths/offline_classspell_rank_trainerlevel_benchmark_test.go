package paths_test

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/levelup"
)

// The offline class-ability, spell-rank and class-trainer-level benchmark: what the advisor puts in front of the model when a player asks at what level a class learns an ability,
// what level a rank of a spell is learned at, how many ranks a spell has, which levels a class trainer teaches something new, or what level a class trainer is, beside the dataset's
// class_spells rows (name, rank, level) and the Classic class trainer lists, with no network. It reads testdata/usability_snapshot. A question is put by a level 30 mage (the
// capture the other benchmarks use), so a question about another class's spell must carry that class's levels, not the mage's list. The dataset holds no class trainer NPC, level or
// training cost, so a question about one must say so. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	csrSrc     = "dataset class_spells (name, rank, level); Wowhead Classic class trainer lists"
	csrLevels  = "dataset class_spells (level of every trainable ability and rank of the class)"
	csrNPCSrc  = "dataset trainers (profession trainers only); no class trainer NPC, level or cost row"
	csrScopeSr = "not a question about when a class learns an ability"
)

// csrFacts is what the advisor gives the model for a question asked by the level 30 mage: the spell facts for the question, and the class facts of a class question.
func csrFacts(q string) string {
	ds := usabStore()
	c := usabChar("MAGE", 30, "Alliance")
	out := ask.SpellFacts(c, ds, q)
	if cl := ask.Classify(q, ds, &c); cl.Topic == ask.TopicClass {
		out += "\n" + ask.ClassFacts(c, ds, cl.Subject)
	}
	return out
}

// csrParsed is the levels a facts text gives for a spell of a class: by rank, and the first rank's.
type csrParsed struct {
	ranks map[int]int
	first int
}

var (
	csrOldLine = regexp.MustCompile(`Spells a (\w+) of level \d+ has learned[^:]*: (.*)`)
	csrOldItem = regexp.MustCompile(`^(.+) \((\d+)\)$`)
	csrNewLine = regexp.MustCompile(`(?m)^- (.+) \((\w+)\): (.+)$`)
	csrRankLv  = regexp.MustCompile(`Rank (\d+) level (\d+)`)
	csrOnlyLv  = regexp.MustCompile(`^level (\d+)`)
)

// csrParse reads every spell level out of a facts text, in the class pack's own words ("Frostbolt (4)") and in the spell facts' ("- Frostbolt (mage): Rank 1 level 4; ...").
func csrParse(facts string) map[string]*csrParsed {
	out := map[string]*csrParsed{}
	put := func(class, name string, rank, level int) {
		k := strings.ToLower(class + "|" + name)
		p := out[k]
		if p == nil {
			p = &csrParsed{ranks: map[int]int{}}
			out[k] = p
		}
		if rank > 0 {
			p.ranks[rank] = level
		}
		if p.first == 0 || rank <= 1 {
			p.first = level
		}
	}
	for _, m := range csrOldLine.FindAllStringSubmatch(facts, -1) {
		for _, it := range strings.Split(m[2], ", ") {
			if im := csrOldItem.FindStringSubmatch(strings.TrimSpace(it)); im != nil {
				lv, _ := strconv.Atoi(im[2])
				put(m[1], im[1], 0, lv)
			}
		}
	}
	for _, m := range csrNewLine.FindAllStringSubmatch(facts, -1) {
		for _, seg := range strings.Split(m[3], "; ") {
			if rm := csrRankLv.FindStringSubmatch(seg); rm != nil {
				r, _ := strconv.Atoi(rm[1])
				lv, _ := strconv.Atoi(rm[2])
				put(m[2], m[1], r, lv)
			} else if lm := csrOnlyLv.FindStringSubmatch(seg); lm != nil {
				lv, _ := strconv.Atoi(lm[1])
				put(m[2], m[1], 0, lv)
			}
		}
	}
	return out
}

// csrRef is the dataset's level of each rank of a class's spell: the lowest level of a rank, ranks only (a rank-less row of a ranked spell is a rune or a variant). A spell with no
// rank at all is rank 0.
func csrRef(t *testing.T, class, name string) map[int]int {
	t.Helper()
	ranked, plain := map[int]int{}, map[int]int{}
	for _, r := range classRows(t, classID(strings.ToUpper(class)), 1, 60) {
		if text(r["name"]) != name {
			continue
		}
		into, rk := plain, 0
		if n := int(num(r["rank"])); n > 0 {
			into, rk = ranked, n
		}
		if lv := int(num(r["level"])); into[rk] == 0 || lv < into[rk] {
			into[rk] = lv
		}
	}
	if len(ranked) > 0 {
		return ranked
	}
	return plain
}

func csrSortedRanks(m map[int]int) []int {
	var rs []int
	for r := range m {
		rs = append(rs, r)
	}
	sort.Ints(rs)
	return rs
}

type csrCase struct {
	q, class, name, kind string
	rank                 int
}

// csrRun puts each question and checks the facts for its kind.
func csrRun(t *testing.T, area, title string, cases []csrCase) {
	var out []benchRow
	for _, c := range cases {
		facts := csrFacts(c.q)
		got := csrParse(facts)[strings.ToLower(c.class+"|"+c.name)]
		var advisor, ref, bad string
		ok := false
		switch c.kind {
		case "level", "top", "count", "ranks":
			want := csrRef(t, c.class, c.name)
			rs := csrSortedRanks(want)
			if len(rs) == 0 {
				t.Fatalf("%s %s: not in the snapshot", c.class, c.name)
			}
			switch {
			case c.kind == "level" && c.rank == 0:
				ref = fmt.Sprintf("%s %s: first rank at level %d", c.class, c.name, want[rs[0]])
				if got != nil {
					advisor = fmt.Sprintf("level %d", got.first)
					ok = got.first == want[rs[0]]
				}
			case c.kind == "level" || c.kind == "top":
				r := c.rank
				if c.kind == "top" {
					r = rs[len(rs)-1]
				}
				ref = fmt.Sprintf("%s %s rank %d: level %d", c.class, c.name, r, want[r])
				if got != nil && got.ranks[r] != 0 {
					advisor = fmt.Sprintf("rank %d at level %d", r, got.ranks[r])
					ok = got.ranks[r] == want[r]
				}
			case c.kind == "count":
				ref = fmt.Sprintf("%s %s: %d ranks, highest rank %d at level %d", c.class, c.name, len(rs), rs[len(rs)-1], want[rs[len(rs)-1]])
				if got != nil {
					advisor = fmt.Sprintf("%d ranks listed", len(got.ranks))
					ok = len(got.ranks) == len(rs)
				}
			default:
				var parts []string
				for _, r := range rs {
					parts = append(parts, fmt.Sprintf("%d@%d", r, want[r]))
				}
				ref = fmt.Sprintf("%s %s ranks: %s", c.class, c.name, strings.Join(parts, " "))
				if got != nil {
					ok = len(got.ranks) == len(rs)
					for _, r := range rs {
						ok = ok && got.ranks[r] == want[r]
					}
					advisor = fmt.Sprintf("%d of %d ranks with their levels", len(got.ranks), len(rs))
				}
			}
			bad = "no level for it in the facts, or another level"
		case "none":
			ref = fmt.Sprintf("class_spells has no %s row for a %s", c.name, c.class)
			advisor = firstLineMatching(facts, "no class_spells row")
			ok = got == nil && strings.Contains(strings.ToLower(facts), "no class_spells row for a "+c.class)
			bad = "the facts carry no statement that the class has no such spell"
		case "levels":
			seen := map[int]bool{}
			for _, r := range classRows(t, classID(strings.ToUpper(c.class)), 1, 60) {
				seen[int(num(r["level"]))] = true
			}
			ref = fmt.Sprintf("class_spells: %d distinct levels of %s abilities and ranks", len(seen), c.class)
			line := firstLineMatching(facts, "Levels a "+c.class+" learns")
			advisor = line
			ok = line != "" && csrLevelsOK(t, line, c.class)
			bad = "no list of the levels a trainer teaches, or one that is not the dataset's"
		case "npc":
			ref = "no class trainer NPC, level or position in the dataset"
			advisor = firstLineMatching(facts, "no class trainer NPC")
			ok = strings.Contains(facts, "holds no class trainer NPC") && strings.Contains(facts, "Say so")
			bad = "no statement that the data holds no class trainer NPC or level"
		case "scope":
			ref = "no spell level line for it"
			advisor = fmt.Sprintf("spell facts: %v", strings.Contains(facts, "Class spell levels"))
			ok = !strings.Contains(facts, "Class spell levels")
			bad = "a spell level line was added to a question about something else"
		}
		out = append(out, benchRow{fmt.Sprintf("%q", c.q), advisor, ref, csrSrc, resultIf(ok, bad)})
	}
	finish(t, area, title, out)
}

// csrLevelsOK: the list in the line is the dataset's distinct levels of the class, all trainable rows (a hidden talent effect is no trainer lesson, a rune no level 1 lesson).
func csrLevelsOK(t *testing.T, line, class string) bool {
	_, list, _ := strings.Cut(line, ": ")
	list, _, _ = strings.Cut(list, ".")
	var got []int
	for _, s := range strings.Split(list, ", ") {
		if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
			got = append(got, n)
		}
	}
	want := levelup.TrainerLevels(usabStore(), class)
	if len(got) == 0 || len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return len(want) >= 20 // every class teaches at 20 or more different levels by 60 in the dataset
}

func TestOfflineBenchmarkClassSpellRankOwnClass(t *testing.T) {
	csrRun(t, "advice-spell-rank-own-class", "Offline class abilities: the mage's own spells, the level of a rank in a player's words", []csrCase{
		{"At what level does a mage learn Frostbolt Rank 3?", "mage", "Frostbolt", "level", 3},
		{"When do I learn Fireball rank 4?", "mage", "Fireball", "level", 4},
		{"What level is Frostbolt rank 2?", "mage", "Frostbolt", "level", 2},
		{"At what level can I train Fireball Rank 6?", "mage", "Fireball", "level", 6},
		{"What level do I get Arcane Missiles rank 3?", "mage", "Arcane Missiles", "level", 3},
		{"What level does a mage learn Evocation?", "mage", "Evocation", "level", 0},
		{"When do mages get Blink?", "mage", "Blink", "level", 0},
		{"At what level do I learn Frost Nova rank 2?", "mage", "Frost Nova", "level", 2},
	})
}

func TestOfflineBenchmarkClassSpellRankOtherClass(t *testing.T) {
	csrRun(t, "advice-spell-rank-other-class", "Offline class abilities: another class's spells asked by a mage", []csrCase{
		{"What level do warlocks get Corruption?", "warlock", "Corruption", "level", 0},
		{"At what level does a warlock learn Corruption Rank 3?", "warlock", "Corruption", "level", 3},
		{"When does a priest get Renew rank 5?", "priest", "Renew", "level", 5},
		{"What level does a warrior learn Charge?", "warrior", "Charge", "level", 0},
		{"What level is Charge rank 3 for a warrior?", "warrior", "Charge", "level", 3},
		{"When does a rogue get Sinister Strike rank 4?", "rogue", "Sinister Strike", "level", 4},
		{"What level do hunters learn Arcane Shot rank 2?", "hunter", "Arcane Shot", "level", 2},
		{"At what level does a druid learn Rejuvenation Rank 3?", "druid", "Rejuvenation", "level", 3},
	})
}

func TestOfflineBenchmarkClassSpellRankMoreClasses(t *testing.T) {
	csrRun(t, "advice-spell-rank-more-classes", "Offline class abilities: shaman, paladin, rogue, hunter and warlock spells", []csrCase{
		{"What level does a shaman get Healing Wave rank 5?", "shaman", "Healing Wave", "level", 5},
		{"At what level does a paladin learn Hammer of Justice?", "paladin", "Hammer of Justice", "level", 0},
		{"What level do paladins get Hammer of Justice rank 2?", "paladin", "Hammer of Justice", "level", 2},
		{"At what level does a rogue learn Stealth rank 2?", "rogue", "Stealth", "level", 2},
		{"What level does a warlock learn Fear?", "warlock", "Fear", "level", 0},
		{"At what level does a hunter get Aspect of the Hawk rank 3?", "hunter", "Aspect of the Hawk", "level", 3},
		{"When does a priest learn Flash Heal?", "priest", "Flash Heal", "level", 0},
		{"What level does a warrior learn Slam?", "warrior", "Slam", "level", 0},
	})
}

func TestOfflineBenchmarkClassSpellRankRanks(t *testing.T) {
	csrRun(t, "advice-spell-rank-ranks", "Offline class abilities: how many ranks, the highest rank and every rank's level", []csrCase{
		{"What level do I get the highest rank of Frostbolt?", "mage", "Frostbolt", "top", 0},
		{"What is the max rank of Renew and at what level is it?", "priest", "Renew", "top", 0},
		{"How many ranks does Corruption have?", "warlock", "Corruption", "count", 0},
		{"How many ranks of Fireball are there?", "mage", "Fireball", "count", 0},
		{"At what levels do I get new ranks of Frostbolt?", "mage", "Frostbolt", "ranks", 0},
		{"At what levels does a priest learn new ranks of Renew?", "priest", "Renew", "ranks", 0},
		{"List the ranks of Heroic Strike for a warrior and their levels", "warrior", "Heroic Strike", "ranks", 0},
		{"When does a rogue get each rank of Eviscerate?", "rogue", "Eviscerate", "ranks", 0},
	})
}

func TestOfflineBenchmarkClassSpellRankNoRow(t *testing.T) {
	csrRun(t, "advice-spell-rank-no-row", "Offline class abilities: a spell the asked class has no row for", []csrCase{
		{"Can a warrior learn Fireball?", "warrior", "Fireball", "none", 0},
		{"What level does a priest get Frostbolt?", "priest", "Frostbolt", "none", 0},
		{"At what level does a rogue learn Corruption?", "rogue", "Corruption", "none", 0},
		{"When does a hunter learn Evocation?", "hunter", "Evocation", "none", 0},
	})
}

func TestOfflineBenchmarkClassTrainerLevels(t *testing.T) {
	csrRun(t, "advice-class-trainer-levels", "Offline class trainer: the levels a trainer teaches at, and the trainer's own level", []csrCase{
		{"At what levels does a rogue learn new abilities?", "rogue", "", "levels", 0},
		{"Which levels does a warrior visit the class trainer for new spells?", "warrior", "", "levels", 0},
		{"What levels does a druid get new spells from the trainer?", "druid", "", "levels", 0},
		{"What level is the mage trainer in Stormwind?", "mage", "", "npc", 0},
		{"What level is the warlock class trainer in Orgrimmar?", "warlock", "", "npc", 0},
		{"How high a level is a class trainer?", "", "", "npc", 0},
	})
}

func TestOfflineBenchmarkClassSpellRankScope(t *testing.T) {
	csrRun(t, "advice-spell-rank-scope", "Offline class abilities: questions that are not about when a class learns an ability get no such line", []csrCase{
		{"What is the best Frostbolt rotation for leveling?", "", "", "scope", 0},
		{"How do I level my mining?", "", "", "scope", 0},
		{"What level is the quest Rude Awakening?", "", "", "scope", 0},
		{"Where do I buy a Warlock Soulstone?", "", "", "scope", 0},
	})
}
