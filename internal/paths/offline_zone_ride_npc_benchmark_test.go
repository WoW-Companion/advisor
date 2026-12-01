package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline zone level range, mount and riding skill, and NPC location benchmark: what the advisor puts in front of the model when a player asks how high a zone's levels run or
// whether a zone suits a level, what a mount costs, binds to or needs, where riding is learned, and where a named trainer, Weapon Master or creature stands, beside the dataset's rows, with
// no network. The dataset holds no zone level range, no riding skill, trainer or cost and no mount vendor, so those cases check that the advisor says so and gives none; the mount items'
// required level, binding and buy price are read from testdata/consumables_snapshot at run time, and the Weapon Master and profession trainer places from testdata/places_snapshot
// (weapon_masters: city, district, map position; profession_tiers: place and rank; npcs: level and zone). A row marked "before" gave the model nothing, or the wrong line, before the fix to the
// words the advisor reads a question by; a difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	zrnZoneSrc = "dataset ui_maps (no level column), npcs (creature levels); game: the zone level brackets of the Warcraft Wiki and the Forever leveling guides"
	zrnRideSrc = "dataset: no riding skill, riding trainer, riding cost or mount vendor row (docs/schema.md lists none); game: Apprentice Riding at level 40, Journeyman at level 60 from a riding trainer"
	zrnItemSrc = "dataset items (required_level, bonding, buy_price copper, sell_price), vendor_sources; game: the mount item's tooltip"
	zrnTrnSrc  = "dataset weapon_masters (city, place, x, y), profession_tiers (trainer_name, place, tier, faction); game: the trainer's NPC page"
	zrnNpcSrc  = "dataset npcs (min_level, max_level, zone_name; the snapshot holds no zone or level for most creatures)"
)

var (
	zrnOnce  sync.Once
	zrnCache store.DataStore
)

// zrnPlaces is the places snapshot, read once for the package.
func zrnPlaces() store.DataStore {
	zrnOnce.Do(func() { zrnCache = store.NewDir("../../testdata/places_snapshot") })
	return zrnCache
}

// zrnRow is one table row: the question, what the advisor put in front of the model, the dataset's value, and the verdict; before is true when the question was answered wrongly before the fix.
func zrnRow(q, got, ref, src string, before bool, bad string, data bool) benchRow {
	if i := strings.Index(got, " Say so"); i > 0 {
		got = got[:i] + " Say so; give none from memory." // the instruction in the line, not its whole text
	}
	check := fmt.Sprintf("%q", q)
	if before {
		check += " (before: differ)"
	}
	res := resultIf(bad == "", bad)
	if bad != "" && data {
		res = "differ (data): " + bad
	}
	return benchRow{check, got, ref, src, res}
}

// ---- zone level ranges ----

// zrnZone is a zone-level question and the game's bracket beside it; before is true for a wording the advisor did not read as a zone question.
type zrnZone struct {
	q      string
	ref    string
	before bool
}

func TestOfflineBenchmarkZoneRideNpcZoneLevels(t *testing.T) {
	cases := []zrnZone{
		{"How high level is Arathi Highlands?", "no level column; game: Arathi Highlands 30-40", true},
		{"How high is the level of Duskwood?", "no level column; game: Duskwood 18-30", true},
		{"When should I leave Durotar for the Barrens?", "no level column; game: Durotar 1-10, then The Barrens 10-25", true},
		{"Is Duskwood a level 20 zone?", "no level column; game: Duskwood 18-30", true},
		{"Minimum level for Ashenvale?", "no level column; game: Ashenvale 18-30", true},
		{"Is Redridge Mountains for level 18?", "no level column; game: Redridge Mountains 15-27", true},
		{"Where are level 20 mobs?", "no level column; game: Ashenvale 18-30, Wetlands 20-30, Hillsbrad Foothills 20-30", true},
		{"Do I need to be a certain level to enter Winterspring?", "no level column; game: Winterspring 53-60, no entry level", true},
		{"What level range is Thousand Needles?", "no level column; game: Thousand Needles 25-35", false},
		{"What are the level requirements for Stonetalon Mountains?", "no level column; game: Stonetalon Mountains 15-27", false},
		{"What level are the quests in Tanaris?", "no level column; game: Tanaris 40-50", false},
		{"What zone has level 45 mobs?", "no level column; game: Tanaris 40-50, Feralas 40-50, Azshara 45-55", false},
		{"At what level should I leave Elwynn Forest?", "no level column; game: Elwynn Forest 1-10, then Westfall 10-20", false},
		{"What is the level of the starting zone for undead?", "no level column; game: Tirisfal Glades 1-10", false},
	}
	var out []benchRow
	for _, c := range cases {
		line, ok := zsrSays(c.q, "Zone levels:")
		bad := ""
		if !ok {
			bad = "no statement that the data holds no zone level, or a figure in it"
		}
		out = append(out, zrnRow(c.q, firstLine(line), c.ref, zrnZoneSrc, c.before, bad, false))
	}
	finish(t, "zone-ride-npc-zone-levels", "Offline zone level range wordings", out)
}

// TestOfflineBenchmarkZoneRideNpcZoneLevelControls: a level question about an item, a profession or a quest is no zone question and gets no zone line.
func TestOfflineBenchmarkZoneRideNpcZoneLevelControls(t *testing.T) {
	var out []benchRow
	for _, c := range [][2]string{
		{"How high level is the [Robe of Power]?", "an item's level, not a zone bracket"},
		{"What is the minimum level to learn mining?", "a skill's level, not a zone bracket"},
		{"What level do I need to ride a mount?", "a mount's level, not a zone bracket"},
		{"How high level is my Journeyman skill?", "a skill rank, not a zone bracket"},
	} {
		bad := ""
		if strings.Contains(ask.LimitFacts(c[0]), "Zone levels:") {
			bad = "the zone level line was added to a question it does not answer"
		}
		out = append(out, zrnRow(c[0], "no zone level line", c[1], zrnZoneSrc, false, bad, false))
	}
	finish(t, "zone-ride-npc-zone-controls", "Offline zone level wordings: questions that are not about a zone", out)
}

// ---- mounts and riding skill ----

// zrnMount is a mount question the item rows answer: the mounts it links and which parts of their tooltips it asks for.
type zrnMount struct {
	q      string
	items  []string
	kinds  string // "bind req buy sell"
	before bool
}

func TestOfflineBenchmarkZoneRideNpcMountItems(t *testing.T) {
	ds := consStore()
	cases := []zrnMount{
		{"How much gold is the [White Kodo]?", []string{"White Kodo"}, "buy", true},
		{"How expensive is the [Swift Stormy Galestrider]?", []string{"Swift Stormy Galestrider"}, "buy", true},
		{"Is the [Horn of the Timber Wolf] cheaper than the [Horn of the Black Wolf]?", []string{"Horn of the Timber Wolf", "Horn of the Black Wolf"}, "buy", true},
		{"How much gold for [Reins of the Frostsaber]?", []string{"Reins of the Frostsaber"}, "buy", true},
		{"What does the [Brown Horse Bridle] cost?", []string{"Brown Horse Bridle"}, "buy", false},
		{"What level do I need for [Horn of the Red Wolf]?", []string{"Horn of the Red Wolf"}, "req", false},
		{"What is the required level for [Swift Regal Galestrider]?", []string{"Swift Regal Galestrider"}, "req", false},
		{"Does [Purple Mechanostrider] bind on use?", []string{"Purple Mechanostrider"}, "bind", false},
		{"Can I trade [Whistle of the Violet Raptor] to a friend?", []string{"Whistle of the Violet Raptor"}, "bind", false},
		{"Can I auction [Gray Ram]?", []string{"Gray Ram"}, "bind", false},
		{"What does a vendor pay for [Brown Horse Bridle]?", []string{"Brown Horse Bridle"}, "sell", false},
		{"How much does [Reins of the Spectral Bear] cost?", []string{"Reins of the Spectral Bear"}, "buy", false},
	}
	var out []benchRow
	for _, c := range cases {
		facts := ask.ItemTooltipFacts(ds, c.q)
		var bad, shown, refs []string
		data := false
		for _, name := range c.items {
			row := rowByName(t, ds, "items", name)
			line := ""
			for _, l := range strings.Split(facts, "\n") {
				if strings.HasPrefix(l, "- "+name+":") {
					line = l
				}
			}
			for _, kind := range strings.Fields(c.kinds) {
				marks, ref, isData := irExpect(t, ds, row, kind)
				refs = append(refs, name+": "+ref)
				missing := false
				for _, m := range marks {
					if !strings.Contains(line, m) {
						missing = true
					}
				}
				switch {
				case missing && isData:
					data = true
					bad = append(bad, "the dataset holds no price for it, so none is given")
				case missing:
					bad = append(bad, fmt.Sprintf("%s: no %q", name, strings.Join(marks, " / ")))
				default:
					shown = append(shown, name+": "+irShow(line, marks))
				}
			}
		}
		got := strings.Join(shown, " / ")
		if len(bad) > 0 {
			got = "missing: " + strings.Join(bad, "; ")
			if data {
				got = "no price stated"
			}
		}
		out = append(out, zrnRow(c.q, got, strings.Join(refs, " / "), zrnItemSrc, c.before, strings.Join(bad, "; "), data))
	}
	finish(t, "zone-ride-npc-mount-items", "Offline mount item price, level and binding", out)
}

func TestOfflineBenchmarkZoneRideNpcRidingSkill(t *testing.T) {
	cases := []zrnZone{
		{"Where do I get a skeletal horse?", "no riding trainer, mount vendor or cost; game: a riding trainer teaches riding; the Undead mount is bought from a horse vendor", true},
		{"How much does riding cost?", "no riding cost; game: Apprentice Riding 90 silver at 40", false},
		{"What level do I need to learn riding?", "no riding level; game: Apprentice Riding at level 40", false},
		{"Where do I train riding as a Dwarf?", "no riding trainer; game: Ironforge's Ram trainer, Dun Morogh", false},
		{"Can I ride at level 30?", "no riding level; game: riding is learned at level 40", false},
		{"Is there a faction requirement for the Frostwolf Howler?", "no mount reputation row; game: honored Frostwolf Clan", false},
		{"What is the cost of an epic mount?", "no mount vendor or cost row; game: 1000 gold at level 60", false},
		{"Who teaches riding in Orgrimmar?", "no riding trainer; game: Kodo or wolf trainer", false},
		{"Do I need riding skill to use a mount?", "no riding skill row; game: the skill is needed", false},
		{"Where can I buy a ram?", "no mount vendor; game: Ironforge ram vendor", false},
	}
	var out []benchRow
	for _, c := range cases {
		line, ok := zsrSays(c.q, "Riding and mounts:")
		bad := ""
		if !ok {
			bad = "no statement that the data holds no riding row, or a figure in it"
		}
		out = append(out, zrnRow(c.q, firstLine(line), c.ref, zrnRideSrc, c.before, bad, false))
	}
	finish(t, "zone-ride-npc-riding-skill", "Offline riding skill and mount asks", out)
}

// ---- NPC and trainer locations ----

// zrnTrainerRows is the profession_tiers rows of one trainer.
func zrnTrainerRows(t *testing.T, ds store.DataStore, name string) []store.Row {
	t.Helper()
	rows, err := ds.Filter("profession_tiers", store.Range{Column: "trainer_name", Min: name, Max: name})
	if err != nil || len(rows) == 0 {
		t.Fatalf("profession_tiers %q: not in the snapshot (%v)", name, err)
	}
	return rows
}

func TestOfflineBenchmarkZoneRideNpcNamedTrainers(t *testing.T) {
	ds := zrnPlaces()
	type tc struct{ q, name, said string }
	cases := []tc{
		{"Where is Lilyssia Nightbreeze?", "Lilyssia Nightbreeze", ""},
		{"Where can I find Godan the enchanter?", "Godan", ""},
		{"Where is Doctor Marsh?", "Doctor Marsh", ""},
		{"Where does Brikk Keencraft stand?", "Brikk Keencraft", ""},
		{"Who is the Master Mycologist Shurome and where?", "Master Mycologist Shurome", ""},
		{"Where is Shurome?", "Master Mycologist Shurome", ""},
		{"Where is Rogvar in Swamp of Sorrows?", "Rogvar", ""},
		{"Where is Hgarth in Stonetalon Mountains?", "Hgarth", ""},
		{"Where do I find Kitta Firewind?", "Kitta Firewind", ""},
		{"Where is Yelmak?", "Yelmak", ""},
	}
	var out []benchRow
	for _, c := range cases {
		facts := ask.NamedTrainerFacts(ds, c.q)
		line := ""
		for _, l := range strings.Split(facts, "\n") {
			if strings.HasPrefix(l, "- "+c.name+":") {
				line = l
			}
		}
		rows := zrnTrainerRows(t, ds, c.name)
		place := str0(rows[0]["place"])
		var bad []string
		for _, m := range []string{place, str0(rows[0]["profession"]) + " " + str0(rows[0]["tier"])} {
			if !strings.Contains(line, m) {
				bad = append(bad, fmt.Sprintf("no %q", m))
			}
		}
		ref := fmt.Sprintf("%s: %s %s, in %s (%s)", c.name, str0(rows[0]["profession"]), str0(rows[0]["tier"]), place, str0(rows[0]["faction"]))
		if line == "" {
			line = "no line"
		}
		out = append(out, zrnRow(c.q, line, ref, zrnTrnSrc, true, strings.Join(bad, "; "), false))
	}
	finish(t, "zone-ride-npc-named-trainers", "Offline named profession trainer locations", out)
}

func TestOfflineBenchmarkZoneRideNpcWeaponMasters(t *testing.T) {
	ds := zrnPlaces()
	rows, err := ds.Filter("weapon_masters", store.Range{Column: "name", Min: "A", Max: "~"})
	if err != nil || len(rows) == 0 {
		t.Fatal("weapon_masters: not in the snapshot")
	}
	byName := map[string]store.Row{}
	for _, r := range rows {
		byName[str0(r["name"])] = r
	}
	var out []benchRow
	for _, c := range [][2]string{
		{"Where is Hanashi the weapon master?", "Hanashi"},
		{"Where is Sayoc in Orgrimmar?", "Sayoc"},
		{"Where do I find Archibald?", "Archibald"},
		{"Where is Buliwyf Stonehand in Stormwind?", "Buliwyf Stonehand"},
		{"Where can I find Woo Ping?", "Woo Ping"},
		{"Where is Ilyenia Moonfire?", "Ilyenia Moonfire"},
		{"Where does Ansekhwa stand?", "Ansekhwa"},
	} {
		r, ok := byName[c[1]]
		if !ok {
			t.Fatalf("weapon_masters %q: not in the snapshot", c[1])
		}
		facts := ask.NamedTrainerFacts(ds, c[0])
		line := ""
		for _, l := range strings.Split(facts, "\n") {
			if strings.HasPrefix(l, "- "+c[1]+":") {
				line = l
			}
		}
		x, y := r["x"].(float64), r["y"].(float64)
		marks := []string{str0(r["city"]), fmt.Sprintf("%.1f, %.1f", x, y), str0(r["faction"])}
		if p := str0(r["place"]); p != "" {
			marks = append(marks, p)
		}
		var bad []string
		for _, m := range marks {
			if !strings.Contains(line, m) {
				bad = append(bad, fmt.Sprintf("no %q", m))
			}
		}
		ref := fmt.Sprintf("%s: %s Weapon Master, %s %s, position %.1f, %.1f", c[1], str0(r["faction"]), str0(r["city"]), str0(r["place"]), x, y)
		if line == "" {
			line = "no line"
		}
		out = append(out, zrnRow(c[0], line, ref, zrnTrnSrc, true, strings.Join(bad, "; "), false))
	}
	finish(t, "zone-ride-npc-weapon-masters", "Offline Weapon Master locations", out)
}

func TestOfflineBenchmarkZoneRideNpcCreatures(t *testing.T) {
	ds := zrnPlaces()
	type tc struct {
		q, name string
		before  bool
	}
	cases := []tc{
		{"Where is Rotted One?", "Rotted One", false},
		{"What zone is Flesh Eater in?", "Flesh Eater", false},
		{"What level is a Syndicate Footpad?", "Syndicate Footpad", false},
		{"In which zone is the Cave Yeti?", "Cave Yeti", false},
		{"Where do I find a Torn Fin Tidehunter?", "Torn Fin Tidehunter", false},
		{"What zone are the Bluegill Raiders in?", "Bluegill Raider", true},
		{"Where do the Syndicate Wizards stand?", "Syndicate Wizard", true},
	}
	var out []benchRow
	for _, c := range cases {
		r := rowByName(t, ds, "npcs", c.name)
		line := ""
		for _, l := range strings.Split(ask.CreatureFacts(ds, c.q), "\n") {
			if strings.HasPrefix(l, "- "+c.name+" (creature") {
				line = l
			}
		}
		level, zone := "level not held", "zone not held"
		if r["min_level"] != nil {
			level = fmt.Sprintf("level %d", num(r["min_level"]))
		}
		if z := str0(r["zone_name"]); z != "" {
			zone = "zone " + z
		}
		bad, data := "", false
		if !strings.Contains(line, fmt.Sprintf("(creature %d): %s; %s", num(r["id"]), level, zone)) {
			bad = "the creature's line does not carry the row's level and zone"
		} else if zone == "zone not held" {
			bad, data = "the dataset holds no zone for the creature, so none is given; game: the creature stands in a zone", true
		}
		got := line
		if got == "" {
			got = "no line"
		}
		out = append(out, zrnRow(c.q, firstLine(strings.TrimPrefix(got, "- ")), fmt.Sprintf("%s: %s, %s", c.name, level, zone), zrnNpcSrc, c.before, bad, data))
	}
	for _, q := range []string{"Where is Hogger?", "Where does Edwin VanCleef stand?", "Where is Lord Hydraxis?"} {
		got := ask.CreatureFacts(ds, q) + ask.NamedTrainerFacts(ds, q)
		bad := ""
		if got != "" {
			bad = "a line for an NPC the dataset does not hold"
		}
		out = append(out, zrnRow(q, "no creature line", "no npcs row in the dataset: no location is given; game: a named NPC with a position", zrnNpcSrc, false, bad, false))
	}
	finish(t, "zone-ride-npc-creatures", "Offline creature and NPC locations", out)
}

func TestOfflineBenchmarkZoneRideNpcTrainerAsks(t *testing.T) {
	ds := zrnPlaces()
	var out []benchRow
	for _, c := range []struct{ q, want, ref string }{
		{"Where is the alchemy trainer in Undercity?", "Doctor Marsh in Undercity", "Doctor Marsh, Undercity (Journeyman)"},
		{"Where do I find the Orgrimmar mining trainer?", "Orgrimmar", "mining trainers in Orgrimmar"},
		{"Where is the tailoring trainer in Undercity?", "Undercity", "tailoring trainers in Undercity"},
	} {
		got := ask.ProfessionTrainerFacts(horde(60), ds, c.q)
		bad := ""
		if !strings.Contains(got, c.want) {
			bad = fmt.Sprintf("no %q", c.want)
		}
		out = append(out, zrnRow(c.q, firstLine(got)[:min(110, len(firstLine(got)))], c.ref, zrnTrnSrc, false, bad, false))
	}
	for _, q := range []string{"Where is the mage trainer in Stormwind?", "Where is the class trainer for hunters in Thunder Bluff?"} {
		got := ask.TrainerWhereFacts(horde(60), q)
		bad := ""
		if !strings.Contains(got, "holds no class trainer NPC") {
			bad = "no statement that the data holds no class trainer NPC"
		}
		out = append(out, zrnRow(q, "the capitals with a class trainer, and no NPC named", "dataset: no class trainer rows; game: a class trainer in each capital", zrnTrnSrc, false, bad, false))
	}
	_ = vendors.Money
	finish(t, "zone-ride-npc-trainer-asks", "Offline trainer location asks by profession and class", out)
}

func str0(v any) string { s, _ := v.(string); return s }
