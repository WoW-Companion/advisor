package talents

import "strings"

// The game's talent rules and the group roles each class can fill. The dataset holds neither (talent_nodes has no tier, row or
// points-required column, no talent table says how many points a level gives, and no table gives a spec a role), so the advisor keeps them
// here, beside the leveling specs, and the talent plan follows the same point rule.

// FirstTalentLevel is the level of a character's first talent point.
const FirstTalentLevel = 10

// TierStep is the points a talent tree asks for each tier below the first: tier n opens with (n-1)*TierStep points spent in that tree.
const TierStep = 5

// Tiers is the number of tiers a talent tree has.
const Tiers = 7

// PointsAtLevel is how many talent points a character of the level has earned in all: one per level from FirstTalentLevel, none before it.
func PointsAtLevel(level int) int {
	return max(level-FirstTalentLevel+1, 0)
}

// TierPoints is the points a character must have spent in a tree to take a talent of the tier (1 is the top row); 0 for a tier a tree lacks.
func TierPoints(tier int) int {
	if tier < 1 || tier > Tiers {
		return 0
	}
	return (tier - 1) * TierStep
}

// EarliestTierLevel is the lowest character level that can take a talent of the tier: the points the tier asks for must already be spent in its tree, so its first point comes at level
// FirstTalentLevel plus those points (tier 1 at level 10, tier 2 at 15, tier 7 at 40); 0 for a tier a tree lacks.
func EarliestTierLevel(tier int) int {
	if tier < 1 || tier > Tiers {
		return 0
	}
	return FirstTalentLevel + TierPoints(tier)
}

// Classes are the nine classes of the era, in the order the game lists them.
var Classes = []string{"Warrior", "Paladin", "Hunter", "Rogue", "Priest", "Shaman", "Mage", "Warlock", "Druid"}

// Roles are the roles a group asks for.
var Roles = []string{"tank", "healer", "damage"}

// classRoles is the specs of each class that fill a role: Protection tanks (a druid tanks as a bear in Feral Combat), Holy, Discipline
// and Restoration heal, every other spec deals damage. A role a class has no spec for is absent.
var classRoles = map[string]map[string][]string{
	"WARRIOR": {"tank": {"Protection"}, "damage": {"Arms", "Fury"}},
	"PALADIN": {"tank": {"Protection"}, "healer": {"Holy"}, "damage": {"Retribution"}},
	"HUNTER":  {"damage": {"Beast Mastery", "Marksmanship", "Survival"}},
	"ROGUE":   {"damage": {"Assassination", "Combat", "Subtlety"}},
	"PRIEST":  {"healer": {"Discipline", "Holy"}, "damage": {"Shadow"}},
	"SHAMAN":  {"healer": {"Restoration"}, "damage": {"Elemental", "Enhancement"}},
	"MAGE":    {"damage": {"Arcane", "Fire", "Frost"}},
	"WARLOCK": {"damage": {"Affliction", "Demonology", "Destruction"}},
	"DRUID":   {"tank": {"Feral Combat"}, "healer": {"Restoration"}, "damage": {"Balance", "Feral Combat"}},
}

// ClassRoleSpecs is the specs of the class that fill the role (tank, healer or damage), none when the class has no spec for it.
func ClassRoleSpecs(class, role string) []string {
	return classRoles[strings.ToUpper(class)][role]
}

// LevelingSpec is the spec the WoW Forever leveling guides open with for the class, "" for a name that is no class.
func LevelingSpec(class string) string {
	return levelingSpecs[strings.ToUpper(class)]
}
