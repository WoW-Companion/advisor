package questie

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/parquet-go/parquet-go"
)

// The downloaded copy of QuestieDB's data (package questiedata) is a folder of Parquet tables. ParseTables
// turns them into the same Index Parse builds from an installed QuestieDB, so every reader of the index
// (the planner, guides, trainers, finishers, landmarks, zones) works unchanged. These row types name only the
// columns read here; the tables hold more, and a release that adds columns is read as before.

type tSpawn struct {
	AreaID int32   `parquet:"area_id"`
	X      float32 `parquet:"x"`
	Y      float32 `parquet:"y"`
}

type tCredit struct {
	Name   string  `parquet:"name"`
	NPCIDs []int32 `parquet:"npc_ids,list"`
}

type tAreaObjective struct {
	Kind   string   `parquet:"kind"`
	Text   string   `parquet:"text"`
	Spawns []tSpawn `parquet:"spawns,list"`
}

type tQuest struct {
	ID                  int32            `parquet:"id"`
	Name                string           `parquet:"name"`
	QuestLevel          int32            `parquet:"quest_level"`
	RequiredLevel       int32            `parquet:"required_level"`
	RequiredMaxLevel    *int32           `parquet:"required_max_level,optional"`
	RequiredRaces       int64            `parquet:"required_races"`
	RequiredClasses     int64            `parquet:"required_classes"`
	ZoneOrSort          *int32           `parquet:"zone_or_sort,optional"`
	StarterNPCs         []int32          `parquet:"starter_npcs,list"`
	StarterObjects      []int32          `parquet:"starter_objects,list"`
	StarterItems        []int32          `parquet:"starter_items,list"`
	EnderNPCs           []int32          `parquet:"ender_npcs,list"`
	EnderObjects        []int32          `parquet:"ender_objects,list"`
	PreQuestSingle      []int32          `parquet:"pre_quest_single,list"`
	PreQuestGroup       []int32          `parquet:"pre_quest_group,list"`
	ExclusiveTo         []int32          `parquet:"exclusive_to,list"`
	NextQuestInChain    *int32           `parquet:"next_quest_in_chain,optional"`
	ParentQuest         *int32           `parquet:"parent_quest,optional"`
	BreadcrumbFor       *int32           `parquet:"breadcrumb_for_quest,optional"`
	SourceItemID        *int32           `parquet:"source_item_id,optional"`
	RequiredSourceItems []int32          `parquet:"required_source_items,list"`
	ObjectivesText      string           `parquet:"objectives_text"`
	ObjectiveNPCs       []int32          `parquet:"objective_npcs,list"`
	ObjectiveObjects    []int32          `parquet:"objective_objects,list"`
	ObjectiveItems      []int32          `parquet:"objective_items,list"`
	KillCredits         []tCredit        `parquet:"kill_credits,list"`
	AreaObjectives      []tAreaObjective `parquet:"area_objectives,list"`
}

type tNPC struct {
	ID                int32    `parquet:"id"`
	Name              string   `parquet:"name"`
	SubName           string   `parquet:"sub_name"`
	MaxLevel          int32    `parquet:"max_level"`
	Rank              int32    `parquet:"rank"`
	FriendlyToFaction string   `parquet:"friendly_to_faction"`
	NPCFlags          int64    `parquet:"npc_flags"`
	Spawns            []tSpawn `parquet:"spawns,list"`
}

type tObject struct {
	ID     int32    `parquet:"id"`
	Name   string   `parquet:"name"`
	Spawns []tSpawn `parquet:"spawns,list"`
}

type tItem struct {
	ID            int32   `parquet:"id"`
	Name          string  `parquet:"name"`
	RequiredLevel *int32  `parquet:"required_level,optional"`
	NPCDrops      []int32 `parquet:"npc_drops,list"`
	ObjectDrops   []int32 `parquet:"object_drops,list"`
}

type tArea struct {
	AreaID  int32  `parquet:"area_id"`
	UIMapID *int32 `parquet:"ui_map_id,optional"`
	Zone    string `parquet:"zone"`
	SubZone string `parquet:"sub_zone"`
}

type tFlagBit struct {
	Name string `parquet:"name"`
	Bit  int64  `parquet:"bit"`
}

func readTable[T any](dir, name string) ([]T, error) {
	rows, err := parquet.ReadFile[T](filepath.Join(dir, name+".parquet"))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrUnreadable, name, err)
	}
	return rows, nil
}

func ids32(l []int32) []int {
	var out []int
	for _, n := range l {
		if n != 0 {
			out = append(out, int(n))
		}
	}
	return out
}

func orZero(p *int32) int {
	if p == nil {
		return 0
	}
	return int(*p)
}

// f64 widens a stored float32 to the decimal it was written as (48.17, not 48.16999816894531), the value the
// installed QuestieDB's own float gives.
func f64(x float32) float64 {
	v, err := strconv.ParseFloat(strconv.FormatFloat(float64(x), 'g', -1, 32), 64)
	if err != nil {
		return float64(x)
	}
	return v
}

func tSpawns(l []tSpawn) []Spawn {
	var out []Spawn
	for _, s := range l {
		out = append(out, Spawn{int(s.AreaID), f64(s.X), f64(s.Y)})
	}
	// The table is sorted already; the same order and cap as spawns() keeps the two indexes equal.
	slices.SortFunc(out, func(a, b Spawn) int {
		switch {
		case a.Area != b.Area:
			return a.Area - b.Area
		case a.X != b.X:
			if a.X < b.X {
				return -1
			}
			return 1
		case a.Y != b.Y:
			if a.Y < b.Y {
				return -1
			}
			return 1
		}
		return 0
	})
	if len(out) > maxSpawns {
		out = out[:maxSpawns]
	}
	return out
}

func tQuestOf(t tQuest) *Quest {
	q := &Quest{ID: int(t.ID), Name: t.Name, Level: int(t.QuestLevel), MinLevel: int(t.RequiredLevel), MaxLevel: orZero(t.RequiredMaxLevel),
		Zone: orZero(t.ZoneOrSort), Races: uint64(t.RequiredRaces) & 0xFFFFFFFF, Classes: uint64(t.RequiredClasses) & 0xFFFFFFFF,
		Next: orZero(t.NextQuestInChain), Parent: orZero(t.ParentQuest), Until: orZero(t.BreadcrumbFor)}
	q.Starters = append(refs32(t.StarterNPCs, false), refs32(t.StarterObjects, true)...)
	q.Finishers = append(refs32(t.EnderNPCs, false), refs32(t.EnderObjects, true)...)
	q.StartItems = ids32(t.StarterItems)
	q.Objective = strings.TrimSpace(t.ObjectivesText)
	q.Creatures = append(refs32(t.ObjectiveNPCs, false), refs32(t.ObjectiveObjects, true)...)
	q.Items = ids32(t.ObjectiveItems)
	if n := orZero(t.SourceItemID); n != 0 {
		q.SrcItems = append(q.SrcItems, n)
	}
	q.SrcItems = append(q.SrcItems, ids32(t.RequiredSourceItems)...)
	q.PreSingle, q.PreGroup, q.Exclusive = ids32(t.PreQuestSingle), ids32(t.PreQuestGroup), ids32(t.ExclusiveTo)
	for _, c := range t.KillCredits {
		if npcs := ids32(c.NPCIDs); len(npcs) > 0 {
			q.Credits = append(q.Credits, Credit{Name: c.Name, NPCs: npcs})
		}
	}
	for _, a := range t.AreaObjectives {
		if sp := tSpawns(a.Spawns); len(sp) > 0 {
			q.Triggers = append(q.Triggers, Trigger{Text: strings.TrimSpace(a.Text), Spawns: sp, End: a.Kind == "trigger_end"})
		}
	}
	return q
}

func refs32(l []int32, object bool) []Ref {
	var out []Ref
	for _, id := range ids32(l) {
		out = append(out, Ref{object, id})
	}
	return out
}

func tEntity(name, sub string, level, rank int, faction string, flags int, sp []tSpawn) Entity {
	return Entity{Name: name, Sub: sub, Level: level, Rank: rank, Faction: faction, Flags: flags, Spawns: tSpawns(sp)}
}

// noDungeonTable is the index's DungeonReason for a downloaded copy: the release has no dungeon table.
const noDungeonTable = "the downloaded quest data has no dungeon list"

// ParseTables builds the index from a downloaded copy's table folder dir. version is QuestieDB's version.
// It returns ErrUnreadable (wrapped) when a table cannot be read or the quests do not look like quests.
func ParseTables(dir, version string) (*Index, error) {
	quests, err := readTable[tQuest](dir, "quests")
	if err != nil {
		return nil, err
	}
	npcs, err := readTable[tNPC](dir, "npcs")
	if err != nil {
		return nil, err
	}
	objects, err := readTable[tObject](dir, "objects")
	if err != nil {
		return nil, err
	}
	items, err := readTable[tItem](dir, "items")
	if err != nil {
		return nil, err
	}
	areas, err := readTable[tArea](dir, "areas")
	if err != nil {
		return nil, err
	}
	bits, err := readTable[tFlagBit](dir, "npc_flag_bits")
	if err != nil {
		return nil, err
	}
	flagBits := map[string]int{}
	for _, b := range bits {
		flagBits[b.Name] = int(b.Bit)
	}
	flags := FlagLayout{Source: "table npc_flag_bits", bits: flagBits}
	ix := &Index{Schema: indexSchema, DB: version, Layout: "tables", FlagLayout: flags.Source,
		Quests: map[int]*Quest{}, Npcs: map[int]Entity{}, Objects: map[int]Entity{}, Items: map[int]Item{}, Areas: map[int]Area{}}
	if len(quests) == 0 {
		return nil, fmt.Errorf("%w: no quests", ErrUnreadable)
	}
	named := 0
	for _, t := range quests {
		if t.Name != "" {
			named++
		}
		ix.Quests[int(t.ID)] = tQuestOf(t)
	}
	if named*2 < len(quests) {
		return nil, fmt.Errorf("%w: most quests have no name", ErrUnreadable)
	}
	npcRows := make(map[int]tNPC, len(npcs))
	for _, n := range npcs {
		npcRows[int(n.ID)] = n
	}
	objRows := make(map[int]tObject, len(objects))
	for _, o := range objects {
		objRows[int(o.ID)] = o
	}
	itemRows := make(map[int]tItem, len(items))
	for _, it := range items {
		itemRows[int(it.ID)] = it
	}
	npcEntity := func(n tNPC) Entity {
		return tEntity(n.Name, n.SubName, int(n.MaxLevel), int(n.Rank), n.FriendlyToFaction, flags.canon(int(n.NPCFlags)), n.Spawns)
	}
	// Keep only the NPCs and objects a quest names, as Parse does.
	keep := func(r Ref) {
		if r.Object {
			if o, ok := objRows[r.ID]; ok {
				ix.Objects[r.ID] = tEntity(o.Name, "", 0, 0, "", 0, o.Spawns)
			}
		} else if n, ok := npcRows[r.ID]; ok {
			ix.Npcs[r.ID] = npcEntity(n)
		}
	}
	for _, q := range ix.Quests {
		for _, group := range [][]Ref{q.Starters, q.Finishers, q.Creatures} {
			for _, r := range group {
				keep(r)
			}
		}
		for _, c := range q.Credits {
			for _, id := range c.NPCs {
				keep(Ref{false, id})
			}
		}
		for _, id := range q.Items {
			row, ok := itemRows[id]
			if !ok {
				continue
			}
			it := Item{Name: row.Name, Npcs: capIDs(ids32(row.NPCDrops)), Objects: capIDs(ids32(row.ObjectDrops))}
			ix.Items[id] = it
			for _, n := range it.Npcs {
				keep(Ref{false, n})
			}
			for _, o := range it.Objects {
				keep(Ref{true, o})
			}
		}
	}
	const services = vendorMask | trainerMask | taxiFlag | FlagInnkeeper | FlagRepair | FlagBattlemaster | FlagStablemaster
	for id, n := range npcRows {
		if _, ok := ix.Npcs[id]; ok {
			continue
		}
		if flags.canon(int(n.NPCFlags))&services == 0 {
			continue
		}
		if e := npcEntity(n); e.Name != "" && len(e.Spawns) > 0 {
			ix.Npcs[id] = e
		}
	}
	for _, a := range areas {
		ix.Areas[int(a.AreaID)] = Area{UIMap: orZero(a.UIMapID), Sub: a.SubZone, Zone: a.Zone}
	}
	ix.markEvents()
	ix.DungeonReason = noDungeonTable
	var nodeItems []nodeItem
	for id, it := range itemRows {
		if objs := ids32(it.ObjectDrops); len(objs) > 0 {
			nodeItems = append(nodeItems, nodeItem{id, it.Name, orZero(it.RequiredLevel), objs})
		}
	}
	ix.linkNodesFrom(len(objRows), func(id int) (Entity, bool) {
		o, ok := objRows[id]
		return tEntity(o.Name, "", 0, 0, "", 0, o.Spawns), ok
	}, nodeItems)
	return ix, nil
}
