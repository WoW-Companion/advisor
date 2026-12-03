package paths_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline resistance benchmark: what the advisor puts before the model when a player asks about elemental resistance: how much of a school a raid fight asks for (Molten Core, Onyxia, Blackwing Lair, Ahn'Qiraj, Naxxramas),
// which armor gives it, which potion and enchant, how a resistance works (the cap, a partial resist, what a level difference does, whether it stacks with armor), what a boss resists or is immune to, and the resistance auras,
// totems and buffs, beside the dataset's rows and the game, with no network. The dataset holds the resistance an armor piece carries (items.stat_types 51 to 56 with an amount), the Alchemy recipes of the protection
// potions and the Enchanting formulas of the resistance enchants, and each resistance spell's name, rank and level (class_spells). It holds no resistance a fight asks for, no formula, cap or partial resist rule, no resistance
// or immunity of a boss, no effect of an aura, totem or buff and no amount a potion absorbs, so a case that asks for one of those checks that the advisor says so, gives only the game's own rule where it has one and lets the
// model read a guide page. The game column is general game knowledge, qualitative except the one rule the advisor itself states (a resistance lowers damage of its own school as an average with a 75% ceiling, reached at
// five resistance per level of the attacker); no browser was used. A difference the dataset's gap causes is a data finding, marked "(data)". A row marked "before" gave the model no line, a line for the wrong thing or no guide
// lookup before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rzGearSrc   = "dataset items (class_id 4 armor; stat types 51 fire, 52 frost, 54 shadow, 55 nature, 56 arcane with an amount, slot, required level, class limit mask); no fight's resistance target or cap; game: the Forever raid guides (Molten Core, Onyxia, Ahn'Qiraj, Naxxramas)"
	rzRuleSrc   = "dataset: no resistance formula, cap, partial resist or level rule; game: Warcraft Wiki Resistance (average mitigation capped at 75%, five resistance per attacker level)"
	rzPotionSrc = "dataset recipes (Alchemy: protection and resistance potions with skill) and items (required level, binding, price; no effect, amount or duration); game: Warcraft Wiki Protection potions, the Forever Alchemy guides"
	rzBossSrc   = "dataset instance_bosses (name, order and mode only: no resistance, immunity or ability); game: the Forever raid guides and Warcraft Wiki boss pages"
	rzSpellSrc  = "dataset class_spells (name, rank and level of Fire, Frost and Nature Resistance Totem, Fire, Frost and Shadow Resistance Aura, Shadow Protection, Aspect of the Wild, Mark of the Wild; no effect, amount or range); game: Warcraft Wiki and the Forever class guides"
	rzQuietSrc  = "no such question: the line must not be added"

	rzGearLine  = "Resistance gear (items class 4;"
	rzNoFigure  = "no resistance a boss or raid asks for, no resistance cap or per-fight target"
	rzRuleLine  = "Resistance rules:"
	rzRuleText  = "75% ceiling"
	rzBuffLine  = "Resistance auras, totems and buffs:"
	rzPotLine   = "Resistance potions (Alchemy recipes"
	rzBossLine  = "Boss abilities and strategy:"
	rzBossNone  = "no boss ability, spell, phase, enrage timer, health or resistance for any boss"
	rzTotemLine = "Class reagents, soul shards, totems and rituals:"
	rzSpellLine = "Class spell levels (class_spells:"
	rzStanceLn  = "Stances, auras, blessings and shapeshift forms:"
)

// rzStore reads the consumables snapshot (the protection potions, their recipes and the enchant formulas), the class spells of the usability snapshot and every other table as ptxStore does, and the armor with resistances of
// the gating, items, usability and recipe-learn snapshots beside the consumables' items.
type rzStore struct {
	base  store.DataStore
	extra []store.DataStore
}

func (s rzStore) Get(table string, id int64) (store.Row, error) {
	r, err := s.base.Get(table, id)
	if err == nil || table != "items" {
		return r, err
	}
	for _, e := range s.extra {
		if r, err2 := e.Get(table, id); err2 == nil {
			return r, nil
		}
	}
	return r, err
}

func (s rzStore) Filter(table string, rg ...store.Range) ([]store.Row, error) {
	rows, err := s.base.Filter(table, rg...)
	if table != "items" {
		return rows, err
	}
	seen := map[int64]bool{}
	for _, r := range rows {
		seen[num(r["id"])] = true
	}
	for _, e := range s.extra {
		more, err2 := e.Filter(table, rg...)
		if err2 != nil {
			continue
		}
		for _, r := range more {
			if id := num(r["id"]); !seen[id] {
				seen[id] = true
				rows = append(rows, r)
			}
		}
	}
	return rows, err
}

func (s rzStore) SearchName(table, text string, limit int) ([]store.Row, error) {
	rows, err := s.base.SearchName(table, text, limit)
	if table != "items" || len(rows) >= limit {
		return rows, err
	}
	seen := map[int64]bool{}
	for _, r := range rows {
		seen[num(r["id"])] = true
	}
	for _, e := range s.extra {
		more, err2 := e.SearchName(table, text, limit)
		if err2 != nil {
			continue
		}
		for _, r := range more {
			if id := num(r["id"]); !seen[id] && len(rows) < limit {
				seen[id] = true
				rows = append(rows, r)
			}
		}
	}
	return rows, err
}

var (
	rzOnce  sync.Once
	rzCache store.DataStore
)

func rzStoreOnce() store.DataStore {
	rzOnce.Do(func() {
		src := func(dirs ...string) store.DataStore {
			var m ptxMix
			for _, d := range dirs {
				m = append(m, store.DirSource(d))
			}
			return store.New(m)
		}
		rzCache = rzStore{
			base:  src(consDir, usabDir, "../../testdata/places_snapshot", "../../testdata/world_snapshot", "../../testdata/advice_snapshot"),
			extra: []store.DataStore{src("../../testdata/gating_snapshot"), src("../../testdata/items_snapshot"), src(usabDir), src("../../testdata/recipelearn_snapshot")},
		}
	})
	return rzCache
}

// rzFacts is every facts line the advisor adds for a resistance question, for a level 60 character of the class, in the order the ask path adds them.
func rzFacts(q, class string) string {
	c := ieChar(60)
	if class != "" {
		c.Class = class
	}
	ds := rzStoreOnce()
	var parts []string
	for _, f := range []string{ask.ItemTooltipFacts(ds, q), ask.ConsumableFacts(ds, q), ask.BossLootFacts(ds, q), ask.LimitFacts(q), ask.MaterialUseFacts(ds, q), ask.SpellFacts(c, ds, q), ask.EffectFacts(c, ds, q), ask.StatFacts(ds, q), ask.ResistanceGearFacts(c, ds, q), ask.ResistanceTopicFacts(ds, q)} {
		if f != "" {
			parts = append(parts, f)
		}
	}
	return strings.Join(parts, "\n")
}

func rzRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, rzFacts, area, title, cases)
}

// rzNeed is a question for the resistance a raid or boss asks for: the gear line says the data holds none, gives the game's rule and lists no piece, and a guide page may be read.
func rzNeed(q, game string) egCase {
	return egCase{q: q, want: []string{rzGearLine, rzNoFigure, "five resistance per level"}, not: []string{"Mitigation and avoidance:", "Stack size:", "Fire resistance:", "Nature resistance:"}, guide: 1, game: game, src: rzGearSrc, data: "the dataset holds no resistance a fight asks for", before: true}
}

func TestOfflineBenchmarkResistanceRequirement(t *testing.T) {
	rzRun(t, "resistance-requirement", "Offline resistance requirement: how much of which school a raid fight asks for", []egCase{
		rzNeed("How much fire resistance do I need for Molten Core?", "fire resistance for the Molten Core fights, the amount in the Forever raid guide"),
		rzNeed("How much fire resistance do I need for Ragnaros?", "Ragnaros is a fire fight; the guide gives the amount"),
		rzNeed("What resistances do I need for Naxxramas?", "the raid's wings ask for different schools (frost for Sapphiron and Kel'Thuzad)"),
		rzNeed("Do I need resistance for Blackwing Lair?", "some Blackwing Lair fights ask for a school, the guide names them"),
		rzNeed("Should I stack shadow resistance for Nefarian?", "the guide says whether a school is worth stacking for the fight"),
		rzNeed("How much nature resistance do I need for Princess Huhuran?", "Huhuran is a nature fight, the guide gives the amount"),
		rzNeed("How much frost resistance for Sapphiron?", "Sapphiron is a frost fight, the guide gives the amount"),
		rzNeed("Is nature resistance worth it for Ahn'Qiraj?", "a nature school fight in the temple, the guide says how much"),
		rzNeed("Is fire resistance needed for Onyxia?", "Onyxia's breath is fire, the guide gives the amount"),
	})
}

func TestOfflineBenchmarkResistanceGearSlots(t *testing.T) {
	g := func(q, class, want, game string, before bool) egCase {
		return egCase{q: q, class: class, want: []string{rzGearLine, rzNoFigure, want}, guide: 1, game: game, src: rzGearSrc, before: before}
	}
	rzRun(t, "resistance-gear-slots", "Offline resistance gear: the piece for the slot and school asked, and the named piece's own value", []egCase{
		g("What frost resistance cloak can I get?", "WARRIOR", "for the back slot", "a cloak with frost resistance, listed by the back slot only", true),
		func() egCase {
			c := g("What frost resistance cloak can I get?", "WARRIOR", "Frostwolf Legionnaire's Cloak (back", "the dataset's cloak with frost resistance", true)
			c.not = []string{"Volcanic Shoulders (shoulder"}
			return c
		}(),
		g("Which boots give fire resistance?", "WARRIOR", "for the feet slot", "fire resistance boots, listed by the feet slot only", true),
		func() egCase {
			c := g("Which boots give fire resistance?", "WARRIOR", "Dark Iron Boots (feet", "the dataset's feet pieces with fire resistance", false)
			c.not = []string{"Flarecore Gloves (hands"}
			return c
		}(),
		g("What fire resistance gloves are there?", "MAGE", "Flarecore Gloves (hands", "Flarecore Gloves carry fire resistance", true),
		g("Best fire resistance helm?", "WARRIOR", "Dark Iron Helm (head", "fire resistance helms of the dataset", false),
		g("Is there a fire resistance belt?", "WARRIOR", "for the waist slot", "fire resistance belts, by the waist slot", true),
		g("Best fire resistance gear for Molten Core?", "WARRIOR", "Fire resistance:", "fire resistance pieces for the raid; the target is in the guide", false),
		g("What shadow resistance neck piece is there?", "WARRIOR", "for the neck slot", "the shadow resistance pieces for the neck slot", true),
		{q: "How much fire resistance does [Flarecore Gloves] give?", class: "MAGE", want: []string{"Flarecore Gloves: +14 Intellect, +10 Stamina, +25 Fire Resistance", rzGearLine}, guide: 1, game: "Flarecore Gloves carry a fire resistance amount the item's own row gives", src: rzGearSrc, before: false},
		{q: "Is there arcane resistance gear for the Ruins of Ahn'Qiraj?", class: "WARRIOR", want: []string{rzGearLine, "Arcane resistance: Wizardweave Turban (head, cloth, +18, needs level 56"}, guide: 1, game: "arcane resistance armor of Tailoring and Leatherworking, the Wizardweave and Chimeric pieces", src: rzGearSrc},
	})
}

func TestOfflineBenchmarkResistancePotions(t *testing.T) {
	p := func(q, want, game string, before bool) egCase {
		return egCase{q: q, want: []string{rzPotLine, want, "no amount of damage a potion absorbs"}, not: []string{rzSpellLine}, guide: 1, game: game, src: rzPotionSrc, before: before}
	}
	rzRun(t, "resistance-potions", "Offline resistance potions: which exist, what they need and what the data holds of their effect", []egCase{
		p("What resistance potions are there?", "Greater Fire Protection Potion (Alchemy skill 290, needs level 48)", "the protection potions of each school, lesser and greater", true),
		p("Is there a Holy Protection Potion?", "Holy Protection Potion (Alchemy skill 100", "a Holy Protection Potion exists beside the five schools'", true),
		p("Where do I get a Greater Shadow Protection Potion?", "Greater Shadow Protection Potion (Alchemy skill 290", "an Alchemy potion, no priest spell", true),
		p("Which potion gives fire resistance?", "Fire Protection Potion (Alchemy skill 165", "the Fire Protection Potion and its greater rank", true),
		p("What is the Greater Fire Protection Potion?", "Greater Fire Protection Potion (Alchemy skill 290", "a greater protection potion of fire", true),
		p("Is the Greater Fire Protection Potion worth it for Ragnaros?", "Greater Fire Protection Potion (Alchemy skill 290", "a potion that takes fire damage, the fight's guide says when", true),
		p("What does the Greater Nature Protection Potion do?", "Greater Nature Protection Potion (Alchemy skill 290", "it takes a set amount of nature damage for a time", true),
		p("What does the Greater Arcane Protection Potion do?", "Greater Arcane Protection Potion (Alchemy skill 290", "a protection potion for arcane damage", true),
		{q: "What level do I need for the Greater Frost Protection Potion?", want: []string{"Greater Frost Protection Potion: requires level 48", "made with Alchemy at skill 290"}, not: []string{rzSpellLine}, game: "a level 48 potion made at Alchemy 290", src: rzPotionSrc},
		{q: "How long does a Frost Protection Potion last?", want: []string{"Potions, elixirs and flasks:", rzPotLine}, not: []string{rzSpellLine}, guide: 1, game: "a potion's duration is in a guide page", src: rzPotionSrc, data: "the dataset holds no potion duration", before: true},
		{q: "How do I make a Greater Fire Protection Potion?", want: []string{"made with Alchemy at skill 290", "1 Crystal Vial"}, game: "an Alchemy recipe at skill 290", src: rzPotionSrc},
		{q: "What level is Enchant Cloak - Lesser Fire Resistance?", want: []string{"Enchant Cloak - Lesser Fire Resistance: an Enchanting recipe (skill 125)"}, not: []string{rzGearLine}, game: "an Enchanting formula at skill 125", src: rzPotionSrc},
		{q: "Which enchant gives fire resistance on a cloak?", want: []string{"Enchant Cloak - Lesser Fire Resistance"}, not: []string{rzGearLine}, guide: 1, game: "the cloak's fire resistance enchants, whose amounts are in a guide page", src: rzPotionSrc, data: "the dataset holds no enchant amount", before: true},
	})
}

func TestOfflineBenchmarkBossResistance(t *testing.T) {
	b := func(q, game string, before bool) egCase {
		return egCase{q: q, want: []string{rzBossLine, rzBossNone}, guide: 1, game: game, src: rzBossSrc, data: "the dataset holds no boss resistance or immunity", before: before}
	}
	rzRun(t, "boss-resistance", "Offline boss resistance: what a boss resists, is immune to and which spells land", []egCase{
		b("Is Ragnaros immune to fire?", "Ragnaros is immune to fire damage; the guide names the fire immune bosses", true),
		b("Does Onyxia have fire immunity?", "Onyxia takes fire damage in the fight; the guide says which schools she resists", true),
		b("What is Onyxia's fire resistance?", "the boss's resistance is in the guide, not the data", false),
		b("What resistance does Chromaggus have?", "each Chromaggus brood is tied to a school; the guide has them", true),
		b("Which bosses are immune to nature damage?", "the guides list the nature immune creatures", false),
		b("Which bosses are immune to frost?", "the guides list the frost immune creatures", true),
		b("Is Sapphiron immune to fire?", "a frost dragon whose fire resistance is in the guide", true),
		b("Can I use fire spells on Ragnaros?", "fire spells do no damage to Ragnaros", false),
		func() egCase {
			c := b("Can a level 60 resist a level 63 boss spell?", "a level 60 can resist a boss spell in part or in full; the resistance rule line says how", true)
			c.want = append(c.want, rzRuleLine, "five resistance per level")
			return c
		}(),
		{q: "Which fire spells can be resisted?", want: []string{"Spell schools and resistances:", rzRuleLine}, guide: 1, game: "fire spells are resisted by a target's fire resistance; the school of a spell is in a guide", src: rzBossSrc, data: "the dataset holds no spell school", before: true},
	})
}

func TestOfflineBenchmarkResistanceRules(t *testing.T) {
	r := func(q, game string, not ...string) egCase {
		return egCase{q: q, want: []string{rzRuleLine, rzRuleText, "five resistance per level", "315 against a level 63 boss"}, not: append([]string{"Mitigation and avoidance:", "Stack size:", "Combat ratings and caps:"}, not...), guide: 1, game: game, src: rzRuleSrc, data: "the dataset holds no resistance formula or cap", before: true}
	}
	rzRun(t, "resistance-rules", "Offline resistance rules: the cap, a partial resist, the level difference and how it stacks with armor", []egCase{
		r("What is the resistance cap at level 60?", "five resistance per level of the attacker: 315 against a level 63 boss"),
		r("What is the resistance cap?", "a 75% ceiling on the average reduction, reached at five resistance per attacker level"),
		r("How does resistance reduce damage?", "an average reduction of the school's damage with a 75% ceiling"),
		r("What is a partial resist?", "a hit that is reduced by a share instead of resisted in full"),
		r("Does resistance stack with armor?", "armor lowers physical damage, a resistance its own magic school's; they do not replace each other"),
		r("What does resistance do to a spell hit?", "it lowers the damage of a spell of its school as an average"),
		r("How much damage does 315 fire resistance prevent?", "up to the 75% average at the level 63 cap"),
		r("Does fire resistance reduce physical damage?", "no: armor lowers Physical damage, a resistance its own school's"),
		r("Does the Shadow Resistance Aura reduce shadow damage?", "the aura adds shadow resistance, which lowers shadow damage as an average"),
		{q: "Does armor reduce spell damage?", want: []string{"Mitigation and avoidance:"}, not: []string{rzRuleLine}, guide: 1, game: "armor lowers Physical damage only: the mitigation line, no resistance rule", src: rzQuietSrc},
		{q: "How does armor reduce damage?", want: []string{"Mitigation and avoidance:"}, not: []string{rzRuleLine}, guide: 1, game: "the armor mitigation line, no resistance rule", src: rzQuietSrc},
		{q: "Is a stun resistance enchant any good?", not: []string{rzRuleLine, rzGearLine}, game: "a stun resistance is no school's resistance: no resistance line", src: rzQuietSrc},
	})
}

func TestOfflineBenchmarkResistanceAurasTotemsBuffs(t *testing.T) {
	a := func(q, game string, extra ...string) egCase {
		return egCase{q: q, want: append([]string{rzBuffLine, "no effect for a resistance spell"}, extra...), not: []string{rzSpellLine, "Stack size:"}, guide: 1, game: game, src: rzSpellSrc, data: "the dataset holds no spell effect or amount", before: true}
	}
	rzRun(t, "resistance-auras-totems", "Offline resistance auras, totems and buffs: what each gives and when a class learns it", []egCase{
		a("What does the Frost Resistance Totem do?", "it raises the party's frost resistance", rzTotemLine),
		a("How much resistance does the Frost Resistance Totem give?", "an amount by rank, in the guide"),
		a("Is Fire Resistance Totem worth it?", "a shaman's fire resistance for a fire fight, the guide says when"),
		a("Does Fire Resistance Totem work on the whole raid?", "it reaches the shaman's party only", rzTotemLine),
		a("Does Fire Resistance Aura stack with Fire Resistance Totem?", "the guide says whether an aura and a totem add", rzTotemLine),
		a("What does Aspect of the Wild give?", "a hunter's aspect that raises nature resistance"),
		a("What is Shadow Protection for priests?", "a priest buff that raises shadow resistance"),
		a("What does Shadow Resistance Aura do?", "a paladin aura that raises shadow resistance", rzStanceLn),
		{q: "What level is Frost Resistance Aura?", want: []string{rzSpellLine, "Frost Resistance Aura (paladin): Rank 1 level 32"}, not: []string{rzBuffLine}, game: "the paladin learns Frost Resistance Aura at level 32", src: rzSpellSrc},
		{q: "When do shamans learn Nature Resistance Totem?", want: []string{rzSpellLine, "Nature Resistance Totem (shaman): Rank 1 level 30"}, not: []string{rzBuffLine}, game: "the shaman learns the totem at level 30", src: rzSpellSrc},
		{q: "At what level do paladins learn Shadow Resistance Aura?", want: []string{rzSpellLine, "Shadow Resistance Aura (paladin): Rank 1 level 28"}, not: []string{rzBuffLine}, game: "the paladin learns the aura at level 28", src: rzSpellSrc},
		{q: "At what level do priests learn Prayer of Shadow Protection?", want: []string{rzSpellLine, "Prayer of Shadow Protection (priest): level 56"}, not: []string{rzBuffLine}, game: "the priest learns the prayer at level 56", src: rzSpellSrc},
		{q: "When does a hunter learn Aspect of the Wild?", want: []string{rzSpellLine, "Aspect of the Wild (hunter): Rank 1 level 46"}, not: []string{rzBuffLine}, game: "the hunter learns the aspect at level 46", src: rzSpellSrc},
		{q: "Can I cast Mark of the Wild in combat?", not: []string{rzBuffLine, rzRuleLine}, game: "a combat question, no resistance line", src: rzQuietSrc},
		{q: "Which race has nature resistance?", want: []string{"Racial traits:"}, not: []string{rzGearLine}, guide: 1, game: "a racial trait, no gear question", src: rzQuietSrc, data: "the dataset holds no racial trait"},
		{q: "Do Night Elves have nature resistance?", want: []string{"Racial traits:"}, not: []string{rzGearLine}, guide: 1, game: "a racial trait, no gear question", src: rzQuietSrc, data: "the dataset holds no racial trait", before: true},
	})
}
