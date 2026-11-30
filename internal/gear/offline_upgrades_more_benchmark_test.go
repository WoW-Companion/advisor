package gear

import "testing"

// More cases of the offline gear-upgrade benchmark (offline_upgrades_benchmark_test.go): the classes, slots, levels and sides it did not play,
// against the same rows and rules. A caster stays in cloth at every level, a plate class wears mail until 40, and a worn piece
// that is already near the top of the table leaves few or no upgrades.
var upMoreCases = []upCase{
	{"Warlock in Pagan Vest, a cloth chest", "WARLOCK", "Horde", "Affliction", "damage", "chest", 28, 14158, "cloth"},
	{"Paladin in Shining Mithril Pauldrons, plate worn after 40", "PALADIN", "Alliance", "Protection", "tank", "shoulder", 46, 250541, ""},
	{"Hunter in Hard Gold Gauntlet, mail from 40", "HUNTER", "Horde", "Marksmanship", "damage", "hands", 48, 250538, ""},
	{"Warrior in Gilded Plate Belt, a shield class", "WARRIOR", "Horde", "Protection", "tank", "waist", 52, 277240, ""},
	{"Rogue in Darkstalker Boots, leather only", "ROGUE", "Horde", "Assassination", "damage", "feet", 25, 5821, "leather"},
	{"Shaman in Turtle Scale Bracers, mail wrists", "SHAMAN", "Horde", "Restoration", "healer", "wrist", 47, 8198, ""},
	{"Priest in Earthen Silk Gloves, a healer's cloth", "PRIEST", "Alliance", "Holy", "healer", "hands", 42, 254017, "cloth"},
	{"Mage in Frostweave Pants near the top of the table", "MAGE", "Alliance", "Fire", "damage", "legs", 56, 13871, "cloth"},
	{"Druid in Heavy Runed Cloak, a cloak any armor type wears", "DRUID", "Horde", "Balance", "damage", "back", 27, 4798, ""},
}

func TestOfflineBenchmarkUpgradeSetsD(t *testing.T) { upgradeSets(t, "d", upMoreCases[:3]) }
func TestOfflineBenchmarkUpgradeSetsE(t *testing.T) { upgradeSets(t, "e", upMoreCases[3:6]) }
func TestOfflineBenchmarkUpgradeSetsF(t *testing.T) { upgradeSets(t, "f", upMoreCases[6:]) }
