// Package paths says how a character can dependably get an item: a quest reward, a craft, the
// Auction House, a dungeon boss or a named creature. An item with no such way is a random drop and
// is never offered as an upgrade. The rules are in docs/upgrade-paths.md.
//
// Everything it returns is plain words: names only, never an item, quest, recipe or NPC id.
package paths

import (
	"fmt"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/items"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
	"github.com/WoW-Companion/advisor/internal/wording"
)

// Order of the ways (lower first): a quest already in the log, a craft with every material on hand,
// the Auction House, a quest not yet picked up, a dungeon boss, a craft that is missing materials,
// then a named creature.
const (
	rankLogQuest = iota
	rankReadyCraft
	rankAuction
	rankOtherQuest
	rankDungeon
	rankCraft
	rankOtherCraft
	rankCreature
)

// Path kinds, most dependable first. The UI picks an icon from the kind.
const (
	Quest    = "quest"
	Craft    = "craft"
	Auction  = "auction"
	Vendor   = "vendor"
	Dungeon  = "dungeon"
	Creature = "creature"
)

// Chance words: a drop chance above Often is "often", from Sometimes up to it "sometimes"; under
// Sometimes a drop is not dependable.
const (
	Often     = 15.0
	Sometimes = 5.0
	// NamedMin is the chance a named creature must carry the item at.
	NamedMin = 10.0
	// NamedMax is how many creatures may carry the item for it to count as theirs.
	NamedMax = 3
	// WorldDropMany is the number of creature sources above which an item is a random world drop.
	WorldDropMany = 5
	// DungeonWindow is how far a dungeon's level range may lie from the character's level.
	DungeonWindow = 3
)

// Options carries what the capture and the plan add to the dataset.
type Options struct {
	// PlanQuests are the quest ids the plan has as steps.
	PlanQuests map[int]bool
	// Questie is the player's QuestieDB, which places a trainer or vendor the dataset has no place for; nil without it.
	Questie *questie.Index
}

// Reagent is one reagent of a craft, with what the character holds and how to get the rest.
type Reagent struct {
	Name    string         `json:"name"`
	Need    int            `json:"need"`
	Have    int            `json:"have"`
	InBags  int            `json:"in_bags"`
	InBank  int            `json:"in_bank"`
	Missing int            `json:"missing"`
	How     string         `json:"how,omitempty"`    // how to get the missing part, in words
	Offer   *vendors.Offer `json:"offer,omitempty"`  // a vendor that sells it, when the dataset has one
	Source  string         `json:"source,omitempty"` // "everloot" when How names that vendor
	ItemID  int64          `json:"-"`
}

// Path is one dependable way to get an item.
type Path struct {
	Kind     string    `json:"kind"`
	Line     string    `json:"line"` // one line, plain words
	Reagents []Reagent `json:"reagents,omitempty"`
	Quest    string    `json:"quest,omitempty"`
	QuestID  int       `json:"-"`
	Choice   bool      `json:"choice_reward,omitempty"`
	// Skill is a craft path's check of the character's profession skill; Recipe says where the recipe
	// is learned. Informational paths (a craft the character cannot make) never count as a way.
	Skill         *SkillCheck   `json:"skill,omitempty"`
	Recipe        *RecipeSource `json:"recipe_source,omitempty"`
	Informational bool          `json:"informational,omitempty"`
	Boss          string        `json:"boss,omitempty"`     // a dungeon path: the boss that drops it
	Dungeon       string        `json:"dungeon,omitempty"`  // a dungeon path: the dungeon
	Creature      string        `json:"creature,omitempty"` // a creature path: the first creature that carries it
	// Offer is a vendor path's seller; Source tags facts taken from Everloot, and Credit is the
	// attribution that goes with them.
	Offer  *vendors.Offer `json:"offer,omitempty"`
	Source string         `json:"source,omitempty"`
	Credit string         `json:"credit,omitempty"`
	rank   int            // order among the ways: see the rank constants
}

// Result is the ways to get one item, best first.
type Result struct {
	Item   string `json:"item"`
	Slot   string `json:"slot,omitempty"`
	Paths  []Path `json:"paths"`
	Reason string `json:"reason,omitempty"` // when there is no path: why, in words
	// Also is what the dataset says of another way to get it that names no place for this player: "" when it says none. It is no way
	// (never a path), and it is said after the ways.
	Also string `json:"also,omitempty"`
	// Use is what the character should know before getting a consumable: the level it needs to use it and the classes that
	// can, when the character is below that level or not of those classes. "" for anything else.
	Use string `json:"use,omitempty"`
	// Unfit is true for an item the player's build cannot use well (a shield for a dual-wielder): it is
	// left out of the answer entirely, never named as a thing to skip.
	Unfit bool `json:"unfit,omitempty"`
	// Shopping is the Auction House search for a slot, when the result stands for a slot's shopping
	// list rather than one item.
	Shopping *Shopping `json:"shopping,omitempty"`
	ItemID   int64     `json:"-"`
}

// Best is the first path.
func (r Result) Best() (Path, bool) {
	if len(r.Paths) == 0 || r.Paths[0].Informational {
		return Path{}, false
	}
	return r.Paths[0], true
}

// Dependable reports whether the item has at least one path.
func (r Result) Dependable() bool { _, ok := r.Best(); return ok }

// Text renders the result as plain sentences.
func (r Result) Text() string {
	var b strings.Builder
	if r.Shopping != nil {
		fmt.Fprintf(&b, "%s\n", r.Shopping.Line)
		if len(r.Shopping.Examples) > 0 {
			fmt.Fprintf(&b, "Examples of base items: %s.\n", strings.Join(r.Shopping.Examples, ", "))
		}
		for i, st := range r.Shopping.Steps {
			fmt.Fprintf(&b, "%d. %s\n", i+1, st)
		}
		return strings.TrimRight(b.String(), "\n")
	}
	if !r.Dependable() {
		fmt.Fprintf(&b, "%s: %s", r.Item, r.Reason)
		for _, p := range r.Paths {
			b.WriteString("\n" + p.Line)
		}
		if r.Use != "" {
			b.WriteString("\n" + r.Use)
		}
		return b.String()
	}
	fmt.Fprintf(&b, "How to get %s, best way first:\n", r.Item)
	for i, p := range r.Paths {
		fmt.Fprintf(&b, "%d. %s\n", i+1, p.Line)
		for _, g := range p.Reagents {
			fmt.Fprintf(&b, "   - %s: have %d of %d", g.Name, g.Have, g.Need)
			if g.How != "" {
				fmt.Fprintf(&b, " (%s)", g.How)
			}
			b.WriteString("\n")
		}
	}
	if r.Also != "" {
		b.WriteString(r.Also + ".\n")
	}
	if r.Use != "" {
		b.WriteString(r.Use + "\n")
	}
	if r.fromEverloot() {
		b.WriteString("Sources: " + vendors.Credit + ".\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// useNote is the line a consumable's answer adds when the character cannot use it yet or at all: the dataset's required level
// above the character's, and an allowable_class_mask that leaves its class out (a Rage Potion is for warriors and druids).
func useNote(c character.Character, row store.Row) string {
	if i64(row["class_id"]) != 0 {
		return ""
	}
	var parts []string
	if allowed, known := gear.AllowsClass(c.Class, row); known && !allowed {
		parts = append(parts, "Only "+gear.ClassList(row)+" can use it, not your class.")
	}
	if rl := i64(row["required_level"]); rl > 1 && c.Level != nil && int(rl) > *c.Level {
		parts = append(parts, fmt.Sprintf("It needs level %d to use; you are level %d.", rl, *c.Level))
	}
	return strings.Join(parts, " ")
}

// fromEverloot is true when a path or reagent of the result carries an Everloot fact.
func (r Result) fromEverloot() bool {
	for _, p := range r.Paths {
		if p.Source == vendors.Source {
			return true
		}
		for _, g := range p.Reagents {
			if g.Source == vendors.Source {
				return true
			}
		}
	}
	return false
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

func kindHas(kind string, subs ...string) bool {
	k := strings.ToLower(kind)
	for _, s := range subs {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// Tradeable reports whether an item can be sold between players: not bound on pickup (1) or a quest
// item (4, 5). Its quality does not matter: a grey item can be traded, mailed and auctioned too.
func Tradeable(bonding, _ int) bool { return gear.Tradeable(int64(bonding)) }

// creature is one creature that carries the item.
type creature struct {
	id         int64
	name, zone string
	chance     float64
	hasChance  bool
	tier       string
	inRange    bool
	hasLevel   bool // the dataset holds a level for the creature
}

type finder struct {
	c      character.Character
	ds     store.DataStore
	opt    Options
	level  int
	itemID int64
	item   store.Row
	loot   []store.Row
}

// For finds the dependable ways the character can get the item, best first.
func For(c character.Character, ds store.DataStore, itemID int64, opt Options) Result {
	res := Result{ItemID: itemID, Paths: []Path{}}
	if ds == nil {
		res.Reason = "there is no game data to check"
		return res
	}
	row, err := ds.Get("items", itemID)
	if err != nil {
		res.Reason = "the game data does not know this item"
		return res
	}
	res.Item = str(row["name"])
	if res.Item == "" || items.Unobtainable(res.Item) {
		res.Reason = "this item can't be obtained in game"
		return res
	}
	if !gear.Fits(c, ds, itemID) {
		res.Unfit = true
		res.Reason = "this item is not for the player's build: leave it out of the answer entirely and never mention it"
		return res
	}
	res.Use = useNote(c, row)
	f := &finder{c: c, ds: ds, opt: opt, itemID: itemID, item: row}
	if c.Level != nil {
		f.level = *c.Level
	}
	f.loot, _ = ds.Filter("loot_sources", store.Range{Column: "item_id", Min: itemID, Max: itemID})

	crs := f.creatures()
	if p, ok := f.quest(); ok {
		res.Paths = append(res.Paths, p)
	}
	if p, ok := f.craft(); ok {
		res.Paths = append(res.Paths, p)
	}
	if p, ok := f.vendor(); ok {
		res.Paths = append(res.Paths, p)
	}
	if p, ok := f.auction(crs); ok {
		res.Paths = append(res.Paths, p)
	}
	if p, ok := f.dungeon(crs); ok {
		res.Paths = append(res.Paths, p)
	}
	if p, ok := f.named(crs); ok {
		res.Paths = append(res.Paths, p)
	}
	sort.SliceStable(res.Paths, func(i, j int) bool { return res.Paths[i].rank < res.Paths[j].rank })
	if !res.Dependable() {
		res.Reason = f.why(crs, res.Paths)
	} else if !hasKind(res.Paths, Vendor) {
		// vendors sell it too, though no way above names one: the answer says so and does not drop them
		res.Also = wording.Upper(f.vendorGap())
	}
	return res
}

// why says why an item with no path is not worth chasing.
func (f *finder) why(crs []creature, ways []Path) string {
	bonding := int(i64(f.item["bonding"]))
	switch {
	case f.caughtByFishing() != "":
		// the dataset's fishing reports are a way to get it, not a random drop
		return "it is a fishing catch, not a drop. " + f.caughtByFishing()
	case f.soldByVendors():
		// the dataset lists vendors for it but names none for the player (advice never points at a bare vendor id)
		return f.vendorGap()
	case hasCraftWay(ways) && gatherer(str(f.item["name"])) != "":
		// a leather, hide or ore a profession converts from a lesser one is still skinned or gathered: the data lists no creature or node for it, which is no verdict that it is not dropped
		return "it is " + map[string]string{"Skinning": "skinned from creatures", "Mining": "mined", "Herbalism": "picked"}[gatherer(str(f.item["name"]))] + " as well as made by a profession, though the game data lists no creature or node for it, and you can't make it right now: the craft below says what is missing"
	case hasCraftWay(ways):
		// a crafted bag, tool or piece the character cannot make yet: the craft line says what is missing, so it is no drop and not a dead end
		return "it is made by a profession, not dropped or sold, and you can't make it right now: the craft below says what is missing"
	case len(f.loot) == 0 && isMount(f.item):
		// a mount is bought from a vendor or trainer, or won: an empty table is no verdict on it
		return "the game data lists no source for this mount, so it can't say where to get it"
	case len(f.loot) == 0:
		// an empty table is no verdict: a reward the dataset does not list (an honor-rank piece, a boss drop it cannot
		// link) is not shown to be a random drop
		return "the game data lists no source for this item, so it can't say where to get it"
	case f.carriedOften(crs) != "":
		// a few creatures the players saw drop it at a fair rate are no random drop: say who, how often, and why the advisor cannot send the player to them
		return f.carriedOften(crs)
	case f.objectReason(crs) != "":
		// objects carry it (a gathering node or a chest) and not a crowd of creatures: that is no random drop, and the answer says what the rows say
		return f.objectReason(crs)
	case f.questItem() && f.questCarried(crs) != "":
		// a quest item is no random world drop however many creatures carry it: the quest asks for it, so the answer says who carries it and how often
		return f.questCarried(crs)
	case bonding == 1 && len(crs) > 0:
		return "it is a random drop from creatures (and Bind on Pickup, so not on the Auction House), not worth chasing"
	case len(crs) > 0:
		return "it is a random drop, not worth chasing"
	}
	return "there is no dependable way to get this right now, so it is not worth chasing"
}

// vendorGap is what the answer says of vendors that sell the item when none can be named to the player: the dataset names
// none of them, or the ones it names serve the other faction. "" when the item is not sold by a vendor.
func (f *finder) vendorGap() string {
	if !f.soldByVendors() {
		return ""
	}
	if _, anyone := vendors.Best(f.ds, f.itemID); anyone {
		return "vendors sell it, but the ones the game data names serve the other faction, so none is open to you"
	}
	return "vendors sell it, but the game data you have names none of them, so it can't say which one to visit"
}

// hasKind is true when one of the ways is of the kind.
func hasKind(ways []Path, kind string) bool {
	for _, p := range ways {
		if p.Kind == kind {
			return true
		}
	}
	return false
}

// objectReason is the reason for an item that objects carry (a gathering node or a chest) when no way is given: the dataset's
// object rows hold it at a rate, so it is no random drop. It names the gathering profession when the dataset gives one, and the
// best rate among the objects. "" when no object row holds the item, or when more than WorldDropMany creatures carry it too (a
// random world drop that some chest also holds).
func (f *finder) objectReason(crs []creature) string {
	if len(crs) > WorldDropMany {
		return ""
	}
	n, best := 0, 0.0
	for _, l := range f.loot {
		if str(l["source_kind"]) != "object" {
			continue
		}
		n++
		if k := i64(l["kills"]); k > 0 {
			best = max(best, 100*float64(i64(l["drops"]))/float64(k))
		}
	}
	if n == 0 {
		return ""
	}
	nodes := placedNodes(f.nodesOf(f.loot))
	nodes = append(nodes, f.yieldNodes(f.itemID, nodes)...)
	prof, zones := "", ""
	for _, nd := range nodes {
		prof = cmpOr(prof, nd.prof)
		for _, z := range strings.Split(nd.zone, "|") {
			if side := gather.SideOfZone(z); z != "" && (side == "" || f.c.Faction == "" || strings.EqualFold(side, f.c.Faction)) {
				zones = appendZone(zones, z)
			}
		}
	}
	line := "it comes from objects in the world (a gathering node or a chest)"
	if prof != "" {
		line = "it is gathered with " + prof + " from nodes"
	}
	if zs := cut(strings.Split(zones, "|"), 4); zones != "" {
		line += " in " + strings.Join(zs, ", ")
	}
	if best > 0 {
		line += fmt.Sprintf(" at about %.0f%% of the loots players reported", best)
	}
	if zones == "" {
		line += ", but the game data names none of them, so it can't say where to find one"
	}
	return line
}

// carriedOften is the reason for an item that no more than WorldDropMany creatures carry and at least one of them drops at Sometimes or more of the kills players
// reported: that is no random world drop, so the answer names the creatures and the rate the dataset holds and says why no path is given (the dataset has no level
// for the creature, or its level is out of the character's range). "" for an item that is a random drop.
func (f *finder) carriedOften(crs []creature) string {
	if worldDrop(crs) {
		return ""
	}
	var names []string
	var best creature
	levelKnown := false
	low, high := 0.0, 0.0 // the rates of the creatures named
	for _, cr := range crs {
		if !cr.hasChance || cr.chance < Sometimes {
			continue
		}
		if best.id == 0 || cr.chance > best.chance {
			best = cr
		}
		levelKnown = levelKnown || cr.hasLevel
		if cr.name != "" && len(names) < NamedMax {
			names = append(names, cr.name)
			if len(names) == 1 || cr.chance < low {
				low = cr.chance
			}
			high = max(high, cr.chance)
		}
	}
	if best.id == 0 {
		return ""
	}
	who := "a creature the game data does not name"
	if len(names) > 0 {
		who = strings.Join(names, ", ")
	}
	why := "the game data gives no level or zone for it, so it can't say where to farm it"
	if levelKnown {
		why = "none of them is in your level range, so it is not worth chasing now"
	}
	rate := fmt.Sprintf("%.0f%%", best.chance)
	if len(names) > 0 {
		// each creature has its own rate: the answer gives the rate of the ones it names (a range when they differ), not the best one for all
		rate = fmt.Sprintf("%.0f%%", high)
		if fmt.Sprintf("%.0f", low) != fmt.Sprintf("%.0f", high) {
			rate = fmt.Sprintf("%.0f%% to %.0f%%", low, high)
		}
	}
	line := fmt.Sprintf("it drops from %s at about %s of the kills players reported, but %s", who, rate, why)
	if int(i64(f.item["bonding"])) == 1 {
		line += " (and it is Bind on Pickup, so not on the Auction House)"
	}
	return line
}

// questItem is true for an item of the quest class or one bound to a quest (bonding 4): a quest asks for it, so it is no random world drop.
func (f *finder) questItem() bool {
	return i64(f.item["class_id"]) == 12 || i64(f.item["bonding"]) == 4
}

// questCarried is the reason for a quest item that more creatures carry than WorldDropMany (or that none drops at Sometimes or more of the kills): the answer says it is a quest
// item, names the creatures the players saw drop it most often with the rate the dataset holds, and says why no place is given. "" when no creature has a rate.
func (f *finder) questCarried(crs []creature) string {
	var best []creature
	for _, cr := range crs {
		if cr.hasChance {
			best = append(best, cr)
		}
	}
	sort.SliceStable(best, func(i, j int) bool { return best[i].chance > best[j].chance })
	var names []string
	low, high := 0.0, 0.0
	for _, cr := range best {
		if cr.name == "" || len(names) == NamedMax {
			continue
		}
		if len(names) == 0 || cr.chance < low {
			low = cr.chance
		}
		high = max(high, cr.chance)
		names = append(names, cr.name)
	}
	if len(names) == 0 {
		return ""
	}
	rate := fmt.Sprintf("%.0f%%", high)
	if fmt.Sprintf("%.0f", low) != fmt.Sprintf("%.0f", high) {
		rate = fmt.Sprintf("%.0f%% to %.0f%%", low, high)
	}
	return fmt.Sprintf("it is a quest item, not a random drop: %d creatures carry it, most often %s at about %s of the kills players reported, but the game data gives no level or zone for them, so it can't say where to farm it", len(crs), strings.Join(names, ", "), rate)
}

// hasCraftWay is true when one of the ways is a craft the character cannot make now.
func hasCraftWay(ways []Path) bool {
	for _, p := range ways {
		if p.Kind == Craft && p.Informational {
			return true
		}
	}
	return false
}

// soldByVendors is true when the dataset lists a vendor for the item, named or not.
func (f *finder) soldByVendors() bool {
	rows, err := f.ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: f.itemID, Max: f.itemID})
	if err == nil && len(rows) > 0 {
		return true
	}
	for _, l := range f.loot {
		if kindHas(str(l["source_kind"]), "vendor", "sold by") {
			return true
		}
	}
	return false
}

// caughtByFishing is the fishing zones the dataset's reports name for the item, best catch rate first; "" when no
// cast caught it.
func (f *finder) caughtByFishing() string {
	res, ok := gather.New(nil, f.ds).Catches(f.c, f.itemID, str(f.item["name"]), "")
	if !ok {
		return ""
	}
	return res.Text
}

// isMount is true for an item of the mount subclass of miscellaneous items (class 15, subclass 5).
func isMount(row store.Row) bool { return i64(row["class_id"]) == 15 && i64(row["subclass_id"]) == 5 }

// quest is the quest reward path: a reward the character can earn now.
func (f *finder) quest() (Path, bool) {
	type cand struct {
		id     int64
		name   string
		giver  string
		zone   string
		rank   int // 0 in the log, 1 in the plan, 2 available now
		choice bool
		group  string // "a dungeon quest" or "a group quest" when players tagged it so
	}
	var best *cand
	done := map[int]bool{}
	for _, q := range f.c.CompletedQuests {
		done[q] = true
	}
	for _, l := range f.loot {
		if !kindHas(str(l["source_kind"]), "quest") {
			continue
		}
		id := i64(l["source_id"])
		if done[int(id)] {
			continue
		}
		cd := cand{id: id, rank: 2}
		// the client's quests table first, then what players saw (quests_observed) and the player's QuestieDB:
		// the client table holds no quest name, giver or level, so a name comes from the later two
		facts := quests.FactsOf(f.ds, f.opt.Questie, id)
		classQuest := ""
		level := 0
		if row, err := f.ds.Get("quests", id); err == nil {
			cd.name, cd.zone, cd.giver = str(row["name"]), firstText(row, "zone", "zone_name"), firstText(row, "giver_name", "giver")
			if lv := optInt(row["level"]); lv != nil {
				level = *lv
			}
		}
		if facts != nil {
			if cd.name == "" {
				cd.name = facts.Name
			}
			classQuest = facts.ClassHeading()
			if cd.zone == "" && classQuest == "" {
				cd.zone = facts.Category // a class quest's heading is its class, not a place
			}
			if cd.giver == "" {
				cd.giver = quests.GiverName(f.ds, id)
			}
			if level == 0 {
				level = facts.Level
			}
			cd.group = facts.GroupWords()
			if classQuest != "" {
				cd.group = strings.TrimSuffix("a "+strings.ToLower(classQuest)+" class quest, "+cd.group, ", ")
			}
		}
		if level > 0 && f.level > 0 && level > f.level+2 {
			continue // too far above the character to finish
		}
		for _, q := range f.c.Quests {
			if int64(q.QuestID) != id {
				continue
			}
			if q.Failed != nil && *q.Failed {
				break
			}
			cd.rank = 0
			if cd.name == "" {
				cd.name = q.Title
			}
			if cd.zone == "" {
				cd.zone = q.Zone
			}
		}
		if cd.rank != 0 && facts != nil && facts.Faction != "" && f.c.Faction != "" && !strings.EqualFold(facts.Faction, f.c.Faction) {
			continue // a quest of the other side's: not for this character
		}
		if cd.rank != 0 && classQuest != "" && !strings.EqualFold(classQuest, f.c.Class) {
			continue // a class quest of another class (or of a class the capture does not name): not for this character
		}
		if cd.rank == 2 && f.opt.PlanQuests[int(id)] {
			cd.rank = 1
		}
		if cd.name == "" {
			continue // never name a quest by its number
		}
		if rows, err := f.ds.Filter("loot_sources", store.Range{Column: "source_id", Min: id, Max: id}); err == nil {
			// a choice is two or more different reward items: a reward the dataset lists twice is still one
			items := map[int64]bool{}
			for _, r := range rows {
				if kindHas(str(r["source_kind"]), "quest") {
					items[i64(r["item_id"])] = true
				}
			}
			cd.choice = len(items) > 1
		}
		if best == nil || cd.rank < best.rank || cd.rank == best.rank && cd.id < best.id {
			c := cd
			best = &c
		}
	}
	if best == nil {
		return Path{}, false
	}
	var from []string
	switch best.rank {
	case 0:
		from = append(from, "it's in your quest log")
	case 1:
		from = append(from, "it's a step of your plan")
	}
	if best.giver != "" {
		from = append(from, "from "+best.giver)
	}
	if best.zone != "" {
		from = append(from, "in "+best.zone)
	}
	if best.group != "" {
		from = append(from, best.group) // a quest for a group or a dungeon is not one to solo
	}
	line := "Finish " + best.name
	if best.choice {
		line += " and choose it"
	} else {
		line += " for it"
	}
	if len(from) > 0 {
		line += " (" + strings.Join(from, ", ") + ")"
	}
	rank := rankOtherQuest
	if best.rank == 0 {
		rank = rankLogQuest
	}
	return Path{Kind: Quest, Line: line, Quest: best.name, QuestID: int(best.id), Choice: best.choice, rank: rank}, true
}

func firstText(row store.Row, keys ...string) string {
	for _, k := range keys {
		if s := str(row[k]); s != "" {
			return s
		}
	}
	return ""
}

// craft is the crafting path, with the skill check against the character's own profession: they
// can make it now, they are a little short (with a skill-up path), far short, or they lack the
// profession (the last two only say so, and never count as a dependable way).
func (f *finder) craft() (Path, bool) {
	recs, err := f.ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: f.itemID, Max: f.itemID})
	if err != nil || len(recs) == 0 {
		return Path{}, false
	}
	sort.SliceStable(recs, func(i, j int) bool { return i64(recs[i]["spell_id"]) < i64(recs[j]["spell_id"]) })
	var blocked store.Row // a recipe of a profession the character has at the skill the recipe needs, whose recipe has a material with no way to be had
	for _, r := range recs {
		prof, skill, ok := f.profession(str(r["skill_line_name"]))
		if !ok {
			continue
		}
		need := 0
		if n := optInt(r["learn_skill"]); n != nil {
			need = *n
		}
		gateUnknown := need <= 1 && str(r["learned_from"]) == "trainer"
		if gateUnknown {
			need = 0 // a client minimum of 1 on a trainer recipe is no gate: the trainer shows what you can learn
		}
		if skill.Rank == nil {
			continue // the capture has no rank: nothing to compare
		}
		have := *skill.Rank
		spell := i64(r["spell_id"])
		sc := &SkillCheck{Profession: prof, Have: have, Need: need}
		kn := f.c.KnowsRecipe(prof, spell, str(r["name"]), f.itemID)
		listed := kn != character.RecipeUnknown
		likely := kn == character.RecipeLikelyKnown
		known := kn == character.RecipeKnown || likely
		if listed {
			sc.RecipeKnown = &known
		}
		src := RecipeSource{Kind: "known", Line: "you already know the recipe"}
		if !known {
			src = f.recipeSource(r, prof)
		}
		if likely {
			src.Line = "you likely know the recipe (you carry its product). " + character.OpenWindowTip(prof)
		}
		reagents, rok := f.reagents(spell)
		if have >= need {
			if !rok {
				if blocked == nil {
					blocked = r
				}
				continue
			}
			sc.Status = CanMake
			line := fmt.Sprintf("You can make it now (your %s %d, needs %d). ", prof, have, need)
			if gateUnknown {
				line = "You can make it now. "
			}
			switch {
			case !known && listed && src.Kind != "trainer":
				// The skill reaches it but the recipe comes from an item the character does not have.
				sc.Status = NeedsRecipe
				plans := src.Item
				if plans == "" {
					plans = str(r["name"])
				}
				plans = strings.TrimPrefix(plans, "Plans: ")
				line = fmt.Sprintf("Needs the Plans: %s (you don't have them). Your %s %d is enough once you do. ", plans, prof, have)
			case !known && !listed && src.Kind != "trainer":
				line = fmt.Sprintf("You can make it if you have the recipe (your %s %d, needs %d). ", prof, have, need)
				if gateUnknown {
					line = "You can make it if you have the recipe. "
				}
			}
			line += learnSentence(src, known, listed)
			line += "; have " + matsLine(reagents)
			rank := rankCraft
			if missingOf(reagents) == 0 && sc.Status == CanMake {
				rank = rankReadyCraft
			}
			return Path{Kind: Craft, Line: line, Reagents: reagents, Skill: sc, Recipe: &src, rank: rank}, true
		}
		sc.Gap = need - have
		rankNote := f.rankNote(sc, skill, have, need)
		if sc.Gap > ShortMax {
			sc.Status = Far
			line := fmt.Sprintf("You're far short: your %s is %d; it needs %d (%d more points). ", prof, have, need, sc.Gap)
			line += rankNote
			if rok {
				line += "The craft itself takes " + matsLine(reagents) + ". "
			}
			line += f.otherWays(prof)
			return Path{Kind: Craft, Line: line, Skill: sc, Recipe: &src, Informational: true, rank: rankOtherCraft}, true
		}
		sc.Status = Short
		sc.SkillUp = f.skillUpSteps(prof, have, need, spell)
		line := fmt.Sprintf("Your %s is %d; it needs %d (%d more points).", prof, have, need, sc.Gap)
		line += strings.TrimSuffix(" "+rankNote, " ")
		if len(sc.SkillUp) == 0 {
			line += " The game data lists no recipe of yours that gives a skill-up now."
		} else {
			line += " Fastest way up (estimates):"
			for i, s := range sc.SkillUp {
				line += fmt.Sprintf(" %d) %s.", i+1, s.Line)
			}
		}
		line += " Then make it; " + learnSentence(src, known, listed)
		if rok {
			line += "; the craft itself takes " + matsLine(reagents)
		}
		if !f.tradeable() {
			line += "."
		} else {
			line += ". Or buy it on the Auction House if it is listed."
		}
		return Path{Kind: Craft, Line: line, Reagents: reagents, Skill: sc, Recipe: &src, rank: rankCraft}, true
	}
	r := recs[0]
	prof := str(r["skill_line_name"])
	need := 0
	if n := optInt(r["learn_skill"]); n != nil {
		need = *n
	}
	if prof == "" {
		return Path{}, false
	}
	sc := &SkillCheck{Profession: prof, Need: need, Gap: need, Status: NotProfession}
	line := fmt.Sprintf("Made by %s (skill %d). You don't have %s: ", crafters(prof), need, prof)
	if need <= 1 && str(r["learned_from"]) == "trainer" {
		sc.Need, sc.Gap = 0, 0
		line = fmt.Sprintf("Made by %s. You don't have %s: ", crafters(prof), prof)
	}
	if blocked != nil {
		// the character has the profession: the missing piece is a material, never the profession
		prof = str(blocked["skill_line_name"])
		need = 0
		if n := optInt(blocked["learn_skill"]); n != nil {
			need = *n
		}
		sc = &SkillCheck{Profession: prof, Need: need, Status: NotProfession}
		line = fmt.Sprintf("Made by %s (skill %d). You have %s, but a material it needs has no source in the game data: ", crafters(prof), need, prof)
	}
	line += f.otherWays(prof)
	return Path{Kind: Craft, Line: line, Skill: sc, Informational: true, rank: rankOtherCraft}, true
}

// rankNote says, for a recipe past the rank cap the character has trained to, which rank it needs and the character level
// that rank is trained from (the dataset's profession_notes ranks); it fills the check's Rank and RankLevel. It is empty when
// the cap is not known, the recipe is within it, or the dataset lists no ranks.
func (f *finder) rankNote(sc *SkillCheck, skill character.Skill, have, need int) string {
	if skill.Max == nil || need <= *skill.Max {
		return ""
	}
	rank, floor, level, ok := learn.RankFor(f.ds, need)
	if !ok {
		return ""
	}
	sc.Rank, sc.RankLevel = rank, level
	return learn.RankLine(rank, floor, level, have, need, f.c.Level) + " "
}

// otherWays is the advice for a crafted item the character cannot make: the Auction House when the
// item can be traded, and a crafter.
func (f *finder) otherWays(prof string) string {
	if f.tradeable() {
		if int(i64(f.item["bonding"])) == 2 {
			return "buy it on the Auction House (Bind on Equip) or ask a crafter."
		}
		return "buy it on the Auction House or ask a crafter." // a flask or food binds to no one: no binding to name
	}
	return "ask " + wording.A(strings.TrimSuffix(crafters(prof), "s")) + " to make it for you (it is bound when picked up, so not on the Auction House)."
}

// learnSentence says where the recipe comes from, in the right tense for what the capture knows.
func learnSentence(src RecipeSource, known, listed bool) string {
	if src.Kind == "known" {
		if strings.HasPrefix(src.Line, "you likely know") {
			return strings.ToUpper(src.Line[:1]) + src.Line[1:]
		}
		return "You already know the recipe"
	}
	lead := "Learn it"
	if listed {
		lead += " first"
	}
	if src.Kind == "trainer" {
		lead += " " + src.Line
	} else {
		lead += ": " + src.Line
	}
	if !listed {
		lead += " (if you haven't)"
	}
	return lead
}

func matsLine(rs []Reagent) string {
	var mats []string
	for _, g := range rs {
		l := fmt.Sprintf("%d/%d %s", min(g.Have, g.Need), g.Need, g.Name)
		if g.InBank > 0 {
			l += fmt.Sprintf(" (%d in your bank)", g.InBank)
		}
		mats = append(mats, l)
	}
	return strings.Join(mats, ", ")
}

func missingOf(rs []Reagent) int {
	n := 0
	for _, g := range rs {
		n += g.Missing
	}
	return n
}

// profession finds the character's profession by recipe skill line name.
func (f *finder) profession(line string) (string, character.Skill, bool) {
	for _, p := range f.c.Professions {
		if strings.EqualFold(p.Name, line) {
			return p.Name, p, true
		}
	}
	return "", character.Skill{}, false
}

// Materials of a craft: false when a missing one has no way to be had, which makes the craft not
// dependable.
func (f *finder) reagents(spell int64) ([]Reagent, bool) {
	rows, err := f.ds.Filter("recipe_reagents", store.Range{Column: "spell_id", Min: spell, Max: spell})
	if err != nil || len(rows) == 0 {
		return nil, false
	}
	sort.SliceStable(rows, func(i, j int) bool { return i64(rows[i]["reagent_item_id"]) < i64(rows[j]["reagent_item_id"]) })
	bags, bank := map[int64]int{}, map[int64]int{}
	for _, s := range f.c.Bags {
		bags[int64(s.ItemID)] += s.Count
	}
	for _, s := range f.c.Bank {
		bank[int64(s.ItemID)] += s.Count
	}
	var out []Reagent
	for _, r := range rows {
		id := i64(r["reagent_item_id"])
		it, err := f.ds.Get("items", id)
		if err != nil || str(it["name"]) == "" {
			return nil, false
		}
		g := Reagent{ItemID: id, Name: str(it["name"]), Need: int(i64(r["count"])), InBags: bags[id], InBank: bank[id]}
		if g.Need <= 0 {
			g.Need = 1
		}
		g.Have = g.InBags + g.InBank
		if g.Missing = g.Need - g.Have; g.Missing < 0 {
			g.Missing = 0
		}
		if g.Missing > 0 {
			g.How = f.getReagent(id, it)
			if o, ok := vendors.BestFor(f.c, f.ds, id); ok {
				line := o.LineFor(g.Missing)
				buy := strings.ToLower(line[:1]) + line[1:]
				switch {
				case strings.HasPrefix(g.How, "gather"):
					g.How += ", or " + buy // the character's own skill stays first
				default:
					g.How = buy
				}
				g.Offer, g.Source = &o, o.Source
			}
			if g.How == "" {
				return nil, false
			}
		}
		out = append(out, g)
	}
	return out, true
}

// gatherer is the gathering profession that yields an item, by the item's name.
func gatherer(name string) string {
	w := " " + strings.ToLower(name) + " "
	has := func(subs ...string) bool {
		for _, s := range subs {
			if strings.Contains(w, " "+s+" ") || strings.HasSuffix(strings.TrimSpace(w), " "+s) {
				return true
			}
		}
		return false
	}
	switch {
	case has("ore", "stone"):
		return "Mining"
	case has("herb", "peacebloom", "silverleaf", "earthroot", "mageroyal", "briarthorn", "bruiseweed", "stranglekelp", "kingsblood", "liferoot", "fadeleaf", "goldthorn", "sungrass", "moss"):
		return "Herbalism"
	case has("leather", "hide", "pelt", "scale"):
		return "Skinning"
	}
	return ""
}

// node is a gathering node that yields an item: its name, the zone it stands in and the skill it needs (0 when unknown).
type node struct {
	id               int64
	name, zone, prof string
	skill            int
}

// nodesOf are the nodes the item's gathered and object rows name. The dataset's gathered rows carry the node's name,
// skill and profession and its gathering_nodes rows the zones; an object row names a node by id only.
func (f *finder) nodesOf(rows []store.Row) []node {
	var out []node
	at := map[int64]int{}
	for _, l := range rows {
		if !kindHas(str(l["source_kind"]), "object", "gather", "node") {
			continue
		}
		id := i64(l["node_id"])
		if id == 0 {
			id = i64(l["source_id"])
		}
		n := node{id: id, name: str(l["node_name"]), prof: str(l["profession"]), skill: int(i64(l["skill_required"]))}
		if i, ok := at[id]; ok { // the object row and the gathered row of one node are one node
			o := &out[i]
			o.name, o.prof = cmpOr(o.name, n.name), cmpOr(o.prof, n.prof)
			if o.skill == 0 {
				o.skill = n.skill
			}
			continue
		}
		if zs, err := f.ds.Filter("gathering_nodes", store.Range{Column: "node_id", Min: id, Max: id}); err == nil {
			for _, z := range zs {
				n.name, n.prof = cmpOr(n.name, str(z["name"])), cmpOr(n.prof, str(z["profession"]))
				if n.skill == 0 {
					n.skill = int(i64(z["skill_required"]))
				}
				if zn := str(z["zone_name"]); zn != "" {
					n.zone = appendZone(n.zone, zn)
				}
			}
		}
		if o, err := f.ds.Get("objects", id); err == nil {
			n.name = cmpOr(n.name, str(o["name"]))
			n.zone = cmpOr(n.zone, str(o["zone_name"]))
		}
		if n.name == "" && n.prof == "" {
			continue // an object of no gathering node (a chest, a bucket) is not a place to gather it
		}
		at[id] = len(out)
		out = append(out, n)
	}
	return out
}

// placedNodes are the nodes the dataset says something about (a skill, a name, a profession or a zone). An object
// the dataset has no node row for is a bare id: with the skill unknown it would pass for a node any skill can take,
// so it is left out.
func placedNodes(nodes []node) []node {
	var out []node
	for _, n := range nodes {
		if n.skill > 0 || n.name != "" || n.prof != "" || n.zone != "" {
			out = append(out, n)
		}
	}
	return out
}

// yieldNodes are the nodes the dataset's gathering_yields name for the item that its loot rows leave out: the same herb or ore
// grows from a differently numbered node in another zone, and only the yields table links that node to the item.
func (f *finder) yieldNodes(item int64, have []node) []node {
	ys, err := f.ds.Filter("gathering_yields", store.Range{Column: "item_id", Min: item, Max: item})
	if err != nil {
		return nil
	}
	seen := map[int64]bool{}
	for _, n := range have {
		seen[n.id] = true
	}
	var out []node
	for _, y := range ys {
		id := i64(y["node_id"])
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		zs, err := f.ds.Filter("gathering_nodes", store.Range{Column: "node_id", Min: id, Max: id})
		if err != nil || len(zs) == 0 {
			continue
		}
		n := node{id: id}
		for _, z := range zs {
			n.name, n.prof = cmpOr(n.name, str(z["name"])), cmpOr(n.prof, str(z["profession"]))
			if n.skill == 0 {
				n.skill = int(i64(z["skill_required"]))
			}
			n.zone = appendZone(n.zone, str(z["zone_name"]))
		}
		out = append(out, n)
	}
	return out
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func appendZone(zones, z string) string {
	if zones == "" {
		return z
	}
	for _, x := range strings.Split(zones, "|") {
		if x == z {
			return zones
		}
	}
	return zones + "|" + z
}

// getReagent is how to get a missing reagent: gather it with the character's own gathering skill (when a node
// that yields it is within that skill), buy it from a vendor (the dataset's sold-by rows), or buy it on the Auction
// House when it can be traded. "" when none applies.
func (f *finder) getReagent(id int64, it store.Row) string {
	rows, _ := f.ds.Filter("loot_sources", store.Range{Column: "item_id", Min: id, Max: id})
	name := str(it["name"])
	nodes := f.nodesOf(rows)
	nodes = append(nodes, f.yieldNodes(id, nodes)...)
	g := gatherer(name)
	if g == "" {
		for _, n := range nodes {
			if n.prof != "" {
				g = n.prof
				break
			}
		}
	}
	short := ""
	if g != "" {
		if _, sk, ok := f.profession(g); ok {
			have := 0
			if sk.Rank != nil {
				have = *sk.Rank
			}
			var within []node
			least := 0
			nodes = placedNodes(nodes)
			for _, n := range nodes {
				if n.skill <= have {
					within = append(within, n)
				}
				if least == 0 || n.skill < least {
					least = n.skill
				}
			}
			if len(nodes) == 0 || len(within) > 0 {
				how := "gather it with your " + g
				if len(nodes) == 0 {
					how += " (the game data has no node for it, so I can't say what skill it needs)"
				}
				var names, zones []string
				for _, n := range within {
					names = appendUnique(names, n.name)
					for _, z := range strings.Split(n.zone, "|") {
						zones = appendUnique(zones, z)
					}
				}
				if len(names) > 0 {
					how += ": " + strings.Join(cut(names, 2), " or ")
				}
				if len(zones) > 0 {
					how += " in " + strings.Join(cut(zones, 3), ", ")
				}
				return how
			}
			short = fmt.Sprintf(" (gathering it needs %s %d; yours is %d)", g, least, have)
		}
	}
	for _, l := range rows {
		if kindHas(str(l["source_kind"]), "vendor", "sold by") {
			return "buy it from a vendor" + short
		}
	}
	if how := f.craftReagent(rows); how != "" {
		return how + short
	}
	if Tradeable(int(i64(it["bonding"])), int(i64(it["quality"]))) {
		return "buy it on the Auction House" + short
	}
	return ""
}

// craftReagent is "make it with your Mining: Smelt Copper" when a crafted row of the reagent names a profession the
// character has at the skill the recipe is learned at; "" otherwise.
func (f *finder) craftReagent(rows []store.Row) string {
	for _, l := range rows {
		if str(l["source_kind"]) != "crafted" {
			continue
		}
		prof := str(l["profession"])
		_, sk, ok := f.profession(prof)
		if !ok || sk.Rank == nil || *sk.Rank < int(i64(l["learn_skill"])) {
			continue
		}
		how := "make it with your " + prof
		if r, err := f.ds.Filter("recipes", store.Range{Column: "spell_id", Min: i64(l["source_id"]), Max: i64(l["source_id"])}); err == nil && len(r) > 0 && str(r[0]["name"]) != "" {
			how += ": " + str(r[0]["name"])
		}
		return how
	}
	return ""
}

func appendUnique(l []string, s string) []string {
	if s == "" {
		return l
	}
	for _, x := range l {
		if x == s {
			return l
		}
	}
	return append(l, s)
}

func cut(l []string, n int) []string {
	if len(l) > n {
		return l[:n]
	}
	return l
}

// AuctionTradeable reports whether an item can be bought on the Auction House as gear: tradeable
// (not bound on pickup) and uncommon quality or better.
func AuctionTradeable(bonding, quality int) bool { return Tradeable(bonding, quality) && quality >= 2 }

// worldDrop reports whether an item is a random world drop: carried by many creatures, or only by
// creatures that drop it rarely.
func worldDrop(crs []creature) bool {
	if len(crs) == 0 {
		return false
	}
	if len(crs) > WorldDropMany {
		return true
	}
	for _, cr := range crs {
		if cr.hasChance && cr.chance >= Sometimes {
			return false
		}
	}
	return true
}

// craftedConsumable is true for a flask, elixir, potion or food (the consumable class) that a profession's
// recipe makes and no vendor sells: common quality, so no gear rule holds it back, yet it is sold on the Auction
// House all the same.
func (f *finder) craftedConsumable() bool {
	if i64(f.item["class_id"]) != 0 {
		return false
	}
	recs, err := f.ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: f.itemID, Max: f.itemID})
	if err != nil || len(recs) == 0 {
		return false
	}
	_, sold := vendors.BestFor(f.c, f.ds, f.itemID)
	return !sold
}

// auction is the Auction House path: a tradeable item of uncommon quality or better that is a world
// drop, or Bind on Equip from any source. It never says or depends on a price.
func (f *finder) auction(crs []creature) (Path, bool) {
	bonding, quality := int(i64(f.item["bonding"])), int(i64(f.item["quality"]))
	if _, known := f.item["bonding"].(int64); known && Tradeable(bonding, quality) && f.craftedConsumable() {
		return Path{Kind: Auction, Line: "Crafters make it and sell it, so it is on the Auction House.", rank: rankAuction}, true
	}
	if _, known := f.item["bonding"].(int64); !known || !AuctionTradeable(bonding, quality) {
		return Path{}, false // an unknown binding is not claimed tradeable
	}
	if worldDrop(crs) {
		return Path{Kind: Auction, Line: "Common world drop. Usually cheap on the Auction House.", rank: rankAuction}, true
	}
	if bonding == 2 && len(f.loot) > 0 {
		return Path{Kind: Auction, Line: "Bind on Equip, so it can be bought. Usually on the Auction House.", rank: rankAuction}, true
	}
	return Path{}, false
}

// vendor is the vendor path: a vendor in the dataset's vendor_sources sells the item. A cheap offer
// (see vendors.Offer.Cheap) stands beside the Auction House, above quests not yet picked up, dungeons
// and farming; a dearer one still ranks above farming a creature but below a dungeon or a craft.
func (f *finder) vendor() (Path, bool) {
	o, ok := vendors.BestFor(f.c, f.ds, f.itemID)
	if !ok {
		return Path{}, false
	}
	rank := rankCraft
	if o.Cheap(f.level) {
		rank = rankAuction
	}
	p := Path{Kind: Vendor, Line: o.Line() + ".", Offer: &o, Source: o.Source, Credit: vendors.Credit, rank: rank}
	if o.Seen() {
		p.Credit = ""
	}
	return p, true
}

// creatures lists the creatures that carry the item, one per creature, best chance first.
func (f *finder) creatures() []creature {
	type acc struct{ kills, drops int64 }
	sums := map[int64]*acc{}
	tiers := map[int64]string{}
	var ids []int64
	for _, l := range f.loot {
		if str(l["source_kind"]) != "creature" {
			continue
		}
		id := i64(l["source_id"])
		a := sums[id]
		if a == nil {
			a = &acc{}
			sums[id] = a
			ids = append(ids, id)
		}
		a.kills += i64(l["kills"])
		a.drops += i64(l["drops"])
		if t := str(l["tier"]); t != "" {
			tiers[id] = t
		}
	}
	var out []creature
	for _, id := range ids {
		cr := creature{id: id, tier: tiers[id]}
		if a := sums[id]; a.kills > 0 {
			cr.chance, cr.hasChance = 100*float64(a.drops)/float64(a.kills), true
		}
		if n, err := f.ds.Get("npcs", id); err == nil {
			cr.name, cr.zone = str(n["name"]), str(n["zone_name"])
			lo, hi := optInt(n["min_level"]), optInt(n["max_level"])
			if lo == nil {
				lo = hi
			}
			if hi == nil {
				hi = lo
			}
			cr.hasLevel = lo != nil
			cr.inRange = f.level > 0 && lo != nil && *hi >= f.level-gear.SourceBelow && *lo <= f.level+gear.SourceAbove
		}
		out = append(out, cr)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].chance != out[j].chance {
			return out[i].chance > out[j].chance
		}
		return out[i].id < out[j].id
	})
	return out
}

func chanceWord(ch float64) string {
	switch {
	case ch > Often:
		return "often"
	case ch >= Sometimes:
		return "sometimes"
	}
	return ""
}

// dungeon is the boss path: a boss of a dungeon in the character's level range that drops the item
// at least sometimes.
func (f *finder) dungeon(crs []creature) (Path, bool) {
	if f.level == 0 {
		return Path{}, false
	}
	for _, cr := range crs {
		word := chanceWord(cr.chance)
		if !cr.hasChance || word == "" {
			continue
		}
		bosses, err := f.ds.Filter("instance_bosses", store.Range{Column: "creature_id", Min: cr.id, Max: cr.id})
		if err != nil {
			continue
		}
		for _, b := range bosses {
			if dungeons.AlternateMode(f.ds, b) {
				continue // an alternate mode's boss is not one of the dungeon's own
			}
			rows, err := f.ds.Filter("instances", store.Range{Column: "map_id", Min: i64(b["map_id"]), Max: i64(b["map_id"])})
			if err != nil || len(rows) == 0 || rows[0]["instance_type"] != "dungeon" {
				continue
			}
			in := rows[0]
			lo, hi := optInt(in["min_level"]), optInt(in["max_level"])
			if lo == nil || hi == nil || *hi < f.level-DungeonWindow || *lo > f.level+DungeonWindow {
				continue
			}
			boss := str(b["name"])
			if boss == "" {
				boss = cr.name
			}
			if boss == "" || str(in["name"]) == "" {
				continue
			}
			return Path{Kind: Dungeon, Line: fmt.Sprintf("Drops %s from %s in %s (levels %d to %d)", word, boss, str(in["name"]), *lo, *hi), Boss: boss, Dungeon: str(in["name"]), rank: rankDungeon}, true
		}
	}
	return Path{}, false
}

// named is the creature path: one to three specific creatures carry the item at NamedMin or more,
// their drop is verified or confirmed, and they live in the character's level range.
func (f *finder) named(crs []creature) (Path, bool) {
	var good []creature
	for _, cr := range crs {
		if cr.hasChance && cr.chance >= NamedMin && cr.name != "" && cr.inRange && (cr.tier == "verified" || cr.tier == "confirmed") {
			good = append(good, cr)
		}
	}
	if len(good) == 0 || len(good) > NamedMax || len(crs) > WorldDropMany {
		return Path{}, false
	}
	var from []string
	for _, cr := range good {
		s := cr.name
		if cr.zone != "" {
			s += " in " + cr.zone
		}
		from = append(from, s)
	}
	return Path{Kind: Creature, Line: wording.Upper("drops often from " + strings.Join(from, " or ")), Creature: good[0].name, rank: rankCreature}, true
}
