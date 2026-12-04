package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
)

// The offline death, boat and zeppelin route, bank, mail and Auction House, dungeon group role and enchant recheck: what the advisor puts in front of the model when a player asks what dying costs and
// whether to run back or use the spirit healer, which boat, zeppelin, orb or tram joins two places for a side and how a trip between two zones is routed, what the bank, the mailbox and the Auction
// House allow, which classes and specs can tank, heal or deal damage in a leveling dungeon, and which enchants a leveling player can make at a skill, in words the earlier benchmarks did not use, beside
// the dataset's rows (class_spells, instances, recipes: the Enchanting formulas with the skill each is learned at, profession_routes) and the guides and wiki pages the earlier benchmarks cite (the
// Forever leveling, dungeon and wow-professions guides, the Warcraft Wiki's Graveyard, Spirit healer, Resurrection sickness, Boat, Zeppelin, Deeprun Tram, Bank, Mail, Auction House, Enchanting
// pages; no browser was used). The dataset holds no graveyard, durability or resurrection sickness rule, no transport row, no bank, mail or Auction House rule and no role flag on a spec, so a
// question for one of those checks that the advisor says the data holds none, names no figure from memory and lets a guide page be read; a question whose answer is a number or a position the data lacks
// is a data finding, marked "(data)". A row marked "before" gave the model a wrong or spurious line, no line, or a wrong route before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT
// receives the tables.

const (
	dzDeathSrc  = "game death rules (Warcraft Wiki: Spirit healer, Resurrection sickness, Corpse run, Durability; WoW Forever death guide); the dataset holds no graveyard, spirit healer, durability-loss or resurrection sickness row"
	dzResSrc    = "dataset class_spells (Resurrection, Redemption, Ancestral Spirit, Reincarnation, Rebirth, Create Soulstone: rank levels); game: Warcraft Wiki class spell pages"
	dzEntrySrc  = "dataset instances (entrance_zone_name, level range, max_players); game: Warcraft Wiki dungeon pages"
	dzBoatSrc   = "game: Warcraft Wiki Boat, Zeppelin, Orb of Translocation and Deeprun Tram pages (Auberdine-Menethil Harbor, Menethil Harbor-Theramore Isle, Auberdine-Rut'theran Village, Auberdine-Valaar's Berth Alliance; Orgrimmar, Undercity, Grom'gol zeppelins and the Undercity-Silvermoon orb Horde; Ratchet-Booty Bay both); dataset: no transport row"
	dzRouteSrc  = "game: Warcraft Wiki transport pages (a zeppelin from Orgrimmar to Undercity is the Horde's way between Kalimdor and the Eastern Kingdoms; the Booty Bay boat and the Grom'gol zeppelin leave from opposite ends of Stranglethorn Vale); dataset ui_maps (continent of each end), no transport row"
	dzBankSrc   = "game bank (Warcraft Wiki, Bank: a bank holds slots and bag slots bought with gold, any capital's or major town's bank holds the same items); the dataset holds no bank slot count, price or rule"
	dzMailSrc   = "game mail (Warcraft Wiki, Mail: attachments, postage, cash on delivery, days a mail is kept); the dataset holds no mail rule"
	dzAuctSrc   = "game Auction House (Warcraft Wiki, Auction House: deposit, cut, 12, 24 and 48 hour auctions, bid and buyout); the dataset holds no Auction House price, fee or rule, only vendor prices"
	dzCitySrc   = "game capital cities (Warcraft Wiki city pages: each capital has a bank, a mailbox and an Auction House); the dataset holds no bank, mailbox or Auction House row or position"
	dzRoleSrc   = "game class roles (Warcraft Wiki class pages; WoW Forever dungeon guides: a warrior, paladin or bear druid tanks; a priest, paladin, shaman or druid heals; every class deals damage); the advisor's own role table in talents; dataset class_spells (Defensive Stance, Holy Shield, Bear Form, Righteous Fury)"
	dzGroupSrc  = "game dungeon groups (Warcraft Wiki, Group and Role; the WoW Forever dungeon guides: a five-player dungeon wants a tank, a healer and three damage dealers); the dataset's instances row holds a size and a level range only"
	dzEnchSrc   = "dataset recipes (Enchanting: name, learn_skill, learn_skill_source, learned_from; the slot of a formula is the word after \"Enchant\" in its name), profession_routes (the wow-professions Enchanting guide); game: Warcraft Wiki, Enchanting"
	dzEnchFxSrc = "the dataset holds no enchant effect, no weapon type an enchant fits and no ranking of enchants; game: an enchant's effect is on its formula's tooltip (Warcraft Wiki, Enchanting)"
	dzQuietSrc  = "no such question: the line must not be added"

	dzDeath = "Death and resurrection:"
	dzRes   = "Resurrection spells by class"
)

// dzFacts is every facts line the advisor adds for a question of these kinds, for a level 30 Horde character of the class (a warrior unless the case names one), in the order the ask path adds them.
func dzFacts(q, class string) string {
	if class == "" {
		class = "WARRIOR"
	}
	level := 30
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: class, Level: &level}
	ds, ts := ptxStore(), tsStore()
	var parts []string
	for _, f := range []string{ask.ItemTooltipFacts(ds, q), ask.DisenchantFacts(ts, q), ask.RecipeSkillFacts(ts, q), ask.SkillColorFacts(ts, q), ask.MaterialUseFacts(ts, q), ask.ProfessionToolFacts(ts, q),
		ask.LimitFacts(q), ask.GuideGapFacts(q), ask.PlaceMissFacts(ds, nil, q), ask.TravelRouteFacts(c, nil, ds, q), ask.TransportListFacts(q), ask.ProfessionRankFacts(c, ts, q), ask.SummonStoneFacts(ds, q),
		ask.CorpseRunFacts(ds, q), ask.ResurrectionFacts(ds, q), ask.SpellFacts(c, ds, q), ask.EffectFacts(c, ds, q), ask.XPFacts(c, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func dzRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, dzFacts, area, title, cases)
}

// ---- death: the corpse run, the spirit healer, durability and resurrection sickness ----

func TestOfflineBenchmarkDeathCorpseRunSpiritHealerSickness(t *testing.T) {
	d := func(q string, before bool, not ...string) egCase {
		return egCase{q: q, want: []string{dzDeath}, not: not, guide: 1, game: "the data holds no timer, distance, durability or sickness figure: none is named from memory, a guide page may be read", src: dzDeathSrc, before: before}
	}
	dzRun(t, "death-corpse-run-spirit-healer-sickness", "Offline dying: corpse run or spirit healer, durability, resurrection sickness and who can resurrect", []egCase{
		d("How much durability do I lose if I res at the spirit healer?", false),
		d("Does dying cost me durability?", false),
		d("Is it better to run back to my corpse or use the spirit healer?", true, "Leashing and evading:"),
		d("Which is faster, running back from the graveyard or paying the spirit healer?", false, "Leashing and evading:"),
		d("How long does resurrection sickness last?", true, dzRes, "Class spell levels"),
		d("Do I get resurrection sickness if I run back to my body?", true, dzRes, "Class spell levels"),
		d("What level does resurrection sickness stop applying?", true, "Class spell levels"),
		d("How much does resurrection sickness reduce my stats?", true, dzRes),
		d("How far from my body can I be to resurrect?", true, "Travel route (from the advisor's travel engine)"),
		d("What happens to my gear when the spirit healer resurrects me?", true, dzRes),
		d("Do I lose XP or gold when I die?", false),
		{q: "Can another player resurrect me instead of the spirit healer?", want: []string{dzDeath, dzRes}, guide: 1, game: "a priest, paladin or shaman resurrects a dead player at their corpse; the data lists each class's spell and its levels", src: dzResSrc},
		{q: "Which classes can resurrect a dead party member in a dungeon?", want: []string{dzRes, "a priest has Resurrection (learnable at level 10, 22, 34, 46, 58)", "a paladin has Redemption (learnable at level 12, 24, 36, 48, 60)"}, guide: 1, game: "priest Resurrection, paladin Redemption, shaman Ancestral Spirit", src: dzResSrc},
		{q: "Where do I end up if I release in Blackfathom Deeps?", want: []string{"Corpse run into Blackfathom Deeps", "its entrance is in Ashenvale"}, guide: 1, game: "a ghost wakes outside the instance and runs back to the entrance in Ashenvale", src: dzEntrySrc},
		{q: "How do I get back to my corpse in Uldaman?", want: []string{"Corpse run into Uldaman", "its entrance is in Badlands"}, guide: 1, game: "Uldaman is entered in the Badlands", src: dzEntrySrc},
		{q: "What level is Blackfathom Deeps for?", not: []string{"Corpse run into"}, game: "a level question, not a death question: no corpse run line", src: dzQuietSrc},
	})
}

// ---- boat, zeppelin, orb and tram lists by question ----

func TestOfflineBenchmarkBoatZeppelinTramListQuestions(t *testing.T) {
	list := "Transport routes (the advisor's own hand-written list"
	b := func(q string, before bool, want ...string) egCase {
		return egCase{q: q, want: append([]string{list}, want...), guide: -1, game: "the routes of a side's boats, zeppelins, orb and tram, named from the advisor's own list; no schedule, dock or ride time", src: dzBoatSrc, before: before}
	}
	dzRun(t, "boat-zeppelin-orb-tram-list", "Offline boats, zeppelins, the orb and the tram: which one joins which places, for which side", []egCase{
		b("Which boat goes from Darkshore to Wetlands?", false, "Boat from Menethil Harbor to Auberdine (and back; Alliance only)"),
		b("Where does the boat from Menethil Harbor go?", false, "Boat from Menethil Harbor to Theramore Isle (and back; Alliance only)", "Boat from Menethil Harbor to Auberdine (and back; Alliance only)"),
		{q: "Which boats go to Theramore?", want: []string{list, "Boat from Menethil Harbor to Theramore Isle (and back; Alliance only)"}, not: []string{"Not in the data:"}, guide: -1, game: "Theramore Isle is the boat from Menethil Harbor; a port the list names is no place missing from the data", src: dzBoatSrc, before: true},
		b("Where do I catch the zeppelin to Grom'gol?", false, "Zeppelin from Orgrimmar to Grom'gol (and back; Horde only)", "Zeppelin from Undercity to Grom'gol (and back; Horde only)"),
		b("Is the Orb of Translocation Horde only?", false, "Orb of Translocation from Undercity to Silvermoon City (and back; Horde only)"),
		b("How do Alliance players cross to Kalimdor?", false, "Boat from Menethil Harbor to Auberdine (and back; Alliance only)", "Boat from Menethil Harbor to Theramore Isle (and back; Alliance only)"),
		b("Which boat joins the Barrens and Stranglethorn Vale?", false, "Boat from Ratchet to Booty Bay (and back; both sides)"),
		b("Is the Deeprun Tram between Ironforge and Stormwind?", false, "Deeprun Tram from Ironforge to Stormwind (and back; Alliance only)"),
		{q: "How long is the zeppelin ride from Undercity to Orgrimmar?", want: []string{"Travel times:"}, guide: 1, game: "the data holds no ride time: none is named from memory", src: dzBoatSrc, data: "the dataset holds no zeppelin ride time"},
		{q: "Can I take a zeppelin from Thunder Bluff?", want: []string{list}, not: []string{"Zeppelin from Thunder Bluff", "Zeppelin to Thunder Bluff"}, guide: -1, game: "no zeppelin stands at Thunder Bluff: the list names none", src: dzBoatSrc},
		{q: "Is there a boat from Stormwind to Darnassus?", want: []string{list}, not: []string{"Boat from Stormwind", "Boat from Darnassus"}, guide: -1, game: "no boat leaves Stormwind or Darnassus: the Alliance sails from Menethil Harbor and Auberdine", src: dzBoatSrc},
		{q: "What is a good quest to do in Westfall?", not: []string{list}, game: "a quest suggestion, no transport question: no list", src: dzQuietSrc},
	})
}

// ---- the route of a trip between two zones, by side ----

func TestOfflineBenchmarkBoatZeppelinTripRoutes(t *testing.T) {
	type trip struct {
		side, from, to string
		must, never    []string
		before         bool
		game           string
	}
	cases := []trip{
		{"Horde", "Undercity", "Stranglethorn Vale", []string{"Zeppelin from Undercity to Grom'gol", "ride to Stranglethorn Vale"}, []string{"Boat"}, false, "the Undercity zeppelin lands at Grom'gol in Stranglethorn Vale"},
		{"Horde", "Orgrimmar", "Silvermoon City", []string{"Zeppelin from Orgrimmar to Undercity, then Orb of Translocation from Undercity to Silvermoon City"}, []string{"Boat"}, false, "the zeppelin to Undercity, then the orb to Silvermoon"},
		{"Horde", "Durotar", "Tirisfal Glades", []string{"Walk or ride to Orgrimmar, then zeppelin from Orgrimmar to Undercity"}, []string{"Boat", "Grom'gol"}, false, "to the Orgrimmar tower, then the zeppelin to Undercity"},
		{"Horde", "Stranglethorn Vale", "The Barrens", []string{"Boat from Booty Bay to Ratchet"}, []string{"Zeppelin"}, false, "the Booty Bay boat lands at Ratchet in the Barrens"},
		{"Horde", "The Barrens", "Undercity", []string{"Walk or ride to Orgrimmar, then zeppelin from Orgrimmar to Undercity"}, []string{"Grom'gol", "Booty Bay"}, true, "on foot to Orgrimmar and its zeppelin; the Booty Bay boat and the Grom'gol zeppelin leave from opposite ends of Stranglethorn Vale"},
		{"Horde", "Thunder Bluff", "Undercity", []string{"Walk or ride to Orgrimmar, then zeppelin from Orgrimmar to Undercity"}, []string{"Grom'gol", "Booty Bay"}, true, "on foot to Orgrimmar and its zeppelin, not the long way round Stranglethorn Vale"},
		{"Horde", "Ashenvale", "Undercity", []string{"Walk or ride to Orgrimmar, then zeppelin from Orgrimmar to Undercity"}, []string{"Grom'gol", "Booty Bay"}, true, "on foot to Orgrimmar and its zeppelin"},
		{"Horde", "Mulgore", "Tirisfal Glades", []string{"zeppelin from Orgrimmar to Undercity"}, []string{"Grom'gol", "Booty Bay"}, true, "on foot to Orgrimmar and its zeppelin"},
		{"Alliance", "Wetlands", "Dustwallow Marsh", []string{"Boat from Menethil Harbor to Theramore Isle", "ride to Dustwallow Marsh"}, []string{"Zeppelin"}, false, "the Menethil Harbor boat lands at Theramore Isle in Dustwallow Marsh"},
		{"Alliance", "Ironforge", "Stormwind City", []string{"Deeprun Tram from Ironforge to Stormwind"}, []string{"Fly"}, false, "the Deeprun Tram"},
		{"Alliance", "Teldrassil", "Wetlands", []string{"Boat from Rut'theran Village to Auberdine", "boat from Auberdine to Menethil Harbor"}, []string{"Zeppelin"}, false, "two boats: Rut'theran Village to Auberdine, then Auberdine to Menethil Harbor"},
		{"Alliance", "Dustwallow Marsh", "Teldrassil", []string{"Boat from Theramore Isle to Menethil Harbor", "boat from Menethil Harbor to Auberdine", "boat from Auberdine to Rut'theran Village"}, []string{"Zeppelin"}, false, "three boats, Theramore Isle to Menethil Harbor to Auberdine to Rut'theran Village"},
		{"Alliance", "Durotar", "Tirisfal Glades", nil, []string{"Zeppelin"}, false, "no Horde zeppelin for the Alliance"},
	}
	zones := worldZones(t)
	var out []benchRow
	for _, tc := range cases {
		p := trTrip(tc.side, tc.from, tc.to)
		got, ok := "(no trip)", len(p.Trips) == 1
		if ok {
			got = p.Trips[0].Travel
		}
		for _, m := range tc.must {
			ok = ok && strings.Contains(got, m)
		}
		for _, n := range tc.never {
			ok = ok && !strings.Contains(got, n)
		}
		ref := tc.game
		if len(tc.must) > 0 {
			ref += "; holds " + strings.Join(tc.must, " + ")
		}
		if len(tc.never) > 0 {
			ref += "; never " + strings.Join(tc.never, ", ")
		}
		cont := func(z string) string {
			if c := zones[z]; c != "" {
				return c
			}
			return "no ui_maps row"
		}
		ref += fmt.Sprintf("; ui_maps %s: %s, %s: %s", tc.from, cont(tc.from), tc.to, cont(tc.to))
		check := fmt.Sprintf("[%s] How do I get from %s to %s?", tc.side, tc.from, tc.to)
		bad := ""
		if !ok {
			bad = "the route step"
		}
		out = append(out, prRow(check, got, ref, dzRouteSrc, tc.before, bad))
	}
	finish(t, "boat-zeppelin-trip-routes", "Offline boat, zeppelin, orb and tram trips between two zones, by side", out)
}

// ---- bank, mailbox and Auction House ----

func TestOfflineBenchmarkBankMailAuctionHouseGuidance(t *testing.T) {
	bank := func(q, mark, data string, before bool) egCase {
		return egCase{q: q, want: []string{mark}, guide: 1, game: "the data holds no bank slot count or price: none is named from memory, a guide page may be read", src: dzBankSrc, data: data, before: before}
	}
	mail := func(q, data string) egCase {
		return egCase{q: q, want: []string{"Mail:"}, guide: 1, game: "the data holds no mail rule: none is named from memory, a guide page may be read", src: dzMailSrc, data: data}
	}
	auc := func(q, data string) egCase {
		return egCase{q: q, want: []string{"Auction House:"}, guide: 1, game: "the data holds no Auction House price, deposit, cut or duration: none is named from memory, a guide page may be read", src: dzAuctSrc, data: data}
	}
	dzRun(t, "bank-mail-auction-house", "Offline bank, mailbox and Auction House guidance for a leveling player", []egCase{
		bank("How many bank slots do I start with?", "Bag and bank size:", "the dataset holds no bank slot count", false),
		bank("How much does a bank bag slot cost?", "Bag and bank size:", "the dataset holds no bank slot price", false),
		bank("How do I buy more bank bag slots?", "Bag and bank size:", "", false),
		bank("Can I use my bank from anywhere?", "Bank rules:", "", false),
		bank("Can I put quest items in the bank?", "Bank rules:", "", false),
		{q: "Where is the bank in Orgrimmar?", want: []string{"Capital city services:"}, guide: 1, game: "the data holds no bank position: none is named from memory", src: dzCitySrc, data: "the dataset holds no bank or mailbox position"},
		{q: "Where is the mailbox in Stormwind?", want: []string{"Capital city services:"}, guide: 1, game: "the data holds no mailbox position: none is named from memory", src: dzCitySrc, data: "the dataset holds no bank or mailbox position"},
		mail("How long do mails stay in the mailbox?", "the dataset holds no mail expiry"),
		mail("How many items can I attach to one mail?", "the dataset holds no mail attachment limit"),
		mail("Can I mail an item to my alt on the other faction?", ""),
		mail("Do mails to my own characters cost postage?", ""),
		auc("How much of a cut does the Auction House take?", "the dataset holds no Auction House cut"),
		auc("How long can an auction run for?", "the dataset holds no auction duration"),
		auc("Do I need to pay a deposit to list an auction?", ""),
		auc("Is the Auction House shared between Horde and Alliance?", ""),
		auc("Should I sell my green items on the Auction House or to a vendor while leveling?", ""),
		{q: "Can I sell a soulbound item on the Auction House?", want: []string{"Item binding:", "Auction House:"}, guide: 1, game: "a soulbound item cannot be mailed, traded or auctioned; the data holds each item's binding", src: dzAuctSrc},
		{q: "Is the guild bank available at level 1?", want: []string{"Guild:"}, guide: 1, game: "the data holds no guild rule: none is named from memory", src: dzBankSrc},
		{q: "Where do I buy a mace?", not: []string{"Bank rules:", "Mail:", "Auction House:", "Capital city services:"}, game: "a vendor question, no bank, mail or Auction House line", src: dzQuietSrc},
	})
}

// ---- dungeon group roles by class and spec ----

func TestOfflineBenchmarkDungeonGroupRoleByClassAndSpec(t *testing.T) {
	r := func(q, class, line string, before bool) egCase {
		return egCase{q: q, class: class, want: []string{"Class roles:", line}, not: []string{"Race, class and faction access:", "Leveling spec:"}, game: "the class's specs by role, from the advisor's own role table", src: dzRoleSrc, before: before}
	}
	dzRun(t, "dungeon-group-role", "Offline dungeon group roles: which classes and specs tank, heal or deal damage", []egCase{
		r("Can a rogue tank a dungeon?", "ROGUE", "Rogue: no tank spec; no healer spec; damage (", false),
		r("Which priest specs can heal?", "PRIEST", "Priest: no tank spec; healer (Discipline, Holy)", false),
		r("Can a shaman tank?", "SHAMAN", "Shaman: no tank spec; healer (Restoration)", false),
		r("Can a druid tank and heal in dungeons?", "DRUID", "Druid: tank (Feral Combat); healer (Restoration)", false),
		r("Can a paladin tank Scarlet Monastery at level 35?", "PALADIN", "Paladin: tank (Protection); healer (Holy)", false),
		r("Can a hunter heal?", "HUNTER", "Hunter: no tank spec; no healer spec", false),
		r("Is a fury warrior able to tank a dungeon?", "WARRIOR", "Warrior: tank (Protection); no healer spec", false),
		r("Can a feral druid tank Stockade at level 24?", "DRUID", "Druid: tank (Feral Combat)", false),
		r("Which warrior spec tanks?", "WARRIOR", "Warrior: tank (Protection)", false),
		r("Who should tank Deadmines?", "", "Warrior: tank (Protection)", true),
		r("Which classes can tank?", "", "Warrior: tank (Protection)", true),
		r("Which classes can heal a dungeon?", "", "Priest: no tank spec; healer (Discipline, Holy)", true),
		r("Which specs can tank in a leveling dungeon?", "", "Druid: tank (Feral Combat)", true),
		{q: "Is it fine to have two healers in a 5-man dungeon?", want: []string{"Group roles and threat:"}, guide: 1, game: "a five-player dungeon wants a tank, a healer and three damage dealers; the data holds no count of healers", src: dzGroupSrc, before: true},
		{q: "Do I need a tank to run Wailing Caverns?", want: []string{"Group roles and threat:"}, guide: 1, game: "a five-player dungeon wants a tank; the data holds no role count", src: dzGroupSrc},
		{q: "Where do I learn Healing Touch?", not: []string{"Class roles:"}, game: "a spell question, no class role line", src: dzQuietSrc},
	})
}

// ---- enchants a leveling player can make, by slot and skill ----

func TestOfflineBenchmarkEnchantsBySlotAndSkill(t *testing.T) {
	e := func(q string, before bool, want ...string) egCase {
		return egCase{q: q, class: "MAGE", want: want, game: "the Enchanting formulas of the slot with the skill each is learned at, from the recipe rows; no effect", src: dzEnchSrc, before: before}
	}
	dzRun(t, "enchant-slot-skill", "Offline enchants a leveling player can make: the formulas of a slot and the skill each needs", []egCase{
		e("Which bracer enchants can I make with 75 Enchanting?", true, "Enchanting formulas for Bracer:", "Enchant Bracer - Minor Agility (skill 75)"),
		e("What chest enchants does an enchanter learn before skill 100?", true, "Enchanting formulas for Chest:", "Enchant Chest - Lesser Intellect (skill 80)"),
		e("Which weapon enchants are available at skill 90?", true, "Enchanting formulas for Weapon:", "Enchant Weapon - Minor Striking (skill 90)"),
		e("Which enchants can I do at skill 60 on a cloak?", false, "Enchanting formulas for Cloak:", "Enchant Cloak - Minor Resistance (skill 45)", "the next at skill 70 (Enchant Cloak - Minor Protection)"),
		e("Can I enchant my shield at skill 105?", false, "Enchanting formulas for Shield:", "Enchant Shield - Minor Stamina (skill 105)"),
		e("Which Enchant Boots recipes are there?", false, "Enchanting formulas for Boots:", "Enchant Boots - Minor Stamina (skill 125)"),
		e("What boot enchants can I make at 130 Enchanting?", true, "Enchanting formulas for Boots:", "Enchant Boots - Minor Agility (skill 125)"),
		e("What enchants can I make at 100 Enchanting?", true, "Enchanting formulas at skill 100"),
		e("What slots can be enchanted?", true, "Enchanting formulas by slot"),
		e("Can I enchant rings?", false, "Enchanting formulas for Ring: none in the data"),
		e("At what skill do I learn Enchant Cloak - Minor Agility?", false, "Enchant Cloak - Minor Agility: an Enchanting recipe (skill 110)"),
		e("How much skill do I need to put Enchant Bracer - Minor Stamina on?", false, "Enchant Bracer - Minor Stamina: an Enchanting recipe (skill 50)"),
		{q: "What do I need to enchant a two-handed weapon?", class: "MAGE", want: []string{"Enchanting: needs the Runed Copper Rod"}, game: "an enchanter needs a Runed rod to enchant: the first is the Runed Copper Rod", src: dzEnchSrc},
		{q: "Can an enchanter disenchant green items at skill 1?", class: "MAGE", want: []string{"Disenchanting"}, guide: 1, game: "an uncommon armor or weapon can be disenchanted at any Enchanting skill from 1", src: dzEnchSrc},
		{q: "What enchant is best for my level 30 weapon?", class: "MAGE", want: []string{"Enchants and gems:"}, game: "the data holds no enchant effect or ranking: none is named as best from memory", src: dzEnchFxSrc},
		{q: "Where do I buy a mace?", class: "MAGE", not: []string{"Enchanting formulas"}, game: "a vendor question, no enchant list", src: dzQuietSrc},
	})
}
