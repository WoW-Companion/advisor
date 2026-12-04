package paths_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/brief"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dungeons"
)

// The offline experience, rested XP, talent point, dungeon boss loot by class, mail, quest reward choice, and elite and group quest recheck: what the advisor puts in front of the model when a player asks
// how much XP a level takes, what rested XP does, how many talent points a level has, which boss drops help a class, what the post may carry, which quest reward to take and whether a quest is elite or
// needs a group, in words the earlier benchmarks did not use, beside the dataset's rows and the game's own values (the Warcraft Wiki's Experience point, Rest, Mob difficulty colors, Talent and Mail pages
// and the Forever class guides, as the earlier benchmarks cite them), with no network and no browser.
// The dataset holds no experience table, no rested XP rule, no per-level talent count, no boss loot (every instance_bosses.creature_id is empty), no mail rule and no quest XP, elite flag or group size
// (quests_observed holds a player's "group" or "dungeon" tag on some quests); so a question whose answer is one of those checks that the advisor says the data holds none, states no figure from memory
// and lets a guide page be read: the difference is the dataset's, marked "(data)". What the advisor does hold it states itself, and the benchmark checks it against the game: the talent rule (one
// point a level from level 10), the gray level and the difficulty colour of a creature or quest, the share of a quest's XP a level gap leaves, the character's own XP bar and rested XP from its capture,
// the upgrades a class may use from a dungeon's drops (armor type, weapon skill, level) and the pick among a quest's rewards. A row marked "before" gave the model a wrong line, no line or a different
// answer from one run to the next before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	xqXPSrc     = "dataset: no experience table (no XP per level, total or per kill); the capture's Progress line holds the character's own XP bar; game: the XP a level needs rises with the level, 1 to 60 takes about 4.1 million in all (Warcraft Wiki, Experience point)"
	xqRestedSrc = "dataset: no rested XP rule; the capture holds the character's rested XP in points; game: rested XP builds while logged out, faster in an inn or a city, and doubles kill XP until spent (Warcraft Wiki, Rest)"
	xqTalentSrc = "game rule: one talent point per level from level 10 (level L has L-9, 51 at level 60; Warcraft Wiki, Talent); dataset: no per-level count (talent_builds and talent_nodes hold a build's points and a tree's nodes)"
	xqColourSrc = "game rule: red 5 or more levels above, orange 3 or 4 above, yellow 2 below to 2 above, green down to the gray level, gray below it (gray level L-5-L/10 to 39, L-1-L/5 from 40, L-9 at 60); a quest gives full XP to 5 levels above it, then 80, 60, 40, 20 and 10 percent (Warcraft Wiki, Mob difficulty colors and Experience point)"
	xqMailSrc   = "dataset: no mail rule (items per mail, postage, cash on delivery, how long a mail is kept); items hold a binding; game: the post carries items and gold between a player's characters and friends (Warcraft Wiki, Mail)"
	xqGroupSrc  = "dataset quests_observed (title, level, heading, faction, tag \"group\" or \"dungeon\" on some quests; group_size empty), instances (max_players); game: group quests are tagged (Group 5) or Elite in the quest log (Warcraft Wiki, Quest; Forever leveling guides)"
	xqBossSrc   = "dataset instance_bosses (name, map_id; creature_id empty on every row), instances; game: the boss and dungeon loot pages (Wowhead Classic) and the Forever class guides"
	xqDropSrc   = "dataset items (class_id, subclass_id, required_level, slot), loot_sources (kills, drops), instance_bosses; composed dungeon over real items; game: armor and weapon proficiency by class (Warcraft Wiki, Armor and Weapon skill)"
	xqPickSrc   = "dataset items (required level, armor class, stats, sell price), weapon_skills; game: a quest reward is chosen at turn-in, one of a set, by what the class can wear and wield (Warcraft Wiki, Quest rewards)"
	xqQuietSrc  = "not a question of this kind: the line must not be added"
)

const (
	xqXPLine     = "Experience per level:"
	xqRestedLine = "Rested XP:"
	xqTalentLine = "Talent points:"
	xqMailLine   = "Mail:"
	xqGroupLine  = "Elite and group quests:"
	xqBossLine   = "Boss and raid loot:"
	xqPickLine   = "Quest rewards (quest rewards seen in your game"
	xqGrayHead   = "Gray level, mob colours and kill XP:"
)

// xqCase is one question: which facts it goes through (kind), the character that puts it, the markers its facts must carry and must not, the line that must say the data holds none and name no figure,
// whether a guide page may be read (1 yes, -1 no, 0 not checked), the game's value and the dataset's.
type xqCase struct {
	kind      string // limit, xp, group, boss, pick, drops or progress
	q         string
	class     string
	level     int
	want, not []string
	none      string // the marker of the line that must say the data holds none and state no figure
	guide     int
	ref, src  string
	data      string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one or the guide lookup was off
	// pick: the quest's reward choices and the weapon worn; progress: the capture's XP bar
	choices     []int64
	worn        map[string]int
	xp, xpMax   *int
	rested      *int
	progressRun bool
}

func xqInt(n int) *int { return &n }

// xqFacts is every line the advisor adds for the kind of question the case is.
func xqFacts(t *testing.T, tc xqCase) string {
	t.Helper()
	class, lv := tc.class, tc.level
	if class == "" {
		class = "WARRIOR"
	}
	if lv == 0 {
		lv = 40
	}
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: class, Level: &lv}
	switch tc.kind {
	case "xp":
		return strings.TrimSpace(ask.XPFacts(c, tc.q) + "\n" + ask.LimitFacts(tc.q))
	case "group":
		ds := rqStore()
		var parts []string
		for _, f := range []string{ask.GroupSizeFacts(ds, tc.q), ask.LimitFacts(tc.q), ask.NamedQuestFacts(ds, tc.q)} {
			if f != "" {
				parts = append(parts, f)
			}
		}
		return strings.Join(parts, "\n")
	case "boss":
		return strings.TrimSpace(ask.LimitFacts(tc.q) + "\n" + ask.BossLootFacts(instStore(), tc.q))
	case "pick":
		cc := rpChar(class, map[string]string{"ROGUE": "Combat", "WARRIOR": "Arms"}[class], "damage", lv, tc.worn)
		r := character.QuestReward{QuestID: 879}
		for _, id := range tc.choices {
			r.Choices = append(r.Choices, character.RewardItem{ID: id, Count: 1})
		}
		cc.QuestRewards = map[int]character.QuestReward{879: r}
		return ask.QuestRewardFacts(cc, rpStore(), nil, tc.q)
	case "drops":
		p, togo, err := dungeons.Named(c, synthStore(), nil, "Synthetic Hollow Keep")
		if err != nil || p == nil {
			t.Fatalf("the composed dungeon: %v %v", p, err)
		}
		var all []string // the rendered pick lists the first three drops; the full list is the pick's own
		for _, d := range p.Drops {
			all = append(all, d.String())
		}
		return strings.Join(all, "\n") + "\n" + dungeons.RenderNamed(c, *p, togo)
	case "progress":
		c.XP, c.XPMax, c.RestedXP = tc.xp, tc.xpMax, tc.rested
		return brief.Character(c, character.Client{}, time.Unix(1_700_000_000, 0))
	}
	return ask.LimitFacts(tc.q)
}

// xqRun checks each question's facts for the markers and the guide lookup, and sets the line they came from beside the dataset and game value.
func xqRun(t *testing.T, area, title string, cases []xqCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := xqFacts(t, tc)
		bad, got := "", ""
		if tc.none != "" {
			line := zdLine(facts, tc.none)
			switch {
			case line == "":
				bad = "no " + strings.TrimSuffix(tc.none, ":") + " line"
			case !strings.Contains(line, "Say so"):
				bad = "the line does not tell the model to say the data holds none"
			case trDigit.MatchString(line):
				bad = "the line states a figure"
			default:
				got = line
			}
		}
		for _, w := range tc.want {
			switch {
			case !strings.Contains(facts, w):
				if bad == "" {
					bad = "no " + w
				}
			default:
				got = mrcAround(facts, w) // the last marker is the most specific
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = mrcAround(facts, n)
			}
		}
		if g := ask.GuideLookup(tc.q) || ask.BossLootGuide(instStore(), tc.q) || ask.NamedQuestGroupGuide(rqStore(), tc.q); bad == "" && tc.guide != 0 && (tc.guide > 0) != g {
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide > 0)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.ref
		if tc.guide > 0 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

func xqChunk(t *testing.T, area, title string, cases []xqCase, n, per int) {
	t.Helper()
	lo, hi := n*per, n*per+per
	if hi > len(cases) {
		hi = len(cases)
	}
	xqRun(t, area, title, cases[lo:hi])
}

// xqXPCases: the experience a level takes: the dataset holds no table, so each wording gets the line that says so and a guide page.
func xqXPCases() []xqCase {
	no := func(q, game string) xqCase {
		return xqCase{kind: "limit", q: q, none: xqXPLine, guide: 1, ref: game, src: xqXPSrc, data: "no experience table: no XP per level, total or per kill"}
	}
	return []xqCase{
		no("How much XP do I need to get from 59 to 60?", "the last level before 60 needs about 494,000 XP"),
		no("What is the total XP to reach level 60?", "level 60 takes about 4.1 million XP in all from level 1"),
		no("How much experience does level 30 take?", "each level needs more than the one before it"),
		no("How many kills do I need to level up?", "kills per level depend on the creature's level and the level's XP"),
		no("Is the XP bar bigger at higher levels?", "yes: the XP a level needs rises with the level"),
		no("How long does it take to level from 50 to 60?", "the time depends on the route; the data holds no hours for a level"),
		no("Does the XP needed double each level?", "no: it rises, but by far less than double after the first levels"),
		no("XP needed for level 2", "level 1 to 2 takes 400 XP"),
	}
}

// xqRestedCases: rested XP in the words a player uses; the character's own rested XP comes from its capture.
func xqRestedCases() []xqCase {
	no := func(q, game string) xqCase {
		return xqCase{kind: "limit", q: q, none: xqRestedLine, guide: 1, ref: game, src: xqRestedSrc, data: "no rested XP rule: no rate, bonus, cap or list of where it builds"}
	}
	return []xqCase{
		no("How much rested XP can I store?", "the pool holds up to one and a half levels"),
		no("Does rested XP apply to quest turn-ins?", "the rested bonus doubles kill XP; whether it reaches a quest's XP is the guide's to say, not the data's"),
		no("Why is my XP bar blue?", "a purple or blue bar is rested XP"),
		no("Is rested experience lost when I level?", "the pool carries over, and is cut to what the new level can hold"),
		no("Is it worth sleeping in an inn for the experience?", "an inn builds rested XP faster than the open world"),
		no("Does resting in a city give rested XP?", "a city builds it as an inn does"),
		no("What happens to rested XP when I hit the cap?", "the pool stops growing at its cap"),
		{kind: "progress", q: "brief: the XP bar", class: "MAGE", level: 30, xp: xqInt(1200), xpMax: xqInt(3600), rested: xqInt(2400), want: []string{"Progress: XP 1200/3600, rested 2400 XP"},
			ref: "the capture's own XP bar and rested XP in points (GetXPExhaustion), never a percentage", src: xqRestedSrc},
		{kind: "progress", q: "brief: no rested XP captured", class: "MAGE", level: 30, xp: xqInt(500), xpMax: xqInt(3600), want: []string{"Progress: XP 500/3600, rested XP not captured"},
			ref: "the capture has no rested XP: the line says it was not captured", src: xqRestedSrc},
		{kind: "progress", q: "brief: level 60", class: "MAGE", level: 60, xp: xqInt(0), xpMax: xqInt(0), want: []string{"Progress: no XP to earn at this level, so no rested XP either"},
			ref: "level 60 earns no experience, so no rested XP", src: xqRestedSrc},
	}
}

// xqTalentCases: how many talent points a level has, in the words a player uses.
func xqTalentCases() []xqCase {
	pts := func(q string, level int, before bool) xqCase {
		n := level - 9
		w := fmt.Sprintf("A level %d character has %d talent points in all.", level, n)
		if n == 1 {
			w = fmt.Sprintf("A level %d character has %d talent point in all.", level, n)
		}
		return xqCase{kind: "limit", q: q, want: []string{xqTalentLine, "one talent point per level from level 10", w}, ref: fmt.Sprintf("level %d has %d talent points (level - 9)", level, n), src: xqTalentSrc, before: before}
	}
	return []xqCase{
		pts("At level 25 how many points can I spend in talents?", 25, true),
		pts("How many points can I put in talents at level 33?", 33, true),
		pts("How many talents can I pick at level 20?", 20, true),
		pts("How many talent points should I have at 38?", 38, false),
		pts("Do I get a talent point at level 10?", 10, false),
		pts("How many talent points do I get by level 50?", 50, false),
		{kind: "limit", q: "Which level gives the last talent point?", want: []string{xqTalentLine, "51 at level 60"}, ref: "the last point comes at level 60: 51 in all", src: xqTalentSrc},
		{kind: "limit", q: "What level do I have 5 talent points?", want: []string{xqTalentLine, "L-9 points"}, ref: "5 points at level 14 (level - 9)", src: xqTalentSrc},
		{kind: "limit", q: "How many points can I put into the arms tree to open tier 4?", want: []string{"Talent tiers:", "A tier 4 talent needs 15 points spent in its tree"}, ref: "tier 4 needs 15 points in the tree", src: xqTalentSrc},
		{kind: "limit", q: "How many unspent talent points do I have?", not: []string{xqTalentLine}, ref: "the character's own unspent points come from the capture: no rule line", src: xqQuietSrc},
	}
}

// xqColourCases: the gray level, the difficulty colour and what a level gap does to a kill's or a quest's XP, worked out for the character's level.
func xqColourCases() []xqCase {
	return []xqCase{
		{kind: "xp", q: "What color is a level 43 mob for a level 40?", class: "WARRIOR", level: 40, want: []string{xqGrayHead, "A level 43 creature or quest is orange for a level 40 character."}, ref: "3 levels above is orange", src: xqColourSrc},
		{kind: "xp", q: "Is a level 32 mob green for a level 40?", class: "WARRIOR", level: 40, want: []string{"A level 32 creature or quest is green for a level 40 character."}, ref: "the gray level at 40 is 31, so 32 is green", src: xqColourSrc},
		{kind: "xp", q: "Is a level 35 quest gray for a level 45?", class: "WARRIOR", level: 45, want: []string{"A level 35 creature or quest is gray for a level 45 character.", "A level 35 quest gives a level 45 character 10% of its XP"}, ref: "the gray level at 45 is 35; a quest 10 levels below gives 10% of its XP", src: xqColourSrc},
		{kind: "xp", q: "What is the lowest level mob that gives XP at 50?", class: "WARRIOR", level: 50, want: []string{"level 50: 39"}, ref: "the gray level at 50 is 39, so a level 40 creature is the lowest that gives XP", src: xqColourSrc, guide: 1},
		{kind: "xp", q: "Does a 5 level lower mob give XP at level 40?", class: "WARRIOR", level: 40, want: []string{"A level 35 creature or quest is green for a level 40 character."}, ref: "the gray level at 40 is 31, so 5 below (35) is green and gives XP", src: xqColourSrc},
		{kind: "xp", q: "Do elites give double XP?", class: "WARRIOR", level: 40, want: []string{"an elite gives double a normal creature's"}, ref: "an elite gives twice a normal creature's XP", src: xqColourSrc},
		{kind: "xp", q: "Do green mobs give less XP than yellow mobs?", class: "WARRIOR", level: 40, want: []string{xqGrayHead, "a creature or quest is red from 5 levels above the character, orange 3 or 4 above, yellow from 2 below to 2 above, green below that"}, ref: "green gives less than yellow", src: xqColourSrc},
		{kind: "xp", q: "At what level does a level 30 quest turn gray?", class: "WARRIOR", level: 30, want: []string{"gray from level 38"}, ref: "a level 30 quest is gray for a character of level 38 (gray level 30)", src: xqColourSrc, guide: 1},
	}
}

// xqMailCases: the post's rules (the dataset holds none) and what binds an item.
func xqMailCases() []xqCase {
	no := func(q, game string) xqCase {
		return xqCase{kind: "limit", q: q, none: xqMailLine, guide: 1, ref: game, src: xqMailSrc, data: "no mail rule: no items per mail, postage, cash on delivery or delay"}
	}
	return []xqCase{
		no("How many items can I attach to one mail?", "a mail carries one item (Classic) and gold"),
		no("Can I mail gold to an alt?", "gold may be mailed to a character of the same account"),
		no("How long do mails last before they get returned?", "an unread mail is kept for 30 days, then returned"),
		{kind: "limit", q: "Can I mail a soulbound item?", want: []string{"Item binding:"}, ref: "the item rows hold a binding: a soulbound item cannot be mailed", src: xqMailSrc, guide: 1},
		no("Does mail cost money?", "postage is charged for an item mailed"),
	}
}

// xqGroupCases: elite and group quests, by the title, the zone or the tag.
func xqGroupCases() []xqCase {
	tag := func(q, want, ref string) xqCase {
		return xqCase{kind: "group", q: q, want: []string{xqGroupLine, want}, ref: ref, src: xqGroupSrc}
	}
	return []xqCase{
		tag("Can I do Arikara solo?", "Arikara: level 28, faction horde, heading \"Thousand Needles\", tag group", "Arikara: level 28, group tag, Thousand Needles"),
		tag("Do I need friends for Tharil'zun?", "Tharil'zun: level 25, faction alliance, heading \"Redridge Mountains\", tag group", "Tharil'zun: level 25, group tag, Redridge Mountains"),
		tag("How many people do I need for Vorrel's Revenge?", "Vorrel's Revenge: level 33, faction horde, heading \"Scarlet Monastery\", tag group", "Vorrel's Revenge: level 33, group tag"),
		{kind: "group", q: "Is The Crown of Will an elite quest?", want: []string{xqGroupLine, "The Crown of Will"}, guide: 1, ref: "The Crown of Will: level 39, group tag, Hillsbrad Foothills", src: xqGroupSrc},
		{kind: "group", q: "What does the (Elite) tag mean in the quest log?", want: []string{xqGroupLine}, not: []string{"Rare spawns and named elites:"}, guide: 1, ref: "an Elite or Group tag in the quest log marks a quest meant for a group", src: xqGroupSrc, before: true},
		{kind: "group", q: "What level should I be to solo an elite quest?", want: []string{xqGroupLine, "do not call an untagged quest solo"}, guide: 1, ref: "the data holds no level for a group quest; a guide page may be read", src: xqGroupSrc},
		{kind: "group", q: "How many players for an elite quest?", want: []string{xqGroupLine, "no suggested group size"}, guide: 1, ref: "an Elite quest is meant for 2 to 5 players; the data holds no size", src: xqGroupSrc, data: "no suggested group size on any quest"},
		{kind: "group", q: "Are dungeon quests group quests?", want: []string{xqGroupLine}, guide: 1, ref: "a quest inside a dungeon is done with the dungeon's party of five", src: xqGroupSrc},
		{kind: "group", q: "Which group quests should I skip while leveling?", want: []string{xqGroupLine}, guide: 1, ref: "group quests wait until a party is found; the data holds the tag only", src: xqGroupSrc},
		{kind: "group", q: "Does the XP from an elite quest count double?", want: []string{"Quest XP rewards:", "holds no XP reward for any quest"}, guide: 1, ref: "a quest's XP is its own, not doubled for an elite tag", src: xqGroupSrc, data: "no XP reward for any quest"},
		{kind: "group", q: "How many players do I need for Kurzen's Mystery?", ref: "no quests_observed row for Kurzen's Mystery: the advisor cannot tell that the title is a quest", src: xqGroupSrc, data: "no row for the quest title, so the question is not recognised as a quest question"},
		{kind: "group", q: "What is the best food for a hunter pet?", not: []string{xqGroupLine}, ref: "not a quest question: no group quest line", src: xqQuietSrc},
	}
}

// xqBossCases: which dungeon or boss gives a class its gear: the data links no boss to a creature, so the advisor says so, names the dungeon of a boss and offers a guide.
func xqBossCases() []xqCase {
	loot := func(q, ref string, before bool) xqCase {
		return xqCase{kind: "boss", q: q, want: []string{xqBossLine}, guide: 1, ref: ref, src: xqBossSrc, before: before, data: "no boss or raid loot: no instance_bosses row links a creature"}
	}
	boss := func(q, name, in, ref string) xqCase {
		return xqCase{kind: "boss", q: q, want: []string{xqBossLine, name + ": an encounter of " + in}, guide: 1, ref: ref, src: xqBossSrc, data: "no loot table for the boss: its row links no creature"}
	}
	return []xqCase{
		loot("What dungeon should I run to get gear for my mage?", "no dungeon is named from memory; the data holds no boss loot; a guide lists the mage's drops", true),
		loot("Best dungeon for a rogue to get gear?", "no dungeon is named from memory; the data holds no boss loot", true),
		loot("Which dungeon is best for loot as a priest?", "no dungeon is named from memory; the data holds no boss loot", false),
		loot("Which Scarlet Monastery boss drops a mail piece for a hunter?", "the hunter wears mail from level 40; the data holds no boss loot", false),
		loot("Which Uldaman boss drops a staff for my druid?", "the data holds no boss loot; a guide lists the staves", false),
		boss("What does Edwin VanCleef drop for a rogue?", "Edwin VanCleef", "Deadmines", "Edwin VanCleef is the last boss of the Deadmines"),
		boss("Does Mutanus the Devourer drop anything a priest can use?", "Mutanus the Devourer", "Wailing Caverns", "Mutanus the Devourer is the last boss of Wailing Caverns"),
		{kind: "boss", q: "Is my gear good enough for Deadmines?", not: []string{xqBossLine}, ref: "a check of the character's own gear is no boss loot question", src: xqQuietSrc},
	}
}

// xqDropCases: the upgrades a class may take from a composed dungeon's drops (plate helm, plate legs and hands, a one-hand sword, a pendant), at the level it names. The advisor lists a drop only for a class
// that can wear or wield it at a level near its requirement, and names the same slot on every run.
func xqDropCases() []xqCase {
	plate := []string{"Steel Plate Helm", "Heavy Mithril Pants", "Heavy Mithril Gauntlet"}
	noPlate := []string{"Steel Plate Helm", "Heavy Mithril Pants", "Heavy Mithril Gauntlet"}
	d := func(class string, lv int, ref string, want []string, not []string, before bool) xqCase {
		who := strings.ToLower(class)
		if lv != 40 {
			who = fmt.Sprintf("level %d %s", lv, who)
		}
		return xqCase{kind: "drops", q: fmt.Sprintf("Which Hollow Keep bosses drop upgrades for my %s?", who), class: class, level: lv, want: want, not: not, ref: ref, src: xqDropSrc, before: before}
	}
	return []xqCase{
		d("WARRIOR", 40, "plate from level 40 and a one-hand sword: the helm, legs, hands and sword; the sword goes to the main hand", append(append([]string{}, plate...), "Knightly Longsword (mainhand"), nil, true),
		d("PALADIN", 40, "plate from level 40 and a one-hand sword", append(append([]string{}, plate...), "Knightly Longsword (mainhand"), nil, false),
		d("HUNTER", 40, "hunters wear mail and leather, no plate; they wield swords", []string{"Knightly Longsword (mainhand", "Pendant of Myzrael"}, noPlate, true),
		d("ROGUE", 40, "rogues wear leather, no plate; they wield swords", []string{"Knightly Longsword (mainhand", "Pendant of Myzrael"}, noPlate, true),
		d("MAGE", 40, "mages wear cloth, no plate; they wield swords", []string{"Knightly Longsword (mainhand", "Pendant of Myzrael"}, noPlate, false),
		d("WARLOCK", 40, "warlocks wear cloth, no plate; they wield swords", []string{"Knightly Longsword (mainhand", "Pendant of Myzrael"}, noPlate, false),
		d("PRIEST", 40, "priests wear cloth, no plate, and wield no sword: only the pendant", []string{"Pendant of Myzrael"}, append([]string{"Knightly Longsword"}, noPlate...), false),
		d("SHAMAN", 40, "shamans wear leather and mail, no plate, and wield no sword: only the pendant", []string{"Pendant of Myzrael"}, append([]string{"Knightly Longsword"}, noPlate...), false),
		d("DRUID", 40, "druids wear leather, no plate, and wield no sword: only the pendant", []string{"Pendant of Myzrael"}, append([]string{"Knightly Longsword"}, noPlate...), false),
		d("WARRIOR", 35, "the plate needs level 40, five levels more than a level 35 warrior has: the sword and the pendant only", []string{"Knightly Longsword (mainhand", "Pendant of Myzrael"}, noPlate, true),
	}
}

// xqPickCases: which reward to take from a quest: a rogue with a dagger and a mace, an axe and a two-handed mace to pick from, in the words a player uses that do not name the reward.
func xqPickCases() []xqCase {
	rogue := func(q string, before bool) xqCase {
		return xqCase{kind: "pick", q: q, class: "ROGUE", level: 20, worn: map[string]int{"mainhand": 7166}, choices: []int64{2848, 3489, 6214},
			want: []string{xqPickLine, "Pick: Bronze Mace, the best upgrade for the main hand", "Heavy Copper Maul (no upgrade)"},
			ref:  "a rogue 20 with a Copper Dagger: the one-hand mace beats the dagger; the two-handed maul is no upgrade for a rogue", src: xqPickSrc, before: before}
	}
	return []xqCase{
		rogue("Which reward should I choose for my main spec?", false),
		rogue("Which item should I choose from the quest?", true),
		rogue("What should I pick when I turn in the quest?", true),
		rogue("Which choice is best at turn-in?", true),
		rogue("Which turn-in item is better?", true),
		rogue("I can choose one item from the quest, which?", true),
		rogue("Should I pick the shield or the weapon from the quest?", true),
		rogue("Which quest item is an upgrade for me?", true),
		{kind: "pick", q: "What should a warrior take from the quest?", class: "WARRIOR", level: 20, worn: map[string]int{"mainhand": 2847}, choices: []int64{2848, 3489, 6214},
			want: []string{xqPickLine, "Pick: Bronze Mace, the best upgrade for the main hand", "Heavy Copper Maul (upgrade for the main hand"},
			ref:  "an arms warrior 20 with a Copper Shortsword: a two-hander is allowed", src: xqPickSrc, before: true},
		{kind: "pick", q: "Which quest should I take from the quest giver?", class: "ROGUE", level: 20, worn: map[string]int{"mainhand": 7166}, choices: []int64{2848, 3489, 6214}, not: []string{xqPickLine},
			ref: "a quest to take from a giver is no reward choice: no reward line", src: xqQuietSrc},
	}
}

var (
	xqXP     = xqXPCases()
	xqRested = xqRestedCases()
	xqTalent = xqTalentCases()
	xqColour = xqColourCases()
	xqMail   = xqMailCases()
	xqGroup  = xqGroupCases()
	xqBoss   = xqBossCases()
	xqDrop   = xqDropCases()
	xqPick   = xqPickCases()
)

func TestOfflineBenchmarkXPPerLevelA(t *testing.T) {
	xqChunk(t, "xp-per-level-a", "Offline XP per level (a)", xqXP, 0, 4)
}
func TestOfflineBenchmarkXPPerLevelB(t *testing.T) {
	xqChunk(t, "xp-per-level-b", "Offline XP per level (b)", xqXP, 1, 4)
}
func TestOfflineBenchmarkRestedXPA(t *testing.T) {
	xqChunk(t, "rested-xp-a", "Offline rested XP (a)", xqRested, 0, 5)
}
func TestOfflineBenchmarkRestedXPB(t *testing.T) {
	xqChunk(t, "rested-xp-b", "Offline rested XP (b)", xqRested, 1, 5)
}
func TestOfflineBenchmarkTalentPointsWordingsA(t *testing.T) {
	xqChunk(t, "talent-points-wordings-a", "Offline talent points by level, other wordings (a)", xqTalent, 0, 5)
}
func TestOfflineBenchmarkTalentPointsWordingsB(t *testing.T) {
	xqChunk(t, "talent-points-wordings-b", "Offline talent points by level, other wordings (b)", xqTalent, 1, 5)
}
func TestOfflineBenchmarkMobColourAndQuestXPA(t *testing.T) {
	xqChunk(t, "mob-colour-quest-xp-a", "Offline gray level, mob colour and quest XP (a)", xqColour, 0, 4)
}
func TestOfflineBenchmarkMobColourAndQuestXPB(t *testing.T) {
	xqChunk(t, "mob-colour-quest-xp-b", "Offline gray level, mob colour and quest XP (b)", xqColour, 1, 4)
}
func TestOfflineBenchmarkMailRulesRecheck(t *testing.T) {
	xqRun(t, "mail-rules-recheck", "Offline mail rules, other wordings", xqMail)
}
func TestOfflineBenchmarkEliteGroupQuestsA(t *testing.T) {
	xqChunk(t, "elite-group-quests-a", "Offline elite and group quests (a)", xqGroup, 0, 4)
}
func TestOfflineBenchmarkEliteGroupQuestsB(t *testing.T) {
	xqChunk(t, "elite-group-quests-b", "Offline elite and group quests (b)", xqGroup, 1, 4)
}
func TestOfflineBenchmarkEliteGroupQuestsC(t *testing.T) {
	xqChunk(t, "elite-group-quests-c", "Offline elite and group quests (c)", xqGroup, 2, 4)
}
func TestOfflineBenchmarkDungeonBossLootAskedA(t *testing.T) {
	xqChunk(t, "dungeon-boss-loot-asked-a", "Offline dungeon boss loot asked by class (a)", xqBoss, 0, 4)
}
func TestOfflineBenchmarkDungeonBossLootAskedB(t *testing.T) {
	xqChunk(t, "dungeon-boss-loot-asked-b", "Offline dungeon boss loot asked by class (b)", xqBoss, 1, 4)
}
func TestOfflineBenchmarkDungeonDropsByClassA(t *testing.T) {
	xqChunk(t, "dungeon-drops-by-class-a", "Offline dungeon drops a class can use (a)", xqDrop, 0, 3)
}
func TestOfflineBenchmarkDungeonDropsByClassB(t *testing.T) {
	xqChunk(t, "dungeon-drops-by-class-b", "Offline dungeon drops a class can use (b)", xqDrop, 1, 3)
}
func TestOfflineBenchmarkDungeonDropsByClassC(t *testing.T) {
	xqChunk(t, "dungeon-drops-by-class-c", "Offline dungeon drops a class can use (c)", xqDrop, 2, 3)
}
func TestOfflineBenchmarkDungeonDropsByClassD(t *testing.T) {
	xqChunk(t, "dungeon-drops-by-class-d", "Offline dungeon drops a class can use (d)", xqDrop, 3, 3)
}
func TestOfflineBenchmarkQuestRewardChoiceWordingsA(t *testing.T) {
	xqChunk(t, "quest-reward-choice-a", "Offline quest reward choice, other wordings (a)", xqPick, 0, 4)
}
func TestOfflineBenchmarkQuestRewardChoiceWordingsB(t *testing.T) {
	xqChunk(t, "quest-reward-choice-b", "Offline quest reward choice, other wordings (b)", xqPick, 1, 4)
}
func TestOfflineBenchmarkQuestRewardChoiceWordingsC(t *testing.T) {
	xqChunk(t, "quest-reward-choice-c", "Offline quest reward choice, other wordings (c)", xqPick, 2, 4)
}
