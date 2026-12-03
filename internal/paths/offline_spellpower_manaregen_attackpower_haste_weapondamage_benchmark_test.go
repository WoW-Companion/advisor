package paths_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// The offline spell power, healing power, mana regeneration, attack power, haste and weapon damage benchmark: what the advisor puts in front of the model when a player asks how spell power or bonus healing
// scales a spell, how Spirit and mana per five seconds regenerate mana, what a point of Strength or Agility gives in attack power, what haste does, or what a weapon's damage, speed and DPS are, beside the
// dataset's item rows (the amount of each stat an item carries; a weapon's damage range and speed) and the guides (the Forever guides the earlier benchmarks cite: no page was read for this run), with no
// network. The dataset holds the amounts an item carries and a weapon's damage range and speed, and nothing of how the game uses them: no spell coefficient, no regeneration rule, no attack power per point,
// no haste conversion (class_spells names a spell, its rank and its level only). A question about one of those gets the line that says so, no figure from memory, and a guide page the model may read
// (ask.GuideLookup); a question that links an item by [name] gets the figures on its row, worked out here from the row itself. A game value the dataset lacks is marked "(data)". A row marked "before" gave the
// model no line, a wrong one, or no guide page before the fix. make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	swPowerSrc  = "dataset items.stats (stat 41 Spell Healing Done, 42 Spell Damage Done, 45 Spell Power: the amount an item carries); class_spells (spell name, rank and level only): no coefficient, no spell damage or healing; guides: a coefficient and a healing target are guide values"
	swRegenSrc  = "dataset items.stats (stat 6 Spirit, 43 Mana Regeneration: the amount an item carries); no regeneration rule, five-second rule or tick size; guides: the five-second rule and Spirit's regeneration are guide values"
	swAPSrc     = "dataset items.stats (stat 38 Attack Power, 39 Ranged Attack Power, Strength, Agility: the amount an item carries); no attack power per point by class or form; guides: the attack power each point gives is a guide value"
	swHasteSrc  = "dataset items.speed_ms (a weapon's speed), items.stats (stat 28 to 30 and 36 Haste Rating where an item has one); no haste conversion, buff or proc rule; guides: what haste does is a guide value"
	swWeaponSrc = "dataset items.dmg_min, dmg_max, speed_ms (computed from the item level tables, per the data schema); DPS = (dmg_min + dmg_max) / 2 / (speed_ms / 1000); no ability damage or weapon speed rule; guides: weapon speed advice is a guide value"
	swItemSrc   = "dataset items.stat_types and items.stats (the item's own row)"
	swQuietSrc  = "no such question: the spell power, regeneration, attack power, haste and weapon line must not be added"

	swPower  = "Spell power and healing:"
	swRegen  = "Mana regeneration:"
	swAP     = "Attack power:"
	swHaste  = "Haste and attack speed:"
	swWeapon = "Weapon damage and speed:"
	swItems  = "Item stats and weapon damage"
)

var (
	swMu     sync.Mutex
	swStores = map[string]store.DataStore{}
)

// swStore is the dataset snapshot that holds the items a case links.
func swStore(dir string) store.DataStore {
	swMu.Lock()
	defer swMu.Unlock()
	if swStores[dir] == nil {
		swStores[dir] = store.NewDir("../../testdata/" + dir)
	}
	return swStores[dir]
}

// swFacts is every facts line the advisor adds for a question of these kinds, in the order the ask path adds them.
func swFacts(q, class string, level int, dir string) string {
	ds := swStore(dir)
	c := character.Character{Name: "Benchtest", Faction: "Horde", Class: class, Level: &level}
	return cqFacts(q, "Horde", class, level, nil) + "\n" + ask.EffectFacts(c, ds, q) + "\n" + ask.ItemTooltipFacts(ds, q) + "\n" + ask.ConsumableFacts(ds, q) + "\n" + ask.StatFacts(ds, q)
}

// swWeaponMarks are the damage, speed and damage per second of a weapon, worked out from its row in the snapshot.
func swWeaponMarks(t *testing.T, dir string, id int64) []string {
	t.Helper()
	row, err := swStore(dir).Get("items", id)
	if err != nil {
		t.Fatalf("item %d in %s: %v", id, dir, err)
	}
	lo, hi, ms := row["dmg_min"].(int64), row["dmg_max"].(int64), row["speed_ms"].(int64)
	secs := float64(ms) / 1000
	return []string{fmt.Sprintf("damage %d to %d", lo, hi), fmt.Sprintf("speed %.2f seconds", secs), fmt.Sprintf("%.1f damage per second", float64(lo+hi)/2/secs)}
}

type swCase struct {
	q         string
	class     string   // "" is a warrior
	level     int      // 0 is 60
	dir       string   // the snapshot that holds the linked items; "" is the gating snapshot
	want, not []string // markers the facts must carry, and must not
	guide     int      // 1: a guide page may be read for the question, -1: it may not, 0: not checked
	game, src string
	data      string // set when the dataset's own gap leaves the value the game has unanswered: the row is a data finding
	before    bool   // before the fix the facts lacked a marker or had a wrong one
}

func swRun(t *testing.T, area, title string, cases []swCase) {
	t.Helper()
	swRunWith(t, area, title, cases, swFacts)
}

// swRunWith is swRun with the facts of a question given by facts: a benchmark of other lines reuses the table and the checks.
func swRunWith(t *testing.T, area, title string, cases []swCase, facts func(q, class string, level int, dir string) string) {
	t.Helper()
	var out []benchRow
	for _, tc := range cases {
		lv, class, dir := tc.level, tc.class, tc.dir
		if lv == 0 {
			lv = 60
		}
		if class == "" {
			class = "WARRIOR"
		}
		if dir == "" {
			dir = "gating_snapshot"
		}
		facts := facts(tc.q, class, lv, dir)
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
			bad = fmt.Sprintf("guide lookup is %v, want %v", g, tc.guide == 1)
		}
		if got == "" {
			if got = firstLine(strings.TrimSpace(facts)); got == "" {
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

// TestOfflineBenchmarkSpellPowerA: what spell power, bonus healing and bonus damage do for a spell, and how much a class needs.
func TestOfflineBenchmarkSpellPowerA(t *testing.T) {
	swRun(t, "spell-power", "Offline spell power and healing power", []swCase{
		{q: "How much spell power do I need as a healer?", class: "PRIEST", want: []string{swPower, "no coefficient"}, guide: 1, data: "the dataset holds no spell power target by role", game: "a spell power target is a guide value", src: swPowerSrc, before: true},
		{q: "What is the spell power coefficient of Frostbolt?", class: "MAGE", want: []string{swPower, "no coefficient or share"}, guide: 1, data: "the dataset holds no spell coefficient", game: "a coefficient is a game value the data lacks", src: swPowerSrc, before: true},
		{q: "Does bonus healing affect Flash Heal?", class: "PRIEST", want: []string{swPower, "no damage or healing for any spell or rank"}, guide: 1, data: "the dataset holds no spell scaling", game: "whether a heal scales is a guide value", src: swPowerSrc, before: true},
		{q: "How does +healing scale Greater Heal?", class: "PRIEST", want: []string{swPower, "no cast time"}, guide: 1, data: "the dataset holds no spell scaling", game: "scaling is a guide value", src: swPowerSrc, before: true},
	})
}

// TestOfflineBenchmarkSpellPowerB: the rest of the cases of TestOfflineBenchmarkSpellPowerA.
func TestOfflineBenchmarkSpellPowerB(t *testing.T) {
	swRun(t, "spell-power-more", "Offline spell power and healing power (more)", []swCase{
		{q: "Should a paladin stack healing power or spell damage?", class: "PALADIN", want: []string{swPower, "no amount a class or role needs"}, guide: 1, data: "the dataset holds no stat target by class", game: "the stat to stack is a guide value", src: swPowerSrc, before: true},
		{q: "Does spell power work on damage over time spells like Corruption?", class: "WARLOCK", want: []string{swPower, "no rule for a damage or healing over time"}, guide: 1, data: "the dataset holds no damage over time rule", game: "a damage over time scaling rule is a guide value", src: swPowerSrc, before: true},
		{q: "What is the difference between spell damage and healing power?", class: "PRIEST", want: []string{swPower, "bonus healing (Spell Healing Done) and bonus damage (Spell Damage Done)"}, guide: 1, game: "the data holds both as separate item stats (41 and 42)", src: swPowerSrc, before: true},
	})
}

// TestOfflineBenchmarkSpellPowerItems: the spell power, bonus healing and bonus damage on an item row.
func TestOfflineBenchmarkSpellPowerItems(t *testing.T) {
	swRun(t, "spell-power-items", "Offline spell power on an item", []swCase{
		{q: "How much spell power does [Ghostweave Vest] give?", dir: "upgrades_snapshot", class: "MAGE", want: []string{swItems, "- Ghostweave Vest: +9 Spell Power, +20 Spirit, +8 Mana Regeneration (mana per 5 seconds)"}, not: []string{swPower}, guide: 0, game: "item 14141 stat types 45, 6, 43 with amounts 9, 20, 8", src: swItemSrc, before: true},
		{q: "How much bonus healing does [Premier Luminous Breastplate] have?", dir: "upgrades_snapshot", class: "PRIEST", want: []string{swItems, "+22 Bonus Healing (Spell Healing Done)", "+7 Bonus Damage (Spell Damage Done)", "+4 Mana Regeneration"}, guide: 0, game: "item 272852 stat types 7, 5, 43, 41, 42 with amounts 26, 7, 4, 22, 7", src: swItemSrc, before: true},
		{q: "What stats does [Gnomish Zapper] have?", dir: "usability_snapshot", class: "MAGE", want: []string{swItems, "- Gnomish Zapper: +5 Stamina, +4 Spell Power"}, guide: 0, game: "item 4547 stat types 7, 45 with amounts 5, 4", src: swItemSrc, before: true},
		{q: "How much spell power does [Nightfall] give?", want: []string{swItems, "- Nightfall: the data lists no stats for this item (stats not known"}, guide: 0, game: "Nightfall lists no stat in the data (stats_status unknown)", src: swItemSrc, before: true},
		{q: "How much spell power does [Thunderfury, Blessed Blade of the Windseeker] give?", want: []string{swItems, "- Thunderfury, Blessed Blade of the Windseeker: the dataset has no row for this item"}, guide: 0, game: "an item the data lacks is said so", src: swItemSrc, before: true},
	})
}

// TestOfflineBenchmarkManaRegenA: the five-second rule, Spirit's regeneration and mana per five seconds.
func TestOfflineBenchmarkManaRegenA(t *testing.T) {
	swRun(t, "mana-regen", "Offline mana regeneration", []swCase{
		{q: "What is the five second rule?", class: "PRIEST", want: []string{swRegen, "no five-second rule"}, guide: 1, data: "the dataset holds no five-second rule", game: "the rule is a guide value", src: swRegenSrc, before: true},
		{q: "How much mana does spirit regenerate per tick?", class: "PRIEST", want: []string{swRegen, "no mana per second from Spirit"}, not: []string{"Cooking fires and food effects:"}, guide: 1, data: "the dataset holds no regeneration rule", game: "Spirit's regeneration is a guide value; a food line is no answer", src: swRegenSrc, before: true},
		{q: "Does MP5 work while casting?", class: "PRIEST", want: []string{swRegen, "no difference in or out of combat"}, guide: 1, data: "the dataset holds no regeneration rule", game: "whether mana per five seconds works while casting is a guide value", src: swRegenSrc, before: true},
		{q: "Is spirit or MP5 better for a healer?", class: "PRIEST", want: []string{swRegen, "mana per five seconds (Mana Regeneration)"}, guide: 1, data: "the dataset holds no regeneration rule", game: "the better stat is a guide value", src: swRegenSrc, before: true},
		{q: "How fast does my mana regenerate out of combat?", class: "MAGE", want: []string{swRegen, "no difference in or out of combat"}, guide: 1, data: "the dataset holds no regeneration rule", game: "the rate is a guide value", src: swRegenSrc, before: true},
		{q: "Should a priest stack spirit?", class: "PRIEST", want: []string{swRegen}, guide: 1, data: "the dataset holds no stat target by class", game: "the stat to stack is a guide value", src: swRegenSrc, before: true},
		{q: "How does the 5 second rule affect spirit regeneration?", class: "PRIEST", want: []string{swRegen, "whether and for how long casting stops Spirit regenerating mana"}, guide: 1, data: "the dataset holds no five-second rule", game: "the rule is a guide value", src: swRegenSrc, before: true},
	})
}

// TestOfflineBenchmarkManaRegenB: mana regeneration on an item and the questions the line must not take.
func TestOfflineBenchmarkManaRegenB(t *testing.T) {
	swRun(t, "mana-regen-items", "Offline mana regeneration on an item, and drinks", []swCase{
		{q: "How much mana per 5 seconds does [Ghostweave Vest] give?", dir: "upgrades_snapshot", class: "PRIEST", want: []string{swItems, "+8 Mana Regeneration (mana per 5 seconds)"}, not: []string{swRegen}, guide: 0, game: "item 14141 stat type 43 with amount 8", src: swItemSrc, before: true},
		{q: "Does a mana potion restore mana faster than spirit?", class: "MAGE", want: []string{swRegen}, guide: 1, data: "the dataset holds no potion effect", game: "a potion's restore is a guide value", src: swRegenSrc, before: true},
	})
}

// TestOfflineBenchmarkAttackPowerA: the attack power a point of Strength or Agility gives, by class and form.
func TestOfflineBenchmarkAttackPowerA(t *testing.T) {
	swRun(t, "attack-power", "Offline attack power per Strength and Agility", []swCase{
		{q: "How much attack power does a point of strength give a warrior?", want: []string{swAP, "no attack power from a point of Strength or Agility"}, guide: 1, data: "the dataset holds no attack power per point", game: "the ratio is a guide value", src: swAPSrc, before: true},
		{q: "How much attack power do I get from agility as a rogue?", class: "ROGUE", want: []string{swAP, "no attack power from a point of Strength or Agility"}, guide: 1, data: "the dataset holds no attack power per point", game: "the ratio is a guide value", src: swAPSrc, before: true},
		{q: "Does agility give a hunter ranged attack power?", class: "HUNTER", want: []string{swAP, "Ranged Attack Power"}, guide: 1, data: "the dataset holds no attack power per point", game: "the ratio is a guide value", src: swAPSrc, before: true},
		{q: "How much attack power does a druid get in cat form?", class: "DRUID", want: []string{swAP, "form (cat, bear)"}, guide: 1, data: "the dataset holds no form rule", game: "a form's attack power is a guide value", src: swAPSrc, before: true},
		{q: "Is strength or agility better for a paladin's attack power?", class: "PALADIN", want: []string{swAP}, guide: 1, data: "the dataset holds no attack power per point", game: "the ratio is a guide value", src: swAPSrc, before: true},
		{q: "How much damage does one attack power add?", want: []string{swAP, "no damage a point of attack power adds"}, guide: 1, data: "the dataset holds no damage per attack power", game: "the conversion is a guide value", src: swAPSrc, before: true},
	})
}

// TestOfflineBenchmarkAttackPowerItems: the attack power on an item row, and the questions the line must not take.
func TestOfflineBenchmarkAttackPowerItems(t *testing.T) {
	swRun(t, "attack-power-items", "Offline attack power on an item", []swCase{
		{q: "How much attack power does [Arcanite Reaper] give?", want: []string{swItems, "- Arcanite Reaper: +13 Stamina, +62 Attack Power"}, not: []string{swAP}, guide: 0, game: "item 12784 stat types 7, 38 with amounts 13, 62", src: swItemSrc, before: true},
		{q: "Does [Arcanite Reaper] have attack power or strength?", want: []string{swItems, "+62 Attack Power"}, not: []string{swAP}, guide: 0, game: "item 12784 stat type 38 amount 62, no Strength", src: swItemSrc, before: true},
		{q: "What attack power does an Elixir of the Mongoose give?", not: []string{swAP}, game: "a consumable's effect is the consumable line's", src: swQuietSrc},
	})
}

// TestOfflineBenchmarkHaste: what haste and attack speed are, and whether the data holds any.
func TestOfflineBenchmarkHaste(t *testing.T) {
	swRun(t, "haste", "Offline haste and attack speed", []swCase{
		{q: "What does haste do?", want: []string{swHaste, "no conversion of a rating to a percentage"}, guide: 1, data: "the dataset holds no haste rule", game: "what haste does is a guide value", src: swHasteSrc, before: true},
		{q: "How much haste rating do I need?", class: "MAGE", want: []string{swHaste, "no haste or attack speed percentage"}, guide: 1, data: "the dataset holds no haste target", game: "a haste target is a guide value", src: swHasteSrc, before: true},
		{q: "Does haste reduce the global cooldown?", class: "MAGE", want: []string{swHaste, "no effect on the global cooldown"}, guide: 1, data: "the dataset holds no global cooldown rule", game: "the global cooldown rule is a guide value", src: swHasteSrc, before: true},
		{q: "Does Blade Flurry give haste?", class: "ROGUE", want: []string{swHaste, "no buff, talent, potion or proc that speeds attacks or casts"}, guide: 1, data: "the dataset holds no ability effect", game: "an ability's effect is a guide value", src: swHasteSrc, before: true},
		{q: "Is there spell haste on gear?", class: "MAGE", want: []string{swHaste, "Haste Rating (with the melee, ranged and spell kinds) only where an item carries one"}, guide: 1, game: "the data holds Haste Rating only on an item row that carries it", src: swHasteSrc, before: true},
		{q: "How can I increase my attack speed?", want: []string{swHaste}, guide: 1, data: "the dataset holds no attack speed rule", game: "what speeds an attack is a guide value", src: swHasteSrc, before: true},
	})
}

// TestOfflineBenchmarkWeaponDamageA: a linked weapon's damage range, speed and damage per second, worked out from its row.
func TestOfflineBenchmarkWeaponDamageA(t *testing.T) {
	swRun(t, "weapon-damage", "Offline weapon damage, speed and DPS of a linked weapon", []swCase{
		{q: "What is the DPS of [Nightfall]?", want: append([]string{swItems, "- Nightfall: "}, swWeaponMarks(t, "gating_snapshot", 19169)...), guide: 0, game: "item 19169: 188 to 282 at 3500 ms", src: swWeaponSrc, before: true},
		{q: "How much damage does [Arcanite Reaper] do?", want: append([]string{swItems, "- Arcanite Reaper: "}, swWeaponMarks(t, "gating_snapshot", 12784)...), guide: 0, game: "item 12784: 154 to 256 at 3800 ms", src: swWeaponSrc, before: true},
		{q: "Which has higher DPS, [Arcanite Reaper] or [Dark Iron Destroyer]?", want: append(append([]string{swItems, "- Arcanite Reaper: ", "- Dark Iron Destroyer: "}, swWeaponMarks(t, "gating_snapshot", 12784)...), swWeaponMarks(t, "gating_snapshot", 17016)...), guide: 0, game: "items 12784 and 17016 from their rows", src: swWeaponSrc, before: true},
		{q: "How fast does [Black Amnesty] swing?", want: append([]string{swItems, "- Black Amnesty: "}, swWeaponMarks(t, "gating_snapshot", 19166)...), guide: 0, game: "item 19166: 54 to 100 at 1600 ms", src: swWeaponSrc, before: true},
		{q: "What is the weapon speed of [Copper Dagger]?", dir: "advice_snapshot", class: "ROGUE", want: append([]string{swItems, "- Copper Dagger: "}, swWeaponMarks(t, "advice_snapshot", 7166)...), guide: 0, game: "item 7166: 7 to 13 at 1700 ms", src: swWeaponSrc, before: true},
		{q: "How much damage per second does [Lesser Magic Wand] do?", dir: "advice_snapshot", class: "MAGE", want: append([]string{swItems, "- Lesser Magic Wand: "}, swWeaponMarks(t, "advice_snapshot", 11287)...), guide: 0, game: "item 11287: 12 to 22 at 1500 ms", src: swWeaponSrc, before: true},
		{q: "What is the attack speed of [Thunderfury, Blessed Blade of the Windseeker]?", want: []string{swItems, "- Thunderfury, Blessed Blade of the Windseeker: the dataset has no row for this item"}, not: []string{swHaste}, guide: 0, game: "an item the data lacks is said so", src: swWeaponSrc, before: true},
		{q: "What is the damage of [Ghostweave Vest]?", dir: "upgrades_snapshot", class: "MAGE", want: []string{swItems, "- Ghostweave Vest: the row holds no damage range or speed"}, guide: 0, game: "item 14141 is cloth armour: no damage range", src: swWeaponSrc, before: true},
	})
}

// TestOfflineBenchmarkWeaponDamageB: weapon damage and speed in general: what DPS is, whether a slow weapon suits a class.
func TestOfflineBenchmarkWeaponDamageB(t *testing.T) {
	swRun(t, "weapon-rules", "Offline weapon speed and DPS rules", []swCase{
		{q: "How is weapon DPS calculated?", want: []string{swWeapon, "damage per second is the average of the range over the speed in seconds"}, guide: 1, game: "DPS is the average damage over the speed", src: swWeaponSrc, before: true},
		{q: "Is a slow weapon better for a warrior?", want: []string{swWeapon, "no rule for which weapon speed suits a class or ability"}, guide: 1, data: "the dataset holds no weapon speed rule", game: "which speed suits a class is a guide value", src: swWeaponSrc, before: true},
		{q: "Does weapon speed matter for a rogue's daggers?", class: "ROGUE", want: []string{swWeapon, "no normalised weapon speed"}, guide: 1, data: "the dataset holds no weapon speed rule", game: "dagger speed is a guide value", src: swWeaponSrc, before: true},
		{q: "What weapon damage do I need to tank?", want: []string{swWeapon}, guide: 1, data: "the dataset holds no damage target", game: "a damage need is a guide value", src: swWeaponSrc, before: true},
		{q: "Should a hunter use a fast or slow weapon for melee?", class: "HUNTER", want: []string{swWeapon}, guide: 1, data: "the dataset holds no weapon speed rule", game: "which speed suits a class is a guide value", src: swWeaponSrc, before: true},
		{q: "What is a good DPS for a level 60 two-hand sword?", want: []string{swWeapon}, guide: 1, data: "the dataset holds no weapon target", game: "a good DPS is a guide value", src: swWeaponSrc, before: true},
	})
}

// TestOfflineBenchmarkStatQuiet: questions with a line of their own, or none, do not get the spell power, regeneration, attack power, haste and weapon lines.
func TestOfflineBenchmarkStatQuiet(t *testing.T) {
	heads := []string{swPower, swRegen, swAP, swHaste, swWeapon, swItems}
	swRun(t, "stat-quiet", "Offline stat lines: questions they must not answer", []swCase{
		{q: "Which class has the best DPS?", not: heads, game: "a role, no weapon", src: swQuietSrc},
		{q: "Where do I buy a mana potion?", not: heads, game: "a vendor question", src: swQuietSrc},
		{q: "What does Spirit of Zanza give?", not: []string{swRegen, swPower, swHaste, swWeapon}, game: "a consumable, no Spirit stat question", src: swQuietSrc},
		{q: "Where is the spirit healer in the Barrens?", not: heads, game: "the death line's question", src: swQuietSrc},
		{q: "Should I use [Nightfall] or keep my sword?", not: heads, game: "no stat or damage asked of the item", src: swQuietSrc},
		{q: "How fast can I get to level 40?", not: heads, game: "a levelling question", src: swQuietSrc},
	})
}
