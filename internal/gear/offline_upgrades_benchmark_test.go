package gear

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	itemdata "github.com/WoW-Companion/advisor/internal/items"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline gear-upgrade benchmark: what upgrade_finder lists for a character who wears a real item in a slot, at a level, beside
// what the dataset's item rows allow, with no network. testdata/upgrades_snapshot (build.sh there) holds every armor row of the nine armor slots
// (head to hands and back) up to item level 66. The reference is written apart from the finder, from the rows alone (the sweep
// benchmark's rules, offline_gearsweep_benchmark_test.go): the class mask, the armor type of the class at the level (plate and mail
// from 40), the weapon types of the class, a required level within two of the character's (item level less five when the row
// holds none), no quest-bound, poor or artifact item, and an item level above the worn item's; by item level alone, no stat-less item of a lower quality than the worn one. A class that cannot wear an item
// type is offered none of it, however high its item level. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the table.

const (
	upSrc         = "dataset items (item_level, required_level, class_id, subclass_id, slot, allowable_class_mask, quality, bonding) against the Classic armor rules"
	upSnapshotDir = "../../testdata/upgrades_snapshot"
)

var (
	upOnce sync.Once
	upDS   store.DataStore
	upRows []store.Row
)

// memoStore reads each table once and answers every range from memory: the benchmark asks for the same item rows for every
// character, and only the required-level window differs.
type memoStore struct {
	store.DataStore
	mu   sync.Mutex
	rows map[string][]store.Row
}

func (m *memoStore) Filter(table string, ranges ...store.Range) ([]store.Row, error) {
	m.mu.Lock()
	all, ok := m.rows[table]
	if !ok {
		var err error
		if all, err = m.DataStore.Filter(table, store.Range{Column: "id", Min: 0, Max: 1 << 40}); err != nil {
			m.mu.Unlock()
			return nil, err
		}
		m.rows[table] = all
	}
	m.mu.Unlock()
	var out []store.Row
next:
	for _, r := range all {
		for _, rg := range ranges {
			v := i64(r[rg.Column])
			if lo, ok := bound(rg.Min); ok && v < lo {
				continue next
			}
			if hi, ok := bound(rg.Max); ok && v > hi {
				continue next
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// bound is a range bound read as a number; ok is false for an open bound.
func bound(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}

func upgradesStore() (store.DataStore, []store.Row) {
	upOnce.Do(func() {
		upDS = &memoStore{DataStore: store.NewDir(upSnapshotDir), rows: map[string][]store.Row{}}
		rows, err := upDS.Filter("items", store.Range{Column: "id", Min: 0, Max: 1 << 40})
		if err != nil {
			panic(err)
		}
		upRows = rows
	})
	return upDS, upRows
}

// upJunk is, written apart from the advisor's own name table, what no player can get: a test, placeholder, unused or old-version
// item (the dataset lists the client's internal rows), by a word of its name.
var upJunk = regexp.MustCompile(`(?i)(^|[^a-z])(test|ph|dnt|deprecated|placeholder|unused)([^a-z]|$)|\(old\)|^monster -`)

func upJunkName(name string) bool {
	return upJunk.MatchString(name) && !strings.HasPrefix(strings.ToLower(name), "test of ")
}

// upRef is the rows' answer for the class in the slot at the level: the items it may be offered (every one of its armor and
// weapon types, a required level in the window, no internal item), and of those the ones it must be offered, whose item level is
// above the worn item's and which cannot be weighed against it by stats (item level alone then decides).
func upRef(rows []store.Row, class, faction string, level int, slot string, worn Item, shields bool) (may, must map[int64]bool) {
	may, must = map[int64]bool{}, map[int64]bool{}
	for _, row := range rows {
		inv := int(i64(row["slot"]))
		cls := i64(row["class_id"])
		it := itemOf(row)
		if inv == 0 || it.ItemLevel <= 1 || it.Quality <= 0 || it.Quality == 6 || it.Bonding == 4 || it.Bonding == 5 ||
			upJunkName(it.Name) || itemdata.WrongFaction(it.Name, faction) {
			continue
		}
		req, _ := ReqLevelOf(it.RequiredLevel, it.ItemLevel)
		if req > level+2 || !sweepUsable(class, max(level, req), row) {
			continue
		}
		isShield := cls == 4 && (inv == 14 || int(i64(row["subclass_id"])) == 6)
		if isShield && !shields {
			continue
		}
		for _, s := range sweepSlots(class, level, inv, isShield) {
			if sweepSlotName(s) != slot {
				continue
			}
			may[it.ID] = true
			// An item that carries no stats (stats_status none) is no upgrade, by item level alone, on a worn piece of a higher quality:
			// the Uncommon one has bonus stats, a Common vanity suit or dress has none.
			if it.ItemLevel > worn.ItemLevel && !(it.Weighable() && worn.Weighable()) && !(it.NoStats && worn.Quality > it.Quality) {
				must[it.ID] = true
			}
		}
	}
	return may, must
}

type upCase struct {
	label, class, faction, spec, role, slot string
	level                                   int
	worn                                    int64
	armor                                   string // the one armor type a class that never changes it wears; empty when it does or the slot takes any
}

var upCases = []upCase{
	{"Rogue in Comfortable Leather Hat", "ROGUE", "Alliance", "Combat", "damage", "head", 36, 8174, "leather"},
	{"Mage in Pale Leggings", "MAGE", "Horde", "Frost", "damage", "legs", 44, 12255, "cloth"},
	{"Warrior in Golden Scale Boots, one level before plate", "WARRIOR", "Alliance", "Fury", "damage", "feet", 39, 3847, ""},
	{"Warrior in Golden Scale Boots, the level plate opens", "WARRIOR", "Horde", "Fury", "damage", "feet", 40, 3847, ""},
	{"Priest in Black Mageweave Headband, cannot wear mail or leather", "PRIEST", "Horde", "Holy", "healer", "head", 45, 10024, "cloth"},
	{"Hunter in Barbaric Gloves", "HUNTER", "Alliance", "Beast Mastery", "damage", "hands", 36, 4254, "leather"},
	{"Shaman in Azure Silk Cloak, any armor type fits a cloak", "SHAMAN", "Horde", "Enhancement", "damage", "back", 40, 7053, ""},
	{"Druid in Earthen Silk Cuffs, a cloth piece a leather class replaces", "DRUID", "Alliance", "Feral Combat", "damage", "wrist", 33, 254019, "leather"},
	{"Paladin in Mithril Coif, mail worn at the level plate opens", "PALADIN", "Alliance", "Protection", "tank", "head", 50, 7931, ""},
}

func TestOfflineBenchmarkUpgradeSetsA(t *testing.T) { upgradeSets(t, "a", upCases[:3]) }
func TestOfflineBenchmarkUpgradeSetsB(t *testing.T) { upgradeSets(t, "b", upCases[3:6]) }
func TestOfflineBenchmarkUpgradeSetsC(t *testing.T) { upgradeSets(t, "c", upCases[6:]) }

// upgradeSets: for each case the finder's candidates in the slot are among the items the rows allow the class, include every one the
// rows say must be offered, are each better than the worn item (an item level above it, or a stat gain when both carry stats) and
// come best gain first.
func upgradeSets(t *testing.T, part string, cases []upCase) {
	ds, rows := upgradesStore()
	var out []benchRow
	for _, tc := range cases {
		lvl, id := tc.level, int(tc.worn)
		c := character.Character{Name: "Bench", Class: tc.class, Faction: tc.faction, Level: &lvl,
			Profile:   &character.Profile{Role: tc.role, Focus: "leveling", Spec: tc.spec},
			Equipment: map[string]character.EquippedItem{tc.slot: {Slot: tc.slot, ItemID: &id}}}
		res, err := Find(c, ds, "", Options{Slot: tc.slot, NoSources: true})
		if err != nil {
			t.Fatal(err)
		}
		wornRow, err := ds.Get("items", tc.worn)
		if err != nil {
			t.Fatalf("%s: the worn item %d: %v", tc.label, tc.worn, err)
		}
		worn := itemOf(wornRow)
		may, must := upRef(rows, tc.class, tc.faction, tc.level, tc.slot, worn, tc.role != "damage")
		got := map[int64]bool{}
		types := map[string]bool{}
		var names, bad []string
		prev := 0.0
		for i, cd := range res.Slots[tc.slot] {
			got[cd.Item.ID] = true
			names = append(names, fmt.Sprintf("%s (%d)", cd.Item.Name, cd.Item.ItemLevel))
			if w := ArmorTypeWord(cd.Item.Class, cd.Item.Subclass); w != "" && cd.Item.Slot != 16 {
				types[w] = true
			}
			if cd.Basis == BasisItemLevel && cd.Item.ItemLevel <= worn.ItemLevel {
				bad = append(bad, fmt.Sprintf("%s is item level %d, not above the worn %d", cd.Item.Name, cd.Item.ItemLevel, worn.ItemLevel))
			}
			if cd.Basis == BasisItemLevel && cd.Item.NoStats && cd.Item.Quality < worn.Quality {
				bad = append(bad, fmt.Sprintf("%s carries no stats and is a lower quality than the worn piece, yet is offered by item level", cd.Item.Name))
			}
			if cd.Basis == BasisStats && cd.Delta <= 0 {
				bad = append(bad, cd.Item.Name+" has no stat gain")
			}
			if i > 0 && cd.Delta > prev+1e-9 {
				bad = append(bad, "not best gain first at "+cd.Item.Name)
			}
			prev = cd.Delta
		}
		var tl []string
		for w := range types {
			tl = append(tl, w)
		}
		sort.Strings(tl)
		if tc.armor != "" && strings.Join(tl, ",") != tc.armor && len(tl) > 0 {
			bad = append(bad, fmt.Sprintf("offers %v armor, the class wears %s", tl, tc.armor))
		}
		var extra, missing []string
		for k := range got {
			if !may[k] {
				extra = append(extra, nameOf(rows, k))
			}
		}
		for k := range must {
			if !got[k] {
				missing = append(missing, nameOf(rows, k))
			}
		}
		sort.Strings(extra)
		sort.Strings(missing)
		if len(extra) > 0 {
			bad = append(bad, fmt.Sprintf("offers %v the rows do not allow", extra))
		}
		if len(missing) > 0 {
			bad = append(bad, fmt.Sprintf("leaves out %v the rows allow", missing))
		}
		top := "none"
		if len(names) > 0 {
			top = names[0]
		}
		out = append(out, benchRow{fmt.Sprintf("%s: level %d %s %s upgrades for %s", tc.label, tc.level, tc.faction, strings.Title(strings.ToLower(tc.class)), tc.slot),
			fmt.Sprintf("%d items, best %s; armor %s", len(got), top, strings.Join(tl, "/")),
			fmt.Sprintf("only from the %d the rows allow, all %d that item level alone decides (above %d)", len(may), len(must), worn.ItemLevel), upSrc,
			resultIf(len(bad) == 0, strings.Join(bad, "; "))})
	}
	finish(t, "gear-upgrade-sets-"+part, "Offline gear upgrades of a worn item, against the rows ("+part+")", out)
}

func nameOf(rows []store.Row, id int64) string {
	for _, r := range rows {
		if i64(r["id"]) == id {
			return fmt.Sprintf("%v (%d)", r["name"], id)
		}
	}
	return fmt.Sprint(id)
}
