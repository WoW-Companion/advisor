package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline mailbox, Auction House, bank, guild, trade window and vendor buyback benchmark: what the advisor puts before the model when a player asks how mail is sent, delayed, kept and returned,
// what the Auction House charges and allows, what the bank holds and what a bank slot costs, how a guild and its charter work, what the trade window takes and which bound items may be traded, and what a
// vendor keeps for buyback, beside the dataset's rows and the game, with no network. The dataset holds no mail, Auction House, bank, guild, trade window or buyback rule (items hold a binding, a buy price, a sell
// price and a vendor row, nothing more), so a case on those checks the advisor says the data holds none, names no figure from memory and lets the model read a Forever guide page; a case on an item's own row (its
// binding, its vendor price) checks the advisor quotes the row. The game column is general game knowledge, qualitative only: no timer, percentage or price is asserted, because none can be checked here. A
// difference the dataset's gap causes is a data finding, marked "(data)". A row marked "before" gave the model nothing, the wrong line, or no guide page before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	mxMailSrc  = "game mail (Warcraft Wiki, Mail); the dataset holds no mail rule: postage, attachments, cash on delivery, delivery delay, keep time"
	mxAuctSrc  = "game Auction House (Warcraft Wiki, Auction House); the dataset holds no deposit, cut, duration, listing limit, bid, buyout or house row"
	mxBankSrc  = "game bank (Warcraft Wiki, Bank); the dataset holds no bank slot count, bank bag slot price or bank rule"
	mxGuildSrc = "game guild (Warcraft Wiki, Guild, Guild charter); the dataset holds no guild rule: charter cost, signatures, size, ranks, disbanding"
	mxTradeSrc = "game trade window (Warcraft Wiki, Trade); the dataset holds no trade window rule: slots, gold, range, faction; an item row holds its binding"
	mxBuySrc   = "game vendor buyback (Warcraft Wiki, Buyback); the dataset holds an item's sell price and a vendor's price, no buyback rule"
	mxItemSrc  = "dataset items (bonding, sell_price, buy_price) and vendor_sources; game item tooltip"
	mxQuietSrc = "no such question: the line must not be added"

	mxMail  = "Mail:"
	mxAuct  = "Auction House:"
	mxBag   = "Bag and bank size:"
	mxBank  = "Bank rules:"
	mxGuild = "Guild:"
	mxTrade = "Trade window:"
	mxVend  = "Vendor rules:"
	mxLoot  = "Group loot rules:"
	mxGold  = "Gold and fees:"
	mxStack = "Stack size:"
)

// mxFacts is the facts the advisor adds for a question of this benchmark's kinds: the limit lines and the tooltip of each item the question links.
func mxFacts(q string) string {
	var parts []string
	for _, f := range []string{ask.LimitFacts(q), ask.ItemTooltipFacts(ptxStore(), q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

type mxCase struct {
	q         string
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own value differs from the game's: the row is a data finding
	before    bool   // before the fix the facts lacked a marker, had a wrong one, or the guide lookup was off
}

func mxRun(t *testing.T, area, title string, cases []mxCase) {
	t.Helper()
	mxRunWith(t, mxFacts, area, title, cases)
}

// mxRunWith checks each case against the facts the function gives for its question.
func mxRunWith(t *testing.T, factsFor func(string) string, area, title string, cases []mxCase) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		facts := factsFor(tc.q)
		bad, got := "", ""
		for _, w := range tc.want {
			if !strings.Contains(facts, w) {
				if bad == "" {
					bad = "no " + w
				}
			} else if got == "" {
				got = ptxAround(facts, w)
			}
		}
		for _, n := range tc.not {
			if bad == "" && strings.Contains(facts, n) {
				bad = "wrongly has " + n
				got = ptxAround(facts, n)
			}
		}
		if g := ask.GuideLookup(tc.q); bad == "" && (tc.guide == 1 && !g || tc.guide == -1 && g) {
			bad = "guide lookup is " + map[bool]string{true: "on", false: "off"}[g] + ", want " + map[bool]string{true: "on", false: "off"}[tc.guide == 1]
		}
		if got == "" {
			if got = firstLine(facts); got == "" {
				got = "no facts line"
			}
		}
		ref := tc.game
		if len(tc.want) > 0 {
			ref += "; carries: " + strings.Join(tc.want, " + ")
		}
		if tc.guide == 1 {
			ref += "; a guide page may be read"
		}
		if bad == "" && tc.data != "" {
			bad = tc.data + " (data)"
		}
		out = append(out, prRow(tc.q, got, ref, tc.src, tc.before, bad))
	}
	finish(t, area, title, out)
}

func TestOfflineBenchmarkMailboxRules(t *testing.T) {
	mxRun(t, "mailbox-rules", "Offline mailbox: keep time, cash on delivery, delivery delay, return and postage", []mxCase{
		{q: "How long does a mail stay in my mailbox before it expires?", want: []string{mxMail}, guide: 1, game: "a mail is kept for a set number of days, then returned or deleted", src: mxMailSrc, data: "the dataset holds no mail keep time"},
		{q: "What is cash on delivery?", want: []string{mxMail}, guide: 1, game: "a mail whose attached item is paid for by the receiver", src: mxMailSrc, data: "the dataset holds no cash on delivery rule"},
		{q: "Is there a delay when I mail an item to another player?", want: []string{mxMail}, guide: 1, game: "an item sent to another player's character may arrive after a delay", src: mxMailSrc, data: "the dataset holds no delivery delay"},
		{q: "Why is my mail from another player delayed?", want: []string{mxMail}, guide: 1, game: "a mail with an attachment to another player is delayed", src: mxMailSrc, data: "the dataset holds no delivery delay", before: true},
		{q: "How do I return a mail to the sender?", want: []string{mxMail}, guide: 1, game: "an unopened mail from a player can be returned from the mailbox", src: mxMailSrc, before: true},
		{q: "Can I send an item to the opposite faction by mail?", want: []string{mxMail}, guide: 1, game: "mail does not cross to the other faction", src: mxMailSrc, data: "the dataset holds no mail rule on factions", before: true},
		{q: "How do I collect my mail?", want: []string{mxMail}, guide: 1, game: "open a mailbox and take each attachment or the money", src: mxMailSrc, before: true},
		{q: "How much postage does a mail cost?", want: []string{mxMail}, guide: 1, game: "a small postage in copper per mail", src: mxMailSrc, data: "the dataset holds no postage"},
		{q: "How many items can I attach to one mail?", want: []string{mxMail}, guide: 1, game: "a mail holds a limited number of attachments", src: mxMailSrc, data: "the dataset holds no attachment limit"},
		{q: "Can I mail a bind on pickup item?", want: []string{mxMail}, guide: 1, game: "a bound item cannot be mailed", src: mxMailSrc, before: true},
		{q: "How many mails does the mailbox hold?", want: []string{mxMail}, not: []string{mxStack}, guide: 1, game: "a mailbox holds a limited number of mails; no stack question", src: mxMailSrc},
		{q: "Can I mail gold to another character?", want: []string{mxMail}, guide: 1, game: "money may be attached to a mail", src: mxMailSrc, data: "the dataset holds no mail rule on money"},
		// an item's own row says whether it can be mailed
		{q: "Can I mail [Robe of Power] to my alt?", want: []string{"Robe of Power", "cannot be traded, mailed or put on the Auction House"}, game: "a Bind on Pickup item cannot be mailed", src: mxItemSrc},
		{q: "Can I mail [Guild Tabard] to my alt?", want: []string{"Guild Tabard", "it can be traded, mailed and put on the Auction House"}, game: "an item that binds to no one can be mailed", src: mxItemSrc},
		// mail armor and an email are no mailbox question
		{q: "Can a mage wear mail armor?", not: []string{mxMail}, game: "a proficiency question, not the post", src: mxQuietSrc},
	})
}

func TestOfflineBenchmarkAuctionHouseDepositCutDuration(t *testing.T) {
	mxRun(t, "auction-house-rules-more", "Offline Auction House: deposit, cut, duration, listing limit, bid, buyout and who shares a house", []mxCase{
		{q: "How much is the Auction House deposit?", want: []string{mxAuct}, guide: 1, game: "a deposit is paid to list an item and lost if it does not sell", src: mxAuctSrc, data: "the dataset holds no deposit"},
		{q: "What percent does the auction house take?", want: []string{mxAuct}, guide: 1, game: "the house keeps a cut of a sale", src: mxAuctSrc, data: "the dataset holds no cut", before: true},
		{q: "What is the auction house tax?", want: []string{mxAuct}, guide: 1, game: "the house keeps a cut of a sale", src: mxAuctSrc, data: "the dataset holds no cut"},
		{q: "What is the maximum auction duration?", want: []string{mxAuct}, guide: 1, game: "a listing runs for one of a few set times", src: mxAuctSrc, data: "the dataset holds no listing duration"},
		{q: "How many auctions can I post at once?", want: []string{mxAuct}, guide: 1, game: "a listing limit is set by the game", src: mxAuctSrc, data: "the dataset holds no listing limit"},
		{q: "Can I cancel an auction after I post it?", want: []string{mxAuct}, guide: 1, game: "a listing may be cancelled while it runs", src: mxAuctSrc},
		{q: "How do I bid on an item in the auction house?", want: []string{mxAuct}, guide: 1, game: "a bid or a buyout at the auctioneer", src: mxAuctSrc},
		{q: "Do Horde and Alliance share an auction house?", want: []string{mxAuct}, guide: 1, game: "each faction has its own houses; the goblin houses are neutral", src: mxAuctSrc, data: "the dataset holds no house row"},
		{q: "Is there a neutral auction house in Booty Bay?", want: []string{mxAuct}, guide: 1, game: "Booty Bay has a neutral house open to both factions", src: mxAuctSrc, data: "the dataset holds no house row"},
		{q: "What happens to an auction that expires?", want: []string{mxAuct}, guide: 1, game: "the item returns to the seller by mail", src: mxAuctSrc},
		{q: "How do I get my gold from a sold auction?", want: []string{mxAuct}, guide: 1, game: "the gold arrives by mail", src: mxAuctSrc},
		// an item's own row says whether it may be listed
		{q: "Can I put [Robe of Power] on the auction house?", want: []string{"Robe of Power", "cannot be traded, mailed or put on the Auction House"}, game: "a Bind on Pickup item cannot be listed", src: mxItemSrc},
		{q: "Can I put [Heavy Mithril Shoulder] on the auction house?", want: []string{"Heavy Mithril Shoulder", "binds when equipped"}, game: "a Bind on Equip item may be listed until it is equipped", src: mxItemSrc},
		// a place, a profession or a plain sell question is no house rule
		{q: "How do I level Alchemy from 150 to 225?", not: []string{mxAuct}, game: "a profession question", src: mxQuietSrc},
	})
}

func TestOfflineBenchmarkBankRulesAndSlots(t *testing.T) {
	mxRun(t, "bank-rules-and-slots", "Offline bank: slots, bank bag slot price, gold, quest items and sharing", []mxCase{
		{q: "How many bank slots do I have?", want: []string{mxBag}, guide: 1, game: "a bank has a number of slots, and bag slots that are bought", src: mxBankSrc, data: "the dataset holds no bank slot count"},
		{q: "How much does the first bank bag slot cost?", want: []string{mxBag}, guide: 1, game: "each bank bag slot costs more than the one before", src: mxBankSrc, data: "the dataset holds no bank bag slot price"},
		{q: "How do I buy another bank bag slot?", want: []string{mxBag}, guide: 1, game: "buy it from the bank window", src: mxBankSrc, data: "the dataset holds no bank bag slot price"},
		{q: "How many bank bag slots are there?", want: []string{mxBag}, guide: 1, game: "a fixed number of bank bag slots", src: mxBankSrc, data: "the dataset holds no bank slot count"},
		{q: "Does the bank hold gold?", want: []string{mxBank}, not: []string{mxBag}, guide: 1, game: "the bank stores items; gold has its own rule", src: mxBankSrc, data: "the dataset holds no bank rule", before: true},
		{q: "Can I put a quest item in the bank?", want: []string{mxBank}, guide: 1, game: "the bank refuses some items", src: mxBankSrc, data: "the dataset holds no bank rule", before: true},
		{q: "Can the bank store a Soulbound item?", want: []string{mxBank}, guide: 1, game: "a soulbound item may be stored", src: mxBankSrc, data: "the dataset holds no bank rule", before: true},
		{q: "Do my alts share a bank?", want: []string{mxBank}, guide: 1, game: "each character has its own bank", src: mxBankSrc, data: "the dataset holds no bank rule", before: true},
		{q: "Can I share my bank with my other characters?", want: []string{mxBank}, guide: 1, game: "each character has its own bank", src: mxBankSrc, data: "the dataset holds no bank rule", before: true},
		{q: "Can I use the bank in every city?", want: []string{"Capital city services:"}, guide: 1, game: "a banker stands in the capitals and some towns", src: mxBankSrc, data: "the dataset holds no banker row"},
		{q: "Does the bank have a gold limit?", want: []string{mxBank}, guide: 1, game: "gold is held by the character, not the bank", src: mxBankSrc, data: "the dataset holds no bank rule", before: true},
		// a trade window and a guild bank are no bank-slot question
		{q: "How many slots does the trade window have?", not: []string{mxBag}, game: "a trade question, not a bank slot", src: mxQuietSrc},
	})
}

func TestOfflineBenchmarkGuildCharterAndBank(t *testing.T) {
	mxRun(t, "guild-charter-and-bank", "Offline guild: charter cost and signatures, starting and leaving, size, tabard and the guild bank", []mxCase{
		{q: "How much does it cost to create a guild?", want: []string{mxGuild}, guide: 1, game: "a guild is started with a charter bought from a registrar", src: mxGuildSrc, data: "the dataset holds no charter row or price", before: true},
		{q: "How many signatures do I need on a guild charter?", want: []string{mxGuild}, not: []string{mxLoot}, guide: 1, game: "a charter needs the signatures of other players", src: mxGuildSrc, data: "the dataset holds no charter rule", before: true},
		{q: "What does a guild charter cost?", want: []string{mxGuild}, guide: 1, game: "a charter is bought from a guild registrar for a small sum", src: mxGuildSrc, data: "the dataset holds no charter row", before: true},
		{q: "Where do I buy a guild charter?", want: []string{mxGuild}, guide: 1, game: "from a guild master (registrar) in a city", src: mxGuildSrc, data: "the dataset holds no registrar row", before: true},
		{q: "What level do I need to start a guild?", want: []string{mxGuild}, guide: 1, game: "a charter has a level requirement", src: mxGuildSrc, data: "the dataset holds no charter rule", before: true},
		{q: "How do I disband a guild?", want: []string{mxGuild}, guide: 1, game: "the guild master disbands it from the guild panel", src: mxGuildSrc, before: true},
		{q: "How many members can a guild have?", want: []string{mxGuild}, guide: 1, game: "a guild holds a large number of members", src: mxGuildSrc, data: "the dataset holds no guild size", before: true},
		{q: "Can both factions sign the same guild charter?", want: []string{mxGuild}, guide: 1, game: "only the guild's own faction signs", src: mxGuildSrc, data: "the dataset holds no charter rule", before: true},
		{q: "Can I be in two guilds at once?", want: []string{mxGuild}, guide: 1, game: "a character belongs to one guild", src: mxGuildSrc, data: "the dataset holds no guild rule", before: true},
		{q: "How do I invite someone to my guild?", want: []string{mxGuild}, guide: 1, game: "an officer invites from the chat or the guild panel", src: mxGuildSrc, before: true},
		{q: "Does the guild have a guild bank?", want: []string{mxGuild, mxGold}, guide: 1, game: "the game's guild bank, if any, is not in the data", src: mxGuildSrc, data: "the dataset holds no guild bank rule", before: true},
		{q: "How many tabs does a guild bank have?", want: []string{mxGuild}, not: []string{mxBag}, guide: 1, game: "a guild bank has its own tabs and slots", src: mxGuildSrc, data: "the dataset holds no guild bank rule", before: true},
		{q: "Can I deposit gold in the guild bank?", want: []string{mxGuild}, not: []string{mxBank}, guide: 1, game: "a guild bank rule, not the personal bank's", src: mxGuildSrc, data: "the dataset holds no guild bank rule", before: true},
		// the guild tabard is an item row: its price is the dataset's
		{q: "How much is the [Guild Tabard] at a vendor?", want: []string{mxGuild, "Guild Tabard", "charges 1g (10000 copper)"}, game: "the tabard is sold by a vendor for 1 gold", src: mxItemSrc, before: true},
		// a profession, a faction leader or a quest of a guild member is no guild rule
		{q: "Can I use trade skills to make a tabard?", not: []string{mxGuild}, game: "a profession question", src: mxQuietSrc},
	})
}

func TestOfflineBenchmarkTradeWindowRules(t *testing.T) {
	mxRun(t, "trade-window-rules", "Offline trade window: slots, gold, range, the other faction, and bound items", []mxCase{
		{q: "How many slots does the trade window have?", want: []string{mxTrade}, guide: 1, game: "the window has a few slots a side and a gold field", src: mxTradeSrc, data: "the dataset holds no trade window rule", before: true},
		{q: "How many items can I trade at once in a trade window?", want: []string{mxTrade}, guide: 1, game: "a few items a side", src: mxTradeSrc, data: "the dataset holds no trade window rule", before: true},
		{q: "Can I trade more than 6 items?", want: []string{mxTrade}, guide: 1, game: "a few items a side", src: mxTradeSrc, data: "the dataset holds no trade window rule", before: true},
		{q: "How close do I need to be to trade a player?", want: []string{mxTrade}, guide: 1, game: "both players must stand near each other", src: mxTradeSrc, data: "the dataset holds no trade range", before: true},
		{q: "Can I trade with a player of the other faction?", want: []string{mxTrade}, guide: 1, game: "players of the opposing faction cannot trade", src: mxTradeSrc, data: "the dataset holds no trade rule on factions", before: true},
		{q: "Is a Bind on Equip item tradeable before I equip it?", want: []string{mxTrade}, guide: 1, game: "a Bind on Equip item is tradeable until it is equipped", src: mxTradeSrc, before: true},
		{q: "Can I trade a bind on equip item?", want: []string{mxTrade}, guide: 1, game: "a Bind on Equip item is tradeable until it is equipped", src: mxTradeSrc, before: true},
		{q: "How do I trade items to another player?", want: []string{mxTrade}, guide: 1, game: "open the trade window on a nearby player, place the items, accept", src: mxTradeSrc, before: true},
		{q: "What is the trade gold limit?", want: []string{mxTrade}, guide: 1, game: "gold goes in the trade window's money field", src: mxTradeSrc, data: "the dataset holds no trade window rule"},
		{q: "Can I trade a soulbound item to a party member?", want: []string{mxTrade, mxLoot}, guide: 1, game: "a soulbound item cannot be traded", src: mxTradeSrc, before: true},
		// an item's own row says whether it can be traded
		{q: "Can I trade [Robe of Power] to a groupmate?", want: []string{"Robe of Power", "cannot be traded, mailed or put on the Auction House"}, game: "a Bind on Pickup item cannot be traded", src: mxItemSrc},
		{q: "Can I trade [Heavy Mithril Shoulder] to a friend?", want: []string{"Heavy Mithril Shoulder", "binds when equipped"}, game: "a Bind on Equip item can be traded until it is equipped", src: mxItemSrc},
		// the trade chat channel, the trade skills and the trade goods are no trade window
		{q: "Does the trade channel have a limit?", not: []string{mxTrade}, game: "the trade chat channel, not a window", src: mxQuietSrc, before: true},
		{q: "How do I use the trade chat channel?", not: []string{mxTrade}, game: "the trade chat channel, not a window", src: mxQuietSrc},
	})
}

func TestOfflineBenchmarkVendorBuyback(t *testing.T) {
	mxRun(t, "vendor-buyback", "Offline vendor buyback: the window, how many, how long, price, and getting a sale back", []mxCase{
		{q: "How do I buy back an item I sold to a vendor?", want: []string{mxVend}, guide: 1, game: "a sold item is listed in the vendor's buyback tab", src: mxBuySrc, data: "the dataset holds no buyback rule", before: true},
		{q: "How many items can I buy back from a vendor?", want: []string{mxVend}, guide: 1, game: "a short list of the most recent sales", src: mxBuySrc, data: "the dataset holds no buyback rule", before: true},
		{q: "How long can I buy back a sold item?", want: []string{mxVend}, guide: 1, game: "only recent sales stay on the list", src: mxBuySrc, data: "the dataset holds no buyback window", before: true},
		{q: "How many items does the vendor buyback hold?", want: []string{mxVend}, not: []string{mxStack}, guide: 1, game: "a short list, not a stack size", src: mxBuySrc, data: "the dataset holds no buyback rule", before: true},
		{q: "I sold an item to the vendor by mistake, can I get it back?", want: []string{mxVend}, guide: 1, game: "buy it back from the vendor's buyback tab", src: mxBuySrc, before: true},
		{q: "How do I repurchase an item I vendored?", want: []string{mxVend}, guide: 1, game: "buy it back from the vendor's buyback tab", src: mxBuySrc, before: true},
		{q: "How do I undo selling an item to a vendor?", want: []string{mxVend}, guide: 1, game: "buy it back from the vendor's buyback tab", src: mxBuySrc, before: true},
		{q: "Is the buyback price the same as the sell price?", want: []string{mxVend}, guide: 1, game: "the vendor asks the price it paid", src: mxBuySrc, data: "the dataset holds no buyback price", before: true},
		{q: "Does buyback work for items I sold at a different vendor?", want: []string{mxVend}, guide: 1, game: "the list is the one vendor's", src: mxBuySrc, data: "the dataset holds no buyback rule", before: true},
		{q: "Where is the buyback tab?", want: []string{mxVend}, guide: 1, game: "in the vendor window", src: mxBuySrc, before: true},
		// the row of the item sold is the dataset's: the price the vendor pays
		{q: "What does a vendor pay for [Runecloth] when I sell it, before I buy it back?", want: []string{"Runecloth", "sells to a vendor for 4s each (400 copper)"}, game: "a vendor pays an item's sell price", src: mxItemSrc},
		{q: "What does a vendor pay for [Thorium Bar] when I sell it?", want: []string{"Thorium Bar", "sells to a vendor for 6s each (600 copper)"}, game: "a vendor pays an item's sell price", src: mxItemSrc},
		// a plain sell question is no buyback rule
		{q: "How do I level Alchemy from 150 to 225?", not: []string{mxVend}, game: "a profession question", src: mxQuietSrc},
	})
}

// ---- the data findings ----

func TestOfflineBenchmarkMailAuctionBankGuildTradeBuybackDataFindings(t *testing.T) {
	var out []benchRow
	for _, g := range []struct{ what, game, src string }{
		{"mail rules: postage, attachments per mail, cash on delivery and when it is returned, the delivery delay and who it applies to, how long a mail is kept, the mailbox's capacity, and whether mail crosses factions or realms", "mail is kept for days, may carry an attachment and money, has a delivery delay between players and does not cross factions", mxMailSrc},
		{"Auction House rules: the deposit and how it is worked out, the cut, the listing durations and limit, bid and buyout, which houses are neutral, and what may not be listed", "a deposit, a cut and a set of durations; neutral houses in the goblin towns", mxAuctSrc},
		{"the number of bank slots, the number and price of bank bag slots, and what the bank refuses or stores (gold, quest items, soulbound items), and whether characters share it", "a bank with slots and bank bags that are bought at a rising price; each character has its own", mxBankSrc},
		{"guild rules: the charter's price, its signatures and level, the registrar, the guild's size, ranks and permissions, how it is disbanded and left, and the guild bank (tabs, slots, deposits, withdrawal limits)", "a guild is started by a charter signed by other players", mxGuildSrc},
		{"trade window rules: slots a side, gold, range, other faction, and which bound items may be traded", "a few slots a side, a gold field, a short range, no trade with the other faction, and a Bind on Equip item tradeable until equipped", mxTradeSrc},
		{"vendor buyback: how many sales a vendor lists, how long, at what price, and whether it lasts across visits", "a short list of the most recent sales, bought back at the price the vendor paid", mxBuySrc},
	} {
		out = append(out, benchRow{g.what, "none named", "game: " + g.game, g.src, "differ (data): the dataset holds no such row, so the advisor says so and names none"})
	}
	finish(t, "advice-mail-auction-bank-guild-trade-buyback-data", "Offline mailbox, Auction House, bank, guild, trade window and buyback: what the dataset does not hold", out)
}
