package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline reputation, flight path, hearthstone, bank and mail benchmark: what the advisor puts in front of the model when a player asks how reputation standings
// and their points work, how flight paths are found and paid for, how the hearthstone is bound, replaced and timed, what the bank holds and who can reach it, and how mail
// is sent, kept and paid for, beside the dataset's rows and the game's own rules, with no network. The dataset holds no faction, no standing, no flight path, flight
// master or fare, no hearthstone item, bind or cooldown, no bank rule and no mail rule (docs/schema.md lists no such table), so the cases it cannot answer check that
// the advisor says so and gives no figure or rule from memory. The reputation ladder (Neutral 0, Friendly 3000, Honored 9000, Revered 21000, Exalted 42000, full at 43000) is the game's
// own (Warcraft Wiki, Reputation); the character's own standing, hearthstone bind and wait come from the capture. A row marked "before" gave the model nothing, or the wrong
// line, before the fix. A difference the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rhRepSrc    = "game reputation ladder (Warcraft Wiki, Reputation); the dataset holds no faction or standing row"
	rhRepNoSrc  = "the dataset holds no faction, standing, reputation gain or grind route; game: no figure given from memory"
	rhFlySrc    = "the dataset holds no flight path, flight master or fare row (docs/schema.md); game: a flight path is learned at its flight master and flown only from a node you know"
	rhHearthSrc = "the dataset holds no hearthstone item, bind or cooldown row; game: bound at an innkeeper, used out of combat (Warcraft Wiki, Hearthstone); the capture holds the character's own bind and wait"
	rhBankSrc   = "the dataset holds no bank, bank slot or bank rule row (docs/schema.md); game: Warcraft Wiki, Bank"
	rhMailSrc   = "the dataset holds no mail rule row (docs/schema.md); game: Warcraft Wiki, Mail"
)

// rhLine is the line of the facts that opens with the topic, "" when none does.
func rhLine(facts, topic string) string {
	for _, l := range strings.Split(facts, "\n") {
		if strings.HasPrefix(l, topic) {
			return l
		}
	}
	return ""
}

// rhCase is one question: the topic line its facts must carry, the words that line must have and must not have; none is true for a line that must state no figure.
type rhCase struct {
	q, topic, ref string
	want, not     []string
	none, before  bool
	absent        bool // the facts must carry no such line
}

// rhRun runs the questions through the advisor's limit facts and checks each carries its topic line, tells the model to say the data holds none and names no figure.
func rhRun(t *testing.T, area, title, src string, facts func(string) string, cases []rhCase) {
	var out []benchRow
	for _, c := range cases {
		line := rhLine(facts(c.q), c.topic)
		bad := ""
		switch {
		case c.absent:
			if line != "" {
				bad = "a " + c.topic + " line in the facts for another kind of question"
			}
			out = append(out, prRow(c.q, "no "+c.topic+" line", c.ref, src, c.before, bad))
			continue
		case line == "":
			bad = "no " + c.topic + " line in the facts"
		case c.none && !strings.Contains(line, "Say so"):
			bad = "the line does not tell the model to say the data holds none"
		case c.none && trDigit.MatchString(line):
			bad = "a figure in a line that must state none"
		}
		for _, w := range c.want {
			if bad == "" && !strings.Contains(line, w) {
				bad = "no " + w
			}
		}
		for _, n := range c.not {
			if bad == "" && strings.Contains(line, n) {
				bad = "wrongly has " + n
			}
		}
		out = append(out, prRow(c.q, firstSentences2(line), c.ref, src, c.before, bad))
	}
	finish(t, area, title, out)
}

// firstSentences2 is the line cut to its first two sentences for a table row.
func firstSentences2(line string) string {
	parts := strings.SplitAfter(line, ". ")
	if len(parts) > 2 {
		parts = parts[:2]
	}
	return strings.TrimSpace(strings.Join(parts, ""))
}

func rhLimit(q string) string { return ask.LimitFacts(q) }

func rhStanding(q string) string { return ask.StandingFacts(character.Character{}, q) }

// rhLadderWant is the ladder the game shows, written here from the game's table and not read from the advisor.
var rhLadderWant = []string{"Neutral 0", "Friendly 3000", "Honored 9000", "Revered 21000", "Exalted 42000", "43000", "Neutral 3000", "Friendly 6000", "Honored 12000", "Revered 21000", "Exalted 1000"}

func TestOfflineBenchmarkReputationLadder(t *testing.T) {
	ladder := func(ref string, before bool, q string) rhCase {
		return rhCase{q: q, topic: "Reputation standings", ref: ref, want: rhLadderWant, before: before}
	}
	rhRun(t, "advice-reputation-ladder", "Offline reputation: the ladder's points and the questions the data cannot answer", rhRepSrc, rhStanding, []rhCase{
		ladder("Friendly starts at 3000, so Neutral holds 3000 points", true, "How many reputation points do I need to get from Neutral to Friendly?"),
		ladder("Exalted starts at 42000", true, "How much rep do I need for Exalted?"),
		ladder("Hated, Hostile, Unfriendly, Neutral, Friendly, Honored, Revered, Exalted", true, "What are the reputation levels in order?"),
		ladder("the bar is full at 43000", true, "What's the reputation cap?"),
		ladder("Honored holds 12000 points", true, "How much reputation do I need to go from Honored to Revered?"),
		ladder("Friendly holds 6000 points", true, "How many points is Friendly worth?"),
		ladder("Revered holds 21000 points", true, "How much rep does it take to get from Revered to Exalted?"),
		{q: "What does it mean when a faction is at war?", topic: "Reputation:", ref: "a reputation question: the data holds no faction or standing", none: true, before: true},
		{q: "How do I get exalted with Argent Dawn?", topic: "Reputation:", ref: "no grind route in the data: say so, name none", none: true},
		{q: "Do I get reputation for killing grey mobs?", topic: "Reputation:", ref: "no reputation gain rule in the data: say so, name none", none: true},
		{q: "How do I get Honored with Stormwind?", topic: "Reputation:", ref: "no reputation gain rule in the data: say so, name none", none: true},
		{q: "Can I lose reputation with a faction?", topic: "Reputation:", ref: "no reputation loss rule in the data: say so, name none", none: true},
		{q: "What reputation do I need to buy the Timbermaw Hold quartermaster's goods?", topic: "Reputation:", ref: "no standing a vendor asks for in the data: say so, name none", none: true},
	})
}

// rhRep is a captured reputation: its standing id, points and, when given, the bar's own bounds.
func rhRep(name string, standing, value int, bar ...int) character.Character {
	r := character.Reputation{FactionID: 1, Name: name, Standing: &standing, Value: &value}
	if len(bar) == 2 {
		r.Min, r.Max = &bar[0], &bar[1]
	}
	return character.Character{Reputations: []character.Reputation{r}}
}

// TestOfflineBenchmarkReputationCaptured: the character's own standing is counted against the game's thresholds, with the capture's bar or without it.
func TestOfflineBenchmarkReputationCaptured(t *testing.T) {
	var out []benchRow
	for _, tc := range []struct {
		name         string
		standing     int
		value        int
		bar          []int
		want, answer string
	}{
		{"Argent Dawn", 5, 4500, []int{3000, 9000}, "Friendly (1500 of 6000 points in the standing; 4500 more to Honored)", "Friendly 3000-8999: 1500 in, 4500 to Honored"},
		{"Cenarion Circle", 6, 10000, nil, "Honored (1000 of 12000 points in the standing; 11000 more to Revered)", "Honored 9000-20999: 1000 in, 11000 to Revered"},
		{"Timbermaw Hold", 7, 25000, nil, "Revered (4000 of 21000 points in the standing; 17000 more to Exalted)", "Revered 21000-41999: 4000 in, 17000 to Exalted"},
		{"Stormwind", 4, 1000, nil, "Neutral (1000 of 3000 points in the standing; 2000 more to Friendly)", "Neutral 0-2999: 1000 in, 2000 to Friendly"},
		{"Thorium Brotherhood", 8, 42500, nil, "Exalted (500 of 1000 points: nothing further to earn)", "Exalted 42000-42999: nothing further"},
		{"Bloodsail Buccaneers", 2, -4000, nil, "Hostile (2000 of 3000 points in the standing; 1000 more to Unfriendly)", "Hostile -6000 to -3001: 2000 in, 1000 to Unfriendly"},
	} {
		q := "What is my " + tc.name + " reputation?"
		line := ask.StandingFacts(rhRep(tc.name, tc.standing, tc.value, tc.bar...), q)
		line = strings.TrimPrefix(line[strings.Index(line, "(from the capture): ")+len("(from the capture): "):], "")
		ok := strings.Contains(line, tc.want)
		out = append(out, prRow(q, firstLine(line), tc.answer, "game reputation ladder (Warcraft Wiki, Reputation); the capture's standing and points", false,
			map[bool]string{true: "", false: "the standing or the points to the next"}[ok]))
	}
	// A character whose reputations were not captured is told so, with no standing guessed.
	q := "What is my Argent Dawn reputation?"
	f := ask.StandingFacts(character.Character{}, q)
	out = append(out, prRow(q+" (nothing captured)", firstLine(f[strings.Index(f, "The character's"):]), "no standing guessed", rhRepNoSrc, false,
		map[bool]string{true: "", false: "a standing was given or the lack not said"}[strings.Contains(f, "were not captured")]))
	finish(t, "advice-reputation-captured", "Offline reputation: the character's own standing and points to the next", out)
}

func TestOfflineBenchmarkFlightPathAnswers(t *testing.T) {
	flight := func(q, ref string, before bool) rhCase {
		return rhCase{q: q, topic: "Flight paths:", ref: ref, none: true, before: before}
	}
	fare := func(q, ref string, before bool) rhCase {
		return rhCase{q: q, topic: "Travel times:", ref: ref, none: true, before: before}
	}
	rhRun(t, "advice-flight-answers", "Offline flight paths: discovery, cost and time, none of them in the dataset", rhFlySrc, rhLimit, []rhCase{
		flight("How do I discover a flight path?", "no flight master row: say so, name none", false),
		flight("Do I need to unlock flight paths before I can fly?", "no flight node row: say so, name none", false),
		flight("Can I fly to a flight point I haven't visited?", "no flight node row: say so, name none", false),
		flight("Which flight point is nearest to Goldshire?", "no flight master position in the data: say so, name none", false),
		flight("Can I fly between continents?", "no flight link row: say so, name none", true),
		flight("Can I take a gryphon from Ironforge to Stormwind?", "no flight link row: say so, name none", true),
		flight("What is the best flight path to unlock first as a new Horde?", "no flight order in the data: say so, name none", false),
		fare("How much does the flight from Stormwind to Ironforge cost?", "no fare in the data: say so, name none", false),
		fare("How long is the flight from Orgrimmar to Thunder Bluff?", "no flight time in the data: say so, name none", false),
		fare("Does the flight cost more at higher levels?", "no fare in the data: say so, name none", true),
		fare("Do flight masters give a discount if I'm Honored?", "no fare discount in the data: say so, name none", true),
		fare("Are flights free for new characters?", "no fare in the data: say so, name none", true),
	})
}

func TestOfflineBenchmarkHearthstoneAnswers(t *testing.T) {
	hearth := func(q, ref string, before bool) rhCase {
		return rhCase{q: q, topic: "Hearthstone:", ref: ref, none: true, before: before}
	}
	rhRun(t, "advice-hearthstone-answers", "Offline hearthstone: binding, replacing and timing, none of them in the dataset", rhHearthSrc, rhLimit, []rhCase{
		hearth("How do I change where my hearthstone is bound?", "no bind rule in the data: say so, name none", false),
		hearth("I lost my hearthstone, how do I get a new one?", "no replacement rule in the data: say so, name none", false),
		hearth("Can I use my hearthstone in combat?", "no combat rule in the data: say so, name none", false),
		hearth("Does hearthing reset when I log out?", "no hearthstone rule in the data: say so, name none", true),
		hearth("Can I rebind my hearthstone more than once an hour?", "no bind rule in the data: say so, name none", false),
		hearth("Does the hearthstone take me to my bound inn?", "no bind rule in the data: say so, name none", false),
		hearth("Can I hearth to a city I have never visited?", "no bind rule in the data: say so, name none", false),
		{q: "How long is the hearthstone cooldown?", topic: "Travel times:", ref: "no cooldown in the data: say so, name none", none: true},
		{q: "How long does the hearthstone cast take?", topic: "Travel times:", ref: "no cast time in the data: say so, name none", none: true},
		{q: "How soon can I hearth again?", topic: "Travel times:", ref: "no cooldown in the data: say so, name none", none: true},
	})
}

// TestOfflineBenchmarkHearthstoneCaptured: the character's own hearthstone, from the capture: where it is bound, whether it is ready, and the whole cooldown the addon recorded.
func TestOfflineBenchmarkHearthstoneCaptured(t *testing.T) {
	var out []benchRow
	const t0 = int64(1_800_000_000)
	ip := func(v int) *int { return &v }
	bp := func(v bool) *bool { return &v }
	at := t0
	base := character.Character{Hearth: "Goldshire", CapturedAt: &at}
	cd := base
	cd.HearthHave, cd.HearthReadyIn, cd.HearthCD = bp(true), ip(1200), ip(3600)
	none := base
	none.HearthHave = bp(false)
	bare := base
	for _, tc := range []struct {
		q, ref string
		c      character.Character
		now    int64
		want   []string
		not    []string
		before bool
	}{
		{"Is my hearthstone ready?", "20 minutes left of a 60 minute cooldown, bound at Goldshire", cd, t0, []string{"bound to Goldshire", "ready in about 20 minutes", "whole cooldown it recorded is 60 minutes"}, nil, true},
		{"How long until my hearthstone is ready?", "20 minutes left, aged with time", cd, t0 + 600, []string{"ready in about 10 minutes"}, nil, true},
		{"Can I hearth again yet?", "wait over: ready now", cd, t0 + 1300, []string{"ready now"}, []string{"ready in about"}, true},
		{"How long is the hearthstone cooldown?", "60 minutes (the game's cooldown; the capture's own recording)", cd, t0, []string{"60 minutes"}, nil, true},
		{"Do I still have a hearthstone?", "the capture says none in the bags", none, t0, []string{"no hearthstone in the bags"}, []string{"ready now"}, true},
		{"Is my hearthstone on cooldown?", "an old capture without the wait: not captured, nothing guessed", bare, t0, []string{"was not captured"}, []string{"ready now", "ready in about", "minutes"}, true},
		{"Where is my hearthstone set?", "Goldshire, from the bind the capture holds", cd, t0, []string{"bound to Goldshire"}, nil, false},
	} {
		line := ask.HearthstoneFacts(tc.c, tc.q, tc.now)
		bad := ""
		if line == "" {
			bad = "no hearthstone facts for the character"
		}
		for _, w := range tc.want {
			if bad == "" && !strings.Contains(line, w) {
				bad = "no " + w
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(line, n) {
				bad = "wrongly has " + n
			}
		}
		out = append(out, prRow(tc.q, line, tc.ref, rhHearthSrc, tc.before, bad))
	}
	// a question that is not about the hearthstone, or about it with no timing or bind word, adds nothing
	for _, q := range []string{"What should I do next?", "Where can I buy a bag?"} {
		line := ask.HearthstoneFacts(cd, q, t0)
		out = append(out, prRow(q, line, "no hearthstone facts for another question", rhHearthSrc, false, map[bool]string{true: "", false: "hearthstone facts added to another question"}[line == ""]))
	}
	finish(t, "advice-hearthstone-captured", "Offline hearthstone: the character's own bind, wait and whole cooldown from the capture", out)
}

func TestOfflineBenchmarkBankAnswers(t *testing.T) {
	size := func(q, ref string) rhCase {
		return rhCase{q: q, topic: "Bag and bank size:", ref: ref, none: true}
	}
	rules := func(q, ref string, before bool) rhCase {
		return rhCase{q: q, topic: "Bank rules:", ref: ref, none: true, before: before}
	}
	rhRun(t, "advice-bank-answers", "Offline bank: slots, bank bag slots and who can reach the bank, none of them in the dataset", rhBankSrc, rhLimit, []rhCase{
		size("How many bank slots do I start with?", "no bank slot count in the data: say so, name none"),
		size("How much does the first bank bag slot cost?", "no bank slot price in the data: say so, name none"),
		size("How many bank bag slots can I buy?", "no bank slot count in the data: say so, name none"),
		size("What is the biggest bag I can put in my bank?", "no bag size in the data: say so, name none"),
		rules("Can I access my bank from any city?", "no bank reach rule in the data: say so, name none", true),
		rules("Can I put quest items in the bank?", "no bank storage rule in the data: say so, name none", true),
		rules("Is the bank shared between my characters?", "no bank sharing rule in the data: say so, name none", true),
		rules("Can I put soulbound items in my bank?", "no bank storage rule in the data: say so, name none", true),
		rules("Can I reach my bank from the auction house?", "no bank reach rule in the data: say so, name none", true),
		{q: "Can I use the guild bank at level 10?", topic: "Gold and fees:", ref: "no guild bank rule in the data: say so, name none", none: true},
		{q: "Where is the bank in Ironforge?", topic: "Capital city services:", ref: "no banker position in the data: say so, name none", none: true},
		{q: "Which items in my bags should I put in the bank?", topic: "Bank rules:", ref: "a keep-or-sell question is answered from the bags, not the bank rules line", absent: true},
	})
}

func TestOfflineBenchmarkMailAnswers(t *testing.T) {
	mail := func(q, ref string, before bool) rhCase {
		return rhCase{q: q, topic: "Mail:", ref: ref, none: true, before: before}
	}
	rhRun(t, "advice-mail-answers", "Offline mail: attachments, cost, delivery and who can be sent mail, none of them in the dataset", rhMailSrc, rhLimit, []rhCase{
		mail("How long does mail stay in my mailbox?", "no mail keeping time in the data: say so, name none", false),
		mail("How many items can I attach to a mail?", "no attachment limit in the data: say so, name none", false),
		mail("Can I send mail to the other faction?", "no mail recipient rule in the data: say so, name none", true),
		mail("How much does it cost to send mail?", "no postage in the data: say so, name none", true),
		mail("Do I get charged to mail my own characters?", "no postage in the data: say so, name none", true),
		mail("What is cash on delivery?", "no cash on delivery rule in the data: say so, name none", true),
		mail("Can I mail gold?", "no mail gold rule in the data: say so, name none", false),
		mail("Can I mail soulbound items to my alt?", "no mail binding rule in the data (the item's binding is): say so, name none", false),
		mail("How long does mail take to arrive?", "no delivery time in the data: say so, name none", false),
		mail("When does mail return to sender?", "no return time in the data: say so, name none", false),
		mail("Can I read my mail anywhere?", "no mailbox reach rule in the data: say so, name none", true),
		mail("How many mails can my mailbox hold?", "no mailbox capacity in the data: say so, name none", true),
		mail("Can I send items through mail to another realm?", "no mail recipient rule in the data: say so, name none", false),
		{q: "How many mails can my mailbox hold?", topic: "Stack size:", ref: "a mailbox is no stack: no stack size line", absent: true, before: true},
		{q: "Which mail armor should my hunter wear at 40?", topic: "Mail:", ref: "mail armor is no post: no mail line", absent: true},
	})
}
