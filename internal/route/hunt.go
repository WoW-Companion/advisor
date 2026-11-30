package route

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Shared hunts (Plan.lua 1.9): objectives of different quests that the same mobs satisfy are one step.
// A kill objective is matched by creature id; an item objective joins the hunt of a creature that drops it.

// huntSrc is what a source knows about an objective's mobs: the creature ids that are the target
// (a kill), or the creatures that drop the item (drop).
type huntSrc struct {
	ids  []int
	drop bool
	open bool // the quest is in the log: its counts are known
}

// Shared is one quest's objective inside a shared hunt step (Plan.lua 1.9 `shared`).
type Shared struct {
	QuestID int    `json:"quest_id"`
	Quest   string `json:"quest"`
	Text    string `json:"text"` // the objective without its count: "Kill Lashtail Raptor"
	Need    int    `json:"need"`
	Have    int    `json:"have"`
	Parked  bool   `json:"parked,omitempty"` // a parked quest riding along: its progress counts now
	Why     string `json:"why,omitempty"`    // with Parked: why the quest is parked
}

// huntEntry is one quest's objective on a hunt spot.
type huntEntry struct {
	Shared
	ids  []int
	drop bool
}

var countTail = regexp.MustCompile(`^(.*?)\s*\((\d+)/(\d+)\)$`)

// splitCount reads "Kill X (3/10)" as ("Kill X", 3, 10); a label with no count is one needed, none had.
func splitCount(label string) (text string, have, need int) {
	if m := countTail.FindStringSubmatch(label); m != nil {
		have, _ = strconv.Atoi(m[2])
		need, _ = strconv.Atoi(m[3])
		return strings.TrimSpace(m[1]), have, need
	}
	return label, 0, 1
}

// addHunt records the objective's mobs on the spot; a non-kill creature objective is not a hunt.
func (s *spot) addHunt(questID int, quest string, h *huntSrc) {
	if h == nil || len(h.ids) == 0 || !h.open {
		return
	}
	if !h.drop && !strings.HasPrefix(s.label, "Kill ") {
		return
	}
	text, have, need := splitCount(s.label)
	s.hunts = []huntEntry{{Shared: Shared{QuestID: questID, Quest: quest, Text: text, Need: need, Have: have}, ids: slices.Clone(h.ids), drop: h.drop}}
}

// huntMatch reports whether a and b are objectives the same mobs satisfy: a shared creature id, or an
// item dropped by a creature the other hunts; two items join when they share a dropping creature.
func huntMatch(a, b *spot) bool {
	for _, x := range a.hunts {
		for _, y := range b.hunts {
			if slices.ContainsFunc(x.ids, func(id int) bool { return slices.Contains(y.ids, id) }) {
				return true
			}
		}
	}
	return false
}

// absorb folds spot s's hunts into node n (a merged stop) and rewrites n's label to the largest need.
func (n *spot) absorb(s *spot) {
	n.hunts = append(slices.Clone(n.hunts), s.hunts...)
	n.setHuntLabel()
}

// setHuntLabel makes the label of a shared hunt: the largest need among the kill objectives (else among
// the items), with the progress of the quest that needs the most.
func (n *spot) setHuntLabel() {
	var best *huntEntry
	for i := range n.hunts {
		h := &n.hunts[i]
		switch {
		case h.Parked:
		case best == nil, best.drop && !h.drop:
			best = h
		case best.drop == h.drop && (h.Need > best.Need || h.Need == best.Need && h.Have > best.Have):
			best = h
		}
	}
	if best != nil {
		n.label = best.Text + " (" + strconv.Itoa(best.Have) + "/" + strconv.Itoa(best.Need) + ")"
	}
}

// sharedOf is the `shared` list of a hunt spot, smallest need first; nil unless two quests share it.
func sharedOf(s *spot) []Shared {
	quests := map[int]bool{}
	for _, h := range s.hunts {
		quests[h.QuestID] = true
	}
	if len(quests) < 2 {
		return nil
	}
	out := make([]Shared, 0, len(s.hunts))
	for _, h := range s.hunts {
		out = append(out, h.Shared)
	}
	slices.SortStableFunc(out, func(a, b Shared) int {
		return cmp.Or(cmp.Compare(a.Need, b.Need), cmp.Compare(a.QuestID, b.QuestID))
	})
	return out
}

// rideAlongs adds each parked quest whose objective the planned hunts' mobs meet to that hunt's shared
// list, with parked = true. The quest stays parked. cands are the parked quests' objective spots.
func rideAlongs(nodes []*spot, cands []parkedHunt) {
	for _, pc := range cands {
		for _, o := range pc.q.objs {
			if len(o.hunts) == 0 {
				continue
			}
			for _, n := range nodes {
				if n.kind != KindObjective || n.m != o.m || len(n.hunts) == 0 || math.Hypot(n.x-o.x, n.y-o.y) > MergeRadius || !huntMatch(n, o) {
					continue
				}
				if slices.ContainsFunc(n.hunts, func(h huntEntry) bool { return h.QuestID == pc.q.id }) {
					continue
				}
				for _, h := range o.hunts {
					h.Parked, h.Why = true, pc.why
					n.hunts = append(slices.Clone(n.hunts), h)
				}
				break
			}
		}
	}
}

// parkedHunt is a quest parked as too high, with the reason, kept for ride-alongs.
type parkedHunt struct {
	q   *quest
	why string
}

// sharesHunt is huntMatch for two stops of different quests (a quest's own objectives never fold together).
func sharesHunt(n, s *spot) bool {
	for _, id := range s.quests {
		if slices.Contains(n.quests, id) {
			return false
		}
	}
	return huntMatch(n, s)
}
