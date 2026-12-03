package paths_test

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
)

// The offline armor mitigation, dodge, parry, block, glancing blow, miss chance, crit chance and diminishing returns recheck: what the advisor puts in front of the model to questions about how much damage armor takes off,
// how often a hit is dodged, parried or blocked and which classes can, what glancing and crushing blows are, how likely a target of another level is to miss or crit, what crit chance a point of agility gives and how a
// boss suppresses crits, and how crowd control diminishes, beside the dataset (items.armor and the Defense, Dodge, Parry, Block and Crit stat amounts of an item; class_spells, which has Shield Block and no Parry, Dodge or Block
// passive) and the game's values (the Forever class and tank guides and the Warcraft Wiki pages Armor, Dodge, Parry, Block, Glancing blow, Miss, Critical strike and Diminishing returns the earlier benchmarks cite; no
// browser was used). The dataset holds an item's amounts and no formula, chance, cap or class list, so a question it cannot answer must carry the line that says so (and the one rule every attacker shares) and let the model
// read a guide page; a figure the game has and the dataset lacks is marked "(data)". A row marked "before" gave the model no line, the wrong line or no guide lookup before the fix. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	maArmorSrc  = "dataset items.armor (an item's own armor value; no damage reduction formula, cap or target armor); game: Warcraft Wiki Armor (reduction from the attacker's level, capped at 75%, Physical damage only), the Forever tank guides"
	maAvoidSrc  = "dataset items.stats (stat types Dodge, Parry, Block, Defense: amounts only), class_spells (Shield Block; no Parry, Dodge or Block row); game: Warcraft Wiki Dodge, Parry, Block, the Forever tank and class guides"
	maTableSrc  = "dataset: no attack table, glancing or crushing blow rule; game: Warcraft Wiki Glancing blow, Crushing blow, Attack table, the Forever tank guides"
	maMissSrc   = "dataset items.stats (hit amounts only: no miss chance by level difference); game: Warcraft Wiki Miss, the Forever class guides' hit tables"
	maCritSrc   = "dataset items.stats (crit amounts only: no base crit chance, no crit per point, no suppression); game: Warcraft Wiki Critical strike, Crit suppression, the Forever class guides"
	maDRSrc     = "dataset class_spells (which class learns each crowd control spell; no category or reset time); game: Warcraft Wiki Diminishing returns, the Forever PvP guides"
	maQuietSrc  = "no such question: the line must not be added"
	maMark      = "Mitigation and avoidance:"
	maNoFigure  = "give no percentage, formula, cap or class list from memory"
	maCombat    = "Combat ratings and caps:"
	maCCMark    = "Crowd control and diminishing returns:"
	maRaceClass = "Race, class and faction access:"
)

func maRun(t *testing.T, area, title string, cases []egCase) {
	t.Helper()
	egRunWith(t, efFacts, area, title, cases)
}

// maAsk is a question the mitigation line answers, with the markers a guide may fill.
func maAsk(q, game, src string, data string, not ...string) egCase {
	return egCase{q: q, want: []string{maMark, maNoFigure}, not: append([]string{"Stack size:"}, not...), guide: 1, game: game, src: src, data: data, before: true}
}

// TestOfflineBenchmarkArmorMitigation: how much damage armor takes off, its cap, what lowers a target's armor and whether armor works against spells: the dataset holds an item's armor and no reduction, so the line says so and
// gives the game's one rule (Physical damage only, capped at 75%). Before the fix none of these carried a line or a guide lookup.
func TestOfflineBenchmarkArmorMitigation(t *testing.T) {
	const noRed = "the dataset holds no damage reduction formula"
	a := func(q, game, data string) egCase { return maAsk(q, game, maArmorSrc, data) }
	maRun(t, "armor-mitigation", "Offline armor mitigation: damage reduction, its cap and what lowers armor", []egCase{
		a("How much damage reduction does armor give at level 60?", "a percent from the armor and the attacker's level", noRed),
		a("How does armor reduce damage?", "armor reduces Physical damage by a percent that falls as the attacker's level rises", ""),
		a("What is the armor cap?", "the damage armor takes off is capped at 75%", ""),
		a("What is the maximum armor damage reduction?", "75%", ""),
		a("How much does 3000 armor reduce physical damage at level 60?", "the percent from the published formula for the attacker's level", noRed),
		a("What is the formula for armor mitigation?", "the published formula, armor over armor plus a level term", noRed),
		a("Does armor work against bosses?", "armor reduces a boss's Physical hits too", ""),
		a("How much armor reduction does Sunder Armor give?", "each stack lowers the target's armor by a set amount", "the dataset holds no armor a debuff takes off"),
		a("How much does Faerie Fire reduce armor?", "the amount its tooltip gives for the rank", "the dataset holds no armor a debuff takes off"),
		{q: "Does armor reduce spell damage?", want: []string{maMark, "armor reduces Physical damage only and never spell damage"}, guide: 1, game: "armor does not reduce spell damage", src: maArmorSrc, before: true},
		{q: "What is the armor damage reduction limit?", want: []string{maMark, "capped at 75%"}, guide: 1, game: "75% of the Physical damage", src: maArmorSrc, before: true},
	})
}

// TestOfflineBenchmarkAvoidance: dodge, parry and block: how likely each is, what a point of agility or defense adds, what block value is, which classes can use each and whether one can be done while stunned or from behind.
func TestOfflineBenchmarkAvoidance(t *testing.T) {
	const noChance = "the dataset holds no avoidance chance"
	const noClass = "the dataset holds no list of which classes dodge, parry or block"
	a := func(q, game, data string, not ...string) egCase { return maAsk(q, game, maAvoidSrc, data, not...) }
	maRun(t, "avoidance", "Offline dodge, parry and block", []egCase{
		a("What is the base dodge chance?", "a base chance by class that agility raises", noChance),
		a("How much dodge does a rogue have?", "the class's base dodge plus its agility", noChance),
		a("How much parry do I have as a warrior?", "the class's base parry plus any parry from gear", noChance),
		a("Can a druid parry?", "a druid dodges and can neither parry nor block", noClass),
		a("Can a rogue block?", "a rogue dodges and parries and carries no shield", noClass),
		a("Can a mage dodge?", "every class dodges", noClass),
		a("Which classes can block?", "the classes that carry a shield", noClass, maRaceClass),
		a("Which classes can parry?", "the classes with the Parry ability", noClass, maRaceClass),
		a("How does block work?", "a blocked hit loses the block value in damage", noChance),
		a("What does block value do?", "each block takes the block value off the hit", noChance),
		a("What is block chance for a paladin with a shield?", "a base chance plus the shield's block rating and defense", noChance),
		a("Can I be hit from behind and still parry?", "a hit from behind cannot be parried, dodged or blocked", noChance),
		a("Can I dodge while stunned?", "a stunned player does not dodge, parry or block", noChance, maCCMark),
		a("Do dodge and parry have diminishing returns?", "Classic has no diminishing returns on a avoidance stat", noChance, maCCMark),
		a("How much does 10 defense skill give?", "each defense point lowers the chance to be hit, crit or crushed by a set amount", "the dataset holds no defense skill effect"),
		a("Does defense skill reduce chance to be hit?", "defense above the attacker's level lowers the chance to be hit", "the dataset holds no defense skill effect"),
	})
}

// TestOfflineBenchmarkGlancingCrushingMiss: glancing and crushing blows, the attack table, the chance for a target of another level to miss, hit or crit, and the miss chance a hit rating covers: the first four got no line before,
// the miss chance and hit questions carried the combat rating line already.
func TestOfflineBenchmarkGlancingCrushingMiss(t *testing.T) {
	g := func(q, game, data string) egCase { return maAsk(q, game, maTableSrc, data) }
	miss := func(q, game string) egCase {
		return egCase{q: q, want: []string{maCombat, "no miss chance by level difference"}, not: []string{"Stack size:"}, guide: 1, game: game, src: maMissSrc, data: "the dataset holds no miss chance by level difference"}
	}
	maRun(t, "glancing-crushing-miss", "Offline glancing blows, crushing blows, the attack table and miss chance", []egCase{
		g("What is the glancing blow chance?", "a melee attack against a higher level target may glance for reduced damage", "the dataset holds no glancing blow rule"),
		g("How much damage do glancing blows do?", "a glancing blow's reduction depends on weapon skill against the target's defense", "the dataset holds no glancing blow rule"),
		g("How does weapon skill affect glancing blows?", "more weapon skill lowers the glancing penalty", "the dataset holds no glancing blow rule"),
		g("How do crushing blows work?", "a higher level creature's melee may crush for 150% against a tank with low defense", "the dataset holds no crushing blow rule"),
		g("How much defense do I need to avoid crushing blows?", "no crushing blow against a tank above a defense value", "the dataset holds no defense figure"),
		g("What is the attack table?", "the order the game rolls a melee attack: miss, dodge, parry, glance, block, crit, crush, hit", "the dataset holds no attack table"),
		g("What is the chance to be missed by a boss as a tank?", "a boss's chance to miss rises with the tank's defense", "the dataset holds no miss chance"),
		miss("What is the miss chance against a level 63 boss?", "the melee miss chance against a boss three levels higher"),
		miss("What is the melee miss chance against a boss?", "the miss chance against a higher level target"),
		miss("What is the spell miss chance against a boss?", "the spell miss chance against a higher level target"),
		miss("What is the dual wield miss chance?", "a dual wielder adds a miss penalty to both hands"),
		miss("What is the miss chance when attacking a higher level enemy?", "a higher level target is missed more often"),
		miss("How much hit do I need against a level 63 mob?", "the hit cap against a boss three levels higher"),
	})
}

// TestOfflineBenchmarkCritChance: the crit chance a class has, what a point of agility or intellect gives, how a boss suppresses crits and how likely a boss is to crit: the dataset holds the crit an item carries and no chance.
func TestOfflineBenchmarkCritChance(t *testing.T) {
	const noCrit = "the dataset holds no crit chance or crit per point"
	c := func(q, game string) egCase { return maAsk(q, game, maCritSrc, noCrit) }
	maRun(t, "crit-chance", "Offline crit chance, crit per point and crit suppression", []egCase{
		c("What is the base crit chance?", "a base chance by class and level that agility raises"),
		c("How much crit does agility give?", "points of agility per percent of crit, by class and level"),
		c("How much crit does 20 agility give a rogue?", "points of agility per percent of crit, by class and level"),
		c("What is crit suppression?", "a target of a higher level is crit less often, the chance falling per level of difference"),
		c("How does crit suppression work for a boss?", "a boss three levels higher cuts the crit chance by a set amount"),
		c("What is the chance to be crit by a boss?", "a boss crits a low defense tank at a set chance"),
		c("What is the crit chance of a level 60 warrior?", "a base chance plus agility and gear"),
		c("What is spell crit chance?", "a base chance plus intellect and gear"),
		c("How much spell crit does intellect give?", "points of intellect per percent of spell crit, by class"),
		{q: "What is the crit cap?", want: []string{maCombat, "Say so"}, not: []string{"Stack size:"}, guide: 1, game: "a crit cap the combat rating line covers", src: maCritSrc, data: "the dataset holds no crit cap"},
		{q: "What is the parry cap?", want: []string{maCombat, "Say so"}, guide: 1, game: "a parry cap the combat rating line covers", src: maAvoidSrc, data: "the dataset holds no parry cap"},
	})
}

// TestOfflineBenchmarkResistanceAndDiminishing: how a resistance reduces damage, how crowd control diminishes and the questions that keep other lines: resistance gear, armor types, a mage's Ice Block, a gem or talent for crit.
func TestOfflineBenchmarkResistanceAndDiminishing(t *testing.T) {
	cc := func(q, game string) egCase {
		return egCase{q: q, want: []string{maCCMark, "no diminishing returns category or reset time"}, not: []string{maMark}, guide: 1, game: game, src: maDRSrc}
	}
	rr := func(q, game string) egCase { // the resistance rule line carries the game's rule, and the armor-laden mitigation line is not added
		return egCase{q: q, want: []string{"Resistance rules:", "75% ceiling"}, not: []string{maMark}, guide: 1, game: game, src: maAvoidSrc, data: "the dataset holds no resistance rule", before: true}
	}
	no := func(q, game string, not ...string) egCase {
		return egCase{q: q, not: append([]string{maMark}, not...), game: game, src: maQuietSrc}
	}
	maRun(t, "resist-diminishing-quiet", "Offline resistance, diminishing returns and the questions that are no mitigation question", []egCase{
		rr("What is the resistance cap?", "a resistance lowers magic damage by a partial amount, capped by the attacker's level"),
		rr("How does resistance reduce damage?", "a resistance gives a chance of a partial resist"),
		cc("Do diminishing returns apply to stuns?", "stuns share a category and each stun on a player is shorter"),
		cc("How long is the diminishing returns reset?", "the category resets after a set time without a hit"),
		cc("How much does a second Polymorph get reduced by diminishing returns?", "the second effect on a player is shorter"),
		cc("Do Fear and Death Coil share diminishing returns?", "the categories are on the Forever PvP guides"),
		no("What armor type can a rogue wear?", "an armor type question: the proficiency line's", "Armor kits:"),
		no("Does a mage get Ice Block at level 30?", "a mage ability's level: the spell line's"),
		no("Which gem gives crit chance?", "a gem for crit: the item rows'"),
		no("Which enchant gives crit chance on gloves?", "an enchant for crit: the enchant line's"),
		no("What gear gives dodge for a tank?", "tank gear: the item rows' and the gear line's"),
		no("How much fire resistance do I need for Molten Core?", "a resistance gear question: the resistance rows'"),
		no("Where can I buy a leather armor kit?", "an armor kit: the kit line's"),
		no("How do I dodge the lava in Molten Core?", "a boss mechanic, no avoidance stat"),
		no("What stats should a warrior tank prioritise?", "a stat priority: the combat rating line's"),
	})
}

// TestMitigationLineWording guards the one rule the line gives for every attacker: armor takes Physical damage only, and the damage it removes is capped at 75%.
func TestMitigationLineWording(t *testing.T) {
	got := ask.LimitFacts("What is the armor cap?")
	for _, w := range []string{"Physical damage only", "never spell damage", "capped at 75%"} {
		if !strings.Contains(got, w) {
			t.Errorf("mitigation line lacks %q", w)
		}
	}
}
