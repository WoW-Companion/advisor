package professions

import (
	"fmt"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/store"
)

// where fills the "where you are" lines: skill, tier, the next tier's cap and gate, the trainer.
func (p *planner) where(pa *Path, sk character.Skill, allowed int, allowedTier Tier) {
	line := fmt.Sprintf("%s skill %d, %s tier", sk.Name, p.skill, pa.Tier)
	if sk.Max != nil {
		line += fmt.Sprintf(" (your rank holds up to %d)", *sk.Max)
	}
	pa.Where = append(pa.Where, line+".")
	if next, ok := p.notes.NextTier(allowed); ok {
		lv := 0
		if p.c.Level != nil {
			lv = *p.c.Level
		}
		if lv >= next.MinLevel {
			pa.Where = append(pa.Where, fmt.Sprintf("Next tier: %s, cap %d, level %d needed (you are level %d, so you can train it).", next.Name, next.SkillCap, next.MinLevel, lv))
		} else {
			pa.Where = append(pa.Where, fmt.Sprintf("Next tier: %s, cap %d, opens at level %d (you are level %d).", next.Name, next.SkillCap, next.MinLevel, lv))
		}
	}
	if sk.Max != nil && *sk.Max < pa.Target {
		pa.Where = append(pa.Where, fmt.Sprintf("Your current rank stops at %d: train the next rank when you get there.", *sk.Max))
	}
	next := "Journeyman"
	if n, ok := p.notes.NextTier(allowed); ok {
		next = n.Name
	}
	// A rank cap below what the level allows means a rank is due now: the one after the cap the character holds.
	// It is the rank to train, so its gate, price and trainer (or book) come first, not the rank the level opens next.
	if sk.Max != nil && *sk.Max < allowed {
		if t, ok := p.notes.NextTier(*sk.Max); ok {
			next = t.Name
			line, via := p.trainNow(t)
			pa.Where = append(pa.Where, line)
			if via {
				return
			}
		}
	}
	pa.Where = append(pa.Where, p.trainerStep(next))
}

// tierRow is what the dataset's profession_tiers holds about one rank for the character's side: the skill and the
// character level it needs and its training price; a zero is a value the dataset does not hold.
type tierRow struct {
	Skill, Level int
	Cost         int64
}

// tierGate reads the rank's row (the cheapest priced row when several sides list it); found is false when the table has
// none.
func tierGate(ds store.DataStore, profession, tier, faction string) (g tierRow, found bool) {
	if ds == nil {
		return g, false
	}
	rows, _ := ds.Filter("profession_tiers", store.Range{Column: "profession", Min: profession, Max: profession})
	for _, r := range rows {
		if !strings.EqualFold(asText(r["tier"]), tier) {
			continue
		}
		if f := asText(r["faction"]); f != "" && !strings.EqualFold(f, "both") && faction != "" && !strings.EqualFold(f, faction) {
			continue
		}
		found = true
		if v := asInt(r["skill_required"]); v != nil && g.Skill == 0 {
			g.Skill = *v
		}
		if v := asInt(r["min_level"]); v != nil && g.Level == 0 {
			g.Level = *v
		}
		if c := asI64(r["cost_copper"]); c > 0 && (g.Cost == 0 || c < g.Cost) {
			g.Cost = c
		}
	}
	return g, found
}

// price says what the rank costs, or that the game data lists no price: a price is never guessed.
func (g tierRow) price() string {
	if g.Cost > 0 {
		return "Training costs " + Money(g.Cost) + "."
	}
	return "The game data lists no training price for it."
}

// trainNow is the line for the rank the character must get next: the skill and character level it needs (the
// dataset's profession_tiers, else the notes' ranks), whether the level is reached, the price, and when the rank is a
// book or a quest and no trainer's, who gives it (via: the line already says where, so no trainer line follows).
func (p *planner) trainNow(t Tier) (line string, via bool) {
	g, found := tierGate(p.ds, p.prof, t.Name, p.c.Faction)
	skill, level := g.Skill, g.Level
	if level == 0 {
		level = t.MinLevel
	}
	if found && skill > 0 {
		line = fmt.Sprintf("Train now: %s %s (character level %d, skill %d, rank cap %d).", p.prof, t.Name, level, skill, t.SkillCap)
	} else {
		// no tier row for this profession: the skill it is opened at is not known, so none is stated
		line = fmt.Sprintf("Train now: %s %s (character level %d, rank cap %d; the game data holds no skill gate for it).", p.prof, t.Name, level, t.SkillCap)
	}
	if p.c.Level != nil && *p.c.Level < level {
		line += fmt.Sprintf(" You are level %d, so not yet.", *p.c.Level)
	}
	how, text := tierAccess(p.ds, p.prof, t.Name, p.c.Faction)
	if how != "" {
		line += " It is not taught by a trainer: " + text + ". " + g.price()
		return line, true
	}
	return line + " " + g.price(), false
}

// continents are the dataset's whole-continent maps: a trainer placed on one has no place.
var continents = map[string]bool{"Kalimdor": true, "Eastern Kingdoms": true}

// notNamed marks a trainer the dataset lists by id only.
const notNamed = "(name not in the dataset)"

// trainerStep is the "where you are" line that names the trainer to visit. A trainer the trainers table names
// comes first; when the table names none for the character's side, the guide trainers of profession_tiers (a
// name and a place, for the tier about to be trained) come before an id-only row; when the dataset names no
// trainer at all, the line says so and sends the player to a capital city. The ranks above Journeyman are taught
// by the few trainers profession_tiers names for that rank, not by every trainer of the profession, so when it
// names one on the character's side for the rank, that trainer is the answer.
func (p *planner) trainerStep(next string) string {
	if !strings.EqualFold(next, "Journeyman") && !strings.EqualFold(next, "Apprentice") && tierTrainer(p.ds, p.prof, next, p.c.Faction) != "" {
		if g := p.guideTrainer(next); g != "" {
			return "Trainer to visit: " + g + "."
		}
	}
	t := p.trainer()
	if t != "" && !strings.Contains(t, notNamed) {
		return "Trainer to visit: " + t + "."
	}
	if g := p.guideTrainer(next); g != "" {
		return "Trainer to visit: " + g + "."
	}
	if t != "" {
		return "Trainer to visit: " + t + "."
	}
	return "The game data names no " + p.prof + " trainer for your side; ask in a capital city."
}

// guideTrainer is a trainer the dataset's profession_tiers names for the profession and the character's side:
// one of the tier about to be trained, the one in the character's zone first, else the first listed.
func (p *planner) guideTrainer(tier string) string {
	rows, _ := p.ds.Filter("profession_tiers", store.Range{Column: "profession", Min: p.prof, Max: p.prof})
	zone := ""
	if l := p.c.Location; l != nil {
		zone = l.Zone
	}
	best, bestScore := "", -1
	for _, r := range rows {
		name, place := asText(r["trainer_name"]), asText(r["place"])
		if name == "" || asText(r["how"]) != "trainer" {
			continue
		}
		if f := asText(r["faction"]); f != "" && !strings.EqualFold(f, "both") && p.c.Faction != "" && !strings.EqualFold(f, p.c.Faction) {
			continue
		}
		score := 0
		if strings.EqualFold(asText(r["tier"]), tier) {
			score += 2
		}
		if zone != "" && strings.Contains(strings.ToLower(place), strings.ToLower(zone)) {
			score++
		}
		if score > bestScore {
			best, bestScore = name, score
			if place != "" {
				best = name + " in " + place
			}
		}
	}
	return best
}

// trainer is the best trainer for the profession: one in the character's zone when there is one,
// else one in a zone known to be on the character's side, then the one teaching the most recipes; a known
// faction that is not the character's is skipped.
func (p *planner) trainer() string {
	rows, _ := p.ds.Filter("trainers", store.Range{Column: "profession", Min: p.prof, Max: p.prof})
	zone := ""
	if l := p.c.Location; l != nil {
		zone = l.Zone
	}
	type cand struct {
		name, zone string
		here       bool
		ownSide    bool // the zone is known to be on the character's side
		recipes    int64
		id         int64
	}
	var cs []cand
	for _, r := range rows {
		if f := asText(r["faction"]); f != "" && p.c.Faction != "" && !strings.EqualFold(f, p.c.Faction) {
			continue
		}
		z := asText(r["zone_name"])
		if continents[z] {
			z = "" // a continent is not a place to walk to
		}
		// a trainer the table does not place or side is placed and sided by the guide trainers of profession_tiers
		gSide, gZone := learn.GuideTrainer(p.ds, p.prof, asI64(r["npc_id"]))
		if z == "" {
			z = gZone
		}
		// the dataset has no faction for most trainers: a trainer in the other side's home zone is not one the
		// character can use
		side := sideOfZone(z)
		if side == "" {
			side = strings.ToLower(gSide)
		}
		if side != "" && p.c.Faction != "" && !strings.EqualFold(side, p.c.Faction) {
			continue
		}
		name := asText(r["name"])
		if name == "" {
			name = curatedTrainers[asI64(r["npc_id"])]
		}
		if name == "" {
			name = fmt.Sprintf("npc %d "+notNamed, asI64(r["npc_id"]))
		}
		cs = append(cs, cand{name, z, zone != "" && strings.EqualFold(z, zone), sideOfZone(z) != "", asI64(r["recipes"]), asI64(r["npc_id"])})
	}
	if len(cs) == 0 {
		return ""
	}
	sort.Slice(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		if a.here != b.here {
			return a.here
		}
		if a.ownSide != b.ownSide { // a zone known to be on the character's side before one of no known side
			return a.ownSide
		}
		if (a.zone != "") != (b.zone != "") {
			return a.zone != ""
		}
		if a.recipes != b.recipes {
			return a.recipes > b.recipes
		}
		return a.id < b.id
	})
	if cs[0].zone != "" {
		return cs[0].name + " in " + cs[0].zone
	}
	return cs[0].name
}

// disenchantable lists the character's own bag and bank items that disenchant into the material.
func (p *planner) disenchantable(material int64) []string {
	bands := rowsBy(p.ds, "disenchant_yields", "material_item_id", material)
	if len(bands) == 0 {
		return nil
	}
	quality := map[int64]string{2: "uncommon", 3: "rare", 4: "epic"}
	class := map[int64]string{2: "weapon", 4: "armor"}
	seen := map[int64]bool{}
	var out []string
	for _, l := range [][]character.ItemStack{p.c.Bags, p.c.Bank} {
		for _, s := range l {
			id := int64(s.ItemID)
			if seen[id] || s.Count == 0 {
				continue
			}
			it, err := p.ds.Get("items", id)
			if err != nil {
				continue
			}
			for _, b := range bands {
				if asText(b["state"]) == "none" || asText(b["item_class"]) != class[asI64(it["class_id"])] || asText(b["quality"]) != quality[asI64(it["quality"])] {
					continue
				}
				if il := asI64(it["item_level"]); il >= asI64(b["min_item_level"]) && il <= asI64(b["max_item_level"]) {
					seen[id] = true
					name := s.Name
					if name == "" {
						name = asText(it["name"])
					}
					out = append(out, name)
					break
				}
			}
		}
	}
	return out
}

// maxNodeLines is how many nodes the preparation lines name for one material.
const maxNodeLines = 3

// prep fills the feeder and preparation lines from the notes and the gathering, fishing and
// disenchanting tables, for the materials the path still needs.
func (p *planner) prep(pa *Path, bands []Band) {
	missing := map[string]bool{}
	raw := map[int64]bool{} // the materials a made one (a bar, a bolt) bottoms out in: the ore a smelt takes is gathered
	for _, b := range bands {
		for _, n := range b.Best.Needs {
			if n.Missing > 0 {
				missing[n.Item] = true
			}
			if n.Make != nil && n.Missing > 0 {
				for _, l := range n.Make.Leaves() {
					if l.Missing > 0 && l.ID != 0 {
						missing[l.Item] = true
						raw[l.ID] = true
					}
				}
			}
		}
	}
	var ids []int64
	for id := range p.short {
		ids = append(ids, id)
	}
	for id := range raw {
		if !p.short[id] {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	add := func(s string) {
		for _, x := range pa.Prep {
			if x == s {
				return
			}
		}
		if len(pa.Prep) < 8 {
			pa.Prep = append(pa.Prep, s)
		}
	}
	for _, f := range p.notes.Feeders {
		if strings.EqualFold(f.To, p.prof) || strings.EqualFold(f.From, p.prof) {
			add(f.From + " → " + f.To + ": " + f.Text)
		}
	}
	if t := p.notes.Special[strings.ToLower(p.prof)]; t != "" {
		add(t)
	}
	reach := pa.Target
	for _, id := range ids {
		name := p.name(id)
		if !missing[name] {
			continue
		}
		if line, ok := p.gatherLine(id, name); ok {
			add(line)
			continue
		}
		if rows := rowsBy(p.ds, "fishing_catches", "item_id", id); len(rows) > 0 {
			sort.SliceStable(rows, func(i, j int) bool { return asFloat(rows[i]["rate"]) > asFloat(rows[j]["rate"]) })
			var zs []string
			for _, r := range rows {
				if z := asText(r["zone_name"]); p.zoneOpen(z) && len(zs) < 2 {
					zs = append(zs, z)
				}
			}
			if len(zs) == 0 {
				continue // every zone the catches were seen in is the other side's home zone
			}
			how := "Fish in " + strings.Join(zs, " or ") + " for " + name
			if fs, ok := skillOf(p.c, "Fishing"); ok && fs.Rank != nil {
				how += fmt.Sprintf(" (you have Fishing %d)", *fs.Rank)
			} else {
				how += " (learn Fishing first)"
			}
			add(how + ".")
		}
		listed := 0 // the nodes named for this item: a few, so one common ore does not use up the lines of the materials after it
		for _, y := range rowsBy(p.ds, "gathering_yields", "item_id", id) {
			for _, n := range rowsBy(p.ds, "gathering_nodes", "node_id", asI64(y["node_id"])) {
				// a node with no skill is a client-language or variant name (Feuillargent, Gisement de fer) the dataset has not
				// read: it is not named to the player, who may have no such node, and the line says nothing when no named node yields the item
				rs := asInt(n["skill_required"])
				if rs == nil || *rs > reach || listed >= maxNodeLines {
					continue
				}
				listed++
				prof := asText(n["profession"])
				how := fmt.Sprintf("Gather %s: %s in %s (%s %d)", name, asText(n["name"]), asText(n["zone_name"]), prof, *rs)
				if !p.has(prof) {
					how += "; needs " + prof
				}
				add(how + ".")
			}
		}
		if mine := p.disenchantable(id); len(mine) > 0 {
			add(fmt.Sprintf("Disenchant your %s for %s.", strings.Join(mine[:min(3, len(mine))], ", "), name))
		} else if len(rowsBy(p.ds, "disenchant_yields", "material_item_id", id)) > 0 {
			add(name + " comes from disenchanting green and better armor and weapons.")
		}
	}
	if strings.EqualFold(p.prof, "Enchanting") {
		p.rod(pa, add)
	}
}

// rod names the rod to make: the best Rod recipe the character can learn by the end of the path.
func (p *planner) rod(pa *Path, add func(string)) {
	recipes, err := Recipes(p.ds, p.prof)
	if err != nil {
		return
	}
	var best *Recipe
	for i, r := range recipes {
		if strings.Contains(strings.ToLower(r.Name), " rod") && r.LearnSkill != nil && *r.LearnSkill <= p.skill+25 {
			if best == nil || *r.LearnSkill > *best.LearnSkill {
				best = &recipes[i]
			}
		}
	}
	if best == nil {
		return
	}
	for _, l := range [][]character.ItemStack{p.c.Bags, p.c.Bank} {
		for _, s := range l {
			if strings.EqualFold(s.Name, best.Name) {
				add("You already hold " + best.Name + ".")
				return
			}
		}
	}
	add(fmt.Sprintf("Make a rod first: %s (learn at %d).", best.Name, *best.LearnSkill))
}

// gatherLine is the "gather here" line from the player's QuestieDB: the zones whose herb or ore
// nodes or fishing schools yield the item, the character's own zone first, with a coordinate. ok is
// false without Questie, or when no node yields it or the character lacks the skill to use it.
func (p *planner) gatherLine(id int64, name string) (string, bool) {
	if p.gather == nil {
		return "", false
	}
	at := questie.Where{}
	if pos := p.c.LastKnownPosition(); pos != nil {
		at = questie.Where{MapID: pos.MapID, Zone: pos.Zone, X: pos.X, Y: pos.Y}
	}
	kind, zones := p.gather.ItemZonesFor(p.c, id, at)
	if len(zones) == 0 {
		return "", false
	}
	skill, how := "Mining", "Mine"
	switch kind {
	case gather.Herb:
		skill, how = "Herbalism", "Pick"
	case gather.Fish:
		skill, how = "Fishing", "Fish"
	}
	line := fmt.Sprintf("%s %s: %s", how, name, gather.Line(zones))
	if gather.AnyQuestie(zones) {
		line += " (" + gather.FromQuestie + ")"
	}
	if !p.has(skill) {
		line += "; needs " + skill
	}
	return line + ".", true
}

// sideOfZone says which faction's home zones a zone is among, "horde" or "alliance", or "" for a neutral or
// unknown zone. A trainer in a capital or starting zone serves that faction only.
func sideOfZone(zone string) string { return gather.SideOfZone(zone) }

// zoneOpen says a zone is not the other faction's capital or starting zone, which a character of a known
// faction cannot fish in at ease. A neutral or unknown zone is open to both.
func (p *planner) zoneOpen(zone string) bool {
	side := sideOfZone(zone)
	return side == "" || p.c.Faction == "" || strings.EqualFold(side, p.c.Faction)
}

// tierAccess says how the dataset's profession_tiers has a rank gained when it is not a trainer's: a "book"
// bought from a vendor or a "quest", with the guide NPC and place of the character's side. how is "" when the
// rank is taught by a trainer or the table has no row for it.
func tierAccess(ds store.DataStore, profession, tier, faction string) (how, text string) {
	if ds == nil {
		return "", ""
	}
	rows, _ := ds.Filter("profession_tiers", store.Range{Column: "profession", Min: profession, Max: profession})
	for _, r := range rows {
		if !strings.EqualFold(asText(r["tier"]), tier) {
			continue
		}
		if f := asText(r["faction"]); f != "" && !strings.EqualFold(f, "both") && faction != "" && !strings.EqualFold(f, faction) {
			continue
		}
		h := asText(r["how"])
		if h != "book" && h != "quest" {
			continue
		}
		who, place := asText(r["trainer_name"]), asText(r["place"])
		switch {
		case who != "" && place != "":
			who += " in " + place
		case who == "":
			who = place
		}
		// the tier row's note names the book or the quest ("Triage quest", "Expert Cookbook"): the player looks for it by name
		name := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(asText(r["note"])), " "+h))
		if strings.EqualFold(name, h) {
			name = ""
		}
		if h == "book" {
			text = "it is a book"
			if name != "" {
				text += " (" + name + ")"
			}
			if who != "" {
				text += " from " + who
			}
		} else {
			text = "it comes from a quest"
			if name != "" {
				text += " (" + name + ")"
			}
			if who != "" {
				text += ": " + who
			}
		}
		return h, text
	}
	return "", ""
}

// curatedTrainers names the profession trainers the dataset lists by id only, from the WoW: Forever guides:
// the Tailoring trainers in Undercity (Horde) and Stormwind (Alliance).
var curatedTrainers = map[int64]string{
	4576: "Josef Gregorian",
	1346: "Georgio Bolero",
}

// expertEarly is what the Forever Tailoring guide does that a rank cap alone does not say: it trains
// Expert at Tailoring 125 and character level 20, for 50 silver, long before the 150 cap needs it.
func expertEarly(profession, faction string, level int) string {
	if !strings.EqualFold(profession, "Tailoring") {
		return ""
	}
	who := "Josef Gregorian in Undercity (Horde) or Georgio Bolero in Stormwind (Alliance)"
	switch strings.ToLower(faction) {
	case "horde":
		who = "Josef Gregorian in Undercity"
	case "alliance":
		who = "Georgio Bolero in Stormwind"
	}
	s := "Train Journeyman before skill 75, Expert as soon as you have Tailoring 125 and character level 20 (about 50s, " + who + "), and Artisan as soon as you have Tailoring 200 and character level 35."
	if level > 0 && level < 20 {
		s += " Expert needs character level 20, so you are not there yet."
	}
	return s
}
