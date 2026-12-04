package questie

import (
	"sort"
	"strings"
)

// The service bits of an NPC's npcFlags: a trainer of any kind, a vendor of any kind (general, ammo,
// food, poison or reagent goods) and a flight master.
const (
	trainerMask = FlagTrainer | FlagClassTrainer | FlagProfTrainer
	vendorMask  = FlagVendor | FlagVendorAmmo | FlagVendorFood | FlagVendorPoison | FlagVendorReagent
	taxiFlag    = FlagFlightMaster
)

// IsVendor reports whether the NPC sells goods.
func (e Entity) IsVendor() bool { return e.Flags&vendorMask != 0 }

// IsTrainer reports whether the NPC trains a class or a profession.
func (e Entity) IsTrainer() bool { return e.Flags&trainerMask != 0 }

// IsInnkeeper reports whether the NPC runs an inn, where a hearthstone is bound.
func (e Entity) IsInnkeeper() bool { return e.Flags&FlagInnkeeper != 0 }

// IsFlightMaster reports whether the NPC runs a flight path.
func (e Entity) IsFlightMaster() bool { return e.Flags&taxiFlag != 0 }

// IsRepairer reports whether the NPC repairs gear.
func (e Entity) IsRepairer() bool { return e.Flags&FlagRepair != 0 }

// IsBattlemaster reports whether the NPC queues a player for a battleground.
func (e Entity) IsBattlemaster() bool { return e.Flags&FlagBattlemaster != 0 }

// IsStablemaster reports whether the NPC stables a hunter's pets.
func (e Entity) IsStablemaster() bool { return e.Flags&FlagStablemaster != 0 }

// Service is an NPC with a place, found by its subname or name.
type Service struct {
	ID     int
	Entity Entity
}

// Services lists the vendors ("vendor"), trainers ("trainer"), flight masters ("flight"), innkeepers ("inn"),
// repairers ("repair"), stable masters ("stable") or battlemasters ("battlemaster") the index holds, by id. An NPC without a spawn is left out: it has no place to name.
func (ix *Index) Services(kind string) []Service {
	if ix == nil {
		return nil
	}
	var out []Service
	for id, e := range ix.Npcs {
		if e.Name == "" || len(e.Spawns) == 0 {
			continue
		}
		switch strings.ToLower(kind) {
		case "trainer":
			if !e.IsTrainer() {
				continue
			}
		case "flight":
			if !e.IsFlightMaster() {
				continue
			}
		case "inn":
			if !e.IsInnkeeper() {
				continue
			}
		case "repair":
			if !e.IsRepairer() {
				continue
			}
		case "stable":
			if !e.IsStablemaster() {
				continue
			}
		case "battlemaster":
			if !e.IsBattlemaster() {
				continue
			}
		default:
			if !e.IsVendor() {
				continue
			}
		}
		out = append(out, Service{ID: id, Entity: e})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// keepService adds the NPC rows with a service bit to the index, whether or not a quest names them, so
// a vendor such as "Shady Goods" can be found by its subname.
func (ix *Index) keepService(npcs map[int]rawRow, l Layout) {
	fl := l.sc("npc", "npcFlags")
	for id, row := range npcs {
		if _, ok := ix.Npcs[id]; ok {
			continue
		}
		if f := l.flags.canon(num(row.scalars()[fl])); f&(vendorMask|trainerMask|taxiFlag|FlagInnkeeper|FlagRepair|FlagBattlemaster|FlagStablemaster) == 0 {
			continue
		}
		if e := buildEntity(row, l, "npc"); e.Name != "" && len(e.Spawns) > 0 {
			ix.Npcs[id] = e
		}
	}
}

// NpcEntity is the NPC's index entry.
func (ix *Index) NpcEntity(id int) (Entity, bool) {
	if ix == nil {
		return Entity{}, false
	}
	e, ok := ix.Npcs[id]
	return e, ok
}
