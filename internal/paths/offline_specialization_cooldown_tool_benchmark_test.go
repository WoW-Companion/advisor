package paths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/learn"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/professions"
	"github.com/WoW-Companion/advisor/internal/store"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

// The offline profession specialization, crafting cooldown and profession tool benchmark: what the advisor answers to a question about choosing a profession
// specialization, about how long a craft's cooldown is (a transmute, Mooncloth, the Salt Shaker), and about the tool a profession needs, where it comes from and
// what the tool recipe takes, beside the dataset's rows and the wow-professions guide's route notes (profession_routes: "carry a Mining Pick"), with no network.
// It reads testdata/tradeskills_snapshot (recipes, recipe_reagents, items, vendor_sources, profession_routes) and testdata/recipelearn_snapshot (the recipe rows
// where-to-learn answers from). The dataset holds no specialization, branch, cooldown or tool-requirement table, so a question about those must carry the facts line
// that says so, name no figure from memory and leave every other question without it. A difference the dataset's own rows cause is marked "(data)". make
// offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	sctSpecSrc = "game specializations (public: Armorsmith, Weaponsmith, Dragonscale, Elemental, Tribal, Gnomish, Goblin); the dataset has no specialization, branch or specialization-trainer table"
	sctCoolSrc = "the dataset has no cooldown column or table: recipes hold a spell, skill line, name, item and learn skill only; game: a transmute, Mooncloth and the Salt Shaker are crafts with a cooldown"
	sctToolSrc = "dataset profession_routes notes (carry a Mining Pick, Skinning Knife, Fishing Pole; rod is Blacksmith-made), items (name, buy_price), vendor_sources, recipes (learn_skill, learned_from)"
	sctMatSrc  = "dataset recipes (creates_item_id, skill_line_name), recipe_reagents (reagent_item_id, count), items (name)"
	sctFindSrc = "dataset recipes (learned_from, learn_skill), trainer_spells, recipe_items, items (name)"
)

// sctLimit checks a batch of questions: each carries the line named by head (the line says the data holds nothing), or, when want is false, none of it.
func sctLimit(t *testing.T, area, title, src, head string, want bool, qs []string, ref string) {
	var out []benchRow
	for _, q := range qs {
		f := ask.LimitFacts(q)
		has := strings.Contains(f, head)
		got := "no " + strings.TrimSuffix(head, ":") + " line"
		if has {
			got = strings.TrimSuffix(head, ":") + " line: the data has none, say so"
		}
		bad := "no line saying the data holds nothing, so one may be made up from memory"
		if !want {
			bad = "the line was added to a question the data or another fact covers"
		}
		ok := has == want && (!want || vtSays(f, head))
		out = append(out, benchRow{q, got, ref, src, resultIf(ok, bad)})
	}
	finish(t, area, title, out)
}

// ---- profession specializations ----

func TestOfflineBenchmarkSpecCooldownToolSpecChoice(t *testing.T) {
	sctLimit(t, "advice-spec-more-choice", "Offline specialization: the choice of one, in more words", sctSpecSrc, "Profession specializations:", true, []string{
		"What does Master Swordsmith do?",
		"Which blacksmith specialization makes the best weapons?",
		"Can I switch from Armorsmith to Weaponsmith?",
		"At what level can I pick Elemental Leatherworking?",
		"Where is the Dragonscale Leatherworking trainer?",
		"Is Goblin Engineering or Gnomish better for PvP?",
		"Can an alchemist specialize in potions or transmutes?",
		"Can tailors specialise in Mooncloth?",
		"Is Potion Master or Transmutation Master the better alchemy pick?",
		"How do enchanters specialize?",
	}, "the data holds no specialization: the facts say so and name no benefit")
}

func TestOfflineBenchmarkSpecCooldownToolSpecNotOverMatched(t *testing.T) {
	sctLimit(t, "advice-spec-more-scope", "Offline specialization: questions that are not about one get no such line", sctSpecSrc, "Profession specializations:", false, []string{
		"What is the gnome Engineering Specialization racial?",
		"What is the best way to level alchemy?",
		"Which tailoring recipes make bags?",
		"Where do I learn blacksmithing?",
		"What do I need to level enchanting?",
	}, "the skill-up and where-to-learn facts answer these")
}

// ---- crafting cooldowns ----

func TestOfflineBenchmarkSpecCooldownToolCooldownNoAnswer(t *testing.T) {
	sctLimit(t, "advice-craft-cooldown", "Offline crafting cooldowns: the data holds none, so none is stated", sctCoolSrc, "Crafting cooldowns:", true, []string{
		"How long is the Transmute: Arcanite cooldown?",
		"How often can I transmute iron to gold?",
		"How long until I can make Mooncloth again?",
		"What is the Salt Shaker cooldown?",
		"Do transmutes share a cooldown?",
		"Which alchemy recipes have a cooldown?",
		"When can I craft Transmute: Arcanite again?",
		"Do any engineering crafts have a cooldown?",
		"What is the cooldown on Refined Deeprock Salt?",
	}, "the data holds no crafting cooldown: the facts say so and give no length")
}

func TestOfflineBenchmarkSpecCooldownToolCooldownNotOverMatched(t *testing.T) {
	sctLimit(t, "advice-craft-cooldown-scope", "Offline crafting cooldowns: other cooldowns and plain recipe questions get no such line", sctCoolSrc, "Crafting cooldowns:", false, []string{
		"How long is the hearthstone cooldown?",
		"What is the cooldown on a healing potion?",
		"Where do I learn Mooncloth?",
		"What skill does Transmute: Arcanite need?",
		"How long is the Shield Wall cooldown?",
		"What does Mooncloth make?",
	}, "the hearthstone, potion and recipe facts answer these")
}

// ---- profession tools ----

// sctToolWant is the tool and the way to get it that the dataset's rows give a profession: the tool item the guide's route notes or the items table name, a vendor's
// price when vendor_sources lists one, else the profession's own recipe.
func sctToolWant(t *testing.T, ds store.DataStore, prof, tool string) string {
	t.Helper()
	it := rowByName(t, ds, "items", tool)
	if v, _ := ds.Filter("vendor_sources", store.Range{Column: "item_id", Min: num(it["id"]), Max: num(it["id"])}); len(v) > 0 {
		return fmt.Sprintf("buy %s from a vendor (%s)", tool, vendors.Money(num(it["buy_price"])))
	}
	recs, _ := ds.Filter("recipes", store.Range{Column: "name", Min: tool, Max: tool})
	for _, r := range recs {
		if text(r["skill_line_name"]) == prof {
			about := map[bool]string{true: "about ", false: ""}[text(r["learn_skill_source"]) == "estimate"]
			return fmt.Sprintf("your %s trainer teaches the %s recipe at %sskill %d", prof, tool, about, num(r["learn_skill"]))
		}
	}
	return ""
}

var sctTools = []struct{ prof, tool string }{
	{"Mining", "Mining Pick"}, {"Skinning", "Skinning Knife"}, {"Fishing", "Fishing Pole"}, {"Blacksmithing", "Blacksmith Hammer"}, {"Engineering", "Arclight Spanner"},
}

func TestOfflineBenchmarkSpecCooldownToolToolFacts(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range sctTools {
		want := sctToolWant(t, ds, tc.prof, tc.tool)
		got := professions.ToolFacts(ds, tc.prof)
		ok := want != "" && strings.Contains(got, "needs the "+tc.tool) && strings.Contains(got, want)
		out = append(out, benchRow{tc.prof + ": the tool and where to get it", got, tc.tool + "; " + want, sctToolSrc, resultIf(ok, "another tool, or a way to get it the rows do not give")})
	}
	// the Enchanting rod: the guide's step says the rod is Blacksmith-made, bought on the Auction House; the Runed Copper Rod is also the recipe the Enchanting trainer teaches
	got := professions.ToolFacts(ds, "Enchanting")
	want := sctToolWant(t, ds, "Enchanting", "Runed Copper Rod")
	out = append(out, benchRow{"Enchanting: the tool and where to get it", got, "Runed Copper Rod; " + want, sctToolSrc, resultIf(want != "" && strings.Contains(got, "needs the Runed Copper Rod") && strings.Contains(got, want), "another rod, or a way to get it the rows do not give")})
	finish(t, "advice-tool-facts", "Offline profession tools: the tool a profession needs and where to get it", out)
}

func TestOfflineBenchmarkSpecCooldownToolNoToolProfessions(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, prof := range []string{"Alchemy", "Tailoring", "Leatherworking", "Cooking", "First Aid", "Herbalism"} {
		rows, _ := ds.Filter("profession_routes", store.Range{Column: "profession", Min: prof, Max: prof})
		named := ""
		for _, r := range rows {
			n := strings.ToLower(text(r["notes"]))
			for _, w := range []string{"carry a", "tool", "hammer", " pick ", " pick,", "knife", "spanner", " pole"} {
				if strings.Contains(" "+n+" ", w) {
					named = text(r["notes"])
				}
			}
		}
		got := professions.ToolFacts(ds, prof)
		ok := named == "" && strings.Contains(got, "name no tool item") && !strings.Contains(got, "needs the")
		out = append(out, benchRow{prof + ": a tool", got, "no tool in the guide's steps for " + prof, sctToolSrc, resultIf(ok, "a tool was named for a profession whose guide steps name none")})
	}
	finish(t, "advice-tool-none", "Offline profession tools: a profession with none names none", out)
}

func TestOfflineBenchmarkSpecCooldownToolToolQuestions(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct{ q, prof, tool string }{
		{"What tool does a skinner need?", "Skinning", "Skinning Knife"},
		{"Do I need a mining pick?", "Mining", "Mining Pick"},
		{"Do blacksmiths need a hammer?", "Blacksmithing", "Blacksmith Hammer"},
		{"What tools does an engineer need?", "Engineering", "Arclight Spanner"},
		{"What rod do I need to enchant a bracer?", "Enchanting", "Runed Copper Rod"},
		{"Which fishing pole do I need to start fishing?", "Fishing", "Fishing Pole"},
		{"What tool do I need for mining?", "Mining", "Mining Pick"},
		{"Does a skinner need a knife?", "Skinning", "Skinning Knife"},
	} {
		f := ask.ProfessionToolFacts(ds, tc.q)
		want := sctToolWant(t, ds, tc.prof, tc.tool)
		ok := want != "" && strings.Contains(f, "- "+tc.prof+": needs the "+tc.tool) && strings.Contains(f, want)
		out = append(out, benchRow{tc.q, strings.ReplaceAll(f, "\n", " "), tc.tool + "; " + want, sctToolSrc, resultIf(ok, "the question gets no tool line, or another tool")})
	}
	for _, tc := range []struct{ q, prof string }{
		{"Does tailoring need a tool?", "Tailoring"}, {"Does herbalism need any tool?", "Herbalism"}, {"What tool does an alchemist need?", "Alchemy"},
	} {
		f := ask.ProfessionToolFacts(ds, tc.q)
		ok := strings.Contains(f, "- "+tc.prof+": the advisor's tool table and the game data name no tool item") && !strings.Contains(f, "needs the")
		out = append(out, benchRow{tc.q, strings.ReplaceAll(f, "\n", " "), "no tool item for " + tc.prof, sctToolSrc, resultIf(ok, "a tool was named for a profession that has none, or no answer")})
	}
	for _, q := range []string{"What tools does the advisor have?", "How do I level mining?", "Which macros do I need?", "Where do I buy a mining pick?"} {
		f := ask.ProfessionToolFacts(ds, q)
		out = append(out, benchRow{q, "tool facts: " + map[bool]string{true: "yes", false: "none"}[f != ""], "no tool line: the question is not a which-tool question", sctToolSrc, resultIf(f == "", "a tool line was added to a question that is not about which tool a profession needs")})
	}
	finish(t, "advice-tool-questions", "Offline profession tools: which-tool questions", out)
}

// TestOfflineBenchmarkSpecCooldownToolRouteTool: a skill-up route tells a character without the tool where to get it: a vendor's price when vendor_sources has one,
// the guide's own step note, else the profession's recipe (the Arclight Spanner is no vendor's: it is an Engineering recipe the trainer teaches at skill 50).
func TestOfflineBenchmarkSpecCooldownToolRouteTool(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range []struct{ prof, tool string }{
		{"Mining", "Mining Pick"}, {"Skinning", "Skinning Knife"}, {"Blacksmithing", "Blacksmith Hammer"}, {"Engineering", "Arclight Spanner"}, {"Fishing", "Fishing Pole"},
	} {
		want := sctToolWant(t, ds, tc.prof, tc.tool)
		route := professions.RouteFacts(tsChar("Horde", 30, tsSkill{tc.prof, 40, 75}), ds, nil, tc.prof)
		line := firstLineMatching(route, "They have no")
		ok := want != "" && strings.Contains(line, "They have no "+tc.tool) && strings.Contains(line, want)
		out = append(out, benchRow{tc.prof + " at skill 40 without " + tc.tool + ": where to get it", line, want, sctToolSrc, resultIf(ok, "the route says to buy a tool the rows show no vendor selling, or names another way")})
	}
	finish(t, "advice-tool-route", "Offline profession tools: where the skill-up route says to get the tool", out)
}

// TestOfflineBenchmarkSpecCooldownToolRecipeMaterials: what the tool recipes take (the rods, the spanner and the SoD blacksmith hammers) are the recipe's reagents and counts.
func TestOfflineBenchmarkSpecCooldownToolRecipeMaterials(t *testing.T) {
	ds := consVendors{tsStore()}
	var out []benchRow
	for _, tc := range []struct{ item, prof string }{
		{"Runed Copper Rod", "Enchanting"}, {"Arclight Spanner", "Engineering"}, {"Copper Rod", "Blacksmithing"}, {"Silver Rod", "Blacksmithing"}, {"Golden Rod", "Blacksmithing"},
		{"Truesilver Rod", "Blacksmithing"}, {"Arcanite Rod", "Blacksmithing"}, {"Runed Silver Rod", "Enchanting"}, {"Runed Golden Rod", "Enchanting"}, {"Runed Truesilver Rod", "Enchanting"},
		{"Cracked Blacksmith Hammer", "Blacksmithing"}, {"Mithril Blacksmith Hammer", "Blacksmithing"},
	} {
		it := rowByName(t, ds, "items", tc.item)
		id := num(it["id"])
		recs, _ := ds.Filter("recipes", store.Range{Column: "creates_item_id", Min: id, Max: id})
		var rec store.Row
		for _, r := range recs {
			if text(r["skill_line_name"]) == tc.prof && (rec == nil || num(r["spell_id"]) < num(rec["spell_id"])) {
				rec = r
			}
		}
		if rec == nil {
			t.Fatalf("%s: no %s recipe in the snapshot", tc.item, tc.prof)
		}
		want := ccMaterials(t, ds, num(rec["spell_id"]))
		res := paths.For(tsChar("Horde", 60, tsSkill{tc.prof, 300, 300}), ds, id, paths.Options{})
		p, found := ccCraft(res)
		label := fmt.Sprintf("%s (%s): the materials and counts", tc.item, tc.prof)
		if !found {
			out = append(out, benchRow{label, "no craft way", strings.Join(want, ", "), sctMatSrc, "differ: no craft way"})
			continue
		}
		got := ccGot(p)
		ok := strings.Join(got, ", ") == strings.Join(want, ", ")
		for _, g := range p.Reagents {
			ok = ok && strings.Contains(p.Line, fmt.Sprintf("/%d %s", g.Need, g.Name))
		}
		out = append(out, benchRow{label, strings.Join(got, ", "), strings.Join(want, ", "), sctMatSrc, resultIf(ok, "a material or a count other than the recipe's")})
	}
	finish(t, "advice-tool-recipe-materials", "Offline profession tools: what the tool recipes take", out)
}

// TestOfflineBenchmarkSpecCooldownToolWhereToLearn: where-to-learn on a tool recipe says the skill it needs, what it makes and, for a trainer recipe, which trainer.
func TestOfflineBenchmarkSpecCooldownToolWhereToLearn(t *testing.T) {
	ds := rmStore()
	var out []benchRow
	for _, name := range []string{"Runed Copper Rod", "Arclight Spanner", "Copper Rod", "Silver Rod", "Truesilver Rod", "Runed Arcanite Rod", "Arcanite Rod", "Cracked Blacksmith Hammer"} {
		rec := rmRecipe(t, name)
		prof := text(rec["skill_line_name"])
		need, est := rmNeed(t, rec)
		res, err := learn.Find(rmChar("Horde", 60), ds, nil, name)
		wantNeed := fmt.Sprintf("It needs %s%s %d.", map[bool]string{true: "about ", false: ""}[est], prof, need)
		if need == 0 {
			wantNeed = "The trainer will show whether you can learn it yet."
		}
		wantMakes := "It makes " + name + "."
		wantFrom := "a " + prof + " trainer (named, or asked for)"
		from := strings.Contains(res.Text, "Learn it from ") || strings.Contains(res.Text, "Ask a "+prof+" trainer")
		if strings.Contains(text(rec["learned_from"]), "item") && !strings.Contains(text(rec["learned_from"]), "trainer") {
			wantFrom = "a recipe item"
			from = strings.Contains(res.Text, "It is learned from the recipe item") || strings.Contains(res.Text, "It is learned from a recipe item")
		}
		ok := err == nil && from && strings.Contains(res.Text, wantNeed) && strings.Contains(res.Text, wantMakes)
		out = append(out, benchRow{name + ": where to learn", strings.ReplaceAll(strings.TrimSpace(res.Text), "\n", " "), wantFrom + "; " + wantNeed + " " + wantMakes, sctFindSrc, resultIf(ok, "a skill, a maker line or a way to learn other than the recipe's")})
	}
	finish(t, "advice-tool-where-to-learn", "Offline profession tools: where a tool recipe is learned", out)
}
