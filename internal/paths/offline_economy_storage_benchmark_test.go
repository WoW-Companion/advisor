package paths_test

import "testing"

// The offline economy and storage benchmark: the Auction House deposit, cut and listing times, mail delivery delay and cash on delivery, bank slots and bag sizes, the trade window and the guild bank, asked in
// words other than the ones the mailbox, Auction House, bank, guild and trade window benchmark uses, beside the dataset's rows and the game, with no network. The dataset holds no deposit, cut, listing time, mail
// delay, cash on delivery rule, bank slot count or price, bag size, trade window limit or guild bank tab or withdrawal limit (items hold a binding, a buy price, a sell price and a vendor row, nothing more), so a case
// on one of those checks the advisor says the data holds none, names no figure from memory and lets the model read a guide page; a case on an item's own row checks the advisor quotes the row. The game column is
// general game knowledge, qualitative only. A difference the dataset's gap causes is a data finding, marked "(data)". A row marked "before" gave the model nothing, a wrong line or an extra one before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

func TestOfflineBenchmarkEconomyAuctionHouse(t *testing.T) {
	mxRun(t, "economy-auction-house", "Offline economy: Auction House deposit, cut and listing times in other words", []mxCase{
		{q: "How much deposit do I pay to list an item at the auction house?", want: []string{mxAuct}, guide: 1, game: "a deposit is paid to list an item and lost if it does not sell", src: mxAuctSrc, data: "the dataset holds no deposit"},
		{q: "Is the deposit the same for every item?", want: []string{mxAuct}, guide: 1, game: "the deposit depends on the item and the listing time", src: mxAuctSrc, data: "the dataset holds no deposit rule", before: true},
		{q: "Does the deposit depend on the vendor price of the item?", want: []string{mxAuct}, guide: 1, game: "the deposit is worked out from the item and the time", src: mxAuctSrc, data: "the dataset holds no deposit rule", before: true},
		{q: "How much does the AH take from my sale?", want: []string{mxAuct}, guide: 1, game: "the house keeps a cut of a sale", src: mxAuctSrc, data: "the dataset holds no cut"},
		{q: "What does the auctioneer charge?", want: []string{mxAuct}, guide: 1, game: "the house charges a deposit and takes a cut of a sale", src: mxAuctSrc, data: "the dataset holds no deposit or cut", before: true},
		{q: "What is the longest I can list an item for?", want: []string{mxAuct}, guide: 1, game: "a listing runs for one of a few set times", src: mxAuctSrc, data: "the dataset holds no listing time", before: true},
		{q: "Can I list for 12 hours, 24 hours or 48 hours?", want: []string{mxAuct}, guide: 1, game: "a listing runs for one of a few set times", src: mxAuctSrc, data: "the dataset holds no listing time", before: true},
		{q: "How does the 8 hour auction option work?", want: []string{mxAuct}, guide: 1, game: "a listing runs for one of a few set times", src: mxAuctSrc, data: "the dataset holds no listing time"},
		{q: "How many auctions can a character hold at once?", want: []string{mxAuct}, not: []string{mxStack}, guide: 1, game: "a limit on listings; no stack question", src: mxAuctSrc, data: "the dataset holds no listing limit", before: true},
		{q: "Do I get my deposit back if I cancel an auction?", want: []string{mxAuct}, guide: 1, game: "a cancelled listing may forfeit its deposit", src: mxAuctSrc, data: "the dataset holds no deposit rule"},
		{q: "How long do I have to collect an expired auction from mail?", want: []string{mxAuct, mxMail}, guide: 1, game: "an expired listing comes back by mail and the mail is kept for a time", src: mxAuctSrc, data: "the dataset holds no mail keep time"},
		// an item's own row says whether it may be listed, and what a vendor pays for it
		{q: "Can I put [Runecloth Bag] on the auction house?", want: []string{"Runecloth Bag", "it can be traded, mailed and put on the Auction House"}, game: "an item that binds to no one can be listed", src: mxItemSrc},
		{q: "How much will [Runecloth Bag] sell for at the auction house?", want: []string{mxAuct, "Runecloth Bag", "sells to a vendor for 50s each (5000 copper)", "holds no Auction House price"}, guide: 1, game: "a vendor pays a fixed sell price; the house price is the market's", src: mxItemSrc},
	})
}

func TestOfflineBenchmarkEconomyMail(t *testing.T) {
	mxRun(t, "economy-mail", "Offline economy: mail delivery delay, cash on delivery, gold and attachments in other words", []mxCase{
		{q: "Is there a one hour delay on mail with items?", want: []string{mxMail}, guide: 1, game: "an item sent to another player's character may arrive after a delay", src: mxMailSrc, data: "the dataset holds no delivery delay", before: true},
		{q: "Is mail between my own characters instant?", want: []string{mxMail}, guide: 1, game: "mail between a player's own characters may arrive at once", src: mxMailSrc, data: "the dataset holds no delivery delay"},
		{q: "How do I send COD?", want: []string{mxMail}, guide: 1, game: "a cash on delivery mail asks the receiver to pay for the attachment", src: mxMailSrc, data: "the dataset holds no cash on delivery rule", before: true},
		{q: "What is a COD?", want: []string{mxMail}, guide: 1, game: "a cash on delivery mail asks the receiver to pay for the attachment", src: mxMailSrc, data: "the dataset holds no cash on delivery rule", before: true},
		{q: "What happens to COD mail that is not paid?", want: []string{mxMail}, guide: 1, game: "an unpaid cash on delivery mail goes back to the sender", src: mxMailSrc, data: "the dataset holds no cash on delivery rule"},
		{q: "What is the maximum amount of gold I can mail?", want: []string{mxMail}, guide: 1, game: "money may be attached to a mail", src: mxMailSrc, data: "the dataset holds no mail rule on money", before: true},
		{q: "How do I take gold from my mail?", want: []string{mxMail}, guide: 1, game: "open the mail and take the money", src: mxMailSrc, before: true},
		{q: "How do I get my money out of the mailbox?", want: []string{mxMail}, guide: 1, game: "open the mail and take the money", src: mxMailSrc, before: true},
		{q: "How many attachments can I put on a mail?", want: []string{mxMail}, guide: 1, game: "a mail holds a limited number of attachments", src: mxMailSrc, data: "the dataset holds no attachment limit"},
		{q: "Is mail free to send?", want: []string{mxMail}, guide: 1, game: "a small postage per mail", src: mxMailSrc, data: "the dataset holds no postage"},
		// an item's own row says whether it can be mailed
		{q: "Can I mail [Runecloth Bag] to my alt?", want: []string{mxMail, "Runecloth Bag", "it can be traded, mailed and put on the Auction House"}, game: "an item that binds to no one can be mailed", src: mxItemSrc},
		// mail armor and the Rockscale Cod fish are no post
		{q: "Which mail armor should a hunter wear?", not: []string{mxMail}, game: "a proficiency question, not the post", src: mxQuietSrc},
	})
}

func TestOfflineBenchmarkEconomyBankAndBags(t *testing.T) {
	mxRun(t, "economy-bank-and-bags", "Offline economy: bank slots, bank bag slot prices and bag sizes in other words", []mxCase{
		{q: "How many slots does the bank have at the start?", want: []string{mxBag}, guide: 1, game: "the bank starts with a number of slots and bag slots that are bought", src: mxBankSrc, data: "the dataset holds no bank slot count"},
		{q: "How much do bank bag slots cost?", want: []string{mxBag}, guide: 1, game: "each bank bag slot costs more than the one before", src: mxBankSrc, data: "the dataset holds no bank bag slot price"},
		{q: "How much gold to unlock the sixth bank bag slot?", want: []string{mxBag}, not: []string{mxBank}, guide: 1, game: "a bank bag slot has a price; no bank rule", src: mxBankSrc, data: "the dataset holds no bank bag slot price", before: true},
		{q: "How many bank bag slots can a character have at most?", want: []string{mxBag}, guide: 1, game: "a fixed number of bank bag slots", src: mxBankSrc, data: "the dataset holds no bank slot count"},
		{q: "Can I put a bag inside the bank?", want: []string{mxBank}, guide: 1, game: "a bank bag slot takes a bag", src: mxBankSrc, data: "the dataset holds no bank rule", before: true},
		{q: "How many slots is the starting backpack?", want: []string{mxBag}, guide: 1, game: "the backpack has a fixed number of slots", src: mxBankSrc, data: "the dataset holds no backpack size"},
		{q: "What is the biggest bag I can make with tailoring?", want: []string{mxBag}, guide: 1, game: "a tailored bag has a slot count", src: mxBankSrc, data: "the dataset holds no bag slot count"},
		{q: "What is the size of a herb bag?", want: []string{mxBag}, guide: 1, game: "a special bag holds only its own kind of item", src: mxBankSrc, data: "the dataset holds no special bag size"},
		{q: "How many slots does an ammo pouch have?", want: []string{mxBag}, guide: 1, game: "an ammo pouch has a slot count", src: mxBankSrc, data: "the dataset holds no ammo pouch size"},
		{q: "What is the key ring size?", want: []string{mxBag}, guide: 1, game: "the key ring has a fixed number of slots", src: mxBankSrc, data: "the dataset holds no key ring size"},
		// an item's own row: a bag's vendor sell price and binding are the dataset's
		{q: "How many slots does [Runecloth Bag] have?", want: []string{mxBag}, guide: 1, game: "a bag has a slot count the item row does not hold", src: mxItemSrc, data: "the dataset holds no bag slot count"},
		{q: "What does a vendor pay for [Runecloth Bag] when I sell it?", want: []string{"Runecloth Bag", "sells to a vendor for 50s each (5000 copper)"}, game: "a vendor pays an item's sell price", src: mxItemSrc},
	})
}

func TestOfflineBenchmarkEconomyTradeWindow(t *testing.T) {
	mxRun(t, "economy-trade-window", "Offline economy: trade window items and gold in other words", []mxCase{
		{q: "How many items can I trade at one time?", want: []string{mxTrade}, guide: 1, game: "a few items a side", src: mxTradeSrc, data: "the dataset holds no trade window rule", before: true},
		{q: "How many slots does a trade have?", want: []string{mxTrade}, guide: 1, game: "a few slots a side and a gold field", src: mxTradeSrc, data: "the dataset holds no trade window rule", before: true},
		{q: "What is the most gold I can put in a trade?", want: []string{mxTrade}, not: []string{"Gold making:"}, guide: 1, game: "gold goes in the trade window's money field; no gold making question", src: mxTradeSrc, data: "the dataset holds no trade window rule", before: true},
		{q: "Can I give gold to someone with trade?", want: []string{mxTrade}, guide: 1, game: "gold goes in the trade window's money field", src: mxTradeSrc, data: "the dataset holds no trade window rule", before: true},
		{q: "Is there a limit on gold in a trade window?", want: []string{mxTrade}, guide: 1, game: "gold goes in the trade window's money field", src: mxTradeSrc, data: "the dataset holds no trade window rule"},
		{q: "Can I trade with someone far away?", want: []string{mxTrade}, guide: 1, game: "both players must stand near each other", src: mxTradeSrc, data: "the dataset holds no trade range"},
		{q: "Can I trade [Runecloth Bag] to a friend?", want: []string{"Runecloth Bag", "it can be traded, mailed and put on the Auction House"}, game: "an item that binds to no one can be traded", src: mxItemSrc},
		// the trade chat channel is no window
		{q: "How do I leave the trade chat channel?", not: []string{mxTrade}, game: "the trade chat channel, not a window", src: mxQuietSrc},
	})
}

func TestOfflineBenchmarkEconomyGuildBank(t *testing.T) {
	mxRun(t, "economy-guild-bank", "Offline economy: guild bank tabs, deposits and withdrawal limits in other words", []mxCase{
		{q: "How many tabs can a guild bank have?", want: []string{mxGuild}, not: []string{mxBag}, guide: 1, game: "a guild bank has its own tabs and slots", src: mxGuildSrc, data: "the dataset holds no guild bank rule"},
		{q: "How much do guild bank tabs cost?", want: []string{mxGuild}, guide: 1, game: "a guild bank tab is bought with gold", src: mxGuildSrc, data: "the dataset holds no guild bank tab price"},
		{q: "How much can a guild member withdraw from the guild bank each day?", want: []string{mxGuild}, guide: 1, game: "a rank may have a daily withdrawal limit", src: mxGuildSrc, data: "the dataset holds no withdrawal limit"},
		{q: "Is there a limit to withdrawals from the guild bank?", want: []string{mxGuild}, guide: 1, game: "a rank may have a daily withdrawal limit", src: mxGuildSrc, data: "the dataset holds no withdrawal limit"},
		{q: "How do I set a gold limit for guild bank withdrawals?", want: []string{mxGuild}, guide: 1, game: "the guild master sets a rank's withdrawal limit", src: mxGuildSrc, data: "the dataset holds no guild bank rule"},
		{q: "Can I deposit items in the guild bank?", want: []string{mxGuild}, guide: 1, game: "a rank may deposit into a tab", src: mxGuildSrc, data: "the dataset holds no guild bank rule"},
		{q: "How many slots per guild bank tab?", want: []string{mxGuild}, guide: 1, game: "a tab has a fixed number of slots", src: mxGuildSrc, data: "the dataset holds no guild bank rule"},
		{q: "How do I set guild bank permissions for ranks?", want: []string{mxGuild}, guide: 1, game: "the guild master sets each rank's rights", src: mxGuildSrc, data: "the dataset holds no guild bank rule"},
		{q: "Who can use the guild bank?", want: []string{mxGuild}, guide: 1, game: "the ranks the guild master allows", src: mxGuildSrc, data: "the dataset holds no guild bank rule"},
		// a personal bank question is no guild bank question
		{q: "How many bank slots do I get at level 60?", want: []string{mxBag}, not: []string{mxGuild}, guide: 1, game: "a personal bank question", src: mxBankSrc, data: "the dataset holds no bank slot count"},
	})
}
