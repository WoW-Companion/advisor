package professions

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The trainer and recipe-source advice benchmark against a published dataset (WOWC_BENCH_DATASET, make
// advice-benchmark): the profession trainers the advisor names for each side, nearest first for a character in a
// given zone, the places it names for a recipe, and the skill the recipe needs, each set beside the dataset's own
// rows (trainers, trainer_spells, recipe_items, vendor_sources, recipes), and the skill-up route answers for every
// profession against the full profession_routes table. A difference caused by missing rows is listed as a data
// difference and never fails; one the advisor makes (a trainer of the other side, a trainer the tables do not hold, a
// place that is not the dataset's, a skill that is not the dataset's) fails the test.

const (
	datasetTrainersSrc = "dataset trainers"
	datasetRecipeSrc   = "dataset recipes, trainer_spells, recipe_items, vendor_sources, npcs"
)

// The zones that belong to one side only, written out here and not read from the advisor, so that a side the
// advisor gets wrong is a difference. A zone in neither list (the Barrens, Stonetalon Mountains, Tanaris, Hillsbrad
// Foothills ...) is open to both.
var (
	refAllianceZones = map[string]bool{"Stormwind City": true, "Elwynn Forest": true, "Westfall": true, "Ironforge": true, "Dun Morogh": true,
		"Loch Modan": true, "Darnassus": true, "Teldrassil": true, "Darkshore": true}
	refHordeZones = map[string]bool{"Orgrimmar": true, "Durotar": true, "Undercity": true, "Tirisfal Glades": true, "Silverpine Forest": true,
		"Mulgore": true, "Thunder Bluff": true}
)

var trainerProfessions = []string{"Alchemy", "Blacksmithing", "Cooking", "Enchanting", "Engineering", "First Aid", "Fishing", "Herbalism",
	"Leatherworking", "Mining", "Poisons", "Skinning", "Tailoring"}

// refNamedTrainer is a trainers row that names its trainer.
type refNamedTrainer struct {
	id         int64
	name, zone string
	x, y       float64
	placed     bool
}

// refGuideTrainer is what the guide trainers of profession_tiers say about a trainer's id: the side it serves and the
// zone of its place ("Tower of Azora, Elwynn Forest" is in Elwynn Forest).
func refGuideTrainer(ds store.DataStore, prof string, npc int64) (side, zone string) {
	rows, _ := ds.Filter("profession_tiers", store.Range{Column: "profession", Min: prof, Max: prof})
	for _, r := range rows {
		if asI64(r["npc_id"]) != npc || asText(r["how"]) != "trainer" {
			continue
		}
		if f := asText(r["faction"]); !strings.EqualFold(f, "both") {
			side = f
		}
		place := asText(r["place"])
		if i := strings.LastIndex(place, ","); i >= 0 {
			place = place[i+1:]
		}
		return side, strings.TrimSpace(place)
	}
	return "", ""
}

// refTrainersOf reads the trainers table for a profession and keeps the named trainers the side may use. The side of
// a trainer is the side of its zone, else the side the guide trainers of profession_tiers give it; a trainer with no
// zone of its own takes the zone of that guide place.
func refTrainersOf(t *testing.T, ds store.DataStore, prof, side string) (usable []refNamedTrainer, total, named, placed int) {
	t.Helper()
	rows, err := ds.Filter("trainers", store.Range{Column: "profession", Min: prof, Max: prof})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		total++
		name, zone := asText(r["name"]), asText(r["zone_name"])
		if name == "" {
			continue
		}
		named++
		x, okx := r["x"].(float64)
		y, oky := r["y"].(float64)
		if zone != "" && okx && oky {
			placed++
		}
		placedHere := zone != "" && okx && oky
		guideSide, guideZone := refGuideTrainer(ds, prof, asI64(r["npc_id"]))
		if zone == "" {
			zone = guideZone
		}
		if (side == "Alliance" && (refHordeZones[zone] || guideSide == "Horde")) || (side == "Horde" && (refAllianceZones[zone] || guideSide == "Alliance")) {
			continue
		}
		usable = append(usable, refNamedTrainer{asI64(r["npc_id"]), name, zone, x, y, placedHere})
	}
	sort.Slice(usable, func(i, j int) bool { return usable[i].id < usable[j].id })
	return
}

func sideChar(side string, zone string) character.Character {
	c := character.Character{Name: "Bench", Class: "MAGE", Faction: side, Level: levelOf(60)}
	if zone != "" {
		c.Location = &character.Location{Zone: zone}
	}
	return c
}

func benchDataset(t *testing.T) store.DataStore {
	t.Helper()
	dir := os.Getenv("WOWC_BENCH_DATASET")
	if dir == "" {
		t.Skip("WOWC_BENCH_DATASET is not set: run make advice-benchmark")
	}
	return store.NewDir(dir)
}

func wayNames(ways []learn.Way) []string {
	var out []string
	for _, w := range ways {
		out = append(out, w.Name)
	}
	return out
}

// plannerTrainerRow checks the "Trainer to visit" line of a profession plan: it names no trainer of the dataset that the
// other side's guide places, and says so when the dataset names none (a data gap, never a failure).
func plannerTrainerRow(t *testing.T, ds store.DataStore, side, prof string, ref []refNamedTrainer) benchRow {
	t.Helper()
	p := &planner{c: character.Character{Faction: side, Level: levelOf(60)}, ds: ds, prof: prof}
	got := p.trainerStep("Journeyman")
	allowed := map[string]bool{}
	for _, r := range ref {
		allowed[r.name] = true
	}
	rows, _ := ds.Filter("trainers", store.Range{Column: "profession", Min: prof, Max: prof})
	var bad []string
	for _, r := range rows {
		if n := asText(r["name"]); n != "" && !allowed[n] && strings.Contains(got, n) {
			// a trainer the table holds but the side may not use, unless the guide trainers name it for the side
			if g, _ := refGuideTrainer(ds, prof, asI64(r["npc_id"])); g != "" && !strings.EqualFold(g, side) {
				bad = append(bad, n+" serves the other side")
			}
		}
	}
	res := "match"
	switch {
	case len(bad) > 0:
		res = "differ: " + strings.Join(bad, "; ")
		t.Errorf("%s %s trainer line: %s", side, prof, strings.Join(bad, "; "))
	case strings.Contains(got, notNamed) || strings.Contains(got, "names no "):
		res = "differ: the dataset names no trainer for the side in this profession (a data gap)"
	}
	return benchRow{fmt.Sprintf("%s: %s plan's trainer line", side, prof), got, "a named trainer of the side; none of the other side's", datasetTrainersSrc + ", dataset profession_tiers", res}
}

// TestTrainerAdviceBenchmark: every trainable profession, for each side, then a character standing in a zone.
func TestTrainerAdviceBenchmark(t *testing.T) {
	ds := benchDataset(t)
	var out []benchRow
	for _, side := range []string{"Alliance", "Horde"} {
		for _, prof := range trainerProfessions {
			ref, total, named, placed := refTrainersOf(t, ds, prof, side)
			ways := learn.ProfessionTrainers(sideChar(side, ""), ds, nil, prof)
			byName := map[string]refNamedTrainer{}
			for _, r := range ref {
				byName[r.name] = r
			}
			var bad []string
			for _, w := range ways {
				r, ok := byName[w.Name]
				switch {
				case !ok:
					bad = append(bad, w.Name+" is not a trainer of the dataset for this side")
				case r.placed && (w.Zone != r.zone || !w.HasXY || w.X != r.x || w.Y != r.y):
					bad = append(bad, fmt.Sprintf("%s is at %s (%.1f, %.1f) in the dataset", w.Name, r.zone, r.x, r.y))
				case !r.placed && w.Zone != "" && w.Zone != r.zone:
					bad = append(bad, w.Name+" is placed where the dataset places nobody")
				}
				if !strings.Contains(w.Line, w.Name) {
					bad = append(bad, "the line does not name "+w.Name)
				}
			}
			if want := min(len(ref), learn.MaxWays); len(ways) != want {
				bad = append(bad, fmt.Sprintf("%d trainer(s) named, the dataset has %d named for the side (at most %d are listed)", len(ways), len(ref), learn.MaxWays))
			}
			res := "match"
			if len(bad) > 0 {
				res = "differ: " + strings.Join(bad, "; ")
				t.Errorf("%s %s: %s", side, prof, strings.Join(bad, "; "))
			}
			advisor := "no trainer named"
			if len(ways) > 0 {
				advisor = strings.Join(wayNames(ways), ", ")
			}
			var refNames []string
			for _, r := range ref {
				refNames = append(refNames, r.name)
			}
			reference := fmt.Sprintf("%d named trainer(s) for the side", len(ref))
			if len(refNames) > 0 {
				reference += ": " + strings.Join(refNames, ", ")
			}
			out = append(out, benchRow{fmt.Sprintf("%s: %s trainers", side, prof), advisor, reference, datasetTrainersSrc, res})
			out = append(out, plannerTrainerRow(t, ds, side, prof, ref))
			if side == "Alliance" {
				// the table is the same for both sides: its gaps are listed once, in the Alliance pass
				res = "match"
				if named < total || placed < named {
					res = fmt.Sprintf("differ: %d of %d trainer rows have no name, %d of the %d named have no zone or coordinates (a data gap)", total-named, total, named-placed, named)
				}
				out = append(out, benchRow{prof + ": trainer rows complete", fmt.Sprintf("%d rows", total), "every row has a name, a zone and coordinates", datasetTrainersSrc, res})
			}
		}
	}
	// a character in a zone is sent to that zone's trainer first
	for _, tc := range []struct{ side, zone, prof string }{
		{"Horde", "Orgrimmar", "Alchemy"}, {"Horde", "Undercity", "Alchemy"}, {"Horde", "Orgrimmar", "Mining"}, {"Horde", "Orgrimmar", "Skinning"}, {"Horde", "Undercity", "Mining"},
		{"Horde", "Undercity", "Blacksmithing"}, {"Horde", "Tirisfal Glades", "Fishing"}, {"Horde", "Thunder Bluff", "Skinning"},
		{"Horde", "Orgrimmar", "Tailoring"}, {"Horde", "Undercity", "Tailoring"}, {"Alliance", "Elwynn Forest", "Blacksmithing"},
		{"Alliance", "Stormwind City", "Tailoring"}, {"Alliance", "Dun Morogh", "Fishing"}, {"Alliance", "Ironforge", "Herbalism"},
		{"Alliance", "Elwynn Forest", "Fishing"}, {"Alliance", "Stormwind City", "Leatherworking"},
	} {
		ref, _, _, _ := refTrainersOf(t, ds, tc.prof, tc.side)
		var here []string
		for _, r := range ref {
			if r.zone == tc.zone {
				here = append(here, r.name)
			}
		}
		ways := learn.ProfessionTrainers(sideChar(tc.side, tc.zone), ds, nil, tc.prof)
		got, firstZone := "no trainer named", ""
		if len(ways) > 0 {
			got, firstZone = ways[0].Name+" in "+ways[0].Zone, ways[0].Zone
		}
		res := "match"
		if len(here) > 0 && firstZone != tc.zone {
			res = "differ: the dataset has a trainer in " + tc.zone + " and the advisor names another first"
			t.Errorf("%s in %s, %s: %s", tc.side, tc.zone, tc.prof, res)
		}
		reference := "no named " + tc.prof + " trainer in " + tc.zone + ": any order"
		if len(here) > 0 {
			reference = "first: " + strings.Join(here, " or ") + " in " + tc.zone
		}
		out = append(out, benchRow{fmt.Sprintf("%s in %s: nearest %s trainer", tc.side, tc.zone, tc.prof), got, reference, datasetTrainersSrc, res})
	}
	out = append(out, continentPlacedRow(t, ds))
	printCounts("trainers", out)
	writeBenchTable(t, "Profession trainer advice (every profession and side, then a character in a zone)", out)
}

// continentPlacedRow counts the named trainers the table places on a continent map: their coordinates are not a zone's.
func continentPlacedRow(t *testing.T, ds store.DataStore) benchRow {
	t.Helper()
	rows, err := ds.Filter("trainers", store.Range{Column: "npc_id", Min: int64(0), Max: int64(1 << 40)})
	if err != nil {
		t.Fatal(err)
	}
	var onContinent []string
	placed := 0
	for _, r := range rows {
		if asText(r["name"]) == "" || r["zone_id"] == nil {
			continue
		}
		placed++
		id := asI64(r["zone_id"])
		if ms, _ := ds.Filter("ui_maps", store.Range{Column: "ui_map_id", Min: id, Max: id}); len(ms) > 0 && asText(ms[0]["type"]) == "continent" {
			onContinent = append(onContinent, asText(r["name"])+" ("+asText(r["profession"])+") on the "+asText(r["zone_name"])+" map")
		}
	}
	res := "match"
	if len(onContinent) > 0 {
		res = "differ: " + strings.Join(onContinent, "; ") + ": the coordinates are the continent map's, not a zone's (a data gap)"
	}
	return benchRow{"trainer rows placed on a zone map", fmt.Sprintf("%d placed trainers", placed), "every placed trainer is on a zone map (ui_maps type zone)", datasetTrainersSrc + ", dataset ui_maps", res}
}

// refSourceTrainers lists the named trainers of the dataset's trainer_spells rows for a spell.
func refSourceTrainers(t *testing.T, ds store.DataStore, spell int64) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	rows, _ := ds.Filter("trainer_spells", store.Range{Column: "spell_id", Min: spell, Max: spell})
	for _, r := range rows {
		ns, _ := ds.Filter("trainers", store.Range{Column: "npc_id", Min: asI64(r["npc_id"]), Max: asI64(r["npc_id"])})
		for _, n := range ns {
			if asText(n["name"]) != "" {
				out[asText(n["name"])] = true
			}
		}
	}
	return out
}

// refSourceVendors lists the named vendors that sell an item (vendor_sources, named by npcs).
func refSourceVendors(ds store.DataStore, item int64) map[string]bool {
	out := map[string]bool{}
	rows, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: item, Max: item})
	for _, r := range rows {
		if n, err := ds.Get("npcs", asI64(r["npc_id"])); err == nil && asText(n["name"]) != "" {
			out[asText(n["name"])] = true
		}
	}
	return out
}

// vendorNamesRow counts the vendors of vendor_sources that npcs names: a vendor with no name cannot be named.
func vendorNamesRow(t *testing.T, ds store.DataStore) benchRow {
	t.Helper()
	rows, err := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: int64(1), Max: int64(1 << 40)})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
	named := 0
	for _, r := range rows {
		id := asI64(r["npc_id"])
		if seen[id] {
			continue
		}
		seen[id] = true
		if n, err := ds.Get("npcs", id); err == nil && asText(n["name"]) != "" {
			named++
		}
	}
	res := "match"
	if named < len(seen) {
		res = fmt.Sprintf("differ: %d of %d vendors have no name in npcs (a data gap): no vendor of a pattern can be named", len(seen)-named, len(seen))
	}
	return benchRow{"vendors of vendor_sources named", fmt.Sprintf("%d vendors", len(seen)), "every vendor has a name in npcs", "dataset vendor_sources, npcs", res}
}

// TestRecipeSourceAdviceBenchmark: where each crafting profession's recipes are learnt, and the skill they need. Per
// profession one recipe a trainer teaches (the third by spell id of those at skill 20 and up that a named trainer teaches, else a trainer the dataset does not name) and one recipe a vendor's pattern teaches (a named vendor when the dataset has one).
func TestRecipeSourceAdviceBenchmark(t *testing.T) {
	ds := benchDataset(t)
	var out []benchRow
	c := sideChar("", "")
	for _, prof := range []string{"Alchemy", "Blacksmithing", "Cooking", "Enchanting", "Engineering", "First Aid", "Leatherworking", "Tailoring"} {
		rows, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: prof, Max: prof})
		if err != nil || len(rows) == 0 {
			t.Fatalf("%s: no recipes: %v", prof, err)
		}
		sort.Slice(rows, func(i, j int) bool { return asI64(rows[i]["spell_id"]) < asI64(rows[j]["spell_id"]) })
		var trainerRows, itemRows, trainerNamed, itemNamed []store.Row
		for _, r := range rows {
			spell, learnSkill := asI64(r["spell_id"]), asI64(r["learn_skill"])
			switch strings.ToLower(asText(r["learned_from"])) {
			case "trainer":
				if ts, _ := ds.Filter("trainer_spells", store.Range{Column: "spell_id", Min: spell, Max: spell}); learnSkill >= 20 && len(ts) > 0 {
					trainerRows = append(trainerRows, r)
					if len(refSourceTrainers(t, ds, spell)) > 0 {
						trainerNamed = append(trainerNamed, r)
					}
				}
			case "item":
				its, _ := ds.Filter("recipe_items", store.Range{Column: "teaches_spell_id", Min: spell, Max: spell})
				for _, it := range its {
					if vs, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: asI64(it["item_id"]), Max: asI64(it["item_id"])}); len(vs) > 0 {
						itemRows = append(itemRows, r)
						if len(refSourceVendors(ds, asI64(it["item_id"]))) > 0 {
							itemNamed = append(itemNamed, r)
						}
						break
					}
				}
			}
		}
		if len(trainerRows) == 0 || len(itemRows) == 0 {
			t.Fatalf("%s: %d trainer and %d vendor-pattern recipes with a source row: nothing to sample", prof, len(trainerRows), len(itemRows))
		}
		// prefer a recipe whose source the dataset names, so the advisor's naming is what is checked
		if len(trainerNamed) > 0 {
			trainerRows = trainerNamed
		}
		if len(itemNamed) > 0 {
			itemRows = itemNamed
		}
		for _, pick := range []struct {
			kind string
			row  store.Row
		}{{"trainer recipe", trainerRows[min(2, len(trainerRows)-1)]}, {"vendor pattern recipe", itemRows[min(2, len(itemRows)-1)]}} {
			r := pick.row
			spell, name := asI64(r["spell_id"]), asText(r["name"])
			res := learn.Recipe(c, ds, nil, r)
			label := fmt.Sprintf("%s: where to learn %s (%s)", prof, name, pick.kind)
			var bad []string
			var gotNames []string
			var want map[string]bool
			if pick.kind == "trainer recipe" {
				want = refSourceTrainers(t, ds, spell)
			} else {
				want = map[string]bool{}
				its, _ := ds.Filter("recipe_items", store.Range{Column: "teaches_spell_id", Min: spell, Max: spell})
				for _, it := range its {
					for n := range refSourceVendors(ds, asI64(it["item_id"])) {
						want[n] = true
					}
				}
			}
			wantKind := map[string]string{"trainer recipe": learn.Trainer, "vendor pattern recipe": learn.Vendor}[pick.kind]
			for _, w := range res.Ways {
				if w.Kind != wantKind {
					continue
				}
				gotNames = append(gotNames, w.Name)
				if !want[w.Name] {
					bad = append(bad, w.Name+" does not "+map[string]string{learn.Trainer: "teach", learn.Vendor: "sell"}[wantKind]+" it in the dataset")
				}
			}
			if len(gotNames) == 0 && len(want) > 0 {
				bad = append(bad, "no "+wantKind+" named, the dataset names "+fmt.Sprint(len(want)))
			}
			var wantNames []string
			for n := range want {
				wantNames = append(wantNames, n)
			}
			sort.Strings(wantNames)
			result := "match"
			if len(bad) > 0 {
				result = "differ: " + strings.Join(bad, "; ")
				t.Errorf("%s: %s", label, strings.Join(bad, "; "))
			} else if len(want) == 0 {
				result = "differ: the dataset lists the source of this recipe but names nobody (a data gap); the advisor names no one"
			}
			advisor := "none named"
			if len(gotNames) > 0 {
				advisor = strings.Join(gotNames, ", ")
			}
			out = append(out, benchRow{label, advisor, "named in the dataset: " + strings.Join(wantNames, ", "), datasetRecipeSrc, result})

			// the skill the recipe needs
			learnSkill := asI64(r["learn_skill"])
			result = "match"
			var gate string
			switch {
			case learnSkill > 1 && int64(res.Gate.Skill) != learnSkill:
				result = fmt.Sprintf("differ: the dataset's learn skill is %d", learnSkill)
				t.Errorf("%s: gate %d, dataset %d", label, res.Gate.Skill, learnSkill)
			case learnSkill <= 1 && res.Gate.Skill > 1:
				result = "differ: the dataset holds no learn skill above 1"
				t.Errorf("%s: gate %d, dataset %d", label, res.Gate.Skill, learnSkill)
			}
			gate = fmt.Sprintf("skill %d", res.Gate.Skill)
			if res.Gate.Skill <= 1 {
				gate = "no skill stated"
			}
			out = append(out, benchRow{fmt.Sprintf("%s: skill to learn %s", prof, name), gate, fmt.Sprintf("learn_skill %d (%s)", learnSkill, asText(r["learn_skill_source"])), "dataset recipes", result})
		}
	}
	out = append(out, vendorNamesRow(t, ds))
	printCounts("recipe-sources", out)
	writeBenchTable(t, "Recipe source and skill advice (one trainer recipe and one vendor pattern per profession)", out)
}

// routeAllCases are the skill-up answers checked against the full profession_routes table: every profession at four skills.
func routeAllCases() []routeCase {
	var cs []routeCase
	for _, p := range []string{"Alchemy", "Blacksmithing", "Cooking", "Enchanting", "Engineering", "First Aid", "Fishing", "Herbalism", "Leatherworking", "Mining", "Skinning", "Tailoring"} {
		for _, s := range []int{1, 100, 200, 280} {
			cs = append(cs, routeCase{p, s})
		}
	}
	return cs
}

// TestRouteAdviceBenchmarkFull: the skill-up answers beside the full dataset's profession_routes rows.
func TestRouteAdviceBenchmarkFull(t *testing.T) {
	ds := benchDataset(t)
	out := routeAnswerRows(t, ds, routeAllCases(), false)
	for _, r := range out {
		if r.result != "match" {
			t.Errorf("%s: advisor %q, dataset %q", r.check, r.advisor, r.reference)
		}
	}
	printCounts("routes-full", out)
	writeBenchTable(t, "Skill-up route answers against the full profession_routes table", out)
}
