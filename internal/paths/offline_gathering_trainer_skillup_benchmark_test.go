package paths_test

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gather"
	"github.com/WoW-Companion/advisor/internal/learn"
)

// The offline gathering, profession-trainer and skill-up benchmark: what the advisor answers to a question about where an ore or herb
// node is and what skill it needs, where the trainer of a profession is, and what skill a recipe or a node asks and gives skill-ups
// for, beside the dataset's rows, the recorded wow-professions.com Forever guide steps (profession_routes, profession_tiers) and the
// game's own skill tables, with no network. It reads testdata/tradeskills_snapshot. The advisor's earlier benchmarks check the nodes
// the dataset holds (gathering facts), the Cooking and First Aid recipe skills and the trainer a plan names; this one adds the herbs
// and ores only the guide route names, a question about the range of skill a node gives skill-ups for, the where_to_gather tool
// without a QuestieDB, a question about where a profession's trainer is, and the rank a recipe above skill 225 needs. A difference
// the dataset's own rows cause is marked "(data)". make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	gtGuideSrc   = "dataset profession_routes (the wow-professions.com guide: gather steps, notes \"X needs skill N\"); game: Warcraft Wiki Herbalism and Mining skill tables"
	gtBandSrc    = "dataset profession_routes (gather steps: skill_from, skill_to, materials); the node table holds no skill-up range"
	gtToolSrc    = "dataset gathering_nodes (name, skill_required, zone_name), gathering_yields, items; the dataset holds no node coordinates"
	gtTrainerSrc = "dataset profession_tiers (tier, trainer_name, place, faction, how), trainers (zone_name); wow-professions.com Forever guides"
	gtRecipeSrc  = "dataset recipes (learn_skill, learn_skill_source), trainer_spells, recipe_items; profession_tiers (Artisan, min_level)"
)

// ---- herbs and ores only the guide route names ----

var gtGameSkill = map[string]int{
	"Kingsblood": 125, "Liferoot": 150, "Stranglekelp": 85, "Khadgar's Whisker": 185, "Ghost Mushroom": 245,
	"Mageroyal": 50, "Bruiseweed": 100, "Goldthorn": 150, "Mithril Ore": 175, "Thorium Ore": 230, "Gold Ore": 155, "Truesilver Ore": 230,
}

// gtGuideSkill is the skill the guide route's note gives an item, read from the rows: "Kingsblood needs skill 125, Liferoot 150".
func gtGuideSkill(t *testing.T, prof, item string) (skill int, found bool) {
	t.Helper()
	q := regexp.QuoteMeta(item)
	re := regexp.MustCompile(`(?:^|[;,] ?)(?:` + q + ` needs skill |` + q + ` )(\d+)`)
	for _, r := range tsRows(t, "profession_routes", "profession", prof) {
		if text(r["kind"]) != "gather" {
			continue
		}
		if m := re.FindStringSubmatch(text(r["notes"])); m != nil {
			fmt.Sscan(m[1], &skill)
			return skill, true
		}
	}
	return 0, false
}

var gtGuideCases = []struct{ node, prof, verb string }{
	{"Kingsblood", "Herbalism", "pick"}, {"Liferoot", "Herbalism", "pick"}, {"Stranglekelp", "Herbalism", "pick"},
	{"Khadgar's Whisker", "Herbalism", "pick"}, {"Ghost Mushroom", "Herbalism", "pick"}, {"Mageroyal", "Herbalism", "pick"},
	{"Bruiseweed", "Herbalism", "pick"}, {"Goldthorn", "Herbalism", "pick"}, {"Mithril Ore", "Mining", "mine"},
	{"Thorium Ore", "Mining", "mine"}, {"Gold Ore", "Mining", "mine"}, {"Truesilver Ore", "Mining", "mine"},
}

// TestOfflineBenchmarkGuideNodes: a herb or ore the node table holds no row for but the guide route has the player gather is answered with
// the guide's own skill for it, when its note gives one, and with no skill when it gives none, never with a skill from memory. The game's
// table is beside it; where the guide gives none or another number, the dataset causes the difference.
func TestOfflineBenchmarkGuideNodes(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range gtGuideCases {
		q := fmt.Sprintf("what skill do I need to %s %s?", tc.verb, tc.node)
		facts := ask.GatherFacts(ds, q)
		line := firstLineMatching(facts, tc.node+":")
		got := 0
		if m := regexp.MustCompile(`needs (?:Herbalism|Mining) (\d+)`).FindStringSubmatch(line); m != nil {
			fmt.Sscan(m[1], &got)
		}
		want, has := gtGuideSkill(t, tc.prof, tc.node)
		ok := line != "" && got == want && (has || strings.Contains(line, "state none")) && strings.Contains(facts, "name no skill or zone from memory")
		res := resultIf(ok, "the guide's skill missing, another skill stated, or no word that the guide gives none")
		game := gtGameSkill[tc.node]
		if res == "match" && game != want {
			res = fmt.Sprintf("differ (data): the guide gives %s, the game %d", map[bool]string{true: fmt.Sprint(want), false: "no skill"}[has], game)
		}
		out = append(out, benchRow{"\"" + q + "\"", line, fmt.Sprintf("guide skill %d (note found %v); game %d", want, has, game), gtGuideSrc, res})
	}
	finish(t, "advice-gather-guide-nodes", "Offline gathering: herbs and ores only the guide route names", out)
}

// gtBands are the skill bands the guide route gathers an item in, read from the rows as "Mining 1 to 65, 65 to 125".
func gtBands(t *testing.T, prof, item string) string {
	t.Helper()
	var bands []string
	rows := tsRows(t, "profession_routes", "profession", prof)
	sort.SliceStable(rows, func(i, j int) bool { return num(rows[i]["skill_from"]) < num(rows[j]["skill_from"]) })
	for _, r := range rows {
		if text(r["kind"]) != "gather" {
			continue
		}
		mats, _ := r["materials"].([]any)
		n := len(mats) / 3
		for i := 0; i < n; i++ {
			if name, _ := mats[n+i].(string); strings.EqualFold(name, item) {
				bands = append(bands, fmt.Sprintf("%d to %d", num(r["skill_from"]), num(r["skill_to"])))
				break
			}
		}
	}
	if len(bands) == 0 {
		return ""
	}
	return prof + " " + strings.Join(bands, ", ")
}

var gtBandCases = []struct{ q, node, prof, item string }{
	{"up to what skill does copper give skill-ups for mining?", "Copper Vein", "Mining", "Copper Ore"},
	{"until what skill does tin ore give skill-ups?", "Tin Vein", "Mining", "Tin Ore"},
	{"does silver ore still give skill points at mining 100?", "Silver Vein", "Mining", "Silver Ore"},
	{"up to what skill does an iron deposit give skill-ups?", "Iron Deposit", "Mining", "Iron Ore"},
	{"up to what skill does peacebloom give skill-ups?", "Peacebloom", "Herbalism", "Peacebloom"},
	{"until what skill does earthroot give skill points?", "Earthroot", "Herbalism", "Earthroot"},
	{"how high does briarthorn give skill-ups in herbalism?", "Briarthorn", "Herbalism", "Briarthorn"},
	{"up to what skill does kingsblood give skill-ups?", "Kingsblood", "Herbalism", "Kingsblood"},
}

// TestOfflineBenchmarkNodeSkillUpRange: the node table holds only the skill a node can first be gathered at, so a question about the range
// of skill it gives skill-ups for is answered with a line that says the data holds no range, and with the bands of the guide route that
// gather it; the answer states no range of its own.
func TestOfflineBenchmarkNodeSkillUpRange(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range gtBandCases {
		facts := ask.GatherFacts(ds, tc.q)
		line := firstLineMatching(facts, tc.node+" skill-ups:")
		bands := gtBands(t, tc.prof, tc.item)
		ok := line != "" && bands != "" && strings.Contains(line, "no range of skill") && strings.Contains(line, "gathers it at skill "+bands) && strings.Contains(line, "name ")
		out = append(out, benchRow{"\"" + tc.q + "\"", line, "no range in the data; guide bands: " + bands, gtBandSrc, resultIf(ok, "no word that the data holds no range, or the guide's bands missing or another")})
	}
	finish(t, "advice-gather-skillup-range", "Offline gathering: the range of skill a node gives skill-ups for", out)
}

// ---- where_to_gather without a QuestieDB ----

// gtZones are the zones of the dataset's nodes that yield the item (or, with no item, of the profession's nodes between the skills), read from the rows.
func gtYieldZones(t *testing.T, item string) []string {
	t.Helper()
	var zones []string
	for _, it := range tsRows(t, "items", "name", item) {
		for _, y := range tsRows(t, "gathering_yields", "item_id", num(it["id"])) {
			// the rows of one node id are one node: a row with no skill is the node under another language's name, and its zone counts when another row of the id has a skill
			rows := tsRows(t, "gathering_nodes", "node_id", num(y["node_id"]))
			skilled := false
			for _, n := range rows {
				skilled = skilled || num(n["skill_required"]) > 0
			}
			for _, n := range rows {
				if z := text(n["zone_name"]); z != "" && skilled && !slices.Contains(zones, z) {
					zones = append(zones, z)
				}
			}
		}
	}
	sort.Strings(zones)
	return zones
}

var gtFindCases = []struct{ item, verb string }{
	{"Copper Ore", "mine"}, {"Tin Ore", "mine"}, {"Silver Ore", "mine"}, {"Iron Ore", "mine"},
	{"Peacebloom", "pick"}, {"Earthroot", "pick"}, {"Briarthorn", "pick"},
}

// TestOfflineBenchmarkGatherToolDataset: for a player with no QuestieDB the where-to-gather answer for an item is the zones the dataset lists
// for the nodes that yield it (no more than six, none the dataset does not list), and says they carry no coordinates, where it used to say no
// spot is known.
func TestOfflineBenchmarkGatherToolDataset(t *testing.T) {
	ds := tsStore()
	g := gather.New(nil, ds)
	var out []benchRow
	for _, tc := range gtFindCases {
		res := g.Find(character.Character{Faction: "Horde"}, tc.item, tc.verb)
		ref := gtYieldZones(t, tc.item)
		var got []string
		ok := len(res.Zones) > 0 && len(res.Zones) == min(6, len(ref)) && strings.Contains(res.Text, "no coordinates")
		for _, z := range res.Zones {
			got = append(got, z.Zone)
			ok = ok && slices.Contains(ref, z.Zone)
		}
		out = append(out, benchRow{fmt.Sprintf("where_to_gather %s (no QuestieDB)", tc.item), res.Text, fmt.Sprintf("%d dataset zone(s): %s", len(ref), strings.Join(ref, ", ")), gtToolSrc,
			resultIf(ok, "no zone, a zone the dataset does not list for the item, or more than six")})
	}
	finish(t, "advice-gather-tool-find", "Offline where-to-gather without a QuestieDB: an item", out)
}

var gtLevelCases = []struct {
	prof, kind string
	rank       int
}{
	{"Mining", "mine", 1}, {"Mining", "mine", 70}, {"Mining", "mine", 130}, {"Herbalism", "herb", 20}, {"Herbalism", "herb", 100},
}

// TestOfflineBenchmarkGatherToolLevel: for a player with no QuestieDB the where-to-gather answer for a skill is the zones of the dataset's nodes
// that skill reaches, those within 50 under it when there are any (else the highest it reaches), never a zone of a node the skill does not reach.
func TestOfflineBenchmarkGatherToolLevel(t *testing.T) {
	ds := tsStore()
	g := gather.New(nil, ds)
	var out []benchRow
	for _, tc := range gtLevelCases {
		c := tsChar("Horde", 40, tsSkill{tc.prof, tc.rank, 300})
		res := g.ForLevel(c, gather.KindOf(tc.kind))
		nodes := map[string]int64{}
		zonesOf := map[string][]string{}
		profRows := tsRows(t, "gathering_nodes", "profession", tc.prof)
		nameOfID := map[int64]string{} // the rows of one node id are one node: a row with no skill is the node under another language's name
		for _, r := range profRows {
			name, s := text(r["name"]), num(r["skill_required"])
			if s <= 0 {
				continue
			}
			nameOfID[num(r["node_id"])] = name
			if cur, ok := nodes[name]; !ok || s < cur {
				nodes[name] = s
			}
		}
		for _, r := range profRows {
			name, ok := nameOfID[num(r["node_id"])]
			if z := text(r["zone_name"]); ok && !slices.Contains(zonesOf[name], z) {
				zonesOf[name] = append(zonesOf[name], z)
			}
		}
		var reach []string
		top := int64(0)
		for n, s := range nodes {
			if s <= int64(tc.rank) {
				reach = append(reach, n)
				top = max(top, s)
			}
		}
		var best []string
		for _, n := range reach {
			if nodes[n] >= int64(max(tc.rank-50, 0)) {
				best = append(best, n)
			}
		}
		if len(best) == 0 {
			for _, n := range reach {
				if nodes[n] == top {
					best = append(best, n)
				}
			}
		}
		var ref []string
		for _, n := range best {
			for _, z := range zonesOf[n] {
				if !slices.Contains(ref, z) {
					ref = append(ref, z)
				}
			}
		}
		sort.Strings(ref)
		ok := len(res.Zones) == min(6, len(ref)) && len(ref) > 0 && strings.Contains(res.Text, "no coordinates")
		for _, z := range res.Zones {
			ok = ok && slices.Contains(ref, z.Zone)
		}
		out = append(out, benchRow{fmt.Sprintf("where to %s at %s %d (no QuestieDB)", tc.kind, tc.prof, tc.rank), res.Text, fmt.Sprintf("%d dataset zone(s) of %s", len(ref), strings.Join(best, ", ")), gtToolSrc,
			resultIf(ok, "no zone, or a zone of a node the skill does not reach")})
	}
	finish(t, "advice-gather-tool-level", "Offline where-to-gather without a QuestieDB: a skill", out)
}

// ---- where a profession's trainer is ----

var gtProfessions = []struct{ prof, word string }{
	{"Alchemy", "alchemy"}, {"Blacksmithing", "blacksmithing"}, {"Enchanting", "enchanting"}, {"Engineering", "engineering"},
	{"Herbalism", "herbalism"}, {"Leatherworking", "leatherworking"}, {"Mining", "mining"}, {"Skinning", "skinning"},
	{"Tailoring", "tailoring"}, {"Cooking", "cooking"}, {"First Aid", "first aid"}, {"Fishing", "fishing"},
}

// gtSideTrainers are the trainers profession_tiers names for the profession, as "Name in Place": the ones the side may use (its own and
// both sides'), and the ones only the other side may.
func gtSideTrainers(t *testing.T, prof, side string) (own, other []string) {
	t.Helper()
	for _, r := range tsRows(t, "profession_tiers", "profession", prof) {
		name, place := text(r["trainer_name"]), text(r["place"])
		if name == "" {
			continue
		}
		if place != "" {
			name += " in " + place
		}
		if f := text(r["faction"]); f != "" && !strings.EqualFold(f, "both") && !strings.EqualFold(f, side) {
			other = append(other, name)
		} else if !slices.Contains(own, name) {
			own = append(own, name)
		}
	}
	return own, other
}

func gtTrainerCase(t *testing.T, side string, cases []struct{ prof, word string }) []benchRow {
	ds := tsStore()
	var out []benchRow
	for _, tc := range cases {
		q := fmt.Sprintf("where is the %s trainer?", tc.word)
		facts := ask.ProfessionTrainerFacts(tsChar(side, 30), ds, q)
		own, other := gtSideTrainers(t, tc.prof, side)
		ok := facts != "" && strings.Contains(facts, "Name no trainer, city or coordinates beyond these")
		for _, n := range own {
			ok = ok && strings.Contains(facts, n)
		}
		for _, n := range other {
			ok = ok && !strings.Contains(facts, n)
		}
		res := resultIf(ok, "no facts, a trainer of the profession missing, or a trainer of the other side named")
		if ok && len(own) == 0 {
			ok = strings.Contains(facts, "the dataset names no "+tc.prof+" trainer")
			res = resultIf(ok, "no word that the dataset names no trainer")
			if ok {
				res = "differ (data): the dataset names no " + tc.prof + " trainer for " + side + " (the game has them in the capitals)"
			}
		}
		out = append(out, benchRow{fmt.Sprintf("%s: %q", side, q), firstLine(facts), fmt.Sprintf("%d named trainer(s) for the side: %s", len(own), strings.Join(own, "; ")), gtTrainerSrc, res})
	}
	return out
}

// TestOfflineBenchmarkProfessionTrainerHorde and ...Alliance: a question about where a profession's trainer is, asked by a character who has no
// plan for it, is answered with the trainers the dataset's guide tiers name for the character's side, each with its place, and none of the other
// side's; where the dataset names none, the answer says so and names nobody.
func TestOfflineBenchmarkProfessionTrainerHorde(t *testing.T) {
	finish(t, "advice-profession-trainer-horde", "Offline profession trainer question: Horde", gtTrainerCase(t, "Horde", gtProfessions))
}

func TestOfflineBenchmarkProfessionTrainerAlliance(t *testing.T) {
	finish(t, "advice-profession-trainer-alliance", "Offline profession trainer question: Alliance", gtTrainerCase(t, "Alliance", gtProfessions))
}

var gtTrainerPhrasing = []struct {
	q, prof, side string
	asks          bool
}{
	{"Where do I learn herbalism?", "Herbalism", "Horde", true},
	{"Who teaches expert blacksmithing?", "Blacksmithing", "Alliance", true},
	{"Where can I train journeyman alchemy?", "Alchemy", "Horde", true},
	{"Where is the tailoring trainer in Stormwind?", "Tailoring", "Horde", true},
	{"Where do I learn Mooncloth Bag for tailoring?", "", "Horde", false},
	{"Where do I learn tailoring patterns?", "", "Horde", false},
	{"Where is the mage trainer in Orgrimmar?", "", "Horde", false},
	{"What is the best way to level cooking?", "", "Horde", false},
}

// TestOfflineBenchmarkProfessionTrainerPhrasing: other ways to ask where a trainer is (learn, teach, train, a rank, a city of the other side) get the
// trainer facts of the side the question names; a question about a recipe, a pattern, a class trainer or leveling gets none.
func TestOfflineBenchmarkProfessionTrainerPhrasing(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range gtTrainerPhrasing {
		facts := ask.ProfessionTrainerFacts(tsChar(tc.side, 30), ds, tc.q)
		side := tc.side
		if strings.Contains(strings.ToLower(tc.q), "stormwind") {
			side = "Alliance"
		}
		var ok bool
		var ref string
		if tc.asks {
			own, other := gtSideTrainers(t, tc.prof, side)
			ok = strings.HasPrefix(facts, tc.prof+" trainers") && strings.Contains(facts, "For "+side+":")
			for _, n := range own {
				ok = ok && strings.Contains(facts, n)
			}
			for _, n := range other {
				ok = ok && !strings.Contains(facts, n)
			}
			ref = fmt.Sprintf("%s trainers for %s: %d named", tc.prof, side, len(own))
		} else {
			ok, ref = facts == "", "no trainer facts: not a question about where a profession's trainer is"
		}
		out = append(out, benchRow{fmt.Sprintf("%s: %q", tc.side, tc.q), firstLine(facts), ref, gtTrainerSrc, resultIf(ok, "the wrong side's or profession's trainers, or trainer facts for a question that asks none")})
	}
	finish(t, "advice-profession-trainer-phrasing", "Offline profession trainer question: phrasings and quiet questions", out)
}

// ---- the skill a recipe needs, and the rank it belongs to ----

var gtRecipeCases = []struct{ recipe, prof string }{
	{"Elixir of Agility", "Alchemy"}, {"Embossed Leather Boots", "Leatherworking"}, {"Thick Armor Kit", "Leatherworking"}, {"Linen Boots", "Tailoring"},
	{"Bolt of Silk Cloth", "Tailoring"}, {"Silk Headband", "Tailoring"}, {"Rough Copper Bomb", "Engineering"}, {"Smelt Mithril", "Mining"},
	{"Rough Sharpening Stone", "Blacksmithing"}, {"Copper Chain Vest", "Blacksmithing"}, {"Mithril Spurs", "Blacksmithing"}, {"Gnomish Cloaking Device", "Engineering"},
}

// gtNeed is the skill the dataset gives a recipe, as the advisor takes it: a trainer's required skill first, else the recipe item's, else the recipe's own.
func gtNeed(t *testing.T, rec map[string]any) (need int64, estimate bool) {
	t.Helper()
	spell := num(rec["spell_id"])
	for _, r := range tsRows(t, "trainer_spells", "spell_id", spell) {
		if n := num(r["required_skill"]); n > 1 && (need == 0 || n < need) {
			need = n
		}
	}
	if need == 0 {
		for _, r := range tsRows(t, "recipe_items", "teaches_spell_id", spell) {
			if n := num(r["required_skill"]); n > 1 && (need == 0 || n < need) {
				need = n
			}
		}
	}
	if need == 0 && num(rec["learn_skill"]) > 1 {
		need = num(rec["learn_skill"])
		estimate = text(rec["learn_skill_source"]) == "estimate"
	}
	return need, estimate
}

func gtRecipeRow(t *testing.T, name, prof string) map[string]any {
	t.Helper()
	for _, r := range tsRows(t, "recipes", "name", name) {
		if text(r["skill_line_name"]) == prof {
			return r
		}
	}
	t.Fatalf("recipe %q (%s) is not in the snapshot", name, prof)
	return nil
}

// TestOfflineBenchmarkRecipeSkillOtherProfessions: the skill the where-to-learn answer gives for a recipe of a crafting profession is the dataset's
// (a trainer's, else the recipe item's, else the recipe's own, "about" for the dataset's estimate), and no number where the dataset holds only the client's 1.
func TestOfflineBenchmarkRecipeSkillOtherProfessions(t *testing.T) {
	ds := tsStore()
	var out []benchRow
	for _, tc := range gtRecipeCases {
		rec := gtRecipeRow(t, tc.recipe, tc.prof)
		need, est := gtNeed(t, rec)
		res, err := learn.Find(tsChar("Horde", 30), ds, nil, tc.recipe)
		want := "no skill number"
		ok := err == nil && res.Gate.Skill == 0
		if need > 1 {
			want = fmt.Sprintf("It needs %s%s %d.", map[bool]string{true: "about ", false: ""}[est], tc.prof, need)
			ok = err == nil && int64(res.Gate.Skill) == need && strings.Contains(res.Text, want)
		}
		out = append(out, benchRow{fmt.Sprintf("%s (%s): the skill to learn it", tc.recipe, tc.prof), firstLine(res.Text) + " " + res.Gate.Line, want, gtRecipeSrc, resultIf(ok, "another skill than the dataset's, or a number where the dataset holds none")})
	}
	finish(t, "advice-skillup-recipe-skill", "Offline recipe skill: crafting professions", out)
}

var gtArtisanCases = []struct{ recipe, prof string }{
	{"Thorium Bracers", "Blacksmithing"}, {"Imperial Plate Bracers", "Blacksmithing"}, {"Wicked Leather Bracers", "Leatherworking"},
	{"Heavy Scorpid Bracers", "Leatherworking"}, {"Transmute: Arcanite", "Alchemy"}, {"Elixir of the Mongoose", "Alchemy"},
	{"Living Breastplate", "Leatherworking"}, {"Major Mana Potion", "Alchemy"},
}

// TestOfflineBenchmarkRecipeSkillArtisanRank: a recipe that needs a skill above 225 needs the Artisan rank, trained from the level the dataset's rank notes
// and the guide's Artisan tier give (35); the answer says so as it does for the Journeyman and Expert ranks.
func TestOfflineBenchmarkRecipeSkillArtisanRank(t *testing.T) {
	ds := tsStore()
	level := int64(0)
	for _, r := range tsRows(t, "profession_tiers", "tier", "Artisan") {
		if n := num(r["min_level"]); n > 0 && (level == 0 || n < level) {
			level = n
		}
	}
	var out []benchRow
	for _, tc := range gtArtisanCases {
		rec := gtRecipeRow(t, tc.recipe, tc.prof)
		need, _ := gtNeed(t, rec)
		res, err := learn.Find(tsChar("Horde", 30), ds, nil, tc.recipe)
		want := fmt.Sprintf("Skill above 225 needs the Artisan rank, trained from character level %d.", level)
		ok := err == nil && need > 225 && level > 0 && strings.Contains(res.Text, want) && res.Gate.Rank == "Artisan" && int64(res.Gate.Level) == level
		out = append(out, benchRow{fmt.Sprintf("%s (%s, skill %d): the rank it needs", tc.recipe, tc.prof, need), strings.ReplaceAll(res.Text, "\n", " "), want, gtRecipeSrc, resultIf(ok, "no Artisan rank, or another level")})
	}
	finish(t, "advice-skillup-artisan-rank", "Offline recipe skill: the Artisan rank above skill 225", out)
}
