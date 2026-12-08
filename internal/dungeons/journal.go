package dungeons

import (
	"fmt"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeonjournal"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
)

// JournalLoot is one item of a boss's loot list in the player's DungeonJournal addon.
type JournalLoot struct {
	ItemID  int64
	Name    string
	Upgrade bool // the item scores as an upgrade for the character
}

// JournalBoss is one boss in the addon's order, with the loot the character's class and spec can use.
type JournalBoss struct {
	Name string
	Loot []JournalLoot
}

// JournalStep is one quest of a chain; State is "done", "in your log" or "".
type JournalStep struct {
	Title string
	State string
}

// JournalChain is a dungeon quest line, in the order to do it, with the breadcrumb quests that lead
// into it.
type JournalChain struct {
	Steps       []JournalStep
	Breadcrumbs []string
}

const (
	maxJournalLoot   = 6
	maxJournalChains = 6
)

// questName is the quest's name: the addon's, else the dataset's or Questie's; "" when none has one.
func questName(ds store.DataStore, dq *dungeonjournal.Quest) string {
	if dq.Name != "" {
		return dq.Name
	}
	if f := quests.FactsOf(ds, nil, int64(dq.ID)); f != nil {
		return f.Name
	}
	return ""
}

func itemName(ds store.DataStore, id int64) string {
	if row, err := ds.Get("items", id); err == nil {
		if n, _ := row["name"].(string); n != "" {
			return n
		}
	}
	return ""
}

// fromJournal adds what the player's DungeonJournal addon knows. The dataset and client tables win
// for ids, positions and anything they already answer; the addon fills the entrance, gives the
// bosses in its curated order with the loot lists for the character's class and spec, adds
// upgrades the dataset's drops lack, and adds the dungeon's quests with their chains. A
// disagreement with the dataset goes to the debug log, never into an answer.
func (p *DungeonPick) fromJournal(d *dungeonjournal.Dungeon, dj *dungeonjournal.Index, c character.Character, ds store.DataStore, cands map[int64]gear.Candidate, items map[int64]bool, spec string) {
	p.Journal = true
	if p.EntranceZone == "" && d.Entrance != "" {
		p.EntranceZone, p.EntranceFromJournal = d.Entrance, true
	} else if d.Entrance != "" && p.EntranceZone != "" && !strings.EqualFold(d.Entrance, p.EntranceZone) && !p.EntranceFromQuestie {
		dungeonjournal.DebugNote(fmt.Sprintf("%s: entrance zone %q here, %q in the dataset", d.Name, d.Entrance, p.EntranceZone))
	}
	known := map[string]bool{}
	for _, n := range p.Bosses {
		known[strings.ToLower(n)] = true
	}
	for _, b := range d.Bosses {
		if len(p.Bosses) > 0 && !known[strings.ToLower(b.Name)] {
			dungeonjournal.DebugNote(fmt.Sprintf("%s: boss %q is not in the dataset's list", d.Name, b.Name))
		}
		jb := JournalBoss{Name: b.Name}
		for _, l := range b.LootFor(c.Class, spec) {
			id := int64(l.ItemID)
			cd, up := cands[id]
			name := l.Name
			if name == "" && up {
				name = cd.Item.Name
			}
			if name == "" && id != 0 && ds != nil {
				name = itemName(ds, id)
			}
			if name == "" {
				continue // an item we cannot name is not worth a line
			}
			jb.Loot = append(jb.Loot, JournalLoot{ItemID: id, Name: name, Upgrade: up})
			if up && !items[id] {
				items[id] = true
				p.Drops = append(p.Drops, Drop{Boss: b.Name, ItemID: id, Item: cd.Item.Name, Slot: cd.Slot, Delta: cd.Delta, Empty: cd.Empty, Journal: true})
			}
		}
		// the upgrades first, then the addon's own order
		sort.SliceStable(jb.Loot, func(i, j int) bool { return jb.Loot[i].Upgrade && !jb.Loot[j].Upgrade })
		if len(jb.Loot) > maxJournalLoot {
			jb.Loot = jb.Loot[:maxJournalLoot]
		}
		p.JournalBosses = append(p.JournalBosses, jb)
	}
	p.journalQuests(d, dj, c, ds)
}

// journalQuests adds the pickups and chains of the dungeon's quests.
func (p *DungeonPick) journalQuests(d *dungeonjournal.Dungeon, dj *dungeonjournal.Index, c character.Character, ds store.DataStore) {
	done := map[int]bool{}
	for _, id := range c.CompletedQuests {
		done[id] = true
	}
	inLog := map[int]bool{}
	for _, q := range c.Quests {
		inLog[q.QuestID] = true
	}
	level := 0
	if c.Level != nil {
		level = *c.Level
	}
	have := map[int64]bool{}
	titles := map[string]bool{}
	for _, q := range p.Pickups {
		have[q.ID] = true
		titles[strings.ToLower(q.Title)] = true
	}
	for _, q := range dj.Pickups(d, done, inLog) {
		if len(p.Pickups) >= p.limit() {
			break
		}
		name := questName(ds, q)
		if name == "" || have[int64(q.ID)] || titles[strings.ToLower(name)] {
			continue
		}
		giver := q.Giver
		if f := quests.FactsOf(ds, nil, int64(q.ID)); f != nil {
			if f.Faction != "" && c.Faction != "" && !strings.EqualFold(f.Faction, c.Faction) && !strings.EqualFold(f.Faction, "both") {
				continue
			}
			if f.Classes != "" && c.Class != "" && !strings.Contains(strings.ToLower(f.Classes), strings.ToLower(c.Class)) {
				continue
			}
			if f.Level > 0 && q.Level > 0 && f.Level != q.Level {
				dungeonjournal.DebugNote(fmt.Sprintf("quest %d: level %d here, %d in the dataset", q.ID, q.Level, f.Level))
			}
			if giver == "" {
				giver = f.Giver
			}
		}
		if lv := q.Level; lv > 0 && level > 0 && !p.ahead && lv > level+LevelWindow {
			continue
		}
		p.Pickups = append(p.Pickups, Pickup{ID: int64(q.ID), Title: name, Giver: giver, Journal: true})
	}
	if !p.ahead {
		return
	}
	seen := map[int]bool{}
	for _, id := range d.QuestIDs {
		if len(p.JournalChains) >= maxJournalChains {
			break
		}
		if seen[id] {
			continue
		}
		chain := dj.Chain(id)
		var jc JournalChain
		for _, q := range chain {
			seen[q.ID] = true
			name := questName(ds, q)
			if name == "" {
				name = fmt.Sprintf("quest %d", q.ID)
			}
			st := JournalStep{Title: name}
			switch {
			case done[q.ID]:
				st.State = "done"
			case inLog[q.ID]:
				st.State = "in your log"
			}
			jc.Steps = append(jc.Steps, st)
			for _, b := range q.Breadcrumbs {
				if bq := dj.Quest(b); bq != nil {
					if n := questName(ds, bq); n != "" {
						jc.Breadcrumbs = append(jc.Breadcrumbs, n+" leads to "+name)
					}
				}
			}
		}
		if len(jc.Steps) > 1 || len(jc.Breadcrumbs) > 0 {
			p.JournalChains = append(p.JournalChains, jc)
		}
	}
}

// journalLines words the addon's boss order and loot, and quest chains, for RenderNamed.
func (p DungeonPick) journalLines(b *strings.Builder) {
	if len(p.JournalBosses) > 0 {
		b.WriteString("       Bosses in order, with the loot your class and spec can use (" + dungeonjournal.Credit + "):\n")
		for i, bo := range p.JournalBosses {
			line := fmt.Sprintf("         %d. %s", i+1, bo.Name)
			if len(bo.Loot) > 0 {
				var names []string
				for _, l := range bo.Loot {
					n := l.Name
					if l.Upgrade {
						n += " (an upgrade for you)"
					}
					names = append(names, n)
				}
				line += ": " + strings.Join(names, ", ")
			}
			b.WriteString(line + "\n")
		}
	}
	if len(p.JournalChains) > 0 {
		b.WriteString("       Quest chains (" + dungeonjournal.Credit + "):\n")
		for _, jc := range p.JournalChains {
			var steps []string
			for _, s := range jc.Steps {
				if s.State != "" {
					s.Title += " [" + s.State + "]"
				}
				steps = append(steps, s.Title)
			}
			b.WriteString("         " + strings.Join(steps, " -> ") + "\n")
			for _, bc := range jc.Breadcrumbs {
				b.WriteString("           Breadcrumb: " + bc + "\n")
			}
		}
	}
}

// JournalRule tells the model how to treat the lines the player's DungeonJournal addon supplied.
const JournalRule = "Lines marked \"from your DungeonJournal addon\" (the bosses in order, the loot per boss, the quest chains and breadcrumbs, the entrance) are facts from the player's own game files, not general knowledge: state them as given, say they come from the player's DungeonJournal addon, and add no boss, item or quest from memory."

// JournalFacts is the addon's part of the pick as facts for an answer: the bosses in order with
// loot, and the quest chains. "" when the addon holds nothing for the dungeon.
func (p DungeonPick) JournalFacts() string {
	var b strings.Builder
	p.journalLines(&b)
	if b.Len() == 0 {
		return ""
	}
	return p.Name + ":\n" + b.String() + JournalRule + "\n"
}
