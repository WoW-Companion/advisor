package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline riding skill, racial mount, class mount quest, rare mount and summoning stone benchmark: what the advisor puts before the model when a player asks what the riding skill costs and when it is learned, who
// teaches it, which reputation or race a racial mount needs, how the warlock's and the paladin's own mounts are earned, where a rare or dungeon-dropped mount comes from and what it costs, how fast a mount is,
// and which dungeons have a summoning (meeting) stone and what it does, beside the dataset's rows and the guides, with no network. The dataset holds a mount only as an item row (required level, binding, sell price:
// testdata/consumables_snapshot) and each dungeon as an instance row (entrance zone, level range, group size: testdata/places_snapshot), plus the warlock's Ritual of Summoning in class_spells (testdata/usability_snapshot).
// It holds no riding skill, trainer or cost, no mount vendor, drop or speed, no reputation or race requirement for a mount, no class mount quest and no stone row, so a case on one of those checks that the advisor says
// the data holds none, names no gold price, level, speed, reputation or boss from memory and lets a guide page be read: the difference is the dataset's, marked "(data)". A row marked "before" gave the model a wrong
// line, no line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	mzRideSrc  = "dataset: no riding skill, trainer, cost or speed row (docs/schema.md lists none); game: Apprentice Riding is learned at level 40 and Journeyman Riding at level 60 from the riding trainer of the race (Warcraft Wiki, Riding)"
	mzRacialSr = "dataset items (a mount's required_level and binding only), vendor_sources and loot_sources (no row for any mount), no reputation table; game: racial mounts are sold by one riding trainer of each race (Warcraft Wiki, Riding)"
	mzClassSrc = "dataset class_spells (no Summon Felsteed, Dreadsteed, Warhorse or Charger row), quests (no class quest chain); game: the warlock's Felsteed (level 40) and Dreadsteed (level 60) and the paladin's Warhorse (level 40) and Charger (level 60) are class quest rewards (Warcraft Wiki class quests, the Forever warlock and paladin guides)"
	mzRareSrc  = "dataset items (the mount's own row), loot_sources and vendor_sources (no mount row); game: Deathcharger's Reins drops in Stratholme, the Razzashi Raptor and the Zulian Tiger in Zul'Gurub, the Qiraji mounts come from the Ahn'Qiraj gates (Warcraft Wiki mounts)"
	mzUseSrc   = "dataset ui_maps and instances hold a map's name, type, level range and size only, no rule where a mount works; game: mounts may not be summoned indoors or in a dungeon (Warcraft Wiki, Mount)"
	mzStoneSrc = "dataset instances (entrance_zone_name, min_level, max_level, max_players), class_spells (Ritual of Summoning, level); no summoning stone row; game: a stone stands by a dungeon entrance and a group at it summons the rest (Warcraft Wiki, Summoning Stone)"
	mzQuietSrc = "no such question: the line must not be added"

	mzRide  = "Riding and mounts:"
	mzUse   = "Where a mount can be used:"
	mzClass = "Class quest chains:"
	mzStone = "Summoning stones (also called meeting stones):"
	mzRep   = "Reputation:"
	mzGold  = "Gold targets:"
)

var (
	mzOnce  sync.Once
	mzCache store.DataStore
)

// mzStore reads the snapshots that hold the rows these questions touch: mount items, dungeons and the warlock's spells.
func mzStore() store.DataStore {
	mzOnce.Do(func() {
		mzCache = store.New(ptxMix{store.DirSource("../../testdata/consumables_snapshot"), store.DirSource(usabDir), store.DirSource("../../testdata/places_snapshot"), store.DirSource("../../testdata/advice_snapshot")})
	})
	return mzCache
}

// mzFacts is every facts line the advisor adds for a question of this benchmark's kinds, in the order the ask path adds them.
func mzFacts(q string) string {
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.ItemTooltipFacts(mzStore(), q), ask.BossLootFacts(mzStore(), q), ask.StandingFacts(horde(60), q), ask.SummonStoneFacts(mzStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func mzRun(t *testing.T, area, title string, cases []mxCase) {
	t.Helper()
	mxRunWith(t, mzFacts, area, title, cases)
}

func TestOfflineBenchmarkRidingSkillLevelCostTrainer(t *testing.T) {
	d := "the dataset holds no riding skill, trainer, level or cost row"
	mzRun(t, "riding-skill-level-cost-trainer", "Offline riding skill: the level, the gold cost, who teaches it and what it adds", []mxCase{
		{q: "How much gold does Apprentice Riding cost?", want: []string{mzRide}, not: []string{mzUse}, guide: 1, game: "Apprentice Riding costs gold at the riding trainer", src: mzRideSrc, data: d},
		{q: "What level do I need to learn Journeyman Riding?", want: []string{mzRide}, not: []string{mzUse}, guide: 1, game: "Journeyman Riding is learned at level 60", src: mzRideSrc, data: d},
		{q: "How much is epic riding training?", want: []string{mzRide}, guide: 1, game: "the 100% mount skill is Journeyman Riding at level 60", src: mzRideSrc, data: d},
		{q: "Where do night elves learn to ride?", want: []string{mzRide}, guide: 1, game: "each race has its own riding trainer", src: mzRideSrc, data: d},
		{q: "Which trainer teaches orcs to ride wolves?", want: []string{mzRide}, guide: 1, game: "the orc riding trainer teaches the wolf", src: mzRideSrc, data: d},
		{q: "Is there a riding trainer in Thunder Bluff?", want: []string{mzRide}, guide: 1, game: "the tauren riding trainer is not in the city", src: mzRideSrc, data: d},
		{q: "Can I buy a mount at level 30?", want: []string{mzRide}, guide: 1, game: "the first riding skill is learned at level 40", src: mzRideSrc, data: d},
		{q: "How much faster is the 100% mount than the 60% mount?", want: []string{mzRide}, not: []string{mzUse}, guide: 1, game: "a 60% and a 100% mount speed", src: mzRideSrc, data: "the dataset holds no mount speed"},
		{q: "What speed does Apprentice Riding give?", want: []string{mzRide}, guide: 1, game: "Apprentice Riding gives a 60% mount", src: mzRideSrc, data: "the dataset holds no mount speed"},
		{q: "How much gold should I save for my first mount at 40?", want: []string{mzRide, mzGold}, guide: 1, game: "the skill and the mount are both bought with gold", src: mzRideSrc, data: "the dataset holds no gold target or riding cost"},
		// a boat or a zeppelin ride is no riding skill
		{q: "How long is the zeppelin ride to Undercity?", not: []string{mzRide}, game: "a zeppelin is no mount", src: mzQuietSrc},
	})
}

func TestOfflineBenchmarkRacialMountVendorsReputation(t *testing.T) {
	d := "the dataset holds no mount vendor, price, reputation or race requirement"
	mzRun(t, "racial-mount-vendor-reputation", "Offline racial mounts: the vendor, the price, the race and the reputation", []mxCase{
		{q: "What reputation do I need for the Ironforge ram?", want: []string{mzRide, mzRep}, guide: 1, game: "the dwarf ram is bought from the Ironforge mount vendor", src: mzRacialSr, data: d, before: true},
		{q: "What reputation for the Orgrimmar wolf?", want: []string{mzRide, mzRep}, guide: 1, game: "the orc wolf is bought from the Orgrimmar mount vendor", src: mzRacialSr, data: d, before: true},
		{q: "Do I need Honored with Thunder Bluff for a kodo?", want: []string{mzRide, mzRep}, guide: 1, game: "the tauren kodo is bought from its riding trainer", src: mzRacialSr, data: d, before: true},
		{q: "Is the Undercity skeletal horse reputation locked?", want: []string{mzRide, mzRep}, guide: 1, game: "the undead horse is bought from its riding trainer", src: mzRacialSr, data: d, before: true},
		{q: "Do I need exalted to buy the Darnassus nightsaber?", want: []string{mzRide, mzRep}, guide: 1, game: "the night elf nightsaber is bought from its riding trainer", src: mzRacialSr, data: d},
		{q: "Which race gets the Skeletal Horse?", want: []string{mzRide}, guide: 1, game: "the Skeletal Horse is the Undead's mount", src: mzRacialSr, data: d},
		{q: "How much is a Swift Palomino?", want: []string{mzRide}, guide: 1, game: "the Swift Palomino is the Alliance human epic mount", src: mzRacialSr, data: d},
		{q: "Can Horde buy the Swift Frostsaber?", want: []string{mzRide}, guide: 1, game: "the Swift Frostsaber is the Alliance night elf epic mount", src: mzRacialSr, data: d},
		{q: "Which faction sells the Great Gray Kodo?", want: []string{mzRide}, guide: 1, game: "the Great Gray Kodo is the Horde tauren epic mount", src: mzRacialSr, data: d},
		{q: "Where do I buy a Mottled Red Raptor?", want: []string{mzRide}, guide: 1, game: "the Mottled Red Raptor is a troll mount", src: mzRacialSr, data: d},
		{q: "Which vendor sells the Black Battlestrider?", want: []string{mzRide}, guide: 1, game: "the Black Battlestrider is the Alliance gnome epic mount", src: mzRacialSr, data: d},
		{q: "How do I get a Frostsaber mount?", want: []string{mzRide}, guide: 1, game: "the night elf and the Winterspring frostsabers are different mounts", src: mzRacialSr, data: d},
		// a hunter's pet of the same kind is no mount
		{q: "What does a wolf eat?", not: []string{mzRide}, game: "a wolf's diet is a hunter pet question", src: mzQuietSrc},
		{q: "How do I tame a raptor?", not: []string{mzRide}, game: "taming is a hunter question", src: mzQuietSrc},
	})
}

func TestOfflineBenchmarkClassMountQuestsInOtherWords(t *testing.T) {
	d := "the dataset holds no class mount spell, quest chain or cost row"
	mzRun(t, "class-mount-quests", "Offline class mounts: the warlock's Felsteed and Dreadsteed and the paladin's Warhorse and Charger", []mxCase{
		{q: "How do I get my warlock Felsteed?", want: []string{mzRide, mzClass}, guide: 1, game: "the Felsteed is the warlock's level 40 class quest reward", src: mzClassSrc, data: d, before: true},
		{q: "How do I get the Dreadsteed?", want: []string{mzRide, mzClass}, guide: 1, game: "the Dreadsteed is the warlock's level 60 class quest reward", src: mzClassSrc, data: d, before: true},
		{q: "What does a warlock need to buy for Felsteed?", want: []string{mzRide, mzClass}, guide: 1, game: "the Felsteed is a quest reward, not bought, though its quest takes reagents and gold", src: mzClassSrc, data: d, before: true},
		{q: "Can a paladin buy a mount instead of the quest?", want: []string{mzRide, mzClass}, guide: 1, game: "a paladin may buy the racial mount from level 40 after the riding skill, the Warhorse is the class quest", src: mzClassSrc, data: d, before: true},
		{q: "Can a druid get a class mount?", want: []string{mzRide, mzClass}, guide: 1, game: "only the warlock and the paladin have a class mount", src: mzClassSrc, data: d, before: true},
		{q: "What level is the paladin Warhorse quest?", want: []string{mzRide, mzClass}, guide: 1, game: "the Warhorse is the paladin's level 40 class mount", src: mzClassSrc, data: d},
		{q: "Where does the paladin Charger quest start?", want: []string{mzRide, mzClass}, guide: 1, game: "the Charger is the paladin's level 60 class mount", src: mzClassSrc, data: d},
		{q: "Which classes get a class mount quest?", want: []string{mzRide, mzClass}, guide: 1, game: "the warlock and the paladin", src: mzClassSrc, data: d},
		{q: "How do I get Summon Felsteed?", want: []string{mzRide, mzClass}, guide: 1, game: "Summon Felsteed is learned from the level 40 warlock quest", src: mzClassSrc, data: d},
		// the class mount quest line is the warlock's own, a shaman's totem quests stay their own line
		{q: "What are the shaman totem quests?", want: []string{mzClass}, not: []string{mzRide}, guide: 1, game: "the shaman's totem quests are no mount", src: mzClassSrc},
	})
}

func TestOfflineBenchmarkRareMountSources(t *testing.T) {
	d := "the dataset holds no mount vendor, drop or drop chance"
	mzRun(t, "rare-mount-sources", "Offline rare and dungeon-dropped mounts: where they come from and what they cost", []mxCase{
		{q: "Which rare mount drops in Zul'Gurub?", want: []string{mzRide}, not: []string{mzUse}, guide: 1, game: "the Razzashi Raptor and the Zulian Tiger drop in Zul'Gurub", src: mzRareSrc, data: d, before: true},
		{q: "Is the mount in Stratholme guaranteed?", want: []string{mzRide}, not: []string{mzUse}, guide: 1, game: "Deathcharger's Reins is a rare drop of the Baron, not guaranteed", src: mzRareSrc, data: d, before: true},
		{q: "Which dungeon has a mount drop?", want: []string{mzRide}, not: []string{mzUse}, guide: 1, game: "Stratholme and Zul'Gurub have mount drops", src: mzRareSrc, data: d, before: true},
		{q: "What mount drops in Upper Blackrock Spire?", want: []string{mzRide}, not: []string{mzUse}, guide: 1, game: "the mount asked is a drop question, not where a mount works", src: mzRareSrc, data: d, before: true},
		{q: "How do I get a Swift Razzashi Raptor?", want: []string{mzRide}, guide: 1, game: "the Razzashi Raptor is a drop of a Zul'Gurub boss", src: mzRareSrc, data: d, before: true},
		{q: "Where does Deathcharger's Reins drop?", want: []string{mzRide}, guide: 1, game: "Deathcharger's Reins drops from the Baron in Stratholme", src: mzRareSrc, data: d, before: true},
		{q: "Where do I get the Swift Zulian Tiger?", want: []string{mzRide}, guide: 1, game: "the Zulian Tiger drops in Zul'Gurub", src: mzRareSrc, data: d, before: true},
		{q: "How do I get the Qiraji battle tank?", want: []string{mzRide}, guide: 1, game: "the Qiraji mounts come from the Ahn'Qiraj gate event and raid", src: mzRareSrc, data: d, before: true},
		{q: "How do I get the Whistle of the Ivory Raptor?", want: []string{mzRide}, guide: 1, game: "the whistle is a Zul'Gurub drop item", src: mzRareSrc, data: d, before: true},
		{q: "How do I get the Winterspring Frostsaber?", want: []string{mzRide}, guide: 1, game: "the Winterspring Frostsaber is sold for reputation", src: mzRareSrc, data: d, before: true},
		{q: "Does Baron Rivendare drop a mount?", want: []string{mzRide}, guide: 1, game: "the Baron drops Deathcharger's Reins", src: mzRareSrc, data: d},
		{q: "How do I get Stormpike Battle Charger?", want: []string{mzRide, mzRep}, guide: 1, game: "an Alterac Valley reputation reward", src: mzRareSrc, data: d},
		{q: "What do I need for the Frostwolf Howler?", want: []string{mzRide, mzRep}, guide: 1, game: "an Alterac Valley reputation reward", src: mzRareSrc, data: d},
		{q: "How fast is the Black War Tiger?", want: []string{mzRide}, guide: 1, game: "an epic mount's speed", src: mzRideSrc, data: "the dataset holds no mount speed"},
	})
}

func TestOfflineBenchmarkMountWhereItWorks(t *testing.T) {
	mzRun(t, "mount-where-it-works", "Offline mounts: where one works, against the questions that only name a place", []mxCase{
		{q: "Can I use my mount indoors?", want: []string{mzUse}, guide: 1, game: "a mount may not be used indoors", src: mzUseSrc, data: "the dataset holds no mount place rule"},
		{q: "Can I ride a mount in Blackrock Depths?", want: []string{mzUse}, guide: 1, game: "a mount may not be used in a dungeon", src: mzUseSrc, data: "the dataset holds no mount place rule"},
		{q: "Why can't I mount in Stratholme?", want: []string{mzUse}, guide: 1, game: "a mount may not be used in a dungeon", src: mzUseSrc, data: "the dataset holds no mount place rule"},
		{q: "Can I use a mount in Alterac Valley?", want: []string{mzUse}, guide: 1, game: "a mount may be used in a battleground", src: mzUseSrc, data: "the dataset holds no mount place rule"},
		{q: "Can I mount up in Orgrimmar?", want: []string{mzUse}, guide: 1, game: "a mount may be used in a capital city", src: mzUseSrc, data: "the dataset holds no mount place rule"},
		// the place named beside a price, a drop or a reputation is no question where a mount works
		{q: "How much is a mount in Stormwind?", not: []string{mzUse}, game: "a price, not a place rule", src: mzQuietSrc},
		{q: "What loot drops in Zul'Gurub besides the mount?", not: []string{mzUse}, game: "a drop, not a place rule", src: mzQuietSrc, before: true},
	})
}

// mzStoneDungeons are the dungeons and raids whose row the stone questions are asked against.
var mzStoneDungeons = []struct{ q, name string }{
	{"Does Ragefire Chasm have a meeting stone?", "Ragefire Chasm"}, {"Is there a summoning stone at Wailing Caverns?", "Wailing Caverns"},
	{"Where is the summoning stone for Scarlet Monastery?", "Scarlet Monastery"}, {"Is there a meeting stone outside Uldaman?", "Uldaman"},
	{"Does Maraudon have a summoning stone?", "Maraudon"}, {"Where is the Zul'Farrak meeting stone?", "Zul'Farrak"},
	{"Does Stratholme have a summoning stone?", "Stratholme"}, {"Does Molten Core have a summoning stone?", "Molten Core"},
	{"Is there a summoning stone at Zul'Gurub?", "Zul'Gurub"}, {"Does Scholomance have a meeting stone?", "Scholomance"},
}

func TestOfflineBenchmarkSummoningStoneDungeonRows(t *testing.T) {
	var out []benchRow
	for _, tc := range mzStoneDungeons {
		r := czInstance(t, tc.name)
		f := mzFacts(tc.q)
		zone := text(r["entrance_zone_name"])
		bad := ""
		switch {
		case !strings.Contains(f, mzStone) || !strings.Contains(f, "no summoning stone row"):
			bad = "no statement that the data holds no stone row"
		case !strings.Contains(f, "its entrance is in "+zone+" (level "+fmt.Sprint(num(r["min_level"]))+"-"+fmt.Sprint(num(r["max_level"]))+","):
			bad = "the entrance zone or the level range is not the dataset's row"
		case !ask.GuideLookup(tc.q):
			bad = "guide lookup is off, want on"
		}
		out = append(out, prRow(tc.q, ptxAround(f, tc.name), fmt.Sprintf("%s: entrance in %s, level %d-%d (the client's map row); no stone row; a guide page may be read", tc.name, zone, num(r["min_level"]), num(r["max_level"])), mzStoneSrc, false, bad))
	}
	finish(t, "summoning-stone-dungeon-rows", "Offline summoning stones: a dungeon asked about gets its own row", out)
}

func TestOfflineBenchmarkSummoningStoneRules(t *testing.T) {
	d := "the dataset holds no stone row, rule, level or list of dungeons that have one"
	mzRun(t, "summoning-stone-rules", "Offline summoning and meeting stones: what the data cannot say, the warlock's own summon and the quiet questions", []mxCase{
		{q: "Which dungeons have a meeting stone?", want: []string{mzStone, "no list of which dungeons or raids have one", "No dungeon is named, so name none"}, guide: 1, game: "most dungeons and some raids have a stone at the entrance", src: mzStoneSrc, data: d},
		{q: "Do meeting stones exist in classic?", want: []string{mzStone}, guide: 1, game: "meeting stones are in the base game", src: mzStoneSrc, data: d},
		{q: "How does a meeting stone work?", want: []string{mzStone}, guide: 1, game: "players at the stone click it to summon the rest of the group", src: mzStoneSrc, data: d},
		{q: "How many players must be at the meeting stone to summon?", want: []string{mzStone}, guide: 1, game: "a number of players click the stone", src: mzStoneSrc, data: d},
		{q: "Can the summoning stone bring a dead player?", want: []string{mzStone}, guide: 1, game: "the summoned player arrives at the stone", src: mzStoneSrc, data: d},
		{q: "At what level can I use a summoning stone?", want: []string{mzStone}, guide: 1, game: "any character who can enter the dungeon", src: mzStoneSrc, data: d},
		{q: "Can I use a meeting stone to find a group?", want: []string{mzStone}, guide: 1, game: "the stone summons a group, it does not form one", src: mzStoneSrc, data: d},
		{q: "How do I summon my party to Blackrock Depths?", want: []string{mzStone, "Searing Gorge", "Ritual of Summoning", "learnable at level 20"}, guide: 1, game: "the warlock's Ritual of Summoning is learned at level 20; the stone is at the dungeon", src: mzStoneSrc},
		{q: "Does a warlock summon replace the meeting stone?", want: []string{mzStone, "Ritual of Summoning", "no stone"}, guide: 1, game: "the warlock's spell is the warlock's own", src: mzStoneSrc},
		// the dungeon's own level and size questions are not stone questions
		{q: "What level should I be for Wailing Caverns?", not: []string{mzStone}, game: "a level range, not a stone", src: mzQuietSrc},
		{q: "How do I get to the Deadmines entrance?", not: []string{mzStone}, game: "a route, not a stone", src: mzQuietSrc},
	})
}
