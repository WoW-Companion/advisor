package questie

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Forever's zone tables beside areaIdToUiMapId.lua: the zone enum (NAME = areaId) and the
// subzone-to-parent table ([subArea] = parentArea). Both are read as text, never run, and only fill what
// the area table's own comments leave unnamed, so a zone new to the game (one the dataset does not have
// yet) still has a name, a UI map and a parent.

var enumLine = regexp.MustCompile(`^\s*\[?"?([A-Z][A-Z0-9_]*)"?\]?\s*=\s*(\d+)\s*,?`)

var smallWords = map[string]bool{"of": true, "the": true, "and": true, "in": true, "on": true, "to": true, "a": true}

// enumName turns an enum key such as RIVERGLADES_THE_FORBIDDING_SEA into "Riverglades The Forbidding Sea"
// style words: capitalised, with the small connectors left lower-case inside.
func enumName(key string) string {
	ws := strings.Split(strings.ToLower(key), "_")
	for i, w := range ws {
		if w == "" || (i > 0 && smallWords[w]) {
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		ws[i] = string(r)
	}
	return strings.Join(ws, " ")
}

// parseZoneEnum reads the zone enum: area id to display name.
func parseZoneEnum(path string) map[int]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[int]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := enumLine.FindStringSubmatch(sc.Text()); m != nil {
			id, _ := strconv.Atoi(m[2])
			out[id] = enumName(m[1])
		}
	}
	return out
}

// parseSubZoneParents reads the subzone-to-parent table: subzone area id to its parent area id.
func parseSubZoneParents(path string) map[int]int {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[int]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := areaLine.FindStringSubmatch(sc.Text()); m != nil {
			sub, _ := strconv.Atoi(m[1])
			parent, _ := strconv.Atoi(m[2])
			if sub != parent {
				out[sub] = parent
			}
		}
	}
	return out
}

// readZoneTables reads the enum and the parent table from the install around the baked TOC.
func readZoneTables(toc string) (names map[int]string, parents map[int]int) {
	base := filepath.Dir(toc)
	names = map[int]string{}
	for _, b := range []string{base, filepath.Join(base, "support", "Forever")} {
		for id, n := range parseZoneEnum(filepath.Join(b, "src", "corrections", "enum", "zones.lua")) {
			if _, ok := names[id]; !ok {
				names[id] = n
			}
		}
	}
	return names, parseSubZoneParents(filepath.Join(base, "support", "Forever", "Zones", "subZoneToParentZone.lua"))
}

// fillZones names the areas the area table's comments leave unnamed and adds the enum's and parent
// table's areas it lacks. A subzone takes its parent's UI map and zone name; an area with no parent is
// a zone named by the enum. The area table's own names always win.
func fillZones(areas map[int]Area, names map[int]string, parents map[int]int) {
	if areas == nil {
		return
	}
	zoneOf := func(id int) (string, int) {
		seen := map[int]bool{}
		for !seen[id] {
			seen[id] = true
			p, ok := parents[id]
			if !ok {
				break
			}
			id = p
		}
		if a, ok := areas[id]; ok && a.Zone != "" && a.Sub == "" {
			return a.Zone, a.UIMap
		}
		if n, ok := names[id]; ok {
			return n, areas[id].UIMap
		}
		return "", areas[id].UIMap
	}
	ids := map[int]bool{}
	for id := range names {
		ids[id] = true
	}
	for id := range parents {
		ids[id] = true
	}
	for id := range ids {
		a, have := areas[id]
		if have && a.Zone != "" {
			continue
		}
		zone, ui := zoneOf(id)
		if _, isSub := parents[id]; isSub {
			if zone == "" {
				continue
			}
			if a.UIMap == 0 {
				a.UIMap = ui
			}
			if a.UIMap == 0 {
				continue
			}
			a.Sub, a.Zone = names[id], zone
			if rest, ok := strings.CutPrefix(a.Sub, zone+" "); ok && rest != "" {
				r := []rune(rest) // the enum prefixes a subzone with its zone: RIVERGLADES_THE_FORBIDDING_SEA
				r[0] = unicode.ToUpper(r[0])
				a.Sub = string(r)
			}
			if a.Sub == zone {
				a.Sub = ""
			}
			areas[id] = a
			continue
		}
		if a.UIMap == 0 || names[id] == "" {
			continue
		}
		a.Zone = names[id]
		areas[id] = a
	}
}

// KnowsPlace reports whether QuestieDB names the place: a zone, subzone, dungeon or NPC, by exact name
// (case aside).
func (ix *Index) KnowsPlace(name string) bool {
	n := strings.TrimSpace(name)
	if ix == nil || n == "" {
		return false
	}
	for _, a := range ix.Areas {
		if strings.EqualFold(a.Zone, n) || strings.EqualFold(a.Sub, n) {
			return true
		}
	}
	for _, d := range ix.Dungeons {
		if strings.EqualFold(d.Name, n) {
			return true
		}
	}
	for _, e := range ix.Npcs {
		if strings.EqualFold(e.Name, n) {
			return true
		}
	}
	return false
}

// ZoneForMap is the zone's name for a UI map id and, when the map is only a subzone's, the subzone's name;
// "" when QuestieDB names no zone on it. A zone-level area wins over a subzone's.
func (ix *Index) ZoneForMap(m int) (zone, sub string) {
	if ix == nil || m == 0 {
		return "", ""
	}
	ids := make([]int, 0, 4)
	for id, a := range ix.Areas {
		if a.UIMap == m && a.Zone != "" {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	for _, id := range ids {
		if a := ix.Areas[id]; a.Sub == "" {
			return a.Zone, ""
		}
	}
	if len(ids) > 0 {
		a := ix.Areas[ids[0]]
		return a.Zone, a.Sub
	}
	return "", ""
}
