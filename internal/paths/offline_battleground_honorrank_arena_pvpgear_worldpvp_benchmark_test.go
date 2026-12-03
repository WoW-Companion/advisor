package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline PvP-reward benchmark: what the advisor puts before the model when a player asks about a battleground's level and queue, the honor rank a PvP piece needs, who sells PvP gear, what a battleground mark
// turns in for, which faction may wear a rank piece or set, the arena, and the rewards of a world PvP zone, beside the dataset's rows and the Forever guides, with no network. The dataset holds the battleground maps
// by name (ui_maps), a rank piece's required level, class mask and binding (items), a rank set's member items (item_sets) and a vendor's price in copper (vendor_sources); it holds no battleground level, bracket or
// team size, no honor point, rank, rank requirement or honor price, no PvP vendor, no mark turn-in or reward, no arena and no world PvP objective or reward. So a question the rows cannot answer must carry the line
// that says so and let a guide page be read, and a question the rows can answer (a piece's level and class, a set's pieces, which faction's rank gear a piece is) must carry the row's value. A difference the
// dataset's own gap causes is marked "(data)". A row marked "before" gave the model a wrong line, no line or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	pgBGSrc    = "dataset ui_maps (names Warsong Gulch, Arathi Basin and Alterac Valley; no level, bracket, team size, queue or battlemaster row), instances (dungeons and raids only); game: Warsong Gulch from level 10 (10 a side), Arathi Basin from 20 (15 a side), Alterac Valley from 51 (40 a side), brackets of ten levels (Warcraft Wiki, Battleground; Forever battleground guides)"
	pgRankSrc  = "dataset items (name, required_level, allowable_class_mask, binding; no honor cost, rank or faction column); game: Alliance ranks Private to Grand Marshal, Horde ranks Scout to High Warlord, a rank piece is bought with honor at the rank it is named for (Warcraft Wiki, PvP ranks; Forever PvP gear guides)"
	pgVendSrc  = "dataset vendor_sources (npc, item, price in copper; no honor price and no PvP quartermaster row), npcs (no PvP vendor flag); game: each faction's quartermasters in its capital and its battleground bases sell rank gear for honor (Forever PvP gear guides)"
	pgMarkSrc  = "dataset items (Marks of Honor of the three battlegrounds: item level, class mask, binding; no turn-in, reward or vendor row); game: a mark is turned in at the battleground's reputation vendors and quest givers (Forever battleground guides)"
	pgSetSrc   = "dataset item_sets (set id, name, member item; no bonus, rank or faction column), items (slot, class mask, level); game: each faction has its own rank sets, the Horde's by Champion's, the Alliance's by Lieutenant Commander's at rank 10 (Warcraft Wiki, PvP ranks)"
	pgFacSrc   = "dataset items (no faction or race column: the rank title in the item name is the only signal), standing facts; game: PvP rank gear and the battleground mounts, tabards and insignia are one faction's (Forever PvP gear guides)"
	pgArenaSrc = "dataset ui_maps and instances (no arena map or row), items (no arena rating or point column); game: arena teams, ratings, points and season gear are in the arena guides (Warcraft Wiki, Arena)"
	pgWorldSrc = "dataset ui_maps (zone names only), npcs and quests of the zone; no world PvP objective, buff or reward row; game: the towers of the Eastern Plaguelands, Silithus's Silithyst, the Hellfire, Zangarmarsh and Terokkar towers and Halaa (Forever world PvP guides)"
	pgQuietSrc = "no PvP question: a zone, a quest or an item that shares a word with one"

	pgBG    = "Battlegrounds: the game data holds no battleground row"
	pgHonor = "Honor and PvP ranks: the game data holds no honor points, rank, rank requirement or title"
	pgWorld = "World PvP objectives:"
	pgArena = "Arenas:"
	pgRep   = "Reputation:"
	pgRankA = "Alliance-only gear: only Alliance players can buy it"
	pgRankH = "Horde-only gear: only Horde players can buy it"
)

// pgFacts is every facts line the advisor adds for a question of these kinds, in the order the ask path adds them, for a level 60 character of the side and class.
func pgFacts(q, side, class string) string {
	ds := gsStore()
	level := 60
	c := character.Character{Name: "Benchtest", Faction: side, Class: class, Level: &level}
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.StandingFacts(c, q), ask.ItemTooltipFacts(ds, q), ask.ItemFitFacts(ds, q), ask.SetFacts(ds, q), ask.ItemSlotFacts(ds, q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// pgCase is one question with the character that puts it: side "" is the Alliance, class "" a warrior.
type pgCase struct {
	q, side, class string
	want, not      []string
	guide          int // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src      string
	data           string // set when the dataset's own gap leaves the game's value unanswered: the row is a data finding
	before         bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

func pgRun(t *testing.T, area, title string, cases []pgCase) {
	t.Helper()
	mx := make([]mxCase, len(cases))
	who := map[string][2]string{}
	for i, tc := range cases {
		if tc.side == "" {
			tc.side = "Alliance"
		}
		if tc.class == "" {
			tc.class = "WARRIOR"
		}
		mx[i] = mxCase{q: tc.q, want: tc.want, not: tc.not, guide: tc.guide, game: tc.game, src: tc.src, data: tc.data, before: tc.before}
		who[tc.q] = [2]string{tc.side, tc.class}
	}
	mxRunWith(t, func(q string) string { return pgFacts(q, who[q][0], who[q][1]) }, area, title, mx)
}

func TestOfflineBenchmarkBattlegroundBracketQueueAnswers(t *testing.T) {
	d := "the dataset holds no battleground entry level, bracket, team size, queue or battlemaster row"
	pgRun(t, "pvp-battleground-bracket-queue", "Offline battlegrounds: level, bracket, team size, queue and battlemaster", []pgCase{
		{q: "What level do I need to enter Warsong Gulch?", want: []string{pgBG}, guide: 1, game: "Warsong Gulch opens at level 10", src: pgBGSrc, data: d, before: true},
		{q: "Which Arathi Basin bracket is a level 38 in?", want: []string{pgBG}, guide: 1, game: "the 30 to 39 bracket", src: pgBGSrc, data: d, before: true},
		{q: "Where do I sign up for Alterac Valley?", want: []string{pgBG}, guide: 1, game: "a battlemaster in a capital or in the zone near the entrance", src: pgBGSrc, data: d, before: true},
		{q: "How many players are on each side in Warsong Gulch?", want: []string{pgBG}, guide: 1, game: "ten a side", src: pgBGSrc, data: d, before: true},
		{q: "Can I queue for a battleground while in a group?", want: []string{pgBG}, guide: 1, game: "a group may queue together", src: pgBGSrc, data: d, before: true},
		{q: "How do I leave a battleground without a deserter penalty?", want: []string{pgBG}, guide: 1, game: "the leave rules and the deserter debuff", src: pgBGSrc, data: d, before: true},
		{q: "What are the objectives of Arathi Basin?", want: []string{pgBG}, guide: 1, game: "hold the resource nodes to reach the point total", src: pgBGSrc, data: d, before: true},
		{q: "Where is the Warsong Gulch battlemaster?", want: []string{pgBG}, not: []string{"Not in the data"}, guide: 1, game: "a battlemaster in each capital", src: pgBGSrc, data: d},
		{q: "Which battleground is best for a level 25 character?", want: []string{pgBG}, guide: 1, game: "Warsong Gulch from level 10 and Arathi Basin from level 20", src: pgBGSrc, data: d, before: true},
		{q: "How long is the queue for Arathi Basin?", want: []string{pgBG}, guide: 1, game: "no fixed queue time", src: pgBGSrc, data: d, before: true},
		{q: "Do I need attunement to enter Alterac Valley?", want: []string{pgBG, "Dungeon keys and attunements:"}, guide: 1, game: "no attunement, from level 51", src: pgBGSrc, data: d},
		{q: "What level is Alterac Mountains?", not: []string{pgBG, pgHonor}, game: "a zone of the open world, no battleground", src: pgQuietSrc},
	})
}

func TestOfflineBenchmarkHonorRankGearAnswers(t *testing.T) {
	d := "the dataset holds no honor cost, rank or rank requirement of a piece"
	pgRun(t, "pvp-honor-rank-gear", "Offline honor rank gear: the rank a piece needs, its level and class, and which faction wears it", []pgCase{
		{q: "What rank do I need for the Knight-Captain's Chain Girdle?", want: []string{pgHonor}, guide: 1, game: "the rank named in the piece's title, a Knight-Captain", src: pgRankSrc, data: d, before: true},
		{q: "At what rank can I buy the Grand Marshal's Longsword?", want: []string{pgHonor}, guide: 1, game: "rank 14", src: pgRankSrc, data: d, before: true},
		{q: "Which PvP rank gives the epic PvP set?", want: []string{pgHonor}, guide: 1, game: "rank 10 for the first epic set", src: pgRankSrc, data: d, before: true},
		{q: "What honor rank is needed for the Champion's Plate Gauntlets?", want: []string{pgHonor}, guide: 1, game: "Champion, rank 10", src: pgRankSrc, data: d, before: true},
		{q: "Can I buy PvP gear with honor at level 55?", want: []string{pgHonor}, guide: 1, game: "a piece needs its rank and a level of its own", src: pgRankSrc, data: d, before: true},
		{q: "What level do I need for [Knight-Captain's Chain Girdle]?", want: []string{pgHonor, "requires level 55;", "only hunters can use it"}, game: "a level 55 chain belt for hunters", src: pgRankSrc},
		{q: "What level does [Blood Guard's Mail Grips] need?", side: "Horde", class: "SHAMAN", want: []string{"requires level 58;", "only shamans can use it"}, game: "a level 58 mail glove for shamans", src: pgRankSrc},
		{q: "Can a Horde warrior wear [Knight-Captain's Chain Girdle]?", side: "Horde", want: []string{pgHonor, pgRankA}, game: "a Knight-Captain's piece is the Alliance's", src: pgFacSrc, before: true},
		{q: "Can an Alliance shaman use [Blood Guard's Mail Grips]?", class: "SHAMAN", want: []string{pgRankH, "only shamans can use it"}, game: "a Blood Guard's piece is the Horde's, for shamans", src: pgFacSrc, before: true},
		{q: "Can an Alliance player buy a Horde PvP set?", want: []string{pgHonor}, guide: 1, game: "no: rank gear is one faction's", src: pgFacSrc, data: "the dataset has no faction column for a piece or a set", before: true},
		{q: "Which PvP gear can a level 60 priest buy?", class: "PRIEST", want: []string{pgHonor}, guide: 1, game: "the cloth rank pieces of the priest's faction", src: pgRankSrc, data: d, before: true},
		{q: "Which faction can buy [Sergeant Major's Plate Wristguards]?", want: []string{pgHonor, pgRankA}, guide: 1, game: "an Alliance rank piece", src: pgFacSrc, before: true},
	})
}

func TestOfflineBenchmarkPvPSetAnswers(t *testing.T) {
	pgRun(t, "pvp-rank-sets", "Offline PvP sets: the pieces and class of a rank set, and the faction it belongs to", []pgCase{
		{q: "Which pieces are in the Lieutenant Commander's Aegis set?", want: []string{"Lieutenant Commander's Aegis (set 401): 6 pieces in the dataset", "only paladins", pgRankA}, game: "six paladin plate pieces of the Alliance", src: pgSetSrc, before: true},
		{q: "Which pieces are in the Champion's Battlegear set?", side: "Horde", want: []string{"Champion's Battlegear (set 281): 6 pieces in the dataset", "only warriors", pgRankH}, game: "six warrior plate pieces of the Horde", src: pgSetSrc, before: true},
		{q: "Which class wears the Champion's Regalia set?", side: "Horde", class: "MAGE", want: []string{"Champion's Regalia (set 341)", "only mages", pgRankH}, game: "the mage set of the Horde", src: pgSetSrc, before: true},
		{q: "Can an Alliance hunter wear the Champion's Pursuit set?", class: "HUNTER", want: []string{"Champion's Pursuit (set 361)", "only hunters", pgRankH}, game: "the Horde's hunter set, so not an Alliance hunter", src: pgSetSrc, before: true},
		{q: "What are the pieces of the Lieutenant Commander's Pursuit set?", class: "HUNTER", want: []string{"Lieutenant Commander's Pursuit (set 362): 6 pieces", pgRankA}, game: "six hunter mail pieces of the Alliance", src: pgSetSrc, before: true},
		{q: "What does the Champion's Earthshaker set bonus give?", side: "Horde", class: "SHAMAN", want: []string{"Champion's Earthshaker (set 301)", pgRankH}, guide: 1, game: "the bonus is on a guide's set page", src: pgSetSrc, data: "the dataset holds no set bonus", before: true},
	})
}

func TestOfflineBenchmarkPvPVendorAnswers(t *testing.T) {
	d := "the dataset holds no PvP quartermaster, honor price or rank vendor row"
	pgRun(t, "pvp-vendors", "Offline PvP vendors: who sells rank gear and weapons", []pgCase{
		{q: "Where is the Horde PvP quartermaster?", side: "Horde", want: []string{pgHonor}, not: []string{"Not in the data"}, guide: 1, game: "the rank quartermasters stand in the capital and the battleground bases", src: pgVendSrc, data: d, before: true},
		{q: "Who sells the Knight-Lieutenant's gear?", want: []string{pgHonor}, guide: 1, game: "the Alliance quartermaster", src: pgVendSrc, data: d},
		{q: "Where do I buy the Field Marshal's Plate Breastplate?", want: []string{pgHonor}, guide: 1, game: "the Alliance quartermaster, for honor", src: pgVendSrc, data: d},
		{q: "What does the Alliance PvP weapon vendor sell?", want: []string{pgHonor}, guide: 1, game: "the rank weapons", src: pgVendSrc, data: d, before: true},
		{q: "Where do I buy [Knight-Captain's Chain Girdle]?", want: []string{pgHonor, "the data lists no vendor that sells it", pgRankA}, guide: 1, game: "the Alliance quartermaster, for honor", src: pgVendSrc, data: d, before: true},
		{q: "How much honor does [Blood Guard's Mail Grips] cost?", side: "Horde", class: "SHAMAN", want: []string{pgHonor, pgRankH}, guide: 1, game: "an honor price at the quartermaster", src: pgVendSrc, data: "the dataset holds the copper price and no honor price", before: true},
		{q: "Which vendor sells rare PvP weapons at rank 3?", want: []string{pgHonor}, guide: 1, game: "the rank vendors' weapons", src: pgVendSrc, data: d},
	})
}

func TestOfflineBenchmarkBattlegroundMarkAnswers(t *testing.T) {
	d := "the dataset holds no mark turn-in, no reward and no mark vendor"
	pgRun(t, "pvp-battleground-marks", "Offline battleground marks: what a mark turns in for and what a win gives", []pgCase{
		{q: "How many Warsong Gulch Marks of Honor do I need for the reward?", want: []string{pgBG, pgHonor}, guide: 1, game: "a stack turned in for a reward", src: pgMarkSrc, data: d, before: true},
		{q: "Where do I turn in Arathi Basin marks of honor?", want: []string{pgBG, pgHonor}, guide: 1, game: "the battleground's reputation vendor", src: pgMarkSrc, data: d},
		{q: "What do Alterac Valley marks buy?", want: []string{pgBG}, guide: 1, game: "reputation and rewards from the faction's officers", src: pgMarkSrc, data: d, before: true},
		{q: "What is the [Warsong Gulch Mark of Honor] used for?", want: []string{pgBG, pgHonor}, guide: 1, game: "a turn-in for the battleground's rewards", src: pgMarkSrc, data: d, before: true},
		{q: "Can I trade the [Arathi Basin Mark of Honor] to another player?", want: []string{"Arathi Basin Mark of Honor: item level 1", "cannot be traded, mailed or put on the Auction House"}, game: "a mark binds when picked up", src: pgMarkSrc},
		{q: "What level do I need to use the [Alterac Valley Mark of Honor]?", want: []string{"no required level listed in the data"}, game: "a mark has no level requirement", src: pgMarkSrc},
		{q: "What do I get for winning Warsong Gulch?", want: []string{pgBG}, guide: 1, game: "honor and a mark for the win", src: pgMarkSrc, data: d, before: true},
		{q: "How much honor does a battleground win give?", want: []string{pgHonor}, guide: 1, game: "honor from kills, objectives and the win", src: pgMarkSrc, data: "the dataset holds no honor value of a kill, an objective or a win", before: true},
	})
}

func TestOfflineBenchmarkFactionPvPRewardAnswers(t *testing.T) {
	d := "the dataset holds no faction, reputation or reward row of a battleground"
	pgRun(t, "pvp-faction-rewards", "Offline faction PvP rewards: mounts, tabards and the insignia of each faction", []pgCase{
		{q: "How do I get the Stormpike Battle Charger?", want: []string{pgRep}, guide: 1, game: "Exalted with the Stormpike Guard, for the Alliance", src: pgFacSrc, data: d},
		{q: "What is the Horde mount from Alterac Valley?", side: "Horde", want: []string{"Riding and mounts:"}, guide: 1, game: "the Horn of the Frostwolf Howler, Exalted with the Frostwolf Clan", src: pgFacSrc, data: d},
		{q: "Which battle tabard do I get from Arathi Basin?", want: []string{pgRep}, guide: 1, game: "the League of Arathor tabard for the Alliance, the Defilers' for the Horde", src: pgFacSrc, data: d},
		{q: "Do the Horde and the Alliance get the same PvP trinket?", want: []string{pgHonor}, guide: 1, game: "the Insignia of the Alliance and of the Horde", src: pgFacSrc, data: d, before: true},
		{q: "Where do I get the Insignia of the Alliance?", want: []string{pgHonor}, guide: 1, game: "a rank vendor of the Alliance", src: pgFacSrc, data: d},
		{q: "What does the PvP trinket do?", want: []string{pgHonor}, guide: 1, game: "it frees the wearer from stuns, fears and other control effects", src: pgFacSrc, data: "the dataset holds no trinket effect"},
	})
}

func TestOfflineBenchmarkArenaAnswers(t *testing.T) {
	d := "the dataset holds no arena map, rating, point, season or arena gear"
	pgRun(t, "pvp-arena", "Offline arena: points, ratings, seasons and arena gear", []pgCase{
		{q: "How do I get arena points?", want: []string{pgArena}, guide: 1, game: "points come from rated arena matches", src: pgArenaSrc, data: d, before: true},
		{q: "What are the arena season rewards?", want: []string{pgArena}, guide: 1, game: "a season's gear and titles", src: pgArenaSrc, data: d, before: true},
		{q: "Which PvP gear needs an arena rating?", want: []string{pgArena}, guide: 1, game: "the arena season sets", src: pgArenaSrc, data: d, before: true},
		{q: "Is there an arena in classic?", want: []string{pgArena}, guide: 1, game: "a guide says which game version has arenas", src: pgArenaSrc, data: d, before: true},
		{q: "What rating do I need for the gladiator title in 2v2?", want: []string{pgArena}, guide: 1, game: "a rating and a season", src: pgArenaSrc, data: d, before: true},
		{q: "How do I queue for a 3v3 arena team?", want: []string{pgArena}, guide: 1, game: "a team of three signs up at the arena master", src: pgArenaSrc, data: d, before: true},
		{q: "How do I fight in the Gurubashi Arena?", not: []string{pgArena}, game: "an open-world event in Stranglethorn Vale, no PvP arena", src: pgQuietSrc},
		{q: "Where is the arena in Blackrock Spire?", not: []string{pgArena}, game: "a dungeon fight, no PvP arena", src: pgQuietSrc},
	})
}

func TestOfflineBenchmarkWorldPvPRewardAnswers(t *testing.T) {
	d := "the dataset holds no world PvP objective, buff or reward"
	pgRun(t, "pvp-world-rewards", "Offline world PvP rewards: towers, Silithyst, Halaa and the zone fights", []pgCase{
		{q: "What do I get for holding the Silithus towers?", want: []string{pgWorld}, guide: 1, game: "a zone buff while the side holds them", src: pgWorldSrc, data: d},
		{q: "What do the Eastern Plaguelands towers give?", want: []string{pgWorld}, guide: 1, game: "a buff and a reward for the side holding them", src: pgWorldSrc, data: d},
		{q: "How do I get the Silithyst reward?", want: []string{pgWorld}, guide: 1, game: "Silithyst is turned in for the side's reputation and a buff", src: pgWorldSrc, data: d},
		{q: "What are the Hellfire Peninsula towers for?", want: []string{pgWorld}, guide: 1, game: "the side that holds them gets a buff", src: pgWorldSrc, data: d},
		{q: "What do I get from the Hellfire Fortifications?", want: []string{pgWorld}, guide: 1, game: "the Hellfire Peninsula towers' buff and rewards", src: pgWorldSrc, data: d, before: true},
		{q: "What does holding Halaa give?", want: []string{pgWorld}, guide: 1, game: "the town's vendors and the side's buff", src: pgWorldSrc, data: d},
		{q: "Which world PvP zones give a reward?", want: []string{pgWorld}, guide: 1, game: "the zones with a PvP objective", src: pgWorldSrc, data: d},
		{q: "What do I get from the Twin Spire Ruins?", want: []string{pgWorld}, guide: 1, game: "a Zangarmarsh PvP objective", src: pgWorldSrc, data: d, before: true},
		{q: "How do I get to Silithus?", not: []string{pgWorld}, game: "a travel question, no PvP objective", src: pgQuietSrc},
	})
}
