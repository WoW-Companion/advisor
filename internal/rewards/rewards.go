// Package rewards reads the quest rewards the player's own game showed (WoWCompanionDB.questRewards) and
// scores them for the character with the gear scoring, for a quest, a quest line and a route's turn-in.
package rewards

import (
	"fmt"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/brief"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/quests"
	"github.com/WoW-Companion/advisor/internal/store"
)

// NotSeen is said of a quest whose reward window the player never opened.
const NotSeen = "rewards not seen yet"

// YourGame marks facts that came from the player's own capture.
const YourGame = "quest rewards seen in your game"

// maxLineSteps caps the quests listed per line; the final quest is always listed.
const maxLineSteps = 12

// Scorer says how much an item improves the character, by the gear scoring.
type Scorer struct {
	best  map[int64]fit
	ds    store.DataStore
	c     character.Character
	later map[int]*Scorer // the scorer of the same character at a higher level, by level
}

type fit struct {
	slot  string
	delta float64
	empty bool // the slot is empty: any item fills it, so a worn slot is the better place to name
	soon  bool // the item needs a level the character has not reached (within the finder's window)
	stats bool // the gain is by the item's stats; false is by item level alone, its stats not being in the data
	req   int  // the level the item needs
}

// NewScorer scores every item the character could wear now or soon. A nil scorer scores nothing.
func NewScorer(c character.Character, ds store.DataStore) *Scorer {
	if ds == nil || c.Level == nil {
		return nil
	}
	group := ""
	if names, _ := brief.TopGroups(c.Talents); len(names) == 1 {
		group = names[0]
	}
	res, err := gear.Find(c, ds, group, gear.Options{NoSources: true})
	if err != nil {
		return nil
	}
	s := &Scorer{best: map[int64]fit{}, ds: ds, c: c}
	for slot, cands := range res.Slots {
		for _, cd := range cands {
			f, ok := s.best[cd.Item.ID]
			if !ok || (f.empty && !cd.Empty) || (f.empty == cd.Empty && (cd.Delta > f.delta || cd.Delta == f.delta && slot < f.slot)) {
				s.best[cd.Item.ID] = fit{slot, cd.Delta, cd.Empty, cd.Soon, cd.Basis == gear.BasisStats, cd.Item.ReqLevel}
			}
		}
	}
	return s
}

// Upgrade is the slot and gain of an item that beats what the character wears; ok is false for any other.
func (s *Scorer) Upgrade(itemID int64) (slot string, delta float64, ok bool) {
	if s == nil {
		return "", 0, false
	}
	f, ok := s.best[itemID]
	return slotWords(f.slot), f.delta, ok
}

func slotWords(slot string) string {
	switch slot {
	case "mainhand":
		return "main hand"
	case "offhand":
		return "off hand"
	}
	return strings.TrimRight(strings.TrimSuffix(slot, "1"), "2")
}

func itemName(ds store.DataStore, it character.RewardItem) string {
	if ds != nil && it.ID > 0 {
		if row, err := ds.Get("items", it.ID); err == nil {
			if n, _ := row["name"].(string); n != "" {
				return n
			}
		}
	}
	if it.Name != "" {
		return it.Name
	}
	return fmt.Sprintf("item %d", it.ID)
}

// BestChoice is the choice that helps the character most; ok is false when none is an upgrade.
func (s *Scorer) BestChoice(r character.QuestReward) (it character.RewardItem, slot string, delta float64, ok bool) {
	for _, ch := range r.Choices {
		if sl, d, up := s.Upgrade(ch.ID); up && (!ok || d > delta) {
			it, slot, delta, ok = ch, sl, d, true
		}
	}
	return
}

// Hint is the short note a turn-in step carries when a captured choice is an upgrade: "reward upgrade:
// Bludgeon of Betrayed Virtues (main hand)"; "" when none is, or the quest's rewards were never seen.
func Hint(s *Scorer, c character.Character, questID int) string {
	r, ok := c.QuestRewards[questID]
	if !ok {
		return ""
	}
	if it, slot, _, up := s.BestChoice(r); up {
		return fmt.Sprintf("reward upgrade: %s (%s)", itemName(s.ds, it), slot)
	}
	return ""
}

// counted puts the count the reward window showed before the name: "5 x Bolt of Linen Cloth"; one item is the name alone.
func counted(it character.RewardItem, name string) string {
	if it.Count > 1 {
		return fmt.Sprintf("%d x %s", it.Count, name)
	}
	return name
}

// upgradeNote is what follows "upgrade for the chest, +4.0": a gain by item level alone says so (the item's stats are not in the data, so
// it is not weighed against the others by stats), and an item the character cannot wear yet says the level it needs.
func upgradeNote(f fit) string {
	var b strings.Builder
	if !f.stats {
		b.WriteString(", by item level alone: its stats are not in the data")
	}
	if f.soon {
		fmt.Fprintf(&b, "; needs level %d, you can wear it from then", f.req)
	}
	return b.String()
}

// reqLevelOf is the level an item row needs, estimated from its item level when the data holds none.
func reqLevelOf(row store.Row) int {
	rl, _ := row["required_level"].(int64)
	il, _ := row["item_level"].(int64)
	l, _ := gear.ReqLevelOf(int(rl), int(il))
	return l
}

// atLevel is the scorer of the same character at a level, for an item that needs more than the finder looks ahead.
func (s *Scorer) atLevel(level int) *Scorer {
	if s.later[level] == nil {
		if s.later == nil {
			s.later = map[int]*Scorer{}
		}
		c := s.c
		c.Level = &level
		s.later[level] = NewScorer(c, s.ds)
	}
	return s.later[level]
}

// laterFit is the gain of an item that needs more than the finder looks ahead, judged at the level it needs; level is the level it needs, and ok
// is false when the item is no upgrade even then, or its row is unknown.
func (s *Scorer) laterFit(ds store.DataStore, id int64) (f fit, level int, known bool) {
	if s == nil || s.c.Level == nil || ds == nil || id <= 0 {
		return fit{}, 0, false
	}
	row, err := ds.Get("items", id)
	if err != nil {
		return fit{}, 0, false
	}
	req := reqLevelOf(row)
	if req <= *s.c.Level+gear.EquipWindow {
		return fit{}, 0, false
	}
	if sl := s.atLevel(req); sl != nil {
		if f, ok := sl.best[id]; ok {
			f.soon, f.req = true, req
			return f, req, true
		}
	}
	return fit{}, req, true
}

func (s *Scorer) itemText(ds store.DataStore, it character.RewardItem) string {
	n := counted(it, itemName(ds, it))
	if slot, d, ok := s.Upgrade(it.ID); ok {
		return fmt.Sprintf("%s (upgrade for the %s, +%.1f%s)", n, slot, d, upgradeNote(s.best[it.ID]))
	}
	// An item that needs more than the finder looks ahead is no "no upgrade": it is judged at the level it needs, and the level is said.
	if f, req, known := s.laterFit(ds, it.ID); known {
		if f.slot != "" {
			return fmt.Sprintf("%s (needs level %d and you are %d; at level %d it is an upgrade for the %s, +%.1f)", n, req, *s.c.Level, req, slotWords(f.slot), f.delta)
		}
		return fmt.Sprintf("%s (needs level %d and you are %d; no upgrade even then)", n, req, *s.c.Level)
	}
	return n + " (no upgrade)"
}

// pick is the choice a player should take: the best gain among the choices the character can wear now, those weighed by stats before those
// by item level alone; else the best of those they can wear soon; else, none being an upgrade, the one that sells for most. "" for a choice
// of fewer than two items.
func (s *Scorer) pick(ds store.DataStore, r character.QuestReward) string {
	if len(r.Choices) < 2 {
		return ""
	}
	type cand struct {
		it character.RewardItem
		f  fit
	}
	var best *cand
	better := func(a, b cand) bool { // a beats b
		if a.f.soon != b.f.soon {
			return !a.f.soon
		}
		if a.f.stats != b.f.stats {
			return a.f.stats
		}
		return a.f.delta > b.f.delta
	}
	if s != nil {
		for _, ch := range r.Choices {
			f, ok := s.best[ch.ID]
			if !ok {
				f, _, _ = s.laterFit(ds, ch.ID)
				ok = f.slot != ""
			}
			if ok {
				c := cand{ch, f}
				if best == nil || better(c, *best) {
					best = &c
				}
			}
		}
	}
	if best != nil {
		switch {
		case best.f.soon:
			return fmt.Sprintf("Pick: none of the choices is an upgrade you can wear now; %s is the best of them for the %s from level %d (+%.1f).", itemName(ds, best.it), slotWords(best.f.slot), best.f.req, best.f.delta)
		case !best.f.stats:
			return fmt.Sprintf("Pick: %s, the best upgrade for the %s (+%.1f), weighed by item level alone.", itemName(ds, best.it), slotWords(best.f.slot), best.f.delta)
		}
		return fmt.Sprintf("Pick: %s, the best upgrade for the %s (+%.1f).", itemName(ds, best.it), slotWords(best.f.slot), best.f.delta)
	}
	var top character.RewardItem
	var price int64 = -1
	for _, ch := range r.Choices {
		if ds == nil || ch.ID <= 0 {
			continue
		}
		if row, err := ds.Get("items", ch.ID); err == nil {
			if p, ok := row["sell_price"].(int64); ok && p*int64(max(ch.Count, 1)) > price {
				top, price = ch, p*int64(max(ch.Count, 1))
			}
		}
	}
	if price < 0 {
		return "Pick: none is an upgrade for this character, and the data holds no sell price to choose by."
	}
	return fmt.Sprintf("Pick: none is an upgrade for this character now, so take the one that sells for most to a vendor: %s (%dg %ds %dc).", itemName(ds, top), price/10000, price/100%100, price%100)
}

// QuestText is one quest's rewards as a facts clause.
func (s *Scorer) QuestText(c character.Character, ds store.DataStore, id int64) string {
	r, ok := c.QuestRewards[int(id)]
	if !ok || len(r.Choices)+len(r.Fixed) == 0 && r.Money == 0 && r.XP == 0 && len(r.Rep) == 0 {
		return NotSeen
	}
	var parts []string
	if len(r.Choices) > 0 {
		var l []string
		for _, ch := range r.Choices {
			l = append(l, s.itemText(ds, ch))
		}
		parts = append(parts, "choose one of: "+strings.Join(l, "; "))
		if p := s.pick(ds, r); p != "" {
			parts = append(parts, p)
		}
	}
	if len(r.Fixed) > 0 {
		var l []string
		for _, it := range r.Fixed {
			l = append(l, counted(it, itemName(ds, it)))
		}
		parts = append(parts, "always: "+strings.Join(l, ", "))
	}
	if r.XP > 0 {
		parts = append(parts, fmt.Sprintf("%d xp", r.XP))
	}
	if r.Money > 0 {
		parts = append(parts, fmt.Sprintf("%dg %ds %dc", r.Money/10000, r.Money/100%100, r.Money%100))
	}
	for _, rp := range r.Rep {
		parts = append(parts, fmt.Sprintf("%+d %s reputation", rp.Amount, rp.Faction))
	}
	return strings.Join(parts, "; ")
}

// Line is a quest line in order; the last quest ends it.
type Line struct {
	Name  string
	Steps []quests.Step
}

// FollowLine is the line a quest sits in: the dataset's quest_lines when they hold it, else the player's
// QuestieDB followed forward through each quest's next-quest link from the quest.
func FollowLine(ds store.DataStore, ix *questie.Index, id int64) (Line, bool) {
	if ch := quests.Of(ds, id); ch.Found {
		return Line{Name: ch.Line, Steps: ch.Steps}, true
	}
	if ix == nil || ix.Quests[int(id)] == nil {
		return Line{}, false
	}
	l := Line{}
	seen := map[int]bool{}
	for cur := int(id); cur != 0 && !seen[cur] && len(l.Steps) < 40; {
		seen[cur] = true
		q := ix.Quests[cur]
		if q == nil {
			break
		}
		l.Steps = append(l.Steps, quests.Step{Position: len(l.Steps) + 1, QuestID: int64(cur), Name: quests.Name(ds, int64(cur))})
		cur = q.Next
	}
	if len(l.Steps) < 2 {
		return Line{}, false
	}
	l.Name = "the line from " + nameOrID(l.Steps[0])
	return l, true
}

func nameOrID(s quests.Step) string {
	if s.Name != "" {
		return s.Name
	}
	return fmt.Sprintf("quest %d", s.QuestID)
}

// datasetLines lists every quest line of the dataset, by line id.
func datasetLines(ds store.DataStore) []Line {
	rows, err := ds.Filter("quest_lines", store.Range{Column: "line_id", Min: int64(1)})
	if err != nil {
		return nil
	}
	seen := map[int64]bool{}
	var ids []int64
	for _, r := range rows {
		id, _ := r["line_id"].(int64)
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var out []Line
	for _, id := range ids {
		for _, r := range rows {
			if q, _ := r["quest_id"].(int64); q != 0 {
				if l, _ := r["line_id"].(int64); l == id {
					if ln, ok := FollowLine(ds, nil, q); ok {
						out = append(out, ln)
					}
					break
				}
			}
		}
	}
	return out
}

// Finish is a line's last quest, what it offers, and how much that helps the character.
type Finish struct {
	Line  Line
	Final quests.Step
	Text  string
	Gain  float64 // the best upgrade among the final quest's choices; 0 when none
	Seen  bool
}

// FinishOf describes how a line ends for the character.
func (s *Scorer) FinishOf(c character.Character, ds store.DataStore, l Line) Finish {
	f := Finish{Line: l, Final: l.Steps[len(l.Steps)-1]}
	f.Text = s.QuestText(c, ds, f.Final.QuestID)
	f.Seen = f.Text != NotSeen
	if r, ok := c.QuestRewards[int(f.Final.QuestID)]; ok {
		if _, _, d, up := s.BestChoice(r); up {
			f.Gain = d
		}
	}
	return f
}

// Facts is the facts block for a reward, faction or quest-line question: the rewards the player's own game
// showed, per quest of each line the text names (or of every line with a captured reward when it names none),
// scored for the character, with the quest that ends each line and what it offers. "" when the capture has
// no quest rewards and the text names no line. named are quests the text names by title.
func Facts(c character.Character, ds store.DataStore, ix *questie.Index, text string, named []int64) string {
	if ds == nil {
		return ""
	}
	norm := " " + names.Normalize(text) + " "
	var lines []Line
	have := map[string]bool{}
	add := func(l Line) {
		if k := fmt.Sprint(l.Steps[0].QuestID, l.Name); !have[k] {
			have[k] = true
			lines = append(lines, l)
		}
	}
	all := datasetLines(ds)
	for _, l := range all {
		if n := names.Normalize(l.Name); n != "" && strings.Contains(norm, " "+n+" ") {
			add(l)
		}
	}
	for _, id := range named {
		if l, ok := FollowLine(ds, ix, id); ok {
			add(l)
		}
	}
	if len(lines) == 0 {
		for _, l := range all {
			for _, st := range l.Steps {
				if _, ok := c.QuestRewards[int(st.QuestID)]; ok {
					add(l)
					break
				}
			}
		}
	}
	if len(lines) == 0 && len(c.QuestRewards) == 0 {
		return ""
	}
	sc := NewScorer(c, ds)
	var b strings.Builder
	b.WriteString("Quest rewards (" + YourGame + "; they come before guides, and nothing from general knowledge): ")
	b.WriteString("a quest the player never opened the reward window of says \"" + NotSeen + "\"; say so and do not guess its reward. ")
	b.WriteString("\"Upgrade\" is scored for this character with the gear scoring.\n")
	if len(lines) == 0 {
		var ids []int
		for id := range c.QuestRewards {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool {
			a, b := c.QuestRewards[ids[i]], c.QuestRewards[ids[j]]
			return a.SeenAt > b.SeenAt || a.SeenAt == b.SeenAt && ids[i] < ids[j]
		})
		for i, id := range ids {
			if i == 8 {
				break
			}
			n := quests.Name(ds, int64(id))
			if n == "" {
				n = fmt.Sprintf("quest %d", id)
			}
			fmt.Fprintf(&b, "- %s: %s\n", n, sc.QuestText(c, ds, int64(id)))
		}
	}
	var fins []Finish
	for _, l := range lines {
		fmt.Fprintf(&b, "Quest line %q (%d quests):\n", l.Name, len(l.Steps))
		for i, st := range l.Steps {
			last := i == len(l.Steps)-1
			if i >= maxLineSteps && !last {
				continue
			}
			mark := ""
			if last {
				mark = " [FINAL quest, ends the line]"
			}
			fmt.Fprintf(&b, "- %s%s: %s\n", nameOrID(st), mark, sc.QuestText(c, ds, st.QuestID))
		}
		fins = append(fins, sc.FinishOf(c, ds, l))
	}
	if len(fins) > 1 {
		best := -1
		for i, f := range fins {
			if f.Gain > 0 && (best < 0 || f.Gain > fins[best].Gain) {
				best = i
			}
		}
		switch {
		case best >= 0:
			fmt.Fprintf(&b, "By final reward, the better line for this character is %q: its last quest: %s.\n", fins[best].Line.Name, fins[best].Text)
		default:
			b.WriteString("No line's final reward seen so far is an upgrade for this character")
			var unseen []string
			for _, f := range fins {
				if !f.Seen {
					unseen = append(unseen, fmt.Sprintf("%q", f.Line.Name))
				}
			}
			if len(unseen) > 0 {
				b.WriteString("; final rewards not seen yet for " + strings.Join(unseen, ", "))
			}
			b.WriteString(".\n")
		}
	}
	b.WriteString(repFacts(c))
	return b.String()
}

// repFacts totals the reputation the captured quests gave, by faction.
func repFacts(c character.Character) string {
	tot := map[string]int{}
	for _, r := range c.QuestRewards {
		for _, rp := range r.Rep {
			tot[rp.Faction] += rp.Amount
		}
	}
	if len(tot) == 0 {
		return ""
	}
	var fs []string
	for f := range tot {
		fs = append(fs, f)
	}
	sort.Strings(fs)
	var l []string
	for _, f := range fs {
		l = append(l, fmt.Sprintf("%s %+d", f, tot[f]))
	}
	return "Reputation the captured quests give: " + strings.Join(l, ", ") + ".\n"
}
