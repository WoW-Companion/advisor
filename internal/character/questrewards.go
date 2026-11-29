package character

import (
	"sort"

	"github.com/WoW-Companion/advisor/internal/lua"
)

// RewardItem is one item a quest reward window showed.
type RewardItem struct {
	ID    int64
	Name  string
	Count int
}

// RewardRep is the reputation a quest gives with one faction.
type RewardRep struct {
	Faction string
	Amount  int
}

// QuestReward is what the quest's reward window showed the player (WoWCompanionDB.questRewards[questID],
// the addon's docs/capture-format.md): the items to choose from, the items always given, money in copper,
// experience and reputation. It is account-wide: any character that saw it recorded it.
type QuestReward struct {
	QuestID int
	Choices []RewardItem
	Fixed   []RewardItem
	Money   int64
	XP      int
	Rep     []RewardRep
	SeenAt  int64
}

func rewardItems(v any) []RewardItem {
	var out []RewardItem
	add := func(e any) {
		if n := asInt64(e); n != nil && *n > 0 {
			out = append(out, RewardItem{ID: *n, Count: 1})
			return
		}
		t := table(e)
		if t == nil {
			return
		}
		var id int64
		for _, k := range []string{"id", "itemID", "itemId", "item"} {
			if n := asInt64(t[k]); n != nil && *n > 0 {
				id = *n
				break
			}
		}
		n := max(i0(t["count"]), i0(t["n"]))
		if n == 0 {
			n = 1
		}
		if id != 0 || asStr(t["name"]) != "" {
			out = append(out, RewardItem{ID: id, Name: asStr(t["name"]), Count: n})
		}
	}
	for _, e := range lua.List(v) {
		add(e)
	}
	return out
}

func rewardRep(v any) []RewardRep {
	var out []RewardRep
	for _, e := range lua.List(v) {
		t := table(e)
		name := asStr(t["faction"])
		if name == "" {
			name = asStr(t["name"])
		}
		amt := i0(t["amount"])
		if amt == 0 {
			amt = i0(t["value"])
		}
		if name != "" && amt != 0 {
			out = append(out, RewardRep{Faction: name, Amount: amt})
		}
	}
	if len(out) == 0 { // a table of faction name -> amount
		for k, e := range table(v) {
			if name := asStr(k); name != "" {
				if amt := i0(e); amt != 0 {
					out = append(out, RewardRep{Faction: name, Amount: amt})
				}
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Faction < out[j].Faction })
	}
	return out
}

// ParseQuestRewards reads WoWCompanionDB.questRewards out of parsed variables. It is tolerant: a capture
// without the table, or an entry without items, gives nothing for it. nil when none.
func ParseQuestRewards(vars map[string]any) map[int]QuestReward {
	db := table(vars[WoWCVariable])
	qr := table(db["questRewards"])
	if qr == nil {
		return nil
	}
	out := map[int]QuestReward{}
	for k, v := range qr {
		id := asInt(k)
		t := table(v)
		if id == nil || *id <= 0 || t == nil {
			continue
		}
		r := QuestReward{QuestID: *id, Choices: rewardItems(t["choices"]), Fixed: rewardItems(t["fixed"]),
			Money: i640(t["money"]), XP: i0(t["xp"]), Rep: rewardRep(t["rep"]), SeenAt: i640(t["seenAt"])}
		out[*id] = r
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
