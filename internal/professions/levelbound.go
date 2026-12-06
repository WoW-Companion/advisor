package professions

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// A level-bound skill has no ranks, tiers or trainer: its cap is a multiple of the character level (Lockpicking:
// five times the level, up to 300) and it rises only by using it. The dataset says which skills these are in a
// profession_notes rules row whose subject is the skill; the generic rank path must never plan one.

// LevelRule is the cap rule of a level-bound skill.
type LevelRule struct {
	Skill string // the skill's name as the dataset's rule row spells it
	Per   int    // skill points of cap per character level
	Max   int    // the highest the cap goes
}

// Cap is the skill cap of a character of the level (Max when the level is unknown).
func (r LevelRule) Cap(level int) int {
	if level <= 0 {
		return r.Max
	}
	return min(r.Per*level, r.Max)
}

// LevelFor is the lowest character level whose cap reaches the skill.
func (r LevelRule) LevelFor(skill int) int {
	if r.Per <= 0 {
		return 0
	}
	return (skill + r.Per - 1) / r.Per
}

var (
	levelRuleText = regexp.MustCompile(`(?i)\b(\w+) times the character level(?:, up to (\d+))?`)
	numberWords   = map[string]int{"two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10}
	// levelBoundBuiltin is the rule a dataset from before the cap rule row carries: only Lockpicking is level-bound.
	levelBoundBuiltin = map[string]LevelRule{"lockpicking": {"Lockpicking", 5, 300}}
)

// LevelBound is the cap rule of a skill whose cap is a multiple of the character level, read from the dataset's
// profession_notes rules rows; a dataset without the row (an older one) still knows Lockpicking. ok is false for
// every ranked profession.
func LevelBound(ds store.DataStore, skill string) (LevelRule, bool) {
	key := strings.ToLower(strings.TrimSpace(skill))
	if key == "" {
		return LevelRule{}, false
	}
	if ds != nil {
		rows, _ := ds.Filter("profession_notes", store.Range{Column: "section", Min: "rules", Max: "rules"})
		for _, r := range rows {
			if !strings.EqualFold(asText(r["subject"]), key) {
				continue
			}
			m := levelRuleText.FindStringSubmatch(asText(r["text"]))
			if m == nil {
				continue
			}
			per, err := strconv.Atoi(m[1])
			if err != nil {
				per = numberWords[strings.ToLower(m[1])]
			}
			top, _ := strconv.Atoi(m[2])
			if top == 0 {
				top = 300
			}
			if per > 0 {
				return LevelRule{asText(r["subject"]), per, top}, true
			}
		}
	}
	b, ok := levelBoundBuiltin[key]
	return b, ok
}

// LockStep is one row of the dataset's lockpicking_routes: where to pick for a band of skill.
type LockStep struct {
	Step, From, To int
	Faction        string
	Zone, Subzone  string
	Place, Object  string
	Notes          string
	AltOf          int // the main step this one is another spot for; 0 on a main step
}

// spot is the step's place worded once: the place, then the zone when the place does not already say it.
func (s LockStep) spot() string {
	where := s.Place
	if where == "" {
		where = s.Subzone
	}
	if s.Zone != "" && !strings.Contains(strings.ToLower(where), strings.ToLower(s.Zone)) {
		if where == "" {
			return s.Zone
		}
		return where + " in " + s.Zone
	}
	return where
}

// LockRoute is a faction's Lockpicking route: its main steps by skill, and the alternatives for each.
type LockRoute struct {
	Main []LockStep
	Alts map[int][]LockStep // main step -> its alternative spots
}

// LoadLockpickingRoute reads the dataset's lockpicking_routes for the faction (and the steps for both); ok is false
// when the dataset has no such table (an older one) or no usable main step. A faction the character does not state
// keeps every step.
func LoadLockpickingRoute(ds store.DataStore, faction string) (LockRoute, bool) {
	rt := LockRoute{Alts: map[int][]LockStep{}}
	if ds == nil {
		return rt, false
	}
	rows, err := ds.Filter("lockpicking_routes", store.Range{Column: "step"})
	if err != nil {
		return rt, false
	}
	for _, r := range rows {
		f := strings.ToLower(asText(r["faction"]))
		if faction != "" && f != "" && f != "both" && !strings.EqualFold(f, faction) {
			continue
		}
		s := LockStep{Step: int(asNum(r["step"])), From: int(asNum(r["skill_from"])), To: int(asNum(r["skill_to"])), Faction: f,
			Zone: asText(r["zone_name"]), Subzone: asText(r["subzone"]), Place: asText(r["place_name"]), Object: asText(r["object_name"]),
			Notes: asText(r["notes"]), AltOf: int(asNum(r["alternative_of"]))}
		if s.To <= s.From {
			continue
		}
		if s.AltOf > 0 {
			rt.Alts[s.AltOf] = append(rt.Alts[s.AltOf], s)
		} else {
			rt.Main = append(rt.Main, s)
		}
	}
	sort.SliceStable(rt.Main, func(i, j int) bool { return rt.Main[i].From < rt.Main[j].From })
	return rt, len(rt.Main) > 0
}

// Covering is the index of the main step whose band holds the skill, -1 when none does.
func (rt LockRoute) Covering(skill int) int {
	for i, s := range rt.Main {
		if skill >= s.From && skill < s.To {
			return i
		}
	}
	return -1
}

// lockboxName is a lockbox, junkbox or locked container by name.
var lockboxName = regexp.MustCompile(`(?i)\b(lock ?box(es)?|junk ?box(es)?|strongbox(es)?|footlocker(s)?)\b`)

// LockReq is a lockable item and the Lockpicking skill its lock needs.
type LockReq struct {
	ID       int64
	Name     string
	Required int
}

// LoadLockRequirements reads the dataset's lock_requirements item rows by item id and by lower-cased name; the maps
// are empty (and ok false) for a dataset without the table.
func LoadLockRequirements(ds store.DataStore) (byID map[int64]LockReq, byName map[string]LockReq, ok bool) {
	byID, byName = map[int64]LockReq{}, map[string]LockReq{}
	if ds == nil {
		return byID, byName, false
	}
	rows, err := ds.Filter("lock_requirements", store.Range{Column: "kind"})
	if err != nil {
		return byID, byName, false
	}
	for _, r := range rows {
		req := LockReq{ID: asNum(r["id"]), Name: asText(r["name"]), Required: int(asNum(r["required_skill"]))}
		if req.Name == "" || req.Required <= 0 || req.Required > 300 {
			continue // a client placeholder above the 300 cap is no lock a player picks
		}
		if asText(r["kind"]) == "item" {
			byID[req.ID] = req
		}
		byName[strings.ToLower(req.Name)] = req
	}
	return byID, byName, len(byName) > 0
}

// Skill-up colours of a lock, by how far the skill is above what the lock needs: orange under 25 over, yellow under
// 50, green under 75, grey from 75.
const (
	lockOrangeSpan = 25
	lockYellowSpan = 50
	lockGreenSpan  = 75
)

// LockColour is the colour of a lock that needs required, at the skill: it never raises skill once grey.
func LockColour(skill, required int) string {
	switch over := skill - required; {
	case over < lockOrangeSpan:
		return "orange"
	case over < lockYellowSpan:
		return "yellow"
	case over < lockGreenSpan:
		return "green"
	}
	return "grey"
}

// LockPoints words how reliably a pick of the colour raises skill.
func lockPoints(colour string) string {
	switch colour {
	case "orange":
		return "every pick raises skill"
	case "yellow":
		return "most picks raise skill"
	case "green":
		return "few picks raise skill"
	}
	return "picks no longer raise skill"
}

// skillValue is the character's rank in a skill, from the professions list else the skill list.
func skillValue(c character.Character, name string) (int, bool) {
	for _, s := range c.Professions {
		if strings.EqualFold(s.Name, name) && s.Rank != nil {
			return *s.Rank, true
		}
	}
	for _, s := range c.Skills {
		if strings.EqualFold(s.Name, name) && s.Rank != nil {
			return *s.Rank, true
		}
	}
	return 0, false
}

// LockHint is the plan's Lockpicking line: where to pick for the skill, for a character whose dataset names it.
type LockHint struct {
	Skill, To int
	Zone      string
	Place     string
	Object    string
}

// lockHint is the main step covering the character's skill, nil when the dataset has no route for the faction, the
// skill sits at its cap (nothing to pick for) or no step covers it.
func lockHint(c character.Character, ds store.DataStore, rule LevelRule, sk character.Skill) *LockHint {
	rt, ok := LoadLockpickingRoute(ds, c.Faction)
	if !ok || sk.Rank == nil {
		return nil
	}
	level := 0
	if c.Level != nil {
		level = *c.Level
	}
	if *sk.Rank >= rule.Cap(level) {
		return nil
	}
	i := rt.Covering(*sk.Rank)
	if i < 0 {
		return nil
	}
	s := rt.Main[i]
	return &LockHint{Skill: *sk.Rank, To: min(s.To, rule.Cap(level)), Zone: s.Zone, Place: s.spot(), Object: s.Object}
}

// bagLockbox is a lockbox in the bags (or bank) and what the dataset says its lock needs.
type bagLockbox struct {
	Name     string
	Count    int
	Required int // 0 when the dataset has no lock row for it
}

func lockboxesHeld(c character.Character, byID map[int64]LockReq, byName map[string]LockReq) []bagLockbox {
	var out []bagLockbox
	idx := map[string]int{}
	add := func(s character.ItemStack) {
		req, known := byID[int64(s.ItemID)]
		if !known {
			req, known = byName[strings.ToLower(s.Name)]
		}
		if !known && !lockboxName.MatchString(s.Name) {
			return
		}
		name := s.Name
		if known && name == "" {
			name = req.Name
		}
		if i, seen := idx[strings.ToLower(name)]; seen {
			out[i].Count += s.Count
			return
		}
		idx[strings.ToLower(name)] = len(out)
		out = append(out, bagLockbox{name, s.Count, req.Required})
	}
	for _, s := range c.Bags {
		add(s)
	}
	return out
}

// LevelBoundLines are the facts of a level-bound skill for the character: the cap rule and where the character is
// under it, no rank and no trainer, the dataset's route step for their faction and skill and the next one, the
// lockboxes in their bags, and when to move on. A dataset without the route says no route data is loaded and never
// words a path as estimated.
func LevelBoundLines(c character.Character, ds store.DataStore, rule LevelRule, skill int) []string {
	name := titleCase(rule.Skill)
	var out []string
	out = append(out, fmt.Sprintf("%s has no ranks, tiers or trainer: its cap is %d × your character level, up to %d, and it rises only by using it. Name no rank, tier or trainer for it, and never call its path an estimate.", name, rule.Per, rule.Max))
	level := 0
	if c.Level != nil {
		level = *c.Level
	}
	cap := rule.Cap(level)
	if level > 0 {
		out = append(out, fmt.Sprintf("You are level %d, so your %s cap is %d; you are at %d.", level, name, cap, skill))
	} else {
		out = append(out, fmt.Sprintf("Your %s is %d; your level is not captured, so the cap (%d × level, up to %d) cannot be stated.", name, skill, rule.Per, rule.Max))
	}
	atCap := level > 0 && skill >= cap
	if atCap {
		if cap >= rule.Max {
			out = append(out, fmt.Sprintf("You are at %d, the most %s ever reaches; nothing is left to climb.", cap, name))
		} else {
			out = append(out, fmt.Sprintf("You are at your cap: it rises %d with each character level (level %d: %d), and that is the limit, not a missing rank or trainer; picking cannot take you past it. Keep levelling the character to raise it.", rule.Per, level+1, rule.Cap(level+1)))
		}
	}
	byID, byName, haveLocks := LoadLockRequirements(ds)
	rt, haveRoute := LoadLockpickingRoute(ds, c.Faction)
	if haveRoute {
		out = append(out, routeLines(rt, rule, name, skill, level, atCap, byName)...)
	} else {
		out = append(out, fmt.Sprintf("No %s route data is loaded (an older dataset): say so, name no place, zone or object for it, never call a path an estimate, and point to picking the lockboxes they carry or loot.", name))
	}
	boxes := lockboxesHeld(c, byID, byName)
	out = append(out, lockboxLines(boxes, skill, haveLocks, haveRoute)...)
	return out
}

// routeLines are the route facts: the faction's step covering the skill with its alternatives and notes, then the next.
func routeLines(rt LockRoute, rule LevelRule, name string, skill, level int, atCap bool, byName map[string]LockReq) []string {
	var out []string
	side := ""
	if len(rt.Main) > 0 && rt.Main[0].Faction != "" && rt.Main[0].Faction != "both" {
		side = " (" + titleCase(rt.Main[0].Faction) + " route)"
	}
	i := rt.Covering(skill)
	if i < 0 {
		last := rt.Main[len(rt.Main)-1]
		if skill >= last.To {
			return append(out, fmt.Sprintf("The route%s ends at skill %d; nothing past it.", side, last.To))
		}
		return append(out, fmt.Sprintf("The route%s has no step for skill %d.", side, skill))
	}
	cur := rt.Main[i]
	out = append(out, fmt.Sprintf("Route step for your skill%s, skill %d to %d: %s", side, cur.From, cur.To, stepText(cur, byName, skill)))
	for _, a := range rt.Alts[cur.Step] {
		if a.To <= skill {
			continue
		}
		from := ""
		if a.From > skill {
			from = fmt.Sprintf(" from skill %d", a.From)
		}
		out = append(out, fmt.Sprintf("  Alternative%s (skill %d to %d): %s", from, a.From, a.To, stepText(a, byName, skill)))
	}
	if level > 0 && cur.To > rule.Cap(level) {
		out = append(out, fmt.Sprintf("  Your cap of %d stops this step short of %d: at your cap, wait for the next character levels.", rule.Cap(level), cur.To))
	}
	if i+1 < len(rt.Main) {
		next := rt.Main[i+1]
		line := fmt.Sprintf("Next step (skill %d to %d): %s", next.From, next.To, stepText(next, byName, skill))
		if need := rule.LevelFor(next.From); level > 0 && next.From > rule.Cap(level) {
			line += fmt.Sprintf(" It starts at skill %d, above your cap of %d: character level %d unlocks it.", next.From, rule.Cap(level), need)
		} else if level > 0 && cur.To > rule.Cap(level) {
			line += fmt.Sprintf(" It starts at skill %d (character level %d).", next.From, need)
		}
		out = append(out, line)
		for _, a := range rt.Alts[next.Step] {
			out = append(out, fmt.Sprintf("  Alternative (skill %d to %d): %s", a.From, a.To, stepText(a, byName, skill)))
		}
	} else {
		out = append(out, fmt.Sprintf("That is the last step of the route; it ends at skill %d.", cur.To))
	}
	out = append(out, "Take every place, zone, object and note about where to pick "+name+" from these lines only, never from general knowledge.")
	return out
}

// stepText words one step: object, place, notes, and the colour of the object at the skill when its lock is known.
func stepText(s LockStep, byName map[string]LockReq, skill int) string {
	var b strings.Builder
	b.WriteString("pick " + s.Object)
	if where := s.spot(); where != "" {
		b.WriteString(" at " + where)
	}
	b.WriteString(".")
	if s.Notes != "" {
		b.WriteString(" Note: " + strings.TrimSuffix(s.Notes, ".") + ".")
	}
	if req, ok := byName[strings.ToLower(s.Object)]; ok {
		col := LockColour(skill, req.Required)
		b.WriteString(fmt.Sprintf(" Its lock needs skill %d: %s at your skill (%s); it turns grey at %d, move on then.", req.Required, col, lockPoints(col), req.Required+lockGreenSpan))
	}
	return b.String()
}

// lockboxLines are the lockboxes in the bags: the ones the skill opens now and the ones that need more.
func lockboxLines(boxes []bagLockbox, skill int, haveLocks, haveRoute bool) []string {
	if len(boxes) == 0 {
		if !haveRoute && !haveLocks {
			return []string{"Lockboxes you loot are the way to raise it: open any you find (none in your bags now)."}
		}
		return nil
	}
	var now, later, unknown []string
	for _, b := range boxes {
		label := b.Name
		if b.Count > 1 {
			label = fmt.Sprintf("%d × %s", b.Count, b.Name)
		}
		switch {
		case b.Required == 0:
			unknown = append(unknown, label)
		case b.Required <= skill:
			col := LockColour(skill, b.Required)
			now = append(now, fmt.Sprintf("%s (needs %d; %s at your skill, %s)", label, b.Required, col, lockPoints(col)))
		default:
			later = append(later, fmt.Sprintf("%s (needs %d, you are %d short; it is a skill-up source once you reach %d)", label, b.Required, b.Required-skill, b.Required))
		}
	}
	var out []string
	if len(now) > 0 {
		out = append(out, "Lockboxes in your bags you can open now (an orange, yellow or green one raises skill and is a skill-up source; a grey one only gives its loot): "+strings.Join(now, "; ")+".")
	}
	if len(later) > 0 {
		out = append(out, "Lockboxes in your bags that need more skill first: "+strings.Join(later, "; ")+".")
	}
	if len(unknown) > 0 {
		out = append(out, "Lockboxes in your bags to pick (the dataset has no lock skill for them: state no skill number): "+strings.Join(unknown, "; ")+".")
	}
	return out
}

// levelBoundPath is the plan of a level-bound skill: no bands, tiers or trainer, the cap rule and the route facts.
func levelBoundPath(c character.Character, ds store.DataStore, rule LevelRule, sk character.Skill, pa Path) Path {
	level := 0
	if c.Level != nil {
		level = *c.Level
	}
	pa.Profession, pa.Skill, pa.Target = sk.Name, *sk.Rank, rule.Cap(level)
	pa.Where = LevelBoundLines(c, ds, rule, *sk.Rank)
	return pa
}
