package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline leveling-zone, zone-order, corpse-run and resurrection benchmark: what the advisor puts in front of the model when a player asks which zone suits a level, in what
// order a side takes the zones, what happens after a death (the corpse run, graveyards, spirit healers, resurrection sickness, durability and the resurrection spells) and what a
// repair costs, beside the dataset's tables and the WoW Forever leveling guides, with no network. The dataset holds no zone level range (ui_maps has no level column), no leveling
// route or zone order, and no graveyard, spirit healer, resurrection sickness or durability-loss row, so a question about one must carry the line that says so, name no figure, and
// let the model read a guide when the player allows it; a question about anything else must not carry it. The guides were not read for this benchmark (no browser): the
// reference for a route or a death rule is "the dataset holds none, a guide does". A row marked "before" gave the model nothing, or the wrong line, before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	zdZoneSrc  = "dataset ui_maps (no level column), quests_observed (level, side, category), npcs (level, zone): no zone level range; the WoW Forever leveling guides give the brackets"
	zdOrderSrc = "dataset: no leveling route, zone order or zone list for a side (docs/schema.md lists none); the WoW Forever leveling guides (Icy Veins, Wowhead) give the route of each side"
	zdDeathSrc = "dataset: no graveyard, spirit healer, resurrection sickness or durability-loss row (docs/schema.md lists none); game rules and guides: Warcraft Wiki (Death, Spirit healer, Resurrection sickness)"
	zdFeeSrc   = "dataset: no repair cost or rate (items has a sell price and a vendor row only); game rule: a repair costs by item level and a vendor's reputation discount (Warcraft Wiki, Repair)"
	zdNoneSrc  = "not a zone-route or death question: the line must not appear"

	zdZoneMark  = "Zone levels:"
	zdOrderMark = "Leveling route:"
	zdDeathMark = "Death and resurrection:"
	zdFeeMark   = "Gold and fees:"
)

// zdCase is one question: the marks its facts must carry and must not, whether the model may read a guide for it, and whether it gave the wrong line before the fix.
type zdCase struct {
	q      string
	want   []string
	not    []string
	guide  bool // a guide lookup is offered
	before bool
}

// zdRun checks every case: the marks of the limit facts, no digit in a line that says the data holds none, and the guide lookup.
func zdRun(t *testing.T, area, title, ref, src string, cases []zdCase) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := ask.LimitFacts(c.q)
		bad := ""
		for _, w := range c.want {
			line := zdLine(facts, w)
			switch {
			case line == "":
				bad = "no " + strings.TrimSuffix(w, ":") + " line"
			case !strings.Contains(line, "Say so"):
				bad = "the " + strings.TrimSuffix(w, ":") + " line does not tell the model to say the data holds none"
			case w != zdFeeMark && trDigit.MatchString(line):
				bad = "the " + strings.TrimSuffix(w, ":") + " line states a figure"
			}
			if bad != "" {
				break
			}
		}
		for _, n := range c.not {
			if bad == "" && zdLine(facts, n) != "" {
				bad = "wrongly has the " + strings.TrimSuffix(n, ":") + " line"
			}
		}
		if bad == "" && c.guide && !ask.GuideLookup(c.q) {
			bad = "no guide lookup is offered"
		}
		got := "no zone-route or death line"
		if len(c.want) > 0 {
			got = strings.Join(zdGot(facts, c.want), " | ")
		} else if l := zdAny(facts); l != "" {
			got = l
		}
		row := prRow(c.q, got, ref, src, c.before, bad)
		if len(c.want) > 0 && c.guide {
			row.reference += "; a guide lookup is offered"
		}
		out = append(out, row)
	}
	finish(t, area, title, out)
}

// zdLine is the line of the facts that starts with the mark, or "".
func zdLine(facts, mark string) string {
	for _, l := range strings.Split(facts, "\n") {
		if strings.HasPrefix(l, mark) {
			return l
		}
	}
	return ""
}

// zdGot is the first words of each marked line the facts carry.
func zdGot(facts string, marks []string) []string {
	var got []string
	for _, m := range marks {
		l := zdLine(facts, m)
		if len(l) > 90 {
			l = l[:90] + "…"
		}
		if l != "" {
			got = append(got, l)
		}
	}
	return got
}

// zdAny is the first words of the first zone-route, death or fee line of the facts, "" when there is none.
func zdAny(facts string) string {
	for _, m := range []string{zdZoneMark, zdOrderMark, zdDeathMark, zdFeeMark} {
		if l := zdLine(facts, m); l != "" {
			if len(l) > 90 {
				l = l[:90] + "…"
			}
			return l
		}
	}
	return ""
}

// TestOfflineBenchmarkZoneRouteLevelFit: which zone suits a level, what a zone's level is and whether to stay or move on carry the line that the dataset holds no zone level range.
func TestOfflineBenchmarkZoneRouteLevelFit(t *testing.T) {
	zdRun(t, "zoneroute-level-fit", "Offline leveling zones: which zone suits a level", "no zone level range in the dataset: say so, name no bracket", zdZoneSrc, []zdCase{
		{q: "which zone should a level 12 Horde character quest in?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "what zone should an Alliance level 22 character go to?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "is Un'Goro Crater good for level 48?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "should I level in Un'Goro Crater at 48?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "should I stay in Duskwood at 28 or move on?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "should I quest in Ashenvale at 24 as Horde?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "what level is Stranglethorn Vale for?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "what is the level range of Westfall?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "where do I go next at level 30, Alliance?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "what zone is good for level 40?", want: []string{zdZoneMark}, guide: true, before: true},
		{q: "where should I quest at 55 as Horde?", want: []string{zdZoneMark}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkZoneRouteOrder: the order of the zones and a leveling route for a side carry the line that the dataset holds none.
func TestOfflineBenchmarkZoneRouteOrder(t *testing.T) {
	zdRun(t, "zoneroute-order", "Offline leveling zones: zone order and leveling route by side", "no zone order or route in the dataset: say so, name no zone order", zdOrderSrc, []zdCase{
		{q: "what is the zone order for Alliance leveling?", want: []string{zdOrderMark}, not: []string{zdZoneMark}, guide: true, before: true},
		{q: "what zone order should Horde level in from 1 to 60?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "what is the best leveling route for a new Alliance character?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "which zones should I quest in as Horde?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "what is the leveling route from 20 to 30 for Horde?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "what is the fastest way to level from 1 to 60 as a Horde?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "how should I level up from 1 to 60?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "after the Barrens where should I go at level 25 as Horde?", want: []string{zdZoneMark, zdOrderMark}, guide: true, before: true},
		{q: "where do I go after Elwynn Forest?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "which zone comes after Redridge Mountains for Alliance?", want: []string{zdOrderMark}, guide: true, before: true},
		{q: "what is the questing progression for Horde in the eastern kingdoms?", want: []string{zdOrderMark}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkZoneRouteNotOrder: a profession, travel, quest-order or item question that says "level", "route" or "order" is no leveling-route question.
func TestOfflineBenchmarkZoneRouteNotOrder(t *testing.T) {
	zdRun(t, "zoneroute-not-order", "Offline leveling zones: questions that are no zone-order question", "not a leveling-route question: no zone line", zdNoneSrc, []zdCase{
		{q: "what is the fastest way to level mining from 1 to 300?", not: []string{zdOrderMark, zdZoneMark}},
		{q: "what is the best route to Ironforge from Stormwind?", not: []string{zdOrderMark, zdZoneMark}},
		{q: "what order should I do the Defias quests in?", not: []string{zdOrderMark, zdZoneMark}},
		{q: "what is the leveling order for alchemy recipes?", not: []string{zdOrderMark, zdZoneMark}},
		{q: "what is the best leveling gear for a level 20 rogue?", not: []string{zdOrderMark, zdZoneMark}},
	})
}

// TestOfflineBenchmarkDeathAsks: dying, the corpse run, graveyards, spirit healers, resurrection sickness, durability and the resurrection spells carry the line that the dataset holds none.
func TestOfflineBenchmarkDeathAsks(t *testing.T) {
	zdRun(t, "death-asks", "Offline death: corpse run, graveyard, spirit healer, resurrection sickness", "no death, graveyard, spirit healer or resurrection row: say so, name no figure", zdDeathSrc, []zdCase{
		{q: "how do I do a corpse run?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "what happens when I die?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "where do I go when I die and my corpse is far away?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "how do I find my corpse?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "where is the nearest graveyard to Goldshire?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "what does a spirit healer do?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "how much durability do I lose when I res at a spirit healer?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "how long does resurrection sickness last?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "does resurrection sickness apply under level 10?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "can I resurrect at the spirit healer in a dungeon?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "can a priest resurrect me in combat?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "can I resurrect where I died?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "how far from my corpse do I have to be to resurrect?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "does a ghost run faster?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "does dying cost durability?", want: []string{zdDeathMark}, guide: true, before: true},
		{q: "how long do I have to release my spirit?", want: []string{zdDeathMark}, not: []string{"Content phases"}, guide: true, before: true},
		{q: "I died and released, how do I get my body back", want: []string{zdDeathMark}, not: []string{"Content phases"}, guide: true, before: true},
	})
}

// TestOfflineBenchmarkDeathNotAsked: a resurrection spell's trainer, the Ghost Wolf form, and a release of content are no death question.
func TestOfflineBenchmarkDeathNotAsked(t *testing.T) {
	zdRun(t, "death-not-asked", "Offline death: questions that are no death question", "not a death question: no death line", zdNoneSrc, []zdCase{
		{q: "what level does a priest learn Resurrection?", not: []string{zdDeathMark}},
		{q: "where do I train the paladin spell Redemption?", not: []string{zdDeathMark}},
		{q: "how fast is the shaman Ghost Wolf form?", not: []string{zdDeathMark}},
		{q: "where do I learn Ghost Wolf?", not: []string{zdDeathMark}},
		{q: "when is the Ahn'Qiraj release?", want: []string{"Content phases"}, not: []string{zdDeathMark}},
		{q: "how do I make a Linen Bandage?", not: []string{zdDeathMark, zdOrderMark, zdZoneMark}},
	})
}

// TestOfflineBenchmarkDeathRepairFee: what a repair costs is the gold-and-fees line, with the death line beside it when the question is about dying.
func TestOfflineBenchmarkDeathRepairFee(t *testing.T) {
	zdRun(t, "death-repair-fee", "Offline death: what a repair costs", "no repair cost or rate in the dataset: say so, name no figure", zdFeeSrc, []zdCase{
		{q: "how much is repair cost at level 30?", want: []string{zdFeeMark}, not: []string{zdDeathMark}},
		{q: "how much does it cost to repair my gear after dying?", want: []string{zdFeeMark, zdDeathMark}, guide: true, before: true},
		{q: "how much does the spirit healer cost to res?", want: []string{zdDeathMark}, guide: true, before: true},
	})
}
