package route

import (
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/rewards"
	"github.com/WoW-Companion/advisor/internal/store"
)

// addRewardHints adds a short note to the label of a turn-in step whose captured reward choices include an
// upgrade for the character: "reward upgrade: Bludgeon of Betrayed Virtues (main hand)". The rewards are
// the ones the player's own game showed (character.QuestRewards); no step changes otherwise.
func addRewardHints(p *Plan, c character.Character, ds store.DataStore) {
	if len(c.QuestRewards) == 0 || ds == nil {
		return
	}
	sc := rewards.NewScorer(c, ds)
	if sc == nil {
		return
	}
	for i := range p.Steps {
		st := &p.Steps[i]
		if st.Kind != KindTurnIn || st.Done {
			continue
		}
		ids := st.QuestIDs
		if len(ids) == 0 && st.QuestID != 0 {
			ids = []int{st.QuestID}
		}
		var hints []string
		for _, id := range ids {
			if h := rewards.Hint(sc, c, id); h != "" {
				hints = append(hints, h)
			}
		}
		if len(hints) > 0 {
			st.Label += " (" + strings.Join(hints, "; ") + ")"
		}
	}
}
