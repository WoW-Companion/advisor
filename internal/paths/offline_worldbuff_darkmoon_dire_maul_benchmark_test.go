package paths_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline world buff benchmark: what the advisor puts before the model when a player asks about Rallying Cry of the Dragonslayer, Spirit of Zandalar, Warchief's Blessing, Songflower Serenade, the Dire Maul tribute
// buffs (Fengus' Ferocity, Slip'kik's Savvy, Mol'dar's Moxie) and the Darkmoon Faire (Sayge's Dark Fortune, the cards and the prizes): how long each lasts, where it comes from, what it gives, whether it survives death, and
// what level or faction may have it, beside the dataset's rows and the game, with no network. The dataset holds no spell or aura row for a world buff: its class_spells has a warrior's rune ability Rallying Cry and a
// druid's Maul, which are no world buff, and its items hold the Darkmoon prizes as plain rows. So a case on a buff's effect, duration, source, level or faction checks that the advisor says the data holds none, answers from no class
// spell row and lets the model read a guide page. The game column is general game knowledge, qualitative only (the Forever world buff guides and the Warcraft Wiki pages for each buff; no browser was used). A difference the dataset's
// gap causes is a data finding, marked "(data)". A row marked "before" gave the model no line, a wrong class spell line or no guide lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	wbSrc      = "dataset class_spells (no world buff row: Rallying Cry is a warrior rune ability, Maul a druid attack), items (Darkmoon prizes), no spell, aura, NPC or object row for a buff; game: Warcraft Wiki World buffs and each buff's page, the Forever world buff guides"
	wbDeathSrc = "dataset: no buff, aura or death rule; game: Warcraft Wiki Buff and World buffs, the Forever world buff guides"
	wbItemSrc  = "dataset items (Darkmoon prizes: required level, binding, price); game: Warcraft Wiki Darkmoon Faire"
	wbQuietSrc = "no such question: the line must not be added"

	wbMark   = "World buffs:"
	wbNoData = "give no effect, duration, source, position, level, faction limit or death rule from memory"
	wbEffect = "Buff and debuff durations:"
	wbClass  = "Class spell levels (class_spells:"
)

var (
	wbOnce  sync.Once
	wbCache store.DataStore
)

// wbStore is the class spells of the usability snapshot and the items of the consumables snapshot (which holds the Darkmoon prizes).
func wbStore() store.DataStore {
	wbOnce.Do(func() {
		wbCache = store.New(ptxMix{store.DirSource(consDir), store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/world_snapshot")})
	})
	return wbCache
}

// wbFacts is every facts line the advisor adds for a question of this benchmark's kinds, for a level 60 character of the class, in the order the ask path adds them.
func wbFacts(q, class string) string {
	c := ieChar(60)
	if class != "" {
		c.Class = class
	}
	ds := wbStore()
	var parts []string
	for _, f := range []string{ask.ItemTooltipFacts(ds, q), ask.LimitFacts(q), ask.SpellFacts(c, ds, q), ask.EffectFacts(c, ds, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func wbRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, wbFacts, area, title, cases)
}

// wbCase is a world buff question whose answer the data cannot give: the world buff line, no class spell line, and a guide page that may be read.
func wbCase(q, game, dataGap string, before bool) egCase {
	return egCase{q: q, want: []string{wbMark, wbNoData}, not: []string{wbClass, "Faction leaders:"}, guide: 1, game: game, src: wbSrc, data: dataGap, before: before}
}

func TestOfflineBenchmarkWorldBuffDurations(t *testing.T) {
	d := func(q, game string) egCase {
		c := wbCase(q, game, "the dataset holds no duration for a world buff", true)
		c.want = append(c.want, wbEffect, "give no duration, stack count or limit from memory")
		return c
	}
	wbRun(t, "world-buff-durations", "Offline world buffs: how long each lasts", []egCase{
		d("How long does Rallying Cry of the Dragonslayer last?", "2 hours"),
		d("How long does Spirit of Zandalar last?", "2 hours"),
		d("How long does Warchief's Blessing last?", "1 hour; a world buff, no paladin blessing and no faction leader"),
		d("How long does Songflower Serenade last?", "1 hour"),
		d("How long does Fengus' Ferocity last?", "2 hours"),
		d("What is the duration of Mol'dar's Moxie?", "2 hours"),
		d("How long does Slip'kik's Savvy last?", "2 hours"),
		d("How long does Sayge's Dark Fortune last?", "2 hours"),
		d("How long do the Dire Maul buffs last?", "2 hours"),
	})
}

func TestOfflineBenchmarkWorldBuffSources(t *testing.T) {
	s := func(q, game string) egCase {
		return wbCase(q, game, "the dataset holds no source for a world buff", true)
	}
	wbRun(t, "world-buff-sources", "Offline world buffs: where each comes from", []egCase{
		s("How do I get Rallying Cry of the Dragonslayer?", "a turn-in of the head of Onyxia or Nefarian in a capital"),
		s("Where do I get Songflower Serenade?", "the songflower plants of Felwood"),
		s("Where do I find a Songflower in Felwood?", "the songflower plants of Felwood"),
		s("How do I get Spirit of Zandalar?", "the Heart of Hakkar turned in at Zul'Gurub's entrance"),
		s("How do I get Warchief's Blessing?", "Horde only, from a head turned in at Orgrimmar"),
		s("How do I get the Dire Maul buff?", "the Dire Maul instance, after its boss falls"),
		s("What is the Dire Maul tribute?", "the Dire Maul tribute run for the Gordok buffs"),
		s("Where do I get Mol'dar's Moxie?", "Dire Maul"),
		s("How do I get Slip'kik's Savvy?", "Dire Maul"),
		s("How do I get Fengus' Ferocity?", "Dire Maul"),
		s("How do I get Sayge's Dark Fortune?", "Sayge at the Darkmoon Faire"),
		s("Who do I hand in the Head of Onyxia to?", "a faction leader's officer in the capital"),
		s("Do I get the Dragonslayer buff for killing Nefarian?", "the head is turned in; the kill itself gives no buff"),
		s("Which Dire Maul boss gives the Mol'dar's Moxie buff?", "a Dire Maul boss"),
		s("How do I get the Zandalar buff?", "the Heart of Hakkar turned in at Zul'Gurub's entrance"),
	})
}

func TestOfflineBenchmarkWorldBuffEffects(t *testing.T) {
	e := func(q, game string, before bool) egCase {
		return wbCase(q, game, "the dataset holds no effect for a world buff", before)
	}
	wbRun(t, "world-buff-effects", "Offline world buffs: what each gives, how many a character may carry", []egCase{
		e("What does Songflower Serenade give?", "a crit and stat bonus", true),
		e("What does Spirit of Zandalar do?", "a stat and speed bonus", true),
		e("What does Warchief's Blessing give?", "a health, attack speed and mana regeneration bonus", true),
		e("What does Fengus' Ferocity do?", "an attack power bonus", true),
		e("What does the Rallying Cry of the Dragonslayer give?", "a crit and attack power bonus", true),
		e("What stats does Mol'dar's Moxie give?", "a crit-free stamina bonus", true),
		e("What world buffs are there?", "the buffs of the capitals, Felwood, Zul'Gurub, Dire Maul and the Faire", true),
		e("Which world buffs can I get?", "the buffs of the capitals, Felwood, Zul'Gurub, Dire Maul and the Faire", true),
		e("How many world buffs can I have at once?", "a character carries a fixed number of buffs", true),
	})
}

func TestOfflineBenchmarkWorldBuffDeathLevelFaction(t *testing.T) {
	g := func(q, game, gap string) egCase {
		c := wbCase(q, game, gap, true)
		c.src = wbDeathSrc
		return c
	}
	wbRun(t, "world-buff-death-level-faction", "Offline world buffs: whether they survive death, and the level and faction limits", []egCase{
		func() egCase {
			c := g("Do world buffs disappear when I die?", "a world buff is removed on death", "the dataset holds no death rule for a buff")
			c.not = append(c.not, "Death and resurrection:")
			return c
		}(),
		g("Does Songflower Serenade survive death?", "a world buff is removed on death", "the dataset holds no death rule for a buff"),
		g("Does Warchief's Blessing last through death?", "a world buff is removed on death", "the dataset holds no death rule for a buff"),
		g("Does Rallying Cry of the Dragonslayer persist after I die?", "a world buff is removed on death", "the dataset holds no death rule for a buff"),
		g("Can an Alliance player get Warchief's Blessing?", "Warchief's Blessing is for the Horde only", "the dataset holds no faction limit for a buff"),
		g("Can the Horde use Songflower Serenade?", "Songflower Serenade is for both factions", "the dataset holds no faction limit for a buff"),
		g("Can I get the Zandalar buff as Alliance?", "Spirit of Zandalar is for both factions", "the dataset holds no faction limit for a buff"),
		g("What level do I need for the Rallying Cry of the Dragonslayer?", "the buff's own tooltip", "the dataset holds no level for a buff"),
		g("What level do I need for Darkmoon Faire buffs?", "the buff's own tooltip", "the dataset holds no level for a buff"),
		g("Can a level 40 character get the Dire Maul buff?", "the buff's own tooltip", "the dataset holds no level for a buff"),
	})
}

func TestOfflineBenchmarkDarkmoonFaire(t *testing.T) {
	wbRun(t, "darkmoon-faire", "Offline Darkmoon Faire: the buff, the cards, the prizes and the event", []egCase{
		func() egCase {
			c := wbCase("What are Darkmoon Faire cards?", "a card is collected and turned in for a reward", "the dataset holds no Darkmoon card row", true)
			c.want = append(c.want, "Holiday and world events:")
			return c
		}(),
		func() egCase {
			c := wbCase("How do I get the Darkmoon Faire buff?", "Sayge at the Faire", "the dataset holds no Darkmoon Faire row", true)
			c.want = append(c.want, "Holiday and world events:")
			return c
		}(),
		{q: "When is the Darkmoon Faire?", want: []string{"Holiday and world events:"}, not: []string{wbMark}, guide: 1, game: "the event's dates move monthly: the event line, no world buff line", src: wbQuietSrc, data: "the dataset holds no event calendar"},
		{q: "Where is the Darkmoon Faire?", want: []string{"Holiday and world events:"}, not: []string{wbMark}, guide: 1, game: "the event's place moves monthly: the event line, no world buff line", src: wbQuietSrc, data: "the dataset holds no event calendar"},
		{q: "What level do I need for the [Greater Darkmoon Prize]?", want: []string{"Greater Darkmoon Prize", "requires level 45"}, not: []string{wbMark}, game: "a level 45 prize", src: wbItemSrc},
		{q: "What level do I need for the [Minor Darkmoon Prize]?", want: []string{"Minor Darkmoon Prize", "requires level 15"}, not: []string{wbMark}, game: "a level 15 prize", src: wbItemSrc},
	})
}

func TestOfflineBenchmarkWorldBuffLinesKept(t *testing.T) {
	wbRun(t, "world-buff-lines-kept", "Offline world buffs: the questions that keep their own line", []egCase{
		{q: "When does a warrior learn Rallying Cry?", class: "WARRIOR", want: []string{wbClass, "Rallying Cry (warrior)"}, not: []string{wbMark}, game: "Rallying Cry is a warrior rune ability, no world buff", src: wbQuietSrc},
		{q: "At what level do druids learn Maul?", class: "DRUID", want: []string{wbClass, "Maul (druid)"}, not: []string{wbMark}, game: "Maul is a druid attack, not the Dire Maul buff", src: wbQuietSrc},
		{q: "Who is the Warchief of the Horde?", want: []string{"Faction leaders:"}, not: []string{wbMark}, guide: 1, game: "a faction leader question: the leader line, no buff", src: wbQuietSrc, data: "the dataset holds no faction leader"},
		{q: "How long does Blessing of Kings last?", want: []string{"Stances, auras, blessings and shapeshift forms:"}, not: []string{wbMark}, guide: 1, game: "a paladin blessing: the blessing line's question", src: wbQuietSrc},
		{q: "What level is the Dire Maul dungeon?", want: nil, not: []string{wbMark}, game: "a dungeon's level range: the dungeon's line, no world buff", src: wbQuietSrc},
	})
}
