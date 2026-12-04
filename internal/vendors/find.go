package vendors

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/store"
)

// Kinds a Search can look for.
const (
	KindVendor  = "vendor"
	KindTrainer = "trainer"
	KindFlight  = "flight"
	// The service NPCs the player's QuestieDB flags: an innkeeper, a gear repairer, a stable master and a battlemaster.
	KindInn          = "inn"
	KindRepair       = "repair"
	KindStable       = "stable"
	KindBattlemaster = "battlemaster"
)

// MaxFound is how many NPCs a search lists; MaxSells is how many goods each one names.
const (
	MaxFound = 5
	MaxSells = 6
)

// Query is one who-sells question. Text is a keyword, an item name or a subname word ("poison",
// "Shady Goods", "reagents"); empty lists the NPCs of the kind in Zone.
type Query struct {
	Text    string
	Zone    string
	Kind    string // vendor (default), trainer or flight
	Faction string // the player's faction; "" lists both
	At      questie.Where
	// Observed are the vendors the player's characters opened (Seen.Vendors), searched beside the dataset and
	// QuestieDB and merged by npc id; use ObservedOf to collect them.
	Observed []character.SeenVendor
}

// ObservedOf is the vendors every one of the characters opened.
func ObservedOf(chars ...character.Character) []character.SeenVendor {
	var out []character.SeenVendor
	for _, c := range chars {
		if c.Seen != nil {
			out = append(out, c.Seen.Vendors...)
		}
	}
	return out
}

// Found is one NPC the search matched.
type Found struct {
	NPCID   int64   `json:"npc_id"`
	Name    string  `json:"name"`
	Sub     string  `json:"subname,omitempty" jsonschema:"the NPC's title, such as Shady Goods"`
	Zone    string  `json:"zone,omitempty"`
	Subzone string  `json:"subzone,omitempty"`
	X       float64 `json:"x,omitempty"`
	Y       float64 `json:"y,omitempty"`
	HasXY   bool    `json:"has_coordinates"`
	Faction string  `json:"faction,omitempty" jsonschema:"Alliance, Horde, or empty for a vendor both factions can use"`
	// FactionKnown is true when a source holds the NPC's side: QuestieDB (an empty side there is a vendor both sides use) or the NPC row.
	FactionKnown bool     `json:"faction_known" jsonschema:"false when no data says which side can use the NPC; Faction is then empty"`
	Sells        []string `json:"sells,omitempty"`
	Questie      bool     `json:"from_questie" jsonschema:"the place or the subname was read from the player's QuestieDB"`
	Observed     bool     `json:"observed,omitempty" jsonschema:"true when one of the player's characters opened this vendor's shop"`
	rank         int
	dist         float64
	matched      map[string]bool
}

// Result is a search's answer: the NPCs (nearest first), the line to say, and Gap when nothing matched.
type Result struct {
	Found []Found `json:"found"`
	Text  string  `json:"text"`
	Gap   string  `json:"gap,omitempty" jsonschema:"set when nothing matched: the data that holds no such NPC"`
}

var stopWords = map[string]bool{"a": true, "an": true, "the": true, "in": true, "at": true, "for": true, "of": true, "to": true, "any": true, "is": true,
	"there": true, "here": true, "who": true, "which": true, "where": true, "vendor": true, "vendors": true, "seller": true, "sellers": true,
	"sells": true, "sell": true, "merchant": true, "merchants": true, "shop": true, "store": true, "trainer": true, "trainers": true,
	"flight": true, "master": true, "path": true, "and": true, "buy": true, "can": true, "i": true,
	"inn": true, "innkeeper": true, "innkeepers": true, "stable": true, "stables": true, "battlemaster": true, "battlemasters": true,
	"repair": true, "repairs": true, "nearest": true, "closest": true}

// serviceWords name a service NPC in a keyword, for a find_vendor call that gives no kind ("innkeeper" in Goldshire, "flight master" in Westfall).
var serviceWords = []struct {
	re   *regexp.Regexp
	kind string
}{
	{regexp.MustCompile(`\binn(?:keepers?)?\b`), KindInn},
	{regexp.MustCompile(`\bstable ?(?:masters?|keepers?)\b|\bstables?\b`), KindStable},
	{regexp.MustCompile(`\bbattle ?masters?\b`), KindBattlemaster},
	{regexp.MustCompile(`\brepair\w*\b|\barmou?rers?\b`), KindRepair},
	{regexp.MustCompile(`\bflight ?(?:masters?|paths?|points?)\b|\bflightmasters?\b`), KindFlight},
}

// kindOf is the kind a search looks for: the one asked, or when none is asked (or the default vendor) the service its keywords name.
func kindOf(kind, text string) string {
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind != "" && kind != KindVendor {
		return kind
	}
	lower := strings.ToLower(text)
	for _, w := range serviceWords {
		if w.re.MatchString(lower) {
			return w.kind
		}
	}
	return cmp.Or(kind, KindVendor)
}

// flagTerms are the keywords an NPC's own vendor type answers when the install's flavor has such a bit
// (the classic-era layout has none): a poison vendor sells poison goods whatever its subname says. Without
// the bit a keyword is matched by name, subname and the items sold (the dataset's vendor_sources).
var flagTerms = map[string]int{"poison": questie.FlagVendorPoison, "poisons": questie.FlagVendorPoison, "reagent": questie.FlagVendorReagent,
	"reagents": questie.FlagVendorReagent, "food": questie.FlagVendorFood, "ammo": questie.FlagVendorAmmo}

// professionWords map a keyword that names a profession or its goods to the dataset's skill line: a vendor
// of that profession's reagents answers it ("poison vendor" is a vendor of the Poisons reagents).
var professionWords = map[string]string{"poison": "Poisons", "poisons": "Poisons", "alchemy": "Alchemy", "alchemist": "Alchemy",
	"tailoring": "Tailoring", "tailor": "Tailoring", "enchanting": "Enchanting", "enchanter": "Enchanting",
	"leatherworking": "Leatherworking", "leatherworker": "Leatherworking", "blacksmithing": "Blacksmithing",
	"blacksmith": "Blacksmithing", "engineering": "Engineering", "engineer": "Engineering", "cooking": "Cooking", "cook": "Cooking"}

func keywords(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '\'') }) {
		if !stopWords[w] {
			out = append(out, w)
		}
	}
	return out
}

// dropSupplyNoise removes "supplies" and "supply" from a question that already names a profession ("tailoring
// supplies"): the profession word carries the meaning.
func dropSupplyNoise(terms []string) []string {
	named := false
	for _, t := range terms {
		named = named || professionWords[t] != ""
	}
	if !named {
		return terms
	}
	var out []string
	for _, t := range terms {
		if t != "supplies" && t != "supply" {
			out = append(out, t)
		}
	}
	return out
}

// reagentItems are the items the recipes of the skill line use, from the dataset's recipes and recipe_reagents.
func reagentItems(ds store.DataStore, line string) map[int64]bool {
	out := map[int64]bool{}
	recipes, err := ds.Filter("recipes", store.Range{Column: "skill_line_name", Min: line, Max: line})
	if err != nil {
		return out
	}
	spells := map[int64]bool{}
	for _, r := range recipes {
		spells[i64(r["spell_id"])] = true
	}
	reag, _ := ds.Filter("recipe_reagents", store.Range{Column: "spell_id"})
	for _, r := range reag {
		if spells[i64(r["spell_id"])] {
			out[i64(r["reagent_item_id"])] = true
		}
	}
	return out
}

func zoneIs(have, want string) bool {
	have, want = strings.ToLower(strings.TrimSpace(have)), strings.ToLower(strings.TrimSpace(want))
	return have != "" && want != "" && (have == want || strings.Contains(have, want) || strings.Contains(want, have))
}

func f64(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	}
	return 0, false
}

func open(npc, side string) bool {
	n, c := strings.ToLower(strings.TrimSpace(npc)), strings.ToLower(strings.TrimSpace(side))
	switch n {
	case "", "neutral", "both", "ah", "ha":
		return true
	case "a":
		n = "alliance"
	case "h":
		n = "horde"
	}
	return c == "" || n == c
}

// Search finds NPCs of the kind for the query, from the dataset's vendor offers and NPC rows and from
// the player's QuestieDB (its subnames and vendor types). Either source may be nil.
func Search(ds store.DataStore, qx *questie.Index, q Query) Result {
	q.Kind = kindOf(q.Kind, q.Text)
	res := search(ds, qx, q, keywords(q.Text))
	if len(res.Found) > 0 {
		return res
	}
	all := keywords(q.Text)
	if q.Zone == "" {
		// "poison vendor in Booty Bay" with no separate zone: the longest tail of the words that names a place with a match.
		for n := min(3, len(all)-1); n >= 1; n-- {
			zq := q
			zq.Zone = strings.Join(all[len(all)-n:], " ")
			if r := search(ds, qx, zq, all[:len(all)-n]); len(r.Found) > 0 {
				return r
			}
		}
	}
	return withUnnamedOffers(ds, q, all, res)
}

// withUnnamedOffers replaces the "no vendor" line of a search that found none with what the dataset does hold: the vendor offers it lists for an item the
// keywords name, though it names no vendor (so the line says that vendors sell it, how many offers there are and at what price, never that none do). The keywords
// may end in a place ("Rune Thread in Orgrimmar"): the item is then the longest run of leading keywords that names an item. res is unchanged for a search that
// names no item with offers, a kind other than vendor or no dataset.
func withUnnamedOffers(ds store.DataStore, q Query, terms []string, res Result) Result {
	if ds == nil || cmp.Or(strings.ToLower(q.Kind), KindVendor) != KindVendor || len(terms) == 0 {
		return res
	}
	for n := len(terms); n >= 1; n-- {
		line := offersOf(ds, terms[:n])
		if line == "" {
			continue
		}
		subject := fmt.Sprintf("%q", strings.TrimSpace(q.Text))
		if q.Zone != "" {
			subject += " in " + q.Zone
		}
		res.Gap = "The dataset lists vendor offers for " + line + ", but names none of the vendors (no name or place), so it cannot say which one to visit or where it stands: that is a gap in the data, not proof that no vendor sells it."
		res.Text = "No vendor can be named for " + subject + ". " + res.Gap
		return res
	}
	return res
}

// offersOf is "Rune Thread (15 offers, 45s to 50s)" for each item (at most three) whose name is the keywords and that the dataset's vendor_sources lists, or "".
func offersOf(ds store.DataStore, terms []string) string {
	ids := map[int64]string{}
	lo, hi := int64(1<<62), int64(0)
	for _, t := range terms[:1] {
		items, err := ds.SearchName("items", t, 200)
		if err != nil {
			return ""
		}
		for _, it := range items {
			id, name := i64(it["id"]), str(it["name"])
			if id != 0 && slices.Equal(keywords(name), terms) {
				ids[id] = name
				lo, hi = min(lo, id), max(hi, id)
			}
		}
	}
	if len(ids) == 0 {
		return ""
	}
	rows, err := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: lo, Max: hi})
	if err != nil {
		return ""
	}
	type span struct{ n, lo, hi int64 }
	by := map[int64]*span{}
	for _, r := range rows {
		id := i64(r["item_id"])
		if _, ok := ids[id]; !ok {
			continue
		}
		p := i64(r["price_copper"])
		s := by[id]
		if s == nil {
			s = &span{lo: p, hi: p}
			by[id] = s
		}
		s.n++
		s.lo, s.hi = min(s.lo, p), max(s.hi, p)
	}
	var keys []int64
	for id := range by {
		keys = append(keys, id)
	}
	sort.Slice(keys, func(i, j int) bool {
		return by[keys[i]].n > by[keys[j]].n || by[keys[i]].n == by[keys[j]].n && keys[i] < keys[j]
	})
	var out []string
	for _, id := range keys {
		if len(out) == 3 {
			break
		}
		s := by[id]
		price := Money(s.lo)
		if s.hi != s.lo {
			price += " to " + Money(s.hi)
		}
		out = append(out, fmt.Sprintf("%s (%d offers, %s)", ids[id], s.n, price))
	}
	return strings.Join(out, "; ")
}

func search(ds store.DataStore, qx *questie.Index, q Query, terms []string) Result {
	kind := cmp.Or(strings.ToLower(q.Kind), KindVendor)
	terms = dropSupplyNoise(terms)
	cand := map[int64]*Found{}
	get := func(id int64) *Found {
		if f := cand[id]; f != nil {
			return f
		}
		f := &Found{NPCID: id, matched: map[string]bool{}}
		cand[id] = f
		return f
	}
	sold := map[int64]map[string]bool{} // npc -> item names, kept for the "sells" list
	if ds != nil && kind == KindVendor {
		datasetVendors(ds, terms, q.Zone, cand, get, sold)
	}
	var seen map[int64]*seenVendor
	if kind == KindVendor {
		seen = observedVendors(ds, qx, terms, q, cand, get, sold)
	}
	for _, s := range qx.Services(kind) {
		f := cand[int64(s.ID)]
		text := strings.ToLower(s.Entity.Name + " " + s.Entity.Sub)
		hit := false
		for _, t := range terms {
			if strings.Contains(text, t) || s.Entity.Flags&flagTerms[t] != 0 {
				hit = true
			}
		}
		if f == nil && (len(terms) == 0 && q.Zone != "" || hit) {
			f = get(int64(s.ID))
		}
		if f == nil {
			continue
		}
		for _, t := range terms {
			if strings.Contains(text, t) || s.Entity.Flags&flagTerms[t] != 0 {
				f.matched[t] = true
			}
		}
		f.Name, f.Sub, f.Questie = s.Entity.Name, s.Entity.Sub, true
		if f.Faction == "" {
			f.Faction = factionName(s.Entity.Faction)
		}
		f.FactionKnown = true
	}
	var list []*Found
	for id, f := range cand {
		if !place(ds, qx, f, id, q, seen[id]) || !open(f.Faction, q.Faction) {
			continue
		}
		all := true
		for _, t := range terms {
			all = all && f.matched[t]
		}
		if !all {
			continue
		}
		list = append(list, f)
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.rank != b.rank {
			return a.rank < b.rank
		}
		if a.dist != b.dist {
			return a.dist < b.dist
		}
		return a.NPCID < b.NPCID
	})
	if len(list) > MaxFound {
		list = list[:MaxFound]
	}
	res := Result{Found: []Found{}}
	for _, f := range list {
		fillSells(ds, f, terms, sold[f.NPCID])
		res.Found = append(res.Found, *f)
	}
	res.Text, res.Gap = render(res.Found, q, kind)
	return res
}

func factionName(q string) string {
	switch q {
	case "A":
		return "Alliance"
	case "H":
		return "Horde"
	}
	return ""
}

// datasetVendors adds the vendors the dataset lists for the keywords' items, or every vendor offer
// when there are no keywords and a zone is named.
func datasetVendors(ds store.DataStore, terms []string, zone string, cand map[int64]*Found, get func(int64) *Found, sold map[int64]map[string]bool) {
	if len(terms) == 0 {
		if zone == "" {
			return
		}
		rows, err := ds.Filter("vendor_sources", store.Range{Column: "npc_id", Min: int64(0)})
		if err != nil {
			return
		}
		for _, r := range rows {
			get(i64(r["npc_id"]))
		}
		return
	}
	names := map[int64]string{}
	byTerm := map[int64][]string{}
	lo, hi := int64(1<<62), int64(0)
	for _, t := range terms {
		if line := professionWords[t]; line != "" {
			for id := range reagentItems(ds, line) {
				if id != 0 {
					byTerm[id] = append(byTerm[id], t)
					lo, hi = min(lo, id), max(hi, id)
				}
			}
		}
		items, err := ds.SearchName("items", t, 60)
		if err != nil {
			continue
		}
		for _, it := range items {
			id := i64(it["id"])
			if id == 0 {
				continue
			}
			names[id] = str(it["name"])
			byTerm[id] = append(byTerm[id], t)
			lo, hi = min(lo, id), max(hi, id)
		}
	}
	if len(byTerm) == 0 {
		return
	}
	rows, err := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: lo, Max: hi})
	if err != nil {
		return
	}
	for _, r := range rows {
		item := i64(r["item_id"])
		ts, ok := byTerm[item]
		if !ok {
			continue
		}
		npc := i64(r["npc_id"])
		f := get(npc)
		for _, t := range ts {
			f.matched[t] = true
		}
		if sold[npc] == nil {
			sold[npc] = map[string]bool{}
		}
		if names[item] == "" {
			if it, err := ds.Get("items", item); err == nil {
				names[item] = str(it["name"])
			}
		}
		if names[item] != "" {
			sold[npc][names[item]] = true
		}
	}
}

// place fills the NPC's name and place from the dataset row, then Questie; false when it has no name
// or stands outside the zone asked for.
func place(ds store.DataStore, qx *questie.Index, f *Found, id int64, q Query, sv *seenVendor) bool {
	if ds != nil {
		if n, err := ds.Get("npcs", id); err == nil {
			if f.Name == "" {
				f.Name = str(n["name"])
			}
			f.Zone = cmp.Or(str(n["zone_name"]), str(n["located_in"]))
			if in := str(n["located_in"]); in != "" && in != f.Zone {
				f.Subzone = in
			}
			if x, ok := f64(n["x"]); ok {
				if y, ok := f64(n["y"]); ok {
					f.X, f.Y, f.HasXY = x, y, true
				}
			}
			f.Faction = cmp.Or(f.Faction, str(n["faction"]))
			if f.Faction == "" {
				// the dataset gives no side for a vendor: one in a capital or starting zone serves that side only
				f.Faction = map[string]string{"horde": "Horde", "alliance": "Alliance"}[gather.SideOfZone(f.Zone)]
			}
		}
	}
	if sv != nil {
		sv.fill(f)
	}
	if f.Name == "" {
		return false
	}
	at := q.At
	if q.Zone != "" {
		at = questie.Where{Zone: q.Zone}
	}
	if e, ok := qx.NpcEntity(int(id)); ok {
		f.Sub = cmp.Or(f.Sub, e.Sub)
		f.Faction = cmp.Or(f.Faction, factionName(e.Faction))
		f.FactionKnown = true // QuestieDB holds the NPC: an empty side there is a vendor both sides use
	}
	f.FactionKnown = f.FactionKnown || f.Faction != ""
	if p, ok := qx.NpcPlace(int(id), at); ok && (f.Zone == "" || !f.HasXY || q.Zone != "" && !zoneIs(f.Zone, q.Zone)) {
		if f.Zone == "" || q.Zone != "" && !zoneIs(f.Zone, q.Zone) {
			f.Zone, f.Subzone = p.Zone, p.Sub
		}
		f.X, f.Y, f.HasXY, f.Questie = p.X, p.Y, true, true
		f.dist = p.Dist
	} else if ok {
		f.Subzone = p.Sub
	}
	if q.Zone != "" && !zoneIs(f.Zone, q.Zone) && !zoneIs(f.Subzone, q.Zone) {
		return false
	}
	f.rank = 1
	if q.At.Zone != "" && (zoneIs(f.Zone, q.At.Zone) || zoneIs(f.Subzone, q.At.Zone)) {
		f.rank = 0
	}
	if f.dist == 0 && !f.Questie {
		f.dist = 1e9
	}
	return true
}

func fillSells(ds store.DataStore, f *Found, terms []string, known map[string]bool) {
	names := map[string]bool{}
	for n := range known {
		names[n] = true
	}
	if ds != nil && len(names) < MaxSells {
		if rows, err := ds.Filter("vendor_sources", store.Range{Column: "npc_id", Min: f.NPCID, Max: f.NPCID}); err == nil {
			for _, r := range rows {
				if it, err := ds.Get("items", i64(r["item_id"])); err == nil && str(it["name"]) != "" {
					names[str(it["name"])] = true
				}
			}
		}
	}
	for n := range names {
		f.Sells = append(f.Sells, n)
	}
	hits := func(n string) int {
		c := 0
		for _, t := range terms {
			if strings.Contains(strings.ToLower(n), t) {
				c++
			}
		}
		return c
	}
	sort.Slice(f.Sells, func(i, j int) bool {
		if a, b := known[f.Sells[i]], known[f.Sells[j]]; a != b {
			return a
		}
		if a, b := hits(f.Sells[i]), hits(f.Sells[j]); a != b {
			return a > b
		}
		return f.Sells[i] < f.Sells[j]
	})
	if len(f.Sells) > MaxSells {
		f.Sells = f.Sells[:MaxSells]
	}
}

func render(found []Found, q Query, kind string) (text, gap string) {
	what := map[string]string{KindVendor: "vendor", KindTrainer: "trainer", KindFlight: "flight master", KindInn: "innkeeper", KindRepair: "repair vendor",
		KindStable: "stable master", KindBattlemaster: "battlemaster"}[kind]
	if what == "" {
		what = kind
	}
	if len(found) == 0 {
		subject := what
		if t := strings.TrimSpace(q.Text); t != "" {
			subject = fmt.Sprintf("%s for %q", what, t)
		}
		if q.Zone != "" {
			subject += " in " + q.Zone
		}
		gap = "The dataset's vendor offers and the player's QuestieDB list no " + subject + "; that is a gap in the data, not proof there is none."
		return "Not in my data: no " + subject + ". " + gap, gap
	}
	var b strings.Builder
	for i, f := range found {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(f.Line())
	}
	return b.String(), ""
}

// Line is "Sly Garrett <Shady Goods>, Booty Bay, Stranglethorn Vale (27.1, 77.2): sells ...".
func (f Found) Line() string {
	s := f.Name
	if f.Sub != "" {
		s += " <" + f.Sub + ">"
	}
	var loc []string
	for _, p := range []string{f.Subzone, f.Zone} {
		if p != "" && (len(loc) == 0 || loc[len(loc)-1] != p) {
			loc = append(loc, p)
		}
	}
	if len(loc) > 0 {
		s += ", " + strings.Join(loc, ", ")
	}
	if f.HasXY {
		s += fmt.Sprintf(" (%.1f, %.1f)", f.X, f.Y)
	}
	switch {
	case f.Faction != "":
		s += ", " + f.Faction
	case f.FactionKnown:
		s += ", open to both factions"
	default:
		s += ", which side can use it is not in the data"
	}
	if len(f.Sells) > 0 {
		s += ": sells " + strings.Join(f.Sells, ", ")
	}
	if f.Questie {
		s += " (from your Questie database)"
	}
	if f.Observed {
		s += " (seen by your characters)"
	}
	return s
}
