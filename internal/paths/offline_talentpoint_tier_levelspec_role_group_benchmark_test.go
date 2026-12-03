package paths_test

import (
	"fmt"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline talent point, talent tier, leveling spec, class role and group makeup benchmark: what the advisor puts in front of the model when a player asks how many
// talent points a level has, what a talent tier needs, which spec a class levels in, which classes can tank or heal and what a dungeon group needs, beside the dataset's
// rows and the game's rules and the WoW Forever guides they come from, with no network. The dataset holds no per-level point count, no tier, row or points-required column
// on a talent node, no role flag on a spec and no group makeup (instances has a group size and a level range), so the figures come from the game's rules and the advisor's
// own tables, and the group makeup question must carry the line that says the data holds none and let the model read a guide when the player allows it (the guides were
// not read for this benchmark: no browser). A row marked "before" gave the model nothing, or the wrong line, before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	tpPointSrc = "game rule: one talent point per level from level 10 (level L has L-9, 51 at level 60); dataset: no per-level count (talent_builds and talent_nodes hold a build's points and a tree's nodes)"
	tpTierSrc  = "game rule: a talent tree has 7 tiers and tier n needs 5(n-1) points spent in that tree; dataset talent_nodes (prerequisite_node_ids, max_rank; no tier, row or points-required column)"
	tpSpecSrc  = "Icy Veins WoW Forever leveling guides' opening spec of each class (advisor talents table); dataset talent_builds holds the builds, no spec ranking"
	tpRoleSrc  = "game: Protection tanks (a Feral Combat druid tanks as a bear), Holy, Discipline and Restoration heal; advisor class role table; dataset talent_trees (names only, no role flag)"
	tpGroupSrc = "dataset instances (max_players, level range; no tank, healer or damage count, no role flag); the WoW Forever dungeon guides give a group's makeup"
	tpNoneSrc  = "not a talent, class role or group makeup question"
)

// tpAsk is a question put through the limit facts every answer carries, with the words that line must hold and not hold.
func tpAsk(q, ref, src string, want []string, not ...string) sxCase {
	return sxCase{q: q, facts: ask.LimitFacts, ref: ref, src: src, want: want, not: not, before: true}
}

func tpPoints(q string, n int, level int) sxCase {
	want := []string{"Talent points:", "one talent point per level from level 10"}
	ref := fmt.Sprintf("a level %d character has %d talent points (level - 9, none before level 10)", level, n)
	if n == 0 {
		want = append(want, fmt.Sprintf("A level %d character has no talent points yet", level))
	} else if n == 1 {
		want = append(want, fmt.Sprintf("A level %d character has %d talent point in all", level, n))
	} else {
		want = append(want, fmt.Sprintf("A level %d character has %d talent points in all", level, n))
	}
	return tpAsk(q, ref, tpPointSrc, want)
}

func tpTier(q, ref string, want ...string) sxCase {
	return tpAsk(q, ref, tpTierSrc, append([]string{"Talent tiers:"}, want...), "Item set bonuses")
}

func tpSpec(q, class, spec string) sxCase {
	return tpAsk(q, "the leveling guides open "+class+" with "+spec, tpSpecSrc, []string{"Leveling spec:", class + " " + spec})
}

func tpRole(q, ref string, want ...string) sxCase {
	return tpAsk(q, ref, tpRoleSrc, append([]string{"Class roles:"}, want...))
}

func tpNo(q, ref, mark string) sxCase {
	c := tpAsk(q, ref, tpNoneSrc, nil, mark)
	c.before = false // a question that is none of these was not answered wrongly before: the check is that no line is added
	return c
}

func tpGroup(q string, before bool) sxCase {
	c := tpAsk(q, "no tank, healer or damage count in the data: say so, name no makeup; a guide lookup is offered", tpGroupSrc, []string{"Group roles and threat:"})
	c.none, c.guide, c.before = "Group roles and threat:", true, before
	return c
}

// TestOfflineBenchmarkTalentPointsByLevel: how many talent points a level has, when the first comes and the most a character earns carry the game's rule and the points of the level asked.
func TestOfflineBenchmarkTalentPointsByLevel(t *testing.T) {
	cases := []sxCase{
		tpPoints("How many talent points do I have at level 30?", 21, 30),
		tpPoints("How many talent points does a level 40 character have?", 31, 40),
		tpPoints("How many talent points will I have at level 60?", 51, 60),
		tpPoints("How many talent points does a level 10 character have?", 1, 10),
		tpPoints("Do I have any talent points at level 9?", 0, 9),
		tpAsk("At what level do I get my first talent point?", "the first talent point comes at level 10", tpPointSrc, []string{"Talent points:", "from level 10 and none before it"}),
		tpAsk("How many total talent points can I earn?", "51 points at level 60, the most", tpPointSrc, []string{"Talent points:", "51 at level 60"}),
		tpAsk("When do I get talents?", "talents start with the point at level 10", tpPointSrc, []string{"Talent points:", "from level 10"}),
		tpNo("How many unspent talent points do I have?", "the character's own unspent points come from the capture: no rule line", "Talent points:"),
		tpNo("How many talent points does my hunter pet get?", "a pet's talent points are no character rule: no talent point line", "Talent points:"),
	}
	sxRun(t, "talent-points-by-level", "Offline talent points: how many a level has", cases)
}

// TestOfflineBenchmarkTalentTiers: what a talent tier needs, how many tiers a tree has and which points count carry the game's tier rule, and a tier of an item set is no talent tier.
func TestOfflineBenchmarkTalentTiers(t *testing.T) {
	cases := []sxCase{
		tpTier("How many points do I need in a tree to unlock the next tier?", "5 more points in the same tree for each tier", "5 more for each tier below the first"),
		tpTier("How many points to get to tier 3 of a talent tree?", "tier 3 needs 10 points in the tree", "A tier 3 talent needs 10 points spent in its tree"),
		tpTier("Can I take a tier 5 talent with 10 points in the tree?", "tier 5 needs 20 points in the tree: no", "A tier 5 talent needs 20 points spent in its tree"),
		tpTier("How many points do I need to get the bottom talent?", "the bottom (7th) tier needs 30 points in its tree", "the bottom talent needs 30 points in its tree"),
		tpTier("How many tiers does a talent tree have?", "a talent tree has 7 tiers", "a talent tree has 7 tiers"),
		tpTier("What does the tier 7 talent need?", "tier 7 needs 30 points in the tree", "A tier 7 talent needs 30 points spent in its tree"),
		tpTier("Do points in another tree count toward a talent's tier?", "only points in the talent's own tree count", "points spent in the other trees do not count"),
		tpTier("How many points do I need for the second tier of talents?", "tier 2 needs 5 points in the tree", "A tier 2 talent needs 5 points spent in its tree"),
		tpNo("What does the Tier 2 set bonus do?", "an item set's tier is no talent tier: no talent tier line", "Talent tiers:"),
	}
	sxRun(t, "talent-tiers", "Offline talent tiers: what a tier needs", cases)
}

// TestOfflineBenchmarkLevelingSpecByClass: which spec each class levels in names the one the Icy Veins WoW Forever leveling guides open with.
func TestOfflineBenchmarkLevelingSpecByClass(t *testing.T) {
	cases := []sxCase{
		tpSpec("What is the best leveling spec for a warrior?", "Warrior", "Arms"),
		tpSpec("Which spec should a hunter level in?", "Hunter", "Beast Mastery"),
		tpSpec("What spec should I level as a mage?", "Mage", "Frost"),
		tpSpec("Best leveling talents for a rogue?", "Rogue", "Combat"),
		tpSpec("Can a priest level as shadow?", "Priest", "Shadow"),
		tpSpec("What spec is best for leveling a paladin?", "Paladin", "Retribution"),
		tpSpec("Best druid leveling spec?", "Druid", "Feral Combat"),
		tpSpec("Should I level as a shaman as enhancement or elemental?", "Shaman", "Enhancement"),
		tpSpec("Can a warlock level as affliction?", "Warlock", "Affliction"),
		tpSpec("Is Fire or Frost better for leveling a mage?", "Mage", "Frost"),
		tpAsk("What is the best spec for leveling?", "no class named: every class's guide spec", tpSpecSrc, []string{"Leveling spec:", "Warrior Arms", "Druid Feral Combat"}),
		tpNo("What is the best spec for leveling mining?", "a profession is no class spec: no leveling spec line", "Leveling spec:"),
	}
	sxRun(t, "leveling-spec-by-class", "Offline leveling specs: the guides' spec of each class", cases)
}

// TestOfflineBenchmarkClassRoles: which classes and specs can tank, heal or deal damage are the specs of the advisor's role table, and a class with none says so.
func TestOfflineBenchmarkClassRoles(t *testing.T) {
	cases := []sxCase{
		tpRole("Can a paladin tank?", "a paladin tanks as Protection", "Paladin: tank (Protection); healer (Holy)"),
		tpRole("Can a druid tank in a dungeon?", "a druid tanks as a bear in Feral Combat", "Druid: tank (Feral Combat)"),
		tpRole("Can a shaman heal a dungeon?", "a shaman heals as Restoration and has no tank spec", "Shaman: no tank spec; healer (Restoration)"),
		tpRole("Which classes can heal?", "paladin, priest, shaman and druid heal; the rest have no healer spec", "Priest: no tank spec; healer (Discipline, Holy)", "Hunter: no tank spec; no healer spec"),
		tpRole("Which spec does a priest heal with?", "a priest heals as Discipline or Holy", "healer (Discipline, Holy)"),
		tpRole("Can a warrior tank without Protection?", "a warrior tanks only as Protection", "Warrior: tank (Protection)"),
		tpRole("Can a hunter be a tank?", "a hunter has no tank spec", "Hunter: no tank spec"),
		tpRole("Is a rogue good for tanking?", "a rogue has no tank spec", "Rogue: no tank spec"),
		tpRole("What role is a mage in a dungeon?", "a mage deals damage and has no tank or healer spec", "Mage: no tank spec; no healer spec; damage (Arcane, Fire, Frost)"),
		tpRole("Can a feral druid heal?", "a druid heals as Restoration, not Feral Combat", "healer (Restoration)"),
		tpRole("Which classes can tank dungeons?", "warrior, paladin and druid tank", "Warrior: tank (Protection)", "Paladin: tank (Protection)", "Druid: tank (Feral Combat)"),
		tpRole("Is Holy or Discipline better for healing dungeons as a priest?", "a priest heals as Discipline or Holy", "Priest: no tank spec; healer (Discipline, Holy)"),
		tpNo("Where do I learn Healing Touch?", "a spell's name is no role question: no class role line", "Class roles:"),
		tpNo("What does the spirit healer do?", "the spirit healer is no class role: no class role line", "Class roles:"),
	}
	sxRun(t, "class-roles", "Offline class roles: who can tank, heal or deal damage", cases)
}

// TestOfflineBenchmarkGroupMakeup: what roles a dungeon group needs and whether it can run without a tank carry the line that the data holds no makeup and offer the guides.
func TestOfflineBenchmarkGroupMakeup(t *testing.T) {
	cases := []sxCase{
		tpGroup("What is the ideal group composition for a five-man dungeon?", true),
		tpGroup("How many tanks and healers does a dungeon need?", true),
		tpGroup("Do I need a healer for Deadmines?", true),
		tpGroup("What group makeup does Scarlet Monastery need?", true),
		tpGroup("Can a dungeon run with no tank?", true),
		tpGroup("What roles do I need in a dungeon group?", true),
		tpGroup("Which classes should I bring to Stratholme?", true),
		tpGroup("Does a party need a tank to clear Wailing Caverns?", true),
		tpNo("How many players does Blackrock Spire take?", "a group size is the instance row's: no group makeup line", "Group roles and threat:"),
	}
	sxRun(t, "group-makeup", "Offline dungeon group makeup: roles a group needs", cases)
}
