package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/rewards"
)

// The offline reputation, currency and quest-reward benchmark: what the advisor answers about the standing a faction needs, the points to the next
// standing, the cost of a rank, a token or a gold limit and the reward of a quest, for both factions and levels 1 to 60, beside the dataset and the
// game's public rules, with no network. The dataset holds no faction, standing, currency or quest-reward table (only a rank's training price in
// profession_tiers, the title, level, side and zone of a quest in quests_observed and the vendor prices), so a question it cannot answer must carry
// the facts line that says so, and one it can answer must carry the dataset's own value. The captured quest rewards are the player's own game
// (the addon's questRewards), composed here for the cases. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark
// runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rcThreshSrc = "game reputation thresholds (Warcraft Wiki, Reputation: Hated -42000, Hostile -6000, Unfriendly -3000, Neutral 0, Friendly 3000, Honored 9000, Revered 21000, Exalted 42000 of 43000)"
	rcNoRepSrc  = "the dataset has no faction, standing, reputation-reward or faction-vendor table (docs/schema.md)"
	rcNoCurSrc  = "the dataset has no currency, token or mark table; an item row holds a gold price only (items.buy_price, vendor_sources.price_copper)"
	rcTierSrc   = "dataset profession_tiers (tier, skill_required, min_level, cost_copper, faction)"
	rcNoQRSrc   = "the dataset has no quest reward table: quests_observed holds title, level, faction and category; loot_sources holds no quest reward row"
	rcCapSrc    = "the player's capture (WoWCompanionDB.questRewards: items, money in copper, xp, reputation), composed here"
)

// rcFacts is the facts the advisor puts before the model for a question: the reputation, limit, guide-gap and quest-reward sections.
func rcFacts(c character.Character, q string) string {
	ds := isStore()
	var parts []string
	for _, f := range []string{ask.StandingFacts(c, q), ask.LimitFacts(q), ask.NamedQuestFacts(ds, q), ask.GuideGapFacts(q), ask.QuestRewardFacts(c, ds, nil, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

// rcSays are the facts lines that tell the model the data holds nothing for a question: one of the heads must open a line.
func rcSays(facts string, heads []string) (string, bool) {
	for _, ln := range strings.Split(facts, "\n") {
		for _, h := range heads {
			if strings.HasPrefix(ln, h) {
				return h + " the data has none, say so", true
			}
		}
	}
	return "no line saying the data holds nothing: the answer may state a figure from memory", false
}

type rcCase struct {
	side  string
	level int
	q     string
	heads []string
}

func rcRun(t *testing.T, area, title, src string, cases []rcCase) {
	var out []benchRow
	for _, tc := range cases {
		got, ok := rcSays(rcFacts(isChar(tc.side, tc.level), tc.q), tc.heads)
		out = append(out, benchRow{fmt.Sprintf("%s L%d: %s", tc.side, tc.level, tc.q), got, "the data holds none: the facts say so and name no value (" + strings.TrimSuffix(tc.heads[0], ":") + ")", src,
			resultIf(ok, "the question gets no line saying the data holds nothing")})
	}
	finish(t, area, title, out)
}

const (
	rcRep     = "Reputation:"
	rcCur     = "Tokens and currencies:"
	rcGold    = "Gold and fees:"
	rcQuest   = "Quest rewards:"
	rcQLine   = "Quest-line rewards and faction choices:"
	rcBG      = "Battlegrounds:"
	rcHoliday = "Holiday and world events:"
	rcHonor   = "Honor and PvP ranks:"
	rcRiding  = "Riding and mounts:"
)

// ---- reputation: standing and points to the next ----

func TestOfflineBenchmarkRepCurrencyStanding(t *testing.T) {
	cases := []struct {
		label, faction, side string
		standing, val        int
		want                 string
	}{
		{"Hated at the floor, -42000", "Defias Brotherhood", "Alliance", 1, -42000, "Defias Brotherhood: Hated (0 of 36000 points in the standing; 36000 more to Hostile)"},
		{"Hostile at -6000", "Stormwind", "Alliance", 2, -6000, "Stormwind: Hostile (0 of 3000 points in the standing; 3000 more to Unfriendly)"},
		{"Neutral one point short of Friendly, 2999", "Orgrimmar", "Horde", 4, 2999, "Orgrimmar: Neutral (2999 of 3000 points in the standing; 1 more to Friendly)"},
		{"Friendly at exactly 3000", "Thunder Bluff", "Horde", 5, 3000, "Thunder Bluff: Friendly (0 of 6000 points in the standing; 6000 more to Honored)"},
		{"Honored at 8999 is still Friendly's last point", "Undercity", "Horde", 5, 8999, "Undercity: Friendly (5999 of 6000 points in the standing; 1 more to Honored)"},
		{"Revered at exactly 21000", "Darnassus", "Alliance", 7, 21000, "Darnassus: Revered (0 of 21000 points in the standing; 21000 more to Exalted)"},
		{"Exalted at 42000", "Darkspear Trolls", "Horde", 8, 42000, "Darkspear Trolls: Exalted (0 of 1000 points: nothing further to earn)"},
		{"Exalted at 42999", "Ironforge", "Alliance", 8, 42999, "Ironforge: Exalted (999 of 1000 points: nothing further to earn)"},
	}
	var out []benchRow
	for _, tc := range cases {
		c := repRow(tc.faction, tc.standing, tc.val, nil, nil)
		c.Faction = tc.side
		got := c.Reputations[0].Progress()
		out = append(out, benchRow{tc.side + ": " + tc.label + ": standing and points to the next", got, tc.want, rcThreshSrc, resultIf(got == tc.want, "the standing or the points to the next")})
	}
	finish(t, "advice-rep-standing-progress", "Offline reputation: the standing and the points to the next", out)
}

// ---- reputation: what a standing unlocks ----

func TestOfflineBenchmarkRepCurrencyUnlockHorde(t *testing.T) {
	rcRun(t, "advice-rep-unlock-horde", "Offline reputation unlocks, Horde: what a standing opens", rcNoRepSrc, []rcCase{
		{"Horde", 25, "What standing do I need with Orgrimmar to get a discount at the vendors?", []string{rcRep}},
		{"Horde", 40, "How do I unlock the Timbermaw Hold quartermaster?", []string{rcRep}},
		{"Horde", 60, "Can I buy the Thorium Brotherhood plans yet?", []string{rcRep}},
		{"Horde", 35, "What does Honored with the Darkspear Trolls unlock?", []string{rcRep}},
		{"Horde", 60, "At what reputation does the Cenarion Circle sell its insignia?", []string{rcRep}},
		{"Horde", 45, "How many points of reputation do I need to reach Exalted with Thunder Bluff?", []string{rcRep}},
		{"Horde", 50, "Which reputation vendor sells the best leatherworking pattern for level 50?", []string{rcRep}},
		{"Horde", 30, "What is the reputation requirement to buy the Warsong Gulch tabard?", []string{rcRep}},
	})
}

func TestOfflineBenchmarkRepCurrencyUnlockAlliance(t *testing.T) {
	rcRun(t, "advice-rep-unlock-alliance", "Offline reputation unlocks, Alliance: what a standing opens", rcNoRepSrc, []rcCase{
		{"Alliance", 20, "What do I need to do to be liked by the Cenarion Circle?", []string{rcRep}},
		{"Alliance", 38, "Which faction do I need to be friendly with to buy the Argent Dawn commission?", []string{rcRep}},
		{"Alliance", 15, "How do I get Stormwind guards to like me again?", []string{rcRep}},
		{"Alliance", 55, "What is the max level of renown with the Darnassus faction?", []string{rcRep}},
		{"Alliance", 60, "How do I get the Timbermaw Hold quartermaster to sell me the Furbolg pattern?", []string{rcRep}},
		{"Alliance", 28, "What reputation do I need for the Gnomeregan Exiles discount?", []string{rcRep}},
		{"Alliance", 60, "How much faction reputation do I earn per Alterac Valley win?", []string{rcRep}},
		{"Alliance", 33, "Does the Ironforge faction sell anything good at Honored?", []string{rcRep}},
	})
}

// ---- currency: costs the dataset holds ----

// rcTierLine is the "Train now" line of the plan for a character who has reached the cap of the rank below the tier.
func rcTierLine(prof, side string, level, skill, cap int) string {
	c := isChar(side, level)
	c.Professions = []character.Skill{{Name: prof, Rank: &skill, Max: &cap}}
	for _, ln := range strings.Split(professions.RenderPath(professions.ComputePathWith(c, isStore(), nil, prof, 0, 1)), "\n") {
		if strings.HasPrefix(ln, "Train now:") {
			return ln
		}
	}
	return ""
}

func TestOfflineBenchmarkRepCurrencyRankCosts(t *testing.T) {
	cases := []struct {
		prof, side, tier  string
		level, skill, cap int
		cost              string // "" when the dataset's cost_copper is null
	}{
		{"Alchemy", "Alliance", "Expert", 22, 150, 150, "50s"},
		{"Blacksmithing", "Horde", "Expert", 24, 150, 150, "50s"},
		{"Enchanting", "Horde", "Artisan", 38, 225, 225, "5g"},
		{"Leatherworking", "Alliance", "Expert", 21, 150, 150, "50s"},
		{"Tailoring", "Horde", "Expert", 30, 150, 150, "50s"},
		{"Engineering", "Alliance", "Expert", 20, 150, 150, "50s"},
		{"Alchemy", "Horde", "Journeyman", 12, 75, 75, ""},
		{"Tailoring", "Horde", "Artisan", 40, 225, 225, ""},
		{"Blacksmithing", "Alliance", "Artisan", 36, 225, 225, ""},
	}
	var out []benchRow
	for _, tc := range cases {
		line := rcTierLine(tc.prof, tc.side, tc.level, tc.skill, tc.cap)
		want := "Training costs " + tc.cost + "."
		if tc.cost == "" {
			want = "The game data lists no training price for it."
		}
		ok := strings.Contains(line, "Train now: "+tc.prof+" "+tc.tier) && strings.Contains(line, want)
		out = append(out, benchRow{fmt.Sprintf("%s L%d: what %s %s costs to train", tc.side, tc.level, tc.tier, tc.prof), line, strings.TrimSuffix(want, "."), rcTierSrc,
			resultIf(ok, "the rank or its price, or a price where the dataset has none")})
	}
	finish(t, "advice-currency-rank-costs", "Offline currency costs: the training price of a rank", out)
}

// ---- currency: costs, caps and tokens the dataset does not hold ----

func TestOfflineBenchmarkRepCurrencyGoldCaps(t *testing.T) {
	rcRun(t, "advice-currency-gold-caps", "Offline currency caps: the gold limit, fees and training costs", rcNoCurSrc, []rcCase{
		{"Alliance", 60, "What is the gold cap?", []string{rcGold}},
		{"Horde", 60, "Is there a limit on how much money my character can hold?", []string{rcGold}},
		{"Alliance", 60, "What is the copper cap on a character?", []string{rcGold}},
		{"Horde", 40, "How much does it cost to repair my gear?", []string{rcGold}},
		{"Alliance", 30, "How much does it cost to respec my talents?", []string{rcGold}},
		{"Horde", 40, "How much gold do I need for riding training at level 40?", []string{rcRiding, "Gold targets:"}},
		{"Alliance", 60, "How much does my epic mount cost?", []string{rcRiding}},
		{"Horde", 20, "How much does a bank slot cost?", []string{"Bag and bank size:"}},
	})
}

func TestOfflineBenchmarkRepCurrencyTokens(t *testing.T) {
	rcRun(t, "advice-currency-tokens", "Offline currency tokens: marks, coins and cards", rcNoCurSrc, []rcCase{
		{"Alliance", 60, "How many Scourgestones do I need for an Argent Dawn Valor token?", []string{rcCur}},
		{"Horde", 60, "How many Coins of Zul'Gurub for the Hakkari bijou reward?", []string{rcCur}},
		{"Alliance", 60, "How many Zandalarian Honor Tokens can I hold at once?", []string{rcCur}},
		{"Horde", 40, "How many Warsong Gulch marks for the next reward?", []string{rcBG, rcCur}},
		{"Alliance", 50, "How many Arathi Basin marks do I need for the set?", []string{rcBG, rcCur}},
		{"Horde", 60, "How many Darkmoon Faire cards make a deck?", []string{rcHoliday, rcCur}},
		{"Alliance", 60, "How many honor points does a rank 5 PvP set cost?", []string{rcHonor}},
		{"Horde", 60, "How many Righteous Orbs does the Argent Dawn vendor want?", []string{rcCur}},
	})
}

// ---- quest rewards the dataset does not hold ----

func TestOfflineBenchmarkRepCurrencyQuestRewardsNone(t *testing.T) {
	rcRun(t, "advice-quest-rewards-none", "Offline quest rewards: the data holds no reward, gold or reputation", rcNoQRSrc, []rcCase{
		{"Horde", 18, "How much gold does the quest Stolen Silver pay?", []string{rcQuest}},
		{"Horde", 20, "What does Counterattack! give as a reward?", []string{rcQuest, rcQLine}},
		{"Alliance", 24, "What item does the Ink Supplies quest give?", []string{rcQuest, rcQLine}},
		{"Alliance", 18, "Which reward should I pick from the quest Return to Verner?", []string{rcQuest, rcQLine}},
		{"Horde", 12, "Which quest has the best money reward at level 12?", []string{rcQuest, rcQLine}},
		{"Alliance", 20, "How much money do the Westfall quests give in total?", []string{rcQuest}},
		{"Horde", 25, "Does the quest Elemental War give a weapon I can use?", []string{rcQuest, rcQLine}},
		{"Alliance", 7, "What do I get from the Timberling Seeds quest?", []string{rcQuest}},
		{"Horde", 21, "Does the quest Blood Shards of Agamaggan give reputation?", []string{rcQuest, rcRep}},
		{"Alliance", 25, "What reward does Seasoned Wolf Kabobs give?", []string{rcQuest, rcQLine}},
	})
}

// ---- quest rewards the player's own game showed ----

func rcCapture(side string, level int, qr map[int]character.QuestReward) character.Character {
	c := isChar(side, level)
	c.QuestRewards = qr
	return c
}

func TestOfflineBenchmarkRepCurrencyCapturedRewards(t *testing.T) {
	ds := isStore()
	linen := character.RewardItem{ID: 2996, Name: "Bolt of Linen Cloth", Count: 5}
	cases := []struct {
		label, side string
		id          int64
		qr          character.QuestReward
		want        []string
	}{
		{"gold, silver and copper of a 12345-copper reward", "Alliance", 345, character.QuestReward{Money: 12345}, []string{"1g 23s 45c"}},
		{"copper only, 50", "Horde", 3281, character.QuestReward{Money: 50}, []string{"0g 0s 50c"}},
		{"ten gold exactly", "Alliance", 119, character.QuestReward{Money: 100000}, []string{"10g 0s 0c"}},
		{"experience", "Horde", 4021, character.QuestReward{XP: 1350}, []string{"1350 xp"}},
		{"reputation gained and lost", "Alliance", 1247, character.QuestReward{Rep: []character.RewardRep{{Faction: "Stormwind", Amount: 250}, {Faction: "Defias Brotherhood", Amount: -75}}}, []string{"+250 Stormwind reputation", "-75 Defias Brotherhood reputation"}},
		{"a fixed reward of five items", "Alliance", 90, character.QuestReward{Fixed: []character.RewardItem{linen}}, []string{"5 x Bolt of Linen Cloth"}},
		{"a choice of one item", "Horde", 6393, character.QuestReward{Choices: []character.RewardItem{{ID: 2996, Name: "Bolt of Linen Cloth", Count: 1}}}, []string{"choose one of: Bolt of Linen Cloth"}},
		{"a quest whose reward window was never opened", "Horde", 5052, character.QuestReward{}, []string{rewards.NotSeen}},
	}
	var out []benchRow
	for _, tc := range cases {
		c := rcCapture(tc.side, 30, map[int]character.QuestReward{int(tc.id): tc.qr})
		got := (*rewards.Scorer)(nil).QuestText(c, ds, tc.id)
		ok := true
		for _, w := range tc.want {
			ok = ok && strings.Contains(got, w)
		}
		out = append(out, benchRow{tc.side + ": " + tc.label, got, strings.Join(tc.want, "; "), rcCapSrc, resultIf(ok, "a reward the capture holds is missing or stated another way")})
	}
	finish(t, "advice-quest-rewards-captured", "Offline quest rewards: what the player's own game showed", out)
}

// TestOfflineBenchmarkRepCurrencyRewardLine: a named quest line's reward text carries the captured rewards and the reputation they gave, and says nothing of a quest not seen.
func TestOfflineBenchmarkRepCurrencyRewardLine(t *testing.T) {
	ds := isStore()
	qr := map[int]character.QuestReward{
		92742: {Money: 25000, Rep: []character.RewardRep{{Faction: "Argent Dawn", Amount: 150}}},
		92753: {Money: 40000, Rep: []character.RewardRep{{Faction: "Argent Dawn", Amount: 350}}},
	}
	var out []benchRow
	for _, side := range []string{"Alliance", "Horde"} {
		c := rcCapture(side, 55, qr)
		f := ask.QuestRewardFacts(c, ds, nil, "what do the Toxic Soil quest rewards give?")
		ok := strings.Contains(f, "2g 50s 0c") && strings.Contains(f, "4g 0s 0c") && strings.Contains(f, "Argent Dawn +500") && strings.Contains(f, rewards.NotSeen)
		out = append(out, benchRow{side + ": the Toxic Soil line, two quests seen", firstLine(strings.TrimPrefix(f, "Quest rewards")), "2g 50s and 4g seen; Argent Dawn +150 and +350 = +500; the rest not seen", rcCapSrc,
			resultIf(ok, "a captured amount, the reputation total or the not-seen note")})
		none := ask.QuestRewardFacts(isChar(side, 55), ds, nil, "what do the Toxic Soil quest rewards give?")
		out = append(out, benchRow{side + ": the Toxic Soil line, nothing captured", firstLine(strings.TrimPrefix(none, "Quest rewards")), "every quest says " + rewards.NotSeen, rcCapSrc,
			resultIf(strings.Contains(none, rewards.NotSeen) && !strings.Contains(none, " xp") && !strings.Contains(none, "reputation:"), "a reward stated that was never captured")})
	}
	finish(t, "advice-quest-rewards-line", "Offline quest rewards: a quest line against the capture", out)
}
