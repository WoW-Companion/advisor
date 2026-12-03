package items

import "strings"

// PvP rank gear is bought with honor by one faction only, and the items table carries no race or faction column, so the
// rank's own name in the item name is the only signal. These are the prefixes that belong to one faction's rank ladder
// alone. A prefix both factions use (Sergeant's) or one ordinary items also start with (Knight's, Champion's, Commander's,
// General's, Marshal's, Scout's, Grunt's, Private's) is left out: an item that wrongly looks faction-locked would vanish
// from the advice, so an unsure name stays offered to both.
var rankPrefixes = []struct{ prefix, faction string }{
	{"Master Sergeant's ", "Alliance"}, {"Sergeant Major's ", "Alliance"}, {"Knight-Lieutenant's ", "Alliance"},
	{"Knight-Captain's ", "Alliance"}, {"Knight-Champion's ", "Alliance"}, {"Lieutenant Commander's ", "Alliance"},
	{"Field Marshal's ", "Alliance"}, {"Grand Marshal's ", "Alliance"},
	{"Senior Sergeant's ", "Horde"}, {"First Sergeant's ", "Horde"}, {"Stone Guard's ", "Horde"}, {"Blood Guard's ", "Horde"},
	{"Legionnaire's ", "Horde"}, {"Centurion's ", "Horde"}, {"Lieutenant General's ", "Horde"}, {"High Warlord's ", "Horde"},
}

// RankFaction is the faction ("Alliance" or "Horde") whose PvP rank ladder an item name belongs to, or "" for an item that
// is no rank gear or whose faction the name does not settle.
func RankFaction(name string) string {
	name = strings.TrimSpace(name)
	for _, p := range rankPrefixes {
		if strings.HasPrefix(name, p.prefix) {
			return p.faction
		}
	}
	return ""
}

// WrongFaction reports whether an item is rank gear of the other faction than the character's. An unknown faction is
// never a reason to leave an item out.
func WrongFaction(name, faction string) bool {
	f := RankFaction(name)
	return f != "" && faction != "" && !strings.EqualFold(f, faction)
}

// setRankPrefixes are the rank names a PvP set's own name starts with, by the faction whose ladder holds the rank: "Champion's Battlegear" is the Horde's rank 10 set and "Lieutenant Commander's Aegis" the
// Alliance's. The rank names that are no set's name alone (Knight's, Commander's, Marshal's, General's) are left out, as in rankPrefixes.
var setRankPrefixes = []struct{ prefix, faction string }{
	{"Lieutenant Commander's ", "Alliance"}, {"Field Marshal's ", "Alliance"}, {"Grand Marshal's ", "Alliance"}, {"Knight-Champion's ", "Alliance"},
	{"Champion's ", "Horde"}, {"Warlord's ", "Horde"}, {"High Warlord's ", "Horde"}, {"Lieutenant General's ", "Horde"}, {"Centurion's ", "Horde"},
}

// RankSetFaction is the faction ("Alliance" or "Horde") whose rank ladder an item set belongs to, or "" for a set that is no PvP rank set or whose faction its name and pieces do not settle. A piece named for
// one faction's rank settles it; the set's own name settles it when the pieces carry the game's newer names (the rank sets of the dataset whose pieces are all "Premier ...").
func RankSetFaction(setName string, pieces []string) string {
	for _, p := range pieces {
		if f := RankFaction(p); f != "" {
			return f
		}
	}
	setName = strings.TrimSpace(setName)
	for _, p := range setRankPrefixes {
		if strings.HasPrefix(setName, p.prefix) {
			return p.faction
		}
	}
	return ""
}

// RankGearNote is the clause that says a rank piece or set is one faction's, "" when the faction is not settled: PvP rank gear is bought from the faction's own quartermaster, so the other faction cannot get
// or wear it. It names no rank, honor cost or vendor: the data holds none.
func RankGearNote(faction string) string {
	if faction == "" {
		return ""
	}
	return faction + "-only gear: only " + faction + " players can buy it, so a character of the other faction cannot get or wear it"
}
