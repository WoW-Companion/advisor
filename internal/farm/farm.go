// Package farm lists the creatures and objects that drop an item, ranked for a captured character,
// from the dataset's loot_sources and npcs tables. The rules are in docs/farm.md.
package farm

import (
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// Spot is one creature or object that drops the item.
type Spot struct {
	Kind string // creature or object
	ID   int64
	Name string // empty when the dataset has no name
	// Everloot is true when the name comes from Everloot's drop rows (npcs.name_source).
	Everloot bool
	MinLevel *int
	MaxLevel *int
	// InRange is true when the level range is known and overlaps the character's level window.
	InRange bool
	// Zone is empty when unknown; ZoneSource then is too. An ore or herb node's Zone lists the zones the dataset's gathering_nodes
	// reports it in, the most reported first.
	Zone       string
	ZoneSource string
	// Skill is "Mining 65" or "Herbalism 1" for an object that is an ore or herb node the dataset's gathering_nodes holds; empty otherwise.
	Skill string
	// Chance is 100 * drops / kills over the source's loot windows; nil when kills is zero or
	// unrecorded.
	Chance *float64
	Kills  int64
	Drops  int64
}

func i64(v any) int64 { n, _ := v.(int64); return n }

func str(v any) string { s, _ := v.(string); return s }

func optInt(v any) *int {
	n, ok := v.(int64)
	if !ok {
		return nil
	}
	i := int(n)
	return &i
}

// IsCrafted is true for a loot_sources kind that is a recipe or other crafting source, not a drop.
func IsCrafted(kind string) bool {
	k := strings.ToLower(kind)
	return strings.Contains(k, "craft") || strings.Contains(k, "recipe") || strings.Contains(k, "spell")
}

// Spots returns the creatures and objects that drop itemID, one per source, in-range sources
// first, then by drop chance (unknown last), then by kind and id. Rows of one source are summed.
// Crafted sources are left out (see Crafted); a missing table or no rows gives none.
func Spots(c character.Character, ds store.DataStore, itemID int64) []Spot {
	rows, err := ds.Filter("loot_sources", store.Range{Column: "item_id", Min: itemID, Max: itemID})
	if err != nil {
		return nil
	}
	type key struct {
		kind string
		id   int64
	}
	byKey := map[key]*Spot{}
	var out []*Spot
	for _, row := range rows {
		kind := str(row["source_kind"])
		if kind != "creature" && kind != "object" {
			continue
		}
		k := key{kind, i64(row["source_id"])}
		s := byKey[k]
		if s == nil {
			s = &Spot{Kind: kind, ID: k.id}
			byKey[k] = s
			out = append(out, s)
		}
		s.Kills += i64(row["kills"])
		s.Drops += i64(row["drops"])
	}
	level := c.Level
	res := make([]Spot, 0, len(out))
	for _, s := range out {
		if s.Kills > 0 {
			p := 100 * float64(s.Drops) / float64(s.Kills)
			s.Chance = &p
		}
		if s.Kind == "object" {
			nodeOf(ds, s)
		}
		if s.Kind == "creature" {
			if n, err := ds.Get("npcs", s.ID); err == nil {
				s.Name = str(n["name"])
				s.Everloot = gear.FromEverloot(n["name_source"])
				s.MinLevel, s.MaxLevel = optInt(n["min_level"]), optInt(n["max_level"])
				if z := str(n["zone_name"]); z != "" {
					s.Zone = z
					s.ZoneSource = str(n["zone_source"])
					if s.ZoneSource == "" {
						s.ZoneSource = "npcs.zone_name"
					}
				}
			}
		}
		lo, hi := s.MinLevel, s.MaxLevel
		if lo == nil {
			lo = hi
		}
		if hi == nil {
			hi = lo
		}
		s.InRange = level != nil && lo != nil && *hi >= *level-gear.SourceBelow && *lo <= *level+gear.SourceAbove
		res = append(res, *s)
	}
	sort.SliceStable(res, func(i, j int) bool {
		a, b := res[i], res[j]
		if a.InRange != b.InRange {
			return a.InRange
		}
		if (a.Chance != nil) != (b.Chance != nil) {
			return a.Chance != nil
		}
		if a.Chance != nil && *a.Chance != *b.Chance {
			return *a.Chance > *b.Chance
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.ID < b.ID
	})
	return res
}

// maxNodeZones is how many zones a node's line lists; the rest are counted.
const maxNodeZones = 5

// nodeOf names an ore or herb node and lists its zones and the skill it needs, from gathering_nodes (Mining and Herbalism nodes the loot windows
// saw): the loot rows say only "object 1731", and the npcs table holds no objects. A row with no skill is a localized or partial row and is left out,
// as the gathering answers leave it out. A node the table lacks keeps no name, zone or skill.
func nodeOf(ds store.DataStore, s *Spot) {
	rows, err := ds.Filter("gathering_nodes", store.Range{Column: "node_id", Min: s.ID, Max: s.ID})
	if err != nil {
		return
	}
	reports := map[string]int64{}
	var zones []string
	skill := int64(0)
	for _, r := range rows {
		sk := i64(r["skill_required"])
		if sk <= 0 || str(r["name"]) == "" {
			continue
		}
		if s.Name == "" {
			s.Name = str(r["name"])
		}
		if prof := str(r["profession"]); s.Skill == "" && prof != "" {
			s.Skill = prof
		}
		if skill == 0 || sk < skill {
			skill = sk
		}
		if z := str(r["zone_name"]); z != "" {
			if _, seen := reports[z]; !seen {
				zones = append(zones, z)
			}
			reports[z] += i64(r["reporters"]) + 1
		}
	}
	if s.Name == "" {
		return
	}
	if s.Skill != "" {
		s.Skill += " " + itoa(skill)
	}
	sort.SliceStable(zones, func(i, j int) bool {
		return reports[zones[i]] > reports[zones[j]] || reports[zones[i]] == reports[zones[j]] && zones[i] < zones[j]
	})
	if len(zones) > maxNodeZones {
		more := len(zones) - maxNodeZones
		zones = append(zones[:maxNodeZones], "and "+itoa(int64(more))+" more")
	}
	if len(zones) > 0 {
		s.Zone, s.ZoneSource = strings.Join(zones, ", "), "gathering_nodes"
	}
}

// Crafted is true when the dataset lists a crafting source for the item, which profession_plan
// covers instead.
func Crafted(ds store.DataStore, itemID int64) bool {
	rows, err := ds.Filter("loot_sources", store.Range{Column: "item_id", Min: itemID, Max: itemID})
	if err != nil {
		return false
	}
	for _, r := range rows {
		if IsCrafted(str(r["source_kind"])) {
			return true
		}
	}
	return false
}

// Resolve turns an item id or name into an item id and name. A name is matched exactly, then by
// prefix, through the dataset's name index; otherwise it returns the candidate names and id 0.
func Resolve(ds store.DataStore, text string) (id int64, name string, candidates []string) {
	text = strings.TrimSpace(text)
	if n, err := strconv.ParseInt(text, 10, 64); err == nil && n > 0 {
		row, err := ds.Get("items", n)
		if err != nil {
			return 0, "", nil
		}
		return n, str(row["name"]), nil
	}
	return names.Resolve(ds, names.Items, text)
}

// Elsewhere is the line for an item no creature or object drops that the dataset still lists a source of: how many vendors sell it (the dataset
// names none of them or their town) and whether a quest rewards it. "" when it lists neither. A vendor's stock and a quest reward are no
// drop, so the farm answer must not leave them out when it says nothing drops the item.
func Elsewhere(ds store.DataStore, itemID int64) string {
	rows, err := ds.Filter("loot_sources", store.Range{Column: "item_id", Min: itemID, Max: itemID})
	if err != nil {
		return ""
	}
	vendors, quests := map[int64]bool{}, map[int64]bool{}
	for _, r := range rows {
		switch str(r["source_kind"]) {
		case "sold by":
			vendors[i64(r["source_id"])] = true
		case "quest reward":
			quests[i64(r["source_id"])] = true
		}
	}
	var parts []string
	if n := len(vendors); n == 1 {
		parts = append(parts, "a vendor sells it (the dataset names no vendor or town)")
	} else if n > 1 {
		parts = append(parts, itoa(int64(n))+" vendors sell it (the dataset names none of them or their town)")
	}
	if n := len(quests); n == 1 {
		parts = append(parts, "a quest rewards it")
	} else if n > 1 {
		parts = append(parts, itoa(int64(n))+" quests reward it")
	}
	if len(parts) == 0 {
		return ""
	}
	return "It is no drop, though: " + strings.Join(parts, " and ") + ".\n"
}
