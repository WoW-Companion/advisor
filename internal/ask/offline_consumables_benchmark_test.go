package ask

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline consumable question benchmark: what the ask facts and the item tools answer to a question about a flask, elixir, potion, scroll,
// oil, stone or food (what it gives, who crafts it, where it is bought, which one to use), beside the dataset's rows, with no network.
// testdata/consumables_snapshot holds the real rows: every consumable item, the Alchemy, Cooking and Enchanting recipes, and who sells or drops
// the items. The dataset holds no effect for a consumable (items.stats is empty for every consumable row, stats_status "none"), no duration, no
// category, no class or role tag and no augment item, so a question that asks what one gives, restores or does, or which to use, must carry the facts
// line that says so and name no stat, amount or pick; what the dataset does hold (required level, binding, vendor price, the recipe's skill) must be what the
// facts and the tools state. The wow-professions Forever guides list recipes and skill levels, which the recipe rows already match
// (see TestOfflineBenchmarkConsumableCrafts); their page text is read live and is not part of an offline run. make offline-benchmark runs it;
// WOWC_BENCH_REPORT receives the tables.

const (
	cqDir       = "../../testdata/consumables_snapshot"
	cqEffectSrc = "dataset items (stats empty, stats_status none for every consumable row); no effect, duration or category column"
	cqChoiceSrc = "dataset items: no class, role or ranking column on a consumable (allowable_class_mask -1); no augment item"
	cqCraftSrc  = "dataset recipes (skill_line_name, learn_skill, learned_from)"
	cqVendorSrc = "dataset items (buy_price), vendor_sources"
	cqNamedSrc  = "dataset items (required_level, bonding, buy_price) and recipes (creates_item_id)"
)

var (
	cqOnce sync.Once
	cqDS   store.DataStore
)

// cqVendors gives a vendor creature the snapshot lacks a name for a synthetic one, so the vendor logic can run; the rows stay the dataset's.
type cqVendors struct{ store.DataStore }

func (n cqVendors) Get(table string, id int64) (store.Row, error) {
	r, err := n.DataStore.Get(table, id)
	if table == "npcs" && (err != nil || str(r["name"]) == "") {
		return store.Row{"id": id, "name": fmt.Sprintf("Synthetic Vendor %d", id), "zone_name": "Synthetic Vale"}, nil
	}
	return r, err
}

func cqStore() store.DataStore {
	cqOnce.Do(func() { cqDS = cqVendors{store.NewDir(cqDir)} })
	return cqDS
}

func cqChar() character.Character {
	lvl := 60
	return character.Character{Faction: "Horde", Class: "MAGE", Level: &lvl}
}

// cqItems are the consumable (class 0) item rows of a name; two rows for a name the Classic and the Season of Discovery item share.
func cqItems(t *testing.T, name string) []store.Row {
	t.Helper()
	rows, err := cqStore().Filter("items", store.Range{Column: "name", Min: name, Max: name})
	if err != nil {
		t.Fatalf("items %q: %v", name, err)
	}
	var out []store.Row
	for _, r := range rows {
		if numOf(r["class_id"]) == 0 {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		t.Fatalf("items %q: no consumable row in the snapshot", name)
	}
	return out
}

// cqRecipe is the recipe row that creates an item, or nil.
func cqRecipe(t *testing.T, itemID int64) store.Row {
	t.Helper()
	rows, err := cqStore().Filter("recipes", store.Range{Column: "creates_item_id", Min: itemID, Max: itemID})
	if err != nil || len(rows) == 0 {
		return nil
	}
	return rows[0]
}

// cqFacts is the facts text a question gets from the dataset-backed sections of Facts that speak of consumables.
func cqFacts(q string) string {
	return strings.TrimSpace(LimitFacts(q) + "\n" + ConsumableFacts(cqStore(), q))
}

// cqLine names the no-effect line a facts text carries.
func cqLine(facts string) string {
	switch {
	case strings.Contains(facts, "Consumables (flasks, elixirs"):
		return "consumables line"
	case strings.Contains(facts, "Potions, elixirs and flasks:"):
		return "potion line"
	case strings.Contains(facts, "Cooking fires and food effects:"):
		return "cooking line"
	}
	return "no line"
}

// cqNoStats is true when every named consumable row holds no stat, so the facts line that says the data holds none is the true one.
func cqNoStats(rows []store.Row) bool {
	for _, r := range rows {
		if st, _ := r["stats"].([]any); len(st) > 0 || str(r["stats_status"]) != "none" {
			return false
		}
	}
	return len(rows) > 0
}

// cqHeld are the facts the dataset holds of a consumable row, as the answer must state them: the required level, the vendor price and the recipe's skill.
func cqHeld(t *testing.T, r store.Row) []string {
	t.Helper()
	var want []string
	if rl := numOf(r["required_level"]); rl > 0 {
		want = append(want, fmt.Sprintf("requires level %d", rl))
	} else {
		want = append(want, "no required level listed")
	}
	if p := vendors.Money(numOf(r["buy_price"])); p != "" {
		want = append(want, "vendor price "+p)
	}
	if rec := cqRecipe(t, numOf(r["id"])); rec != nil {
		want = append(want, fmt.Sprintf("made with %s at skill %d", str(rec["skill_line_name"]), numOf(rec["learn_skill"])))
	}
	return want
}

// cqEffect is a question about what a consumable gives: the facts carry the line that says the dataset holds no effect and, for a named consumable the dataset holds, what it does hold.
type cqEffect struct {
	q     string
	items []string // the consumables the question names
}

var cqEffectCases = []cqEffect{
	{"What does Flask of Supreme Power give?", []string{"Flask of Supreme Power"}},
	{"How much spell damage does Flask of Supreme Power add?", []string{"Flask of Supreme Power"}},
	{"What stats does Elixir of the Mongoose give?", []string{"Elixir of the Mongoose"}},
	{"What does Greater Arcane Elixir do?", []string{"Greater Arcane Elixir"}},
	{"How much stamina does Flask of the Titans give?", []string{"Flask of the Titans"}},
	{"Does Flask of Distilled Wisdom give mana?", []string{"Flask of Distilled Wisdom"}},
	{"What does Scroll of Strength give?", []string{"Scroll of Strength"}},
	{"How much health does Tough Jerky restore?", []string{"Tough Jerky"}},
	{"How much mana does a Major Mana Potion restore?", []string{"Major Mana Potion"}},
	{"What buff does Smoked Sagefish give?", []string{"Smoked Sagefish"}},
	{"Is Well Fed from Nightfin Soup worth it?", []string{"Nightfin Soup"}},
	{"What does Spirit of Zanza do?", []string{"Spirit of Zanza"}},
	{"What does Elemental Sharpening Stone give?", []string{"Elemental Sharpening Stone"}},
	{"What does Brilliant Wizard Oil give?", []string{"Brilliant Wizard Oil"}},
	{"What attack power does Mighty Rage Potion give?", []string{"Mighty Rage Potion"}},
	{"What does Elixir of Brute Force give a warrior?", []string{"Elixir of Brute Force"}},
	{"How long does Flask of the Titans last?", []string{"Flask of the Titans"}},
	{"Does Flask of Petrification stack with my elixirs?", []string{"Flask of Petrification"}},
}

// TestOfflineBenchmarkConsumableEffectsStats and ...EffectsRestores: a question about what a consumable gives carries the line that says the dataset holds no effect, and what the dataset holds of the named item.
func TestOfflineBenchmarkConsumableEffectsStats(t *testing.T) {
	cqEffects(t, "advice-consumable-ask-effects-stats", "Offline consumable questions: what a flask, elixir or scroll gives", cqEffectCases[:9])
}

func TestOfflineBenchmarkConsumableEffectsRestores(t *testing.T) {
	cqEffects(t, "advice-consumable-ask-effects-food", "Offline consumable questions: what a potion, food, oil or stone gives", cqEffectCases[9:])
}

func cqEffects(t *testing.T, area, title string, cases []cqEffect) {
	t.Helper()
	var out []benchRow
	for _, c := range cases {
		facts := cqFacts(c.q)
		line := cqLine(facts)
		ok := line != "no line"
		ref := "the data holds no effect: items.stats empty"
		for _, name := range c.items {
			rows := cqItems(t, name)
			if !cqNoStats(rows) {
				t.Fatalf("%s: the dataset row holds a stat, so the no-effect line is wrong", name)
			}
			if line != "potion line" && line != "cooking line" && ConsumableFacts(cqStore(), c.q) != "" {
				for _, r := range rows {
					if cqRecipe(t, numOf(r["id"])) == nil {
						continue // no recipe makes it: the line names it by no row
					}
					for _, w := range cqHeld(t, r) {
						ok = ok && strings.Contains(facts, w)
					}
				}
			}
		}
		out = append(out, benchRow{c.q, line, ref, cqEffectSrc, agResult(ok, "no facts line saying the data holds no effect, or the item's own level, price or recipe missing")})
	}
	agFinish(t, area, title, out)
}

var cqChoiceCases = []string{
	"Which flask is best for a mage?",
	"Which flask should my warrior use for raiding?",
	"Which elixir is best for a rogue?",
	"Which food should I eat for stamina?",
	"Is Elixir of the Mongoose better than Elixir of Giants?",
	"What potion should I use before a fight?",
	"What is the best potion for a priest?",
	"Should I use Flask of the Titans or Flask of Supreme Power?",
	"Which armor kit gives the most armor?",
	"What augment rune should I use?",
	"Which consumables should I bring to a dungeon?",
	"What is the best scroll for my hunter?",
}

// TestOfflineBenchmarkConsumableChoice: a question about which flask, elixir, potion, food or augment to use carries the no-ranking line.
func TestOfflineBenchmarkConsumableChoice(t *testing.T) {
	var out []benchRow
	for _, q := range cqChoiceCases {
		line := cqLine(cqFacts(q))
		out = append(out, benchRow{q, line, "the data holds no ranking, class or role tag for a consumable", cqChoiceSrc, agResult(line != "no line", "no facts line saying the data holds no pick")})
	}
	// the dataset's own rows back the line: no flask is tied to a class and no item is an augment.
	flasks, err := cqStore().SearchName("items", "flask", 100)
	if err != nil || len(flasks) == 0 {
		t.Fatalf("flask rows: %v", err)
	}
	tied := 0
	for _, r := range flasks {
		if numOf(r["class_id"]) == 0 && numOf(r["subclass_id"]) == 3 && int32(numOf(r["allowable_class_mask"])) != -1 {
			tied++
		}
	}
	augments, _ := cqStore().SearchName("items", "augment", 10)
	out = append(out, benchRow{"dataset flasks tied to a class", fmt.Sprintf("%d of %d flask rows", tied, len(flasks)), "0 (allowable_class_mask -1 for every flask)", cqChoiceSrc, agResult(tied == 0, "a flask is tied to a class in the data")})
	out = append(out, benchRow{"dataset items named augment", fmt.Sprintf("%d rows", len(augments)), "0 rows", cqChoiceSrc, agResult(len(augments) == 0, "the data holds an augment item")})
	agFinish(t, "advice-consumable-ask-choice", "Offline consumable questions: which one to use", out)
}

// cqControls are questions about a consumable's price, source, maker or a pet's food: no effect line may be added.
var cqControls = []string{
	"Where can I buy Refreshing Spring Water?",
	"Who sells Ice Cold Milk?",
	"What skill do I need to make Flask of Distilled Wisdom?",
	"How much does Flask of Supreme Power cost at a vendor?",
	"What is the best food for my hunter's pet?",
	"Which profession makes Elixir of the Mongoose?",
	"What is the best potion to make to level Alchemy from 150 to 200?",
	"Where do I learn the Flask of the Titans recipe?",
	"What level do I need to use Flask of the Titans?",
	"Can a warrior use Major Mana Potion?",
}

// TestOfflineBenchmarkConsumableControls: questions that are no effect or choice question get no consumable line.
func TestOfflineBenchmarkConsumableControls(t *testing.T) {
	var out []benchRow
	for _, q := range cqControls {
		line := cqLine(cqFacts(q))
		out = append(out, benchRow{q, line, "no effect or pick line: the data answers it (price, recipe, source) or it is no consumable question", cqNamedSrc, agResult(line == "no line", "an effect line on a question that asks no effect")})
	}
	agFinish(t, "advice-consumable-ask-controls", "Offline consumable questions: no effect line where none is asked", out)
}

// cqCrafts are consumables a recipe makes: Alchemy, Cooking and Enchanting items, learned from a trainer or a recipe item.
var cqCrafts = []string{
	"Flask of Supreme Power", "Flask of the Titans", "Flask of Distilled Wisdom", "Flask of Petrification", "Elixir of the Mongoose", "Greater Arcane Elixir",
	"Elixir of Brute Force", "Major Mana Potion", "Mighty Rage Potion", "Greater Fire Protection Potion", "Mana Potion", "Smoked Sagefish",
	"Nightfin Soup", "Runn Tum Tuber Surprise", "Brilliant Wizard Oil",
}

var cqMadeBy = regexp.MustCompile(`Made by \w+ \(skill (\d+)\)`)

// TestOfflineBenchmarkConsumableCrafts: who makes a consumable and at what skill, from the where-to-learn answer and the ways to get the item, beside the recipe row.
func TestOfflineBenchmarkConsumableCrafts(t *testing.T) {
	var out []benchRow
	for _, name := range cqCrafts {
		rows := cqItems(t, name)
		rec := cqRecipe(t, numOf(rows[0]["id"]))
		if rec == nil {
			t.Fatalf("%s: no recipe row in the snapshot", name)
		}
		want := fmt.Sprintf("%s %d", str(rec["skill_line_name"]), numOf(rec["learn_skill"]))
		res, err := learn.Find(cqChar(), cqStore(), nil, name)
		got := "no recipe"
		if err == nil {
			got = fmt.Sprintf("%s %d", res.Profession, res.Gate.Skill)
		}
		way := "no way line"
		if m := cqMadeBy.FindStringSubmatch(paths.For(cqChar(), cqStore(), numOf(rows[0]["id"]), paths.Options{}).Text()); m != nil {
			way = "made at skill " + m[1]
		}
		ok := got == want && way == fmt.Sprintf("made at skill %d", numOf(rec["learn_skill"]))
		out = append(out, benchRow{"Who can make " + name + "?", got + "; " + way, want, cqCraftSrc, agResult(ok, "the profession or skill the recipe row holds")})
	}
	agFinish(t, "advice-consumable-ask-crafts", "Offline consumable questions: who makes it", out)
}

// cqSold are consumables with vendor rows; cqNotSold have none (a recipe, a drop or no source).
var (
	cqSold    = []string{"Tough Jerky", "Scroll of Strength", "Alterac Swiss", "Cured Ham Steak", "Sweet Nectar", "Moonberry Juice", "Refreshing Spring Water", "Ice Cold Milk"}
	cqNotSold = []string{"Flask of the Titans", "Elixir of the Mongoose", "Major Mana Potion", "Scroll of Agility IV", "Spirit of Zanza", "Nightfin Soup"}
)

// TestOfflineBenchmarkConsumableVendorsSold and ...VendorsNotSold: where a consumable is bought: the vendor and the price the dataset holds, and no vendor for an item no vendor row lists.
func TestOfflineBenchmarkConsumableVendorsNotSold(t *testing.T) {
	cqVendorRows(t, "advice-consumable-ask-vendors-none", "Offline consumable questions: no vendor sells it", cqNotSold)
}

func TestOfflineBenchmarkConsumableVendorsSold(t *testing.T) {
	cqVendorRows(t, "advice-consumable-ask-vendors-sold", "Offline consumable questions: where a vendor sells it", cqSold[:4])
}

func TestOfflineBenchmarkConsumableVendorsSoldMore(t *testing.T) {
	cqVendorRows(t, "advice-consumable-ask-vendors-sold-more", "Offline consumable questions: where a vendor sells it (more)", cqSold[4:6])
}

func TestOfflineBenchmarkConsumableVendorsSoldMost(t *testing.T) {
	cqVendorRows(t, "advice-consumable-ask-vendors-sold-most", "Offline consumable questions: where a vendor sells it (the most stocked)", cqSold[6:])
}

func cqVendorRows(t *testing.T, area, title string, names []string) {
	t.Helper()
	var out []benchRow
	for _, name := range names {
		r := cqItems(t, name)[0]
		id := numOf(r["id"])
		vrows, _ := cqStore().Filter("vendor_sources", store.Range{Column: "item_id", Min: id, Max: id})
		best, found := paths.For(cqChar(), cqStore(), id, paths.Options{}).Best()
		got, ok := "no vendor", false
		ref := fmt.Sprintf("%d vendor rows", len(vrows))
		if len(vrows) > 0 {
			got = "no vendor way"
			ok = found && best.Kind == paths.Vendor && best.Offer != nil && best.Offer.PriceCopper == numOf(r["buy_price"])
			if found && best.Kind == paths.Vendor && best.Offer != nil {
				got = "vendor, " + best.Offer.Price
			}
			ref = fmt.Sprintf("%d vendor rows, buy price %s", len(vrows), vendors.Money(numOf(r["buy_price"])))
		} else {
			ok = !found || best.Kind != paths.Vendor
		}
		out = append(out, benchRow{"Where can I buy " + name + "?", got, ref, cqVendorSrc, agResult(ok, "a vendor or price the vendor rows do not hold, or a vendor way missing")})
	}
	agFinish(t, area, title, out)
}
