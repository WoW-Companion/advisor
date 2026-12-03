package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline death, resurrection, durability, repair, hearthstone and bind point benchmark: what the advisor puts in front of the model when a player asks what dying costs (graveyards, spirit healers,
// releasing, resurrection sickness, durability lost), who can bring a player back and from what level, how gear is repaired and what a repair costs, and how the hearthstone and the bind point work, beside
// the dataset's rows (class_spells for Resurrection, Redemption, Ancestral Spirit, Reincarnation, Rebirth, Create Soulstone and Astral Recall; instances for the zone a dungeon's entrance stands in) and the
// game (Warcraft Wiki: Graveyard, Spirit healer, Resurrection sickness, Durability, Repair, Hearthstone, Innkeeper; the WoW Forever guides the earlier benchmarks cite; no page was read for this run), with no
// network. The dataset holds no graveyard, spirit healer, sickness, durability loss, repair price or vendor flag, hearthstone item, bind rule or cooldown, so a case on those checks the advisor says so, names
// none from memory and lets the model read a guide page (ask.GuideLookup); a game fact the dataset lacks is marked "(data)". A row marked "before" gave the model no line, a wrong one, or no guide page before
// the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	ddDeathSrc  = "game death rules (Warcraft Wiki: Graveyard, Spirit healer, Corpse run, Resurrection sickness, Durability; WoW Forever death guide); the dataset holds no graveyard, spirit healer, sickness or durability loss row"
	ddSpellSrc  = "dataset class_spells (Resurrection, Redemption, Ancestral Spirit, Reincarnation, Rebirth, Create Soulstone, Astral Recall, Ghost Wolf, Feign Death: rank levels); game: Warcraft Wiki class spell pages"
	ddRepairSrc = "game repair and durability (Warcraft Wiki: Repair, Durability; armorers, weaponsmiths and many vendors repair); the dataset holds no durability, repair price, discount or repair flag on a vendor"
	ddHearthSrc = "game hearthstone and bind point (Warcraft Wiki: Hearthstone, Innkeeper; bound at an innkeeper, a cooldown, a cast); the dataset holds no hearthstone item row, bind rule or cooldown; the capture holds the character's own bind"

	ddTravelMark = "Travel times:"
	ddHearthMark = "Hearthstone:"
	ddOwnMark    = "The character's own hearthstone"
	ddPhaseMark  = "Content phases, releases and expansion cutoff"
	ddRouteMark  = "Leveling route:"
	ddZoneMark   = "Zone levels:"
)

// ddFacts is every facts line the advisor adds for a question of this benchmark's kinds, in the order the ask path adds them, for a level 60 Horde shaman whose capture holds a hearthstone bound at Orgrimmar.
func ddFacts(q string) string {
	lv := 60
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: "SHAMAN", Level: &lv, Hearth: "Orgrimmar"}
	parts := []string{mwFacts(q, "Horde", "SHAMAN")}
	for _, f := range []string{ask.CorpseRunFacts(cqStore(), q), ask.ResurrectionFacts(cqStore(), q), ask.HearthstoneFacts(c, q, 1)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

type ddCase struct {
	q         string
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

func ddRun(t *testing.T, area, title string, cases []ddCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := ddFacts(tc.q)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if g := ask.GuideLookup(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

// ---- what dying costs ----

func TestOfflineBenchmarkDeathCosts(t *testing.T) {
	ddRun(t, "death-costs", "Offline what dying costs: sickness, durability, gold and the battleground", []ddCase{
		{q: "How long does resurrection sickness last?", want: []string{dtDeathMark}, guide: 1, game: "sickness follows a spirit healer resurrection; its length rises with level", src: ddDeathSrc, data: "the dataset holds no sickness length"},
		{q: "Do I get sickness when a paladin resurrects me?", want: []string{dtDeathMark, dtResMark}, guide: 1, game: "a player's resurrection spell gives no sickness; a spirit healer does", src: ddDeathSrc, data: "the dataset holds no sickness rule"},
		{q: "How much durability do I lose when I die?", want: []string{dtDeathMark}, not: []string{dtRepMark}, guide: 1, game: "dying costs durability on the worn gear", src: ddDeathSrc, data: "the dataset holds no durability loss"},
		{q: "How much durability do I lose per death?", want: []string{dtDeathMark}, not: []string{dtRepMark}, guide: 1, game: "dying costs durability on the worn gear", src: ddDeathSrc, data: "the dataset holds no durability loss"},
		{q: "Do I lose durability from pvp deaths?", want: []string{dtDeathMark}, not: []string{dtRepMark}, guide: 1, game: "a death at the hands of a player costs no durability; a death to a monster does", src: ddDeathSrc, data: "the dataset holds no durability loss", before: true},
		{q: "What is the penalty for dying in a battleground?", want: []string{dtDeathMark}, guide: 1, game: "a ghost wakes at the battleground's own graveyard", src: ddDeathSrc, before: true},
		{q: "Does dying cost gold?", want: []string{dtDeathMark}, guide: 1, game: "dying costs durability, and so a repair bill, not gold itself", src: ddDeathSrc, before: true},
		{q: "Does dying in a raid damage my gear more?", want: []string{dtDeathMark}, guide: 1, game: "durability lost by a death does not rise in a raid", src: ddDeathSrc, before: true},
		{q: "What is the death penalty?", want: []string{dtDeathMark}, guide: 1, game: "durability lost and a run back as a ghost", src: ddDeathSrc, data: "the dataset holds no durability loss"},
		{q: "Does the hearthstone cooldown reset when I die?", want: []string{ddHearthMark, dtDeathMark}, guide: 1, game: "a death does not reset the hearthstone's cooldown", src: ddHearthSrc, data: "the dataset holds no cooldown"},
	})
}

// ---- graveyards, releasing and the way back ----

func TestOfflineBenchmarkDeathReleaseAndRun(t *testing.T) {
	ddRun(t, "death-release-run", "Offline releasing the spirit, where a ghost wakes and the run back", []ddCase{
		{q: "How do I release my spirit?", want: []string{dtDeathMark}, guide: 1, game: "release at the death prompt: the ghost wakes at a graveyard", src: ddDeathSrc},
		{q: "Where do I appear when I release in Stranglethorn Vale?", want: []string{dtDeathMark}, not: []string{ddPhaseMark}, guide: 1, game: "the graveyard of the zone, such as Booty Bay or Grom'gol", src: ddDeathSrc, data: "the dataset holds no graveyard row", before: true},
		{q: "Where do I respawn after dying in Tanaris?", want: []string{dtDeathMark}, not: []string{ddRouteMark, ddZoneMark}, guide: 1, game: "the graveyard nearest the zone, near Gadgetzan", src: ddDeathSrc, data: "the dataset holds no graveyard row", before: true},
		{q: "How do I leave the spirit world?", want: []string{dtDeathMark}, guide: 1, game: "run to the corpse or take a spirit healer's resurrection", src: ddDeathSrc, before: true},
		{q: "Should I release or wait for a res?", want: []string{dtDeathMark}, not: []string{ddPhaseMark}, guide: 1, game: "waiting keeps the corpse in place for a resurrection spell", src: ddDeathSrc, before: true},
		{q: "Can I res without releasing?", want: []string{dtDeathMark}, not: []string{ddPhaseMark}, guide: 1, game: "a resurrection spell works on a body before its spirit is released", src: ddDeathSrc, before: true},
		{q: "How far can my ghost be from my corpse to resurrect?", want: []string{dtDeathMark}, guide: 1, game: "a ghost must reach its corpse's reclaim distance", src: ddDeathSrc, data: "the dataset holds no reclaim distance"},
		{q: "What happens if I log out as a ghost?", want: []string{dtDeathMark}, guide: 1, game: "the ghost stays a ghost on the next login", src: ddDeathSrc},
		{q: "What happens if I die in Molten Core?", want: []string{dtDeathMark, "Corpse run into Molten Core", "its entrance is in Searing Gorge"}, guide: 1, game: "a ghost runs back through Blackrock Mountain", src: dtEntrySrc},
		{q: "Where does my ghost start in Blackrock Depths?", want: []string{dtDeathMark, "its entrance is in Searing Gorge"}, guide: 1, game: "the graveyard outside the mountain", src: dtEntrySrc},
		{q: "Does dying in Scarlet Monastery reset the instance?", want: []string{dtDeathMark, "its entrance is in Tirisfal Glades"}, guide: 1, game: "no: a ghost runs back in while the instance stays", src: dtEntrySrc, before: true},
		{q: "Can I resurrect in a battleground?", want: []string{dtDeathMark, dtResMark}, guide: 1, game: "a ghost wakes at the battleground graveyard", src: ddDeathSrc},
	})
}

// ---- who can resurrect, and the class spells that bring a player back or home ----

func TestOfflineBenchmarkResurrectionSpellsAndAstralRecall(t *testing.T) {
	ddRun(t, "resurrection-astral-recall", "Offline resurrection and recall spells of a class: the levels the dataset holds", []ddCase{
		{q: "Can a warlock resurrect?", want: []string{dtResMark, "a warlock has Create Soulstone (learnable at level 18, 30, 40, 50, 60)"}, guide: 1, game: "a warlock's Create Soulstone brings its holder back", src: ddSpellSrc},
		{q: "Do shamans get Reincarnation?", want: []string{dtDeathMark, "- Reincarnation (shaman): level 30."}, guide: 1, game: "a shaman learns Reincarnation at 30", src: ddSpellSrc, before: true},
		{q: "Does a shaman have Astral Recall?", want: []string{"- Astral Recall (shaman): level 30."}, game: "a shaman learns Astral Recall at 30", src: ddSpellSrc, before: true},
		{q: "What level does a shaman learn Reincarnation?", want: []string{"- Reincarnation (shaman): level 30."}, not: []string{dtDeathMark}, game: "a shaman learns Reincarnation at 30", src: ddSpellSrc},
		{q: "What level does a hunter learn Feign Death?", want: []string{"- Feign Death (hunter): level 30."}, not: []string{dtDeathMark}, game: "a hunter learns Feign Death at 30", src: ddSpellSrc},
		{q: "What level does a shaman get Ghost Wolf?", want: []string{"- Ghost Wolf (shaman): level 20."}, not: []string{dtDeathMark}, game: "a shaman learns Ghost Wolf at 20", src: ddSpellSrc},
		{q: "Can I res my friend in combat as a druid?", want: []string{dtResMark, "a druid has Rebirth"}, guide: 1, game: "Rebirth is the druid's resurrection cast in combat", src: ddSpellSrc},
	})
}

// ---- durability and repair ----

func TestOfflineBenchmarkRedGearArmorerRepair(t *testing.T) {
	ddRun(t, "durability-repair", "Offline durability and repair: red gear, armorers, what repairs", []ddCase{
		{q: "My gear is red, what do I do?", want: []string{dtRepMark}, guide: 1, game: "a red item is broken: repair it at a vendor", src: ddRepairSrc, before: true},
		{q: "Does durability loss happen when I take damage?", want: []string{dtRepMark}, not: []string{dtDeathMark}, guide: 1, game: "durability falls as items are used and hit in combat", src: ddRepairSrc, data: "the dataset holds no durability rule", before: true},
		{q: "Is there an armorer in Thunder Bluff?", want: []string{dtRepMark}, guide: 1, game: "an armorer sells and repairs armor", src: ddRepairSrc, data: "the dataset holds no repair flag on a vendor", before: true},
		{q: "Where can I find a weaponsmith that repairs?", want: []string{dtRepMark}, guide: 1, game: "a weaponsmith sells and repairs weapons", src: ddRepairSrc, data: "the dataset holds no repair flag on a vendor"},
		{q: "Where can I repair in Ironforge?", want: []string{dtRepMark}, guide: 1, game: "the city's armor and weapon vendors repair", src: ddRepairSrc, data: "the dataset holds no repair flag on a vendor"},
		{q: "Does the repair vendor in Booty Bay repair weapons?", want: []string{dtRepMark}, guide: 1, game: "a repair vendor repairs worn gear, weapons included", src: ddRepairSrc},
		{q: "What is the cheapest way to repair?", want: []string{dtRepMark}, guide: 1, game: "a repair price by item level and damage; a friendly faction's vendor takes less", src: ddRepairSrc, data: "the dataset holds no repair price"},
		{q: "Does repair cost depend on item level?", want: []string{dtFeeMark}, guide: 1, game: "yes, the item's level and damage set the price", src: ddRepairSrc, data: "the dataset holds no repair price"},
		{q: "Can I repair with a mount?", want: []string{dtRepMark}, guide: 1, game: "a mount cannot repair gear", src: ddRepairSrc},
	})
}

// ---- hearthstone and bind point ----

func TestOfflineBenchmarkHearthstoneAndBindPoint(t *testing.T) {
	ddRun(t, "hearthstone-bind-point", "Offline hearthstone and bind point: where it is bound, how it changes, its cooldown", []ddCase{
		{q: "Where can I bind my home?", want: []string{ddHearthMark, "bound to Orgrimmar"}, guide: 1, game: "talk to an innkeeper in an inn", src: ddHearthSrc, data: "the dataset holds no innkeeper row or bind rule", before: true},
		{q: "Where am I bound?", want: []string{ddHearthMark, "bound to Orgrimmar"}, guide: 1, game: "the inn the capture recorded", src: ddHearthSrc, before: true},
		{q: "Where is my bind point?", want: []string{ddHearthMark, "bound to Orgrimmar"}, guide: 1, game: "the inn the capture recorded", src: ddHearthSrc},
		{q: "Is my hearthstone bound to Orgrimmar?", want: []string{ddHearthMark, "bound to Orgrimmar"}, guide: 1, game: "the inn the capture recorded", src: ddHearthSrc},
		{q: "How do I rebind my hearthstone?", want: []string{ddHearthMark}, guide: 1, game: "talk to the innkeeper of the new inn and choose to make it home", src: ddHearthSrc, data: "the dataset holds no bind rule"},
		{q: "Where do I set my home as a Horde?", want: []string{ddHearthMark}, guide: 1, game: "an innkeeper in a Horde town or capital", src: ddHearthSrc, data: "the dataset holds no innkeeper row"},
		{q: "What is the hearthstone cooldown?", want: []string{ddTravelMark, ddHearthMark}, guide: 1, game: "a long cooldown; the dataset holds none", src: ddHearthSrc, data: "the dataset holds no hearthstone cooldown"},
		{q: "Can I use the hearthstone while in combat?", want: []string{ddHearthMark}, guide: 1, game: "no: a cast out of combat", src: ddHearthSrc, data: "the dataset holds no combat rule"},
		{q: "How do I get a new hearthstone if I lose mine?", want: []string{ddHearthMark}, guide: 1, game: "an innkeeper sells a new one", src: ddHearthSrc, data: "the dataset holds no hearthstone item row"},
		{q: "Does Astral Recall use the hearthstone cooldown?", want: []string{ddTravelMark, ddHearthMark}, guide: 1, game: "Astral Recall has its own cooldown and shares nothing with the hearthstone", src: ddHearthSrc, data: "the dataset holds no cooldown"},
		{q: "Can I bind at an inn in an enemy city?", want: []string{ddHearthMark}, guide: 1, game: "a hostile city's inn is not open to a bind", src: ddHearthSrc, data: "the dataset holds no bind rule"},
		{q: "What does the innkeeper do?", want: []string{"Capital city services:"}, guide: 1, game: "an innkeeper sets the home bind and sells food", src: ddHearthSrc, data: "the dataset holds no innkeeper row"},
		// not about dying or the hearthstone
		{q: "What does Death Wish do?", not: []string{dtDeathMark}, game: "a warrior talent, no death question", src: axQuietSrc},
		{q: "What level is Death Coil?", want: []string{"Death Coil (warlock)"}, not: []string{dtDeathMark}, game: "a warlock spell's level, no death question", src: axQuietSrc},
		{q: "What does Hearthglen look like?", not: []string{ddHearthMark}, game: "a zone, no hearthstone question", src: axQuietSrc},
		{q: "What level does a warrior learn Charge?", not: []string{dtDeathMark, dtRepMark, ddHearthMark}, game: "a spell question, no death, repair or hearthstone line", src: axQuietSrc},
		{q: "Where is the nearest vendor in Orgrimmar?", not: []string{dtRepMark, ddHearthMark}, game: "a vendor question, no repair line", src: axQuietSrc},
	})
}

// ---- the data findings ----

func TestOfflineBenchmarkDeathDurabilityHearthBindDataFindings(t *testing.T) {
	var out []benchRow
	for _, g := range []struct{ what, game, src string }{
		{"the length, level range and stat penalty of resurrection sickness, and which resurrections give it", "sickness follows a spirit healer resurrection and fades with time", ddDeathSrc},
		{"the durability a death costs (a share of each worn item), whether a pvp death costs any, and the reclaim distance of a corpse", "dying costs durability on worn gear; a ghost runs back to its corpse", ddDeathSrc},
		{"graveyards and spirit healers: no row, no position, no zone's graveyard (npcs holds creatures with a zone only when Everloot saw them)", "each zone has its own graveyards, such as Darkshire and Raven Hill in Duskwood", ddDeathSrc},
		{"an item's durability, the repair price and rate, a repair discount for reputation, and which vendors, armorers and weaponsmiths repair", "every armorer, weaponsmith and many vendors repair; the price rises with the item's level and damage", ddRepairSrc},
		{"the Hearthstone item and its cooldown, cast time and combat rule: the snapshot's items hold no Hearthstone row, and the spell's cooldown is no column", "the hearthstone casts out of combat and returns the player to the bound inn after a long cooldown", ddHearthSrc},
		{"an innkeeper's position, which towns have an inn, and the bind rule (one home at a time, a new bind replaces the old)", "an innkeeper in an inn sets the home; one bind at a time", ddHearthSrc},
		{"Astral Recall's cooldown, cast time and whether it shares the hearthstone's cooldown (class_spells holds the level only)", "Astral Recall is the shaman's own return to the bind point", ddSpellSrc},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, g.src, "differ (data): the dataset holds no such row, so the advisor says so and names none"})
	}
	finish(t, "advice-death-durability-hearth-bind-data", "Offline death, durability, repair, hearthstone and bind point: what the dataset does not hold", out)
}
