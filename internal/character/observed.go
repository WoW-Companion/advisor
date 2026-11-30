package character

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/WoW-Companion/advisor/internal/lua"
)

// SeenByYou is the mark on a fact that came from what the player saw in game
// (WoWCompanionDB.observed, docs/observed-format.md of the addon).
const SeenByYou = "seen by you"

// SeenOffer is one thing a trainer teaches, as the trainer window showed it.
type SeenOffer struct {
	Name       string
	Rank       string
	State      string // available, unavailable or used (already known)
	Cost       int64  // copper
	Level      int    // the character level it needs, 0 when none shown
	Skill      string // the skill gate's profession, "" when none
	SkillLevel int
	Spell      int64
}

// SeenTrainer is one trainer the player opened.
type SeenTrainer struct {
	NPC     int64
	Name    string
	Map     int
	X, Y    float64
	Faction string
	T       int64
	Offers  []SeenOffer
}

// SeenStock is one item a vendor sold, with its price in copper.
type SeenStock struct {
	ItemID int64
	Price  int64
	Ext    bool // also costs tokens or items
}

// SeenVendor is one vendor the player opened.
type SeenVendor struct {
	NPC     int64
	Name    string
	Map     int
	X, Y    float64
	Faction string
	T       int64
	Items   []SeenStock
}

// SeenGather is one aggregated gathering or fishing row: where, what and how much.
type SeenGather struct {
	Kind               string // herb, mine, skin or fish
	Source             string
	Map                int
	CX, CY             int // the cell: floor(percent / 5)
	N                  int
	T                  int64
	SkillMin, SkillMax int
	Items              map[int64]int // item id -> total looted
}

// SeenGiver is where the player saw a quest's giver, from an accepted event.
type SeenGiver struct {
	QuestID int
	NPC     string
	NPCID   int64
	Map     int
	X, Y    float64
	T       int64
}

// Observed is what the player saw, read from the addon's SavedVariables. Every list may be empty.
type Observed struct {
	Trainers []SeenTrainer
	Vendors  []SeenVendor
	Gather   []SeenGather
	Givers   []SeenGiver
	// Flights are the flight masters the player opened.
	Flights []SeenFlight
	// Nodes are the flight map nodes the addon captured (flightPoints.nodes of every character), merged by node id.
	Nodes []FlightNode
}

// FlightNode is one node of the flight map as the addon captured it.
type FlightNode struct {
	ID    int
	Map   int
	X, Y  float64
	Name  string // "Ratchet, The Barrens"
	State string // "reachable" or "unreachable" for a known node
	// ZoneMap, ZoneX and ZoneY are the node's position on its zone map, when the capture has them.
	ZoneMap      int
	ZoneX, ZoneY float64
}

// Known reports whether the capture marks the node as a flight point the character has.
func (n FlightNode) Known() bool { return n.State == "reachable" || n.State == "unreachable" }

// FlightNodeRadius is how far, in map percent, a flight master may stand from its captured node and still match it.
const FlightNodeRadius = 3.0

// NodeNear is the captured node nearest (x, y) on map m within FlightNodeRadius, by its zone position when
// the capture has one and by its own map position otherwise.
func (o *Observed) NodeNear(m int, x, y float64) (FlightNode, bool) {
	if o == nil {
		return FlightNode{}, false
	}
	var best FlightNode
	bd, ok := FlightNodeRadius, false
	for _, n := range o.Nodes {
		if n.Name == "" {
			continue
		}
		if n.ZoneMap != 0 && n.ZoneMap == m {
			if d := math.Hypot(n.ZoneX-x, n.ZoneY-y); d <= bd {
				best, bd, ok = n, d, true
			}
		}
		if n.Map == m {
			if d := math.Hypot(n.X-x, n.Y-y); d <= bd {
				best, bd, ok = n, d, true
			}
		}
	}
	return best, ok
}

// Empty reports whether nothing was observed.
func (o *Observed) Empty() bool {
	return o == nil || len(o.Trainers) == 0 && len(o.Vendors) == 0 && len(o.Gather) == 0 && len(o.Givers) == 0 && len(o.Flights) == 0
}

func fl(v any) float64 {
	if p := asFloat(v); p != nil {
		return *p
	}
	if p := asInt(v); p != nil {
		return float64(*p)
	}
	return 0
}

func i0(v any) int { return derefInt(asInt(v)) }

func i640(v any) int64 {
	if p := asInt64(v); p != nil {
		return *p
	}
	return 0
}

// ParseObserved reads WoWCompanionDB.observed out of parsed variables: trainers, vendors,
// gathering and the quest givers of accepted events (the newest sighting of each quest wins).
// It is tolerant: a missing section or field is empty.
func ParseObserved(vars map[string]any) *Observed {
	db := table(vars[WoWCVariable])
	obs := table(db["observed"])
	nodes := flightNodes(db)
	if obs == nil && len(nodes) == 0 {
		return nil
	}
	o := &Observed{Nodes: nodes}
	if obs == nil {
		return o
	}
	o.Trainers, _ = each(obs["trainers"], func(t lua.Table) (SeenTrainer, bool) {
		tr := SeenTrainer{NPC: i640(t["npc"]), Name: asStr(t["name"]), Map: i0(t["map"]), X: fl(t["x"]), Y: fl(t["y"]),
			Faction: asStr(t["faction"]), T: i640(t["t"])}
		tr.Offers, _ = each(t["offers"], func(e lua.Table) (SeenOffer, bool) {
			return SeenOffer{Name: asStr(e["name"]), Rank: asStr(e["rank"]), State: asStr(e["state"]), Cost: i640(e["cost"]), Level: i0(e["level"]),
				Skill: asStr(e["skill"]), SkillLevel: i0(e["skillLevel"]), Spell: i640(e["spell"])}, asStr(e["name"]) != "" || i640(e["spell"]) != 0
		})
		return tr, tr.Name != "" || tr.NPC != 0
	})
	o.Vendors, _ = each(obs["vendors"], func(t lua.Table) (SeenVendor, bool) {
		v := SeenVendor{NPC: i640(t["npc"]), Name: asStr(t["name"]), Map: i0(t["map"]), X: fl(t["x"]), Y: fl(t["y"]),
			Faction: asStr(t["faction"]), T: i640(t["t"])}
		v.Items, _ = each(t["items"], func(e lua.Table) (SeenStock, bool) {
			id := i640(e["id"])
			ext := asBool(e["ext"])
			return SeenStock{ItemID: id, Price: i640(e["price"]), Ext: ext != nil && *ext}, id != 0
		})
		return v, v.Name != "" || v.NPC != 0
	})
	o.Flights, _ = each(obs["flightmasters"], func(t lua.Table) (SeenFlight, bool) {
		f := SeenFlight{NPC: i640(t["npc"]), Name: asStr(t["name"]), Map: i0(t["map"]), X: fl(t["x"]), Y: fl(t["y"]),
			Faction: asStr(t["faction"]), T: i640(t["t"]), Node: asStr(t["node"])}
		return f, f.Name != "" || f.NPC != 0
	})
	o.Gather, _ = each(obs["gathering"], func(t lua.Table) (SeenGather, bool) {
		g := SeenGather{Kind: asStr(t["kind"]), Source: asStr(t["source"]), Map: i0(t["map"]), CX: i0(t["cx"]), CY: i0(t["cy"]),
			N: i0(t["n"]), T: i640(t["t"]), SkillMin: i0(t["skillMin"]), SkillMax: i0(t["skillMax"]), Items: map[int64]int{}}
		for k, v := range table(t["items"]) {
			if id := asInt64(k); id != nil {
				c := i0(table(v)["count"])
				if c == 0 {
					c = 1
				}
				g.Items[*id] = c
			}
		}
		return g, g.Kind != ""
	})
	latest := map[int]SeenGiver{}
	for _, e := range lua.List(obs["events"]) {
		t := table(e)
		if asStr(t["ev"]) != "accepted" || asStr(t["npc"]) == "" || t["npcX"] == nil || t["npcY"] == nil {
			continue
		}
		g := SeenGiver{QuestID: i0(t["questID"]), NPC: asStr(t["npc"]), NPCID: i640(t["npcId"]), Map: i0(t["npcMap"]),
			X: fl(t["npcX"]), Y: fl(t["npcY"]), T: i640(t["t"])}
		if g.QuestID != 0 && g.T >= latest[g.QuestID].T {
			latest[g.QuestID] = g
		}
	}
	for _, g := range latest {
		o.Givers = append(o.Givers, g)
	}
	sort.Slice(o.Givers, func(i, j int) bool { return o.Givers[i].QuestID < o.Givers[j].QuestID })
	return o
}

// factionOpen reports whether a trainer or vendor of the faction (as the addon records it) serves a
// character of faction char; an empty one serves everyone.
func factionOpen(npc, char string) bool {
	return npc == "" || char == "" || strings.EqualFold(npc, char)
}

// TrainersFor lists the seen trainers open to the character's faction, newest first.
func (o *Observed) TrainersFor(faction string) []SeenTrainer {
	if o == nil {
		return nil
	}
	var out []SeenTrainer
	for _, t := range o.Trainers {
		if factionOpen(t.Faction, faction) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].T > out[j].T })
	return out
}

// VendorsOf lists the seen vendors open to the faction that sold the item, with the stock row.
func (o *Observed) VendorsOf(item int64, faction string) (vs []SeenVendor, stock []SeenStock) {
	if o == nil {
		return nil, nil
	}
	for _, v := range o.Vendors {
		if !factionOpen(v.Faction, faction) {
			continue
		}
		for _, it := range v.Items {
			if it.ItemID == item {
				vs, stock = append(vs, v), append(stock, it)
				break
			}
		}
	}
	return vs, stock
}

// GiverOf is the seen giver of a quest.
func (o *Observed) GiverOf(questID int) (SeenGiver, bool) {
	if o == nil {
		return SeenGiver{}, false
	}
	for _, g := range o.Givers {
		if g.QuestID == questID {
			return g, true
		}
	}
	return SeenGiver{}, false
}

// ParseAddon reads the addon's SavedVariables text: the stat totals of one character and what the
// player saw.
func ParseAddon(text, key, name string) (*Totals, *Observed) {
	vars, err := lua.Parse(text)
	if err != nil {
		return nil, nil
	}
	return totalsOf(vars, key, name), ParseObserved(vars)
}

// AttachAddon returns c with what the addon recorded in its SavedVariables file: the stat totals and
// the observations ("seen by you"). Nothing is attached when the file is missing or unreadable.
func AttachAddon(addonSV string, c Character) Character {
	if addonSV == "" {
		return c
	}
	raw, err := os.ReadFile(addonSV)
	if err != nil {
		return c
	}
	t, o := ParseAddon(string(raw), c.Key, c.Name)
	if vars, err := lua.Parse(string(raw)); err == nil && c.QuestRewards == nil {
		c.QuestRewards = ParseQuestRewards(vars)
	}
	if t != nil {
		c.Totals = t
	}
	if !o.Empty() {
		c.Seen = o
	}
	return c
}

// ZoneOfMap names the zone of a uiMapID from what the capture knows (where the character stood, the
// NPCs it met); "" when it knows none. A name is never invented.
func (c Character) ZoneOfMap(mapID int) string {
	if l := c.Location; l != nil && l.Zone != "" && l.MapID != nil && *l.MapID == mapID {
		return l.Zone
	}
	for _, n := range c.NPCs {
		if n.MapID != nil && *n.MapID == mapID && n.Zone != "" {
			return n.Zone
		}
	}
	return ""
}

// SeenFlight is one flight master the player opened: a known flight point.
type SeenFlight struct {
	NPC     int64
	Name    string
	Map     int
	X, Y    float64
	Faction string
	T       int64
	Node    string // the taxi node name recorded for this flight master, when the addon had it
}

// FlightsFor lists the seen flight masters open to the faction, newest first.
func (o *Observed) FlightsFor(faction string) []SeenFlight {
	if o == nil {
		return nil
	}
	var out []SeenFlight
	for _, f := range o.Flights {
		if factionOpen(f.Faction, faction) {
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].T > out[j].T })
	return out
}

// StaleAfter is how old an observation may be and still count as current price data.
const StaleAfter = 30 * 24 * time.Hour

// SeenAgo says when something was seen, in plain words ("seen 3 days ago"); "" when t is unknown.
func SeenAgo(t int64, now time.Time) string {
	if t <= 0 {
		return ""
	}
	d := now.Sub(time.Unix(t, 0))
	n := func(v int64, unit string) string {
		if v == 1 {
			return "seen 1 " + unit + " ago"
		}
		return fmt.Sprintf("seen %d %ss ago", v, unit)
	}
	switch {
	case d < time.Hour:
		return "seen just now"
	case d < 24*time.Hour:
		return n(int64(d/time.Hour), "hour")
	case d < 60*24*time.Hour:
		return n(int64(d/(24*time.Hour)), "day")
	}
	return n(int64(d/(30*24*time.Hour)), "month")
}

// Stale reports whether an observation made at t is too old to count as current prices.
func Stale(t int64, now time.Time) bool {
	return t > 0 && now.Sub(time.Unix(t, 0)) > StaleAfter
}

// SeenNote is the freshness phrase for an observation: "seen 3 days ago", with "; prices may have
// changed" added once it is older than StaleAfter.
func SeenNote(t int64, now time.Time) string {
	s := SeenAgo(t, now)
	if s != "" && Stale(t, now) {
		s += "; prices may have changed"
	}
	return s
}

// SeenRecipe is one recipe the player's own trade skill window listed.
type SeenRecipe struct {
	Name       string
	ID         int64  // the spell or item id in the recipe's link, 0 when none
	Difficulty string // orange, yellow, green or grey at the skill the window was opened at
	Makes      int64  // item id, 0 when none
	MakesCount int
	Reagents   []ItemStack
}

// SeenRecipes is one profession's recipes and when the window was read.
type SeenRecipes struct {
	SeenAt  int64
	Entries []SeenRecipe
}

func wowcRecipes(v any) map[string]SeenRecipes {
	t := table(v)
	if len(t) == 0 {
		return nil
	}
	out := map[string]SeenRecipes{}
	for k, e := range t {
		pt := table(e)
		prof := strings.ToLower(strings.TrimSpace(asStr(k)))
		if pt == nil || prof == "" {
			continue
		}
		r := SeenRecipes{SeenAt: i640(pt["seenAt"])}
		r.Entries, _ = each(pt["entries"], func(x lua.Table) (SeenRecipe, bool) {
			sr := SeenRecipe{Name: strings.TrimSpace(asStr(x["name"])), ID: i640(x["id"]), Difficulty: strings.ToLower(asStr(x["difficulty"]))}
			if m := table(x["makes"]); m != nil {
				sr.Makes, sr.MakesCount = i640(m["item"]), i0(m["count"])
			}
			for _, rg := range lua.List(x["reagents"]) {
				rt := table(rg)
				if id := i640(rt["item"]); id != 0 {
					n := i0(rt["count"])
					if n <= 0 {
						n = 1
					}
					sr.Reagents = append(sr.Reagents, ItemStack{ItemID: int(id), Count: n})
				}
			}
			return sr, sr.Name != ""
		})
		out[prof] = r
	}
	return out
}

// Recipe finds a recipe the player's window listed for the profession, by name (case-blind).
func (c Character) Recipe(profession, name string) (SeenRecipe, bool) {
	rs, ok := c.Recipes[strings.ToLower(strings.TrimSpace(profession))]
	if !ok {
		return SeenRecipe{}, false
	}
	for _, r := range rs.Entries {
		if strings.EqualFold(r.Name, strings.TrimSpace(name)) {
			return r, true
		}
	}
	return SeenRecipe{}, false
}

// RecipeEntry finds the recipe the profession's window listed by spell id, name (case-blind) or created item id,
// whichever the caller holds; a zero id or empty name is not matched.
func (c Character) RecipeEntry(profession string, spell int64, name string, creates int64) (SeenRecipe, bool) {
	rs, ok := c.Recipes[strings.ToLower(strings.TrimSpace(profession))]
	if !ok {
		return SeenRecipe{}, false
	}
	name = strings.TrimSpace(name)
	for _, r := range rs.Entries {
		if spell != 0 && r.ID == spell || name != "" && strings.EqualFold(r.Name, name) || creates != 0 && r.Makes == creates {
			return r, true
		}
	}
	return SeenRecipe{}, false
}

// TrainerUsed reports whether a trainer the player opened lists the recipe (by spell id or name) as "used": already
// learned. The window's own list is the newer word when it holds the recipe; this is for a recipe it lacks.
func (c Character) TrainerUsed(spell int64, name string) bool {
	if c.Seen == nil {
		return false
	}
	name = strings.TrimSpace(name)
	for _, t := range c.Seen.Trainers {
		for _, o := range t.Offers {
			if o.State == "used" && (spell != 0 && o.Spell == spell || name != "" && strings.EqualFold(strings.TrimSpace(o.Name), name)) {
				return true
			}
		}
	}
	return false
}

// WithRecipeProfessions adds a profession for each one the character has recorded recipes for and
// the skills do not list: a recipe window only opens for a profession the character has. The skill
// level of an added one is unknown. It returns c unchanged when nothing needs adding.
func (c Character) WithRecipeProfessions() Character {
	var add []Skill
	for prof, rs := range c.Recipes {
		if len(rs.Entries) == 0 {
			continue
		}
		have := false
		for _, p := range c.Professions {
			have = have || strings.EqualFold(p.Name, prof)
		}
		if !have {
			words := strings.Fields(prof)
			for i, w := range words {
				words[i] = strings.ToUpper(w[:1]) + w[1:]
			}
			add = append(add, Skill{Name: strings.Join(words, " "), Group: "Professions", FromRecipes: true})
		}
	}
	if len(add) == 0 {
		return c
	}
	sort.Slice(add, func(i, j int) bool { return add[i].Name < add[j].Name })
	c.Professions = append(append([]Skill{}, c.Professions...), add...)
	return c
}

// Knowledge says whether the character knows a recipe.
type Knowledge int

const (
	// RecipeUnknown: nothing recorded decides it (no known spells and no recorded list for the profession).
	RecipeUnknown Knowledge = iota
	// RecipeKnown: the spell is a known spell, or the recipe is in the recorded list for the profession.
	RecipeKnown
	// RecipeNotKnown: the character has a spell list or a recorded recipe list and the recipe is in neither.
	RecipeNotKnown
	// RecipeLikelyKnown: no recipe list was recorded for the profession (its window was never opened), but the
	// character carries the item the recipe makes. It is inferred, never read: say "likely", never "learn it".
	RecipeLikelyKnown
)

// OpenWindowTip is the one line to say when a profession's recipes were never captured.
func OpenWindowTip(profession string) string {
	return "Open your " + profession + " window once so I can see your recipes"
}

// HasRecipeList reports whether the capture holds recipes for the profession (its trade skill or craft window was read).
func (c Character) HasRecipeList(profession string) bool {
	return len(c.Recipes[strings.ToLower(strings.TrimSpace(profession))].Entries) > 0
}

// Carries reports whether the item is in the bags or the bank.
func (c Character) Carries(item int64) bool {
	if item == 0 {
		return false
	}
	for _, l := range [][]ItemStack{c.Bags, c.Bank} {
		for _, s := range l {
			if int64(s.ItemID) == item && s.Count > 0 {
				return true
			}
		}
	}
	return false
}

// LikelyKnowsMaker reports whether the character probably knows a recipe of the profession that makes the
// item: no recipe list was captured for the profession and the item is in the bags or the bank.
func (c Character) LikelyKnowsMaker(profession string, creates int64) bool {
	return !c.HasRecipeList(profession) && c.Carries(creates)
}

// KnowsRecipe decides whether the character knows a recipe, by its spell id, its name and the item it
// creates. Known spells and the recorded recipes for the profession both count as known; when either
// source exists and the recipe is in neither, it is not known (even if the other source is empty).
func (c Character) KnowsRecipe(profession string, spell int64, name string, creates int64) Knowledge {
	if spell != 0 && c.KnownSpells[spell] {
		return RecipeKnown
	}
	rs, listed := c.Recipes[strings.ToLower(strings.TrimSpace(profession))]
	listed = listed && len(rs.Entries) > 0
	for _, r := range rs.Entries {
		switch {
		case spell != 0 && r.ID == spell,
			name != "" && strings.EqualFold(r.Name, strings.TrimSpace(name)),
			creates != 0 && r.Makes == creates:
			return RecipeKnown
		}
	}
	if c.LikelyKnowsMaker(profession, creates) {
		return RecipeLikelyKnown
	}
	if listed || len(c.KnownSpells) > 0 {
		return RecipeNotKnown
	}
	return RecipeUnknown
}

// flightNodes reads characters.*.flightPoints.nodes, merged by node id (a node without an id by its place);
// a known state wins over an unknown one.
func flightNodes(db lua.Table) []FlightNode {
	merged := map[string]FlightNode{}
	for _, rec := range table(db["characters"]) {
		nodes, _ := each(table(table(rec)["flightPoints"])["nodes"], func(t lua.Table) (FlightNode, bool) {
			n := FlightNode{ID: i0(t["id"]), Map: i0(t["map"]), X: fl(t["x"]), Y: fl(t["y"]), Name: asStr(t["name"]), State: asStr(t["state"]),
				ZoneMap: i0(t["zoneMap"]), ZoneX: fl(t["zoneX"]), ZoneY: fl(t["zoneY"])}
			return n, n.Map != 0 && n.Name != ""
		})
		for _, n := range nodes {
			k := fmt.Sprintf("%d|%d|%s", n.ID, n.Map, n.Name)
			if n.ID != 0 {
				k = fmt.Sprint(n.ID)
			}
			if old, ok := merged[k]; !ok || !old.Known() && n.Known() {
				merged[k] = n
			}
		}
	}
	out := make([]FlightNode, 0, len(merged))
	for _, n := range merged {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		return cmp.Or(cmp.Compare(out[i].Map, out[j].Map), cmp.Compare(out[i].ID, out[j].ID), cmp.Compare(out[i].Name, out[j].Name)) < 0
	})
	return out
}
