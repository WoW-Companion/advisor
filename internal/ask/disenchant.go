package ask

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/names"
	"github.com/WoW-Companion/advisor/internal/store"
)

// disenchantAsk is a question about disenchanting an item: whether it can be, and what it gives.
var disenchantAsk = regexp.MustCompile(`(?i)\bdis-?enchant\w*|\bde'?(?:d|ing)\b|\bshatter\w*\b|\b(?:turn|break|crack)\w*\b.{0,20}\binto\b.{0,20}\b(?:dust|essences?|shards?)\b|\b(?:which|what) (?:dust|essences?|shards?)\b.{0,30}\b(?:green|uncommon|blue|rare|epic|purple)\b.{0,20}\b(?:give|gives|drop|drops|yield|yields)\b|` + disenchantSource)

// disenchantSource is where a disenchant material comes from, asked without the word: "what does Strange Dust come from", "how do I get Large Glimmering Shards", "where do I farm Dream Dust".
const disenchantSource = `\b(?:come|comes|coming|drop|drops|obtain\w*|get|gets|getting|farm\w*|give|gives|yield|yields|source of|sources of)\b.{0,30}\b(?:strange|soul|vision|dream|illusion) dust\b|\b(?:strange|soul|vision|dream|illusion) dust\b.{0,30}\b(?:come|comes|drop|drops|from|obtain\w*|get|farm\w*)\b|` +
	`\b(?:come|comes|coming|drop|drops|obtain\w*|get|gets|getting|farm\w*|give|gives|yield|yields|source of|sources of)\b.{0,30}\b(?:(?:lesser|greater) (?:magic|astral|mystic|nether|eternal) essence|(?:small|large) (?:glimmering|glowing|radiant|brilliant) shard)s?\b|\b(?:(?:lesser|greater) (?:magic|astral|mystic|nether|eternal) essence|(?:small|large) (?:glimmering|glowing|radiant|brilliant) shard)s?\b.{0,30}\b(?:come|comes|drop|drops|from|obtain\w*|get|farm\w*)\b`

// disenchantBreakDown is "what does [Item] break down into": the words of a disenchant question with no disenchant word, taken for one only when the question links an item.
var disenchantBreakDown = regexp.MustCompile(`(?i)\bbreak(?:s|ing)?\b.{0,20}\bdown\b.{0,12}\binto\b`)

// disenchantBreakGear is "break down" said of uncommon or better gear with no link and no "into": "the minimum enchanting skill to break down green gear". The words are the disenchant question's own.
var disenchantBreakGear = regexp.MustCompile(`(?i)\bbreak(?:s|ing)?\s+down\b.{0,25}\b(?:uncommon|greens?|blues?|epics?|purples?|gear)\b|\b(?:uncommon|greens?|blues?|epics?|purples?)\b.{0,25}\bbreak(?:s|ing)?\s+down\b`)

// disenchantSkillGuide is a question about the Enchanting skill a disenchant takes: the data holds none, a guide page may.
var disenchantSkillGuide = regexp.MustCompile(`(?i)\b(?:skill|levels?|need\w*|require\w*|minimum|how (?:high|much))\b.{0,40}\benchanting\b|\benchanting\b.{0,40}\b(?:skill|levels?|need\w*|require\w*|minimum)\b|` +
	`\bskill\b.{0,40}\bdis-?enchant\w*|\bdis-?enchant\w*.{0,40}\bskill\b|\bdis-?enchant(?:s|ing)?\s+(?:need|require)s?\b|\bwhat\b.{0,25}\b(?:need|require)\w*\b.{0,15}\bto dis-?enchant\b|\benchanting\s+(?:skill\s+)?\d{1,3}\b|\b(?:only|just)\s+(?:an?\s+)?enchanters?\b|\benchanters?\s+only\b|\bwithout\s+(?:the\s+)?enchanting\b`)

// disenchantSkillUpAsk is a question about whether disenchanting raises the Enchanting skill: the guide's Enchanting steps carry a note on it.
var disenchantSkillUpAsk = regexp.MustCompile(`(?i)\b(?:skill ?-?ups?|skill points?|level(?:l?ing| up)|raise|increase|improve|gain|train)\b|\blevel(?:l?ing)?\s+(?:up\s+)?(?:my\s+|your\s+|the\s+)?enchanting\b`)

// disenchantSkillUpLine is the guide's own note on the skill points a disenchant gives (the Enchanting route steps' notes that name disenchanting), "" when the question does not ask for skill points or the
// dataset's route holds no such note.
func disenchantSkillUpLine(ds store.DataStore, text string) string {
	if !disenchantSkillUpAsk.MatchString(text) {
		return ""
	}
	rows, err := ds.Filter("profession_routes", store.Range{Column: "profession", Min: "Enchanting", Max: "Enchanting"})
	if err != nil {
		return ""
	}
	for _, r := range rows {
		if n := strings.TrimSpace(str(r["notes"])); strings.Contains(strings.ToLower(n), "disenchanting") {
			return "- Skill from disenchanting: the wow-professions.com Enchanting guide notes \"" + n + "\"; the data holds no skill-up chance or count for a disenchant, so name no figure beyond the note"
		}
	}
	return ""
}

// disenchantAsked is true for a question about disenchanting: its own words, or "break down" said of a linked item or of uncommon or better gear.
func disenchantAsked(text string) bool {
	return disenchantAsk.MatchString(text) || disenchantBreakDown.MatchString(text) && itemInBrackets.MatchString(text) || disenchantBreakGear.MatchString(text)
}

// DisenchantSkillAsked is true for a question about the Enchanting skill a disenchant needs.
func DisenchantSkillAsked(text string) bool {
	return disenchantAsked(text) && disenchantSkillGuide.MatchString(text)
}

var (
	disenchantClass   = map[int64]string{2: "weapon", 4: "armor"}
	disenchantQuality = map[int64]string{2: "uncommon", 3: "rare", 4: "epic"}
)

// DisenchantFacts is what disenchanting gives for each item the question links by [name], from the item row and the dataset's disenchant bands (item
// class, quality and item level): the materials with their chance and count. An item that is not armor or a weapon of uncommon quality or better cannot be
// disenchanted; an item no band covers, or none the dataset rates, gets no material from memory. "" for a question that is not about disenchanting.
func DisenchantFacts(ds store.DataStore, text string) string {
	if ds == nil || !disenchantAsked(text) {
		return ""
	}
	bands, err := ds.Filter("disenchant_yields", store.Range{Column: "band_id", Min: int64(0)})
	if err != nil {
		bands = nil
	}
	lines := []string{"Disenchanting (from the item rows and the disenchant bands; answer from these, not from memory): " + bandCoverage(bands) +
		"; the data holds no Enchanting skill needed, and no flag for the few items the game will not disenchant"}
	for _, m := range itemInBrackets.FindAllStringSubmatch(text, maxLootItems) {
		name := strings.TrimSpace(m[1])
		hits, _, err := names.Find(ds, names.Items, name, 1)
		var row store.Row
		if err == nil && len(hits) == 1 && strings.EqualFold(hits[0].Name, name) {
			row, _ = ds.Get("items", hits[0].ID)
		}
		lines = append(lines, "- "+name+": "+disenchantLine(ds, bands, row))
	}
	if !itemInBrackets.MatchString(text) {
		for _, row := range gearNamed(ds, text) {
			lines = append(lines, "- "+str(row["name"])+": "+disenchantLine(ds, bands, row))
		}
	}
	lines = append(lines, materialBandLines(ds, bands, text)...)
	lines = append(lines, levelBandLines(ds, bands, text)...)
	if m := requiredLevelGreen.FindStringSubmatch(text); m != nil && !itemLevelGiven.MatchString(text) && !itemInBrackets.MatchString(text) && len(lines) == 1 {
		lv := m[1] + m[2]
		lines = append(lines, "- \"level "+lv+"\" with no item level is the item's required level, and a band is by item level, which is a different number (the item row holds both): give no band or material for it from that level; ask for the item's name or its item level")
	}
	if l := disenchantSkillUpLine(ds, text); l != "" {
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

// gearNamed are the armor and weapon rows of uncommon quality or better whose full name the question gives without a link (the longest name first, none inside another, at most maxLootItems).
func gearNamed(ds store.DataStore, text string) []store.Row {
	rows, err := ds.Filter("items", store.Range{Column: "quality", Min: int64(2)})
	if err != nil {
		return nil
	}
	t := strings.ToLower(text)
	var hits []store.Row
	for _, r := range rows {
		name := str(r["name"])
		if len(name) >= 6 && disenchantClass[i64(r["class_id"])] != "" && i64(r["quality"]) >= 2 && wordIn(t, strings.ToLower(name)) {
			hits = append(hits, r)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return len(str(hits[i]["name"])) > len(str(hits[j]["name"])) })
	var out []store.Row
	var kept []string
	for _, r := range hits {
		low := strings.ToLower(str(r["name"]))
		inside := false
		for _, k := range kept {
			inside = inside || strings.Contains(k, low)
		}
		if inside || len(out) >= maxLootItems {
			continue
		}
		kept = append(kept, low)
		out = append(out, r)
	}
	return out
}

// materialBandLines are a line for each disenchant material the question names (Strange Dust, Soul Dust): the bands that give it, with the chance and count of each, from the rated bands.
func materialBandLines(ds store.DataStore, bands []store.Row, text string) []string {
	t := strings.ToLower(text)
	byName := map[string][]store.Row{}
	var order []string
	named := map[int64]string{} // material id -> its name when the question names it, else ""
	for _, b := range bands {
		if str(b["state"]) == "none" {
			continue
		}
		id := i64(b["material_item_id"])
		n, seen := named[id]
		if !seen {
			if it, err := ds.Get("items", id); err == nil && str(it["name"]) != "" && wordIn(t, strings.ToLower(str(it["name"]))) {
				n = str(it["name"])
			}
			named[id] = n
		}
		if n == "" {
			continue
		}
		if _, ok := byName[n]; !ok {
			order = append(order, n)
		}
		byName[n] = append(byName[n], b)
	}
	sort.Strings(order)
	var lines []string
	for _, n := range order {
		rows := byName[n]
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			if str(a["item_class"]) != str(b["item_class"]) {
				return str(a["item_class"]) > str(b["item_class"])
			}
			if str(a["quality"]) != str(b["quality"]) {
				return qualityRank(str(a["quality"])) < qualityRank(str(b["quality"]))
			}
			return i64(a["min_item_level"]) < i64(b["min_item_level"])
		})
		var parts []string
		for i, b := range rows {
			if i == maxBandsShown {
				parts = append(parts, fmt.Sprintf("and %d more bands", len(rows)-maxBandsShown))
				break
			}
			parts = append(parts, fmt.Sprintf("%s %s item level %d to %d (%.0f%% of the time, %d to %d)", str(b["quality"]), str(b["item_class"]), i64(b["min_item_level"]), i64(b["max_item_level"]), f64(b["chance"])*100, i64(b["min_count"]), i64(b["max_count"])))
		}
		lines = append(lines, "- "+n+": a disenchant material, given by disenchanting "+strings.Join(parts, "; ")+"; no other band gives it in the dataset")
	}
	return lines
}

// maxBandsShown is how many bands a material's line names.
const maxBandsShown = 10

func qualityRank(q string) int {
	switch q {
	case "uncommon":
		return 0
	case "rare":
		return 1
	}
	return 2
}

var (
	itemLevelGiven = regexp.MustCompile(`(?i)\b(?:item ?level|i-?level|ilvl)\s*(\d{1,3})\b|\b(\d{1,3})\s*(?:item ?level|i-?level|ilvl)\b`)
	qualityGiven   = regexp.MustCompile(`(?i)\b(green|uncommon|blue|rare|purple|epic)\b`)
	weaponGiven    = regexp.MustCompile(`(?i)\b(?:weapons?|swords?|axes?|maces?|daggers?|staff|staves|wands?|bows?|guns?|crossbows?|polearms?|spears?|fist weapons?|thrown)\b`)
	armorGiven     = regexp.MustCompile(`(?i)\b(?:armou?r|chest|robes?|helms?|helmets?|boots|gloves|bracers?|belts?|shoulders?|pants|legs|leggings|cloaks?|shields?|vests?|breastplates?|mantles?|caps?|hoods?|rings?|necklaces?|trinkets?)\b`)
)

// levelBandLines are the line for a quality and item level the question gives with no item ("a green armor of item level 33"): the band's materials with their chance and count, for the class the
// question names (armor and weapon when it names none). A level and quality no rated band covers says so and names no material.
func levelBandLines(ds store.DataStore, bands []store.Row, text string) []string {
	lv := itemLevelGiven.FindStringSubmatch(text)
	q := qualityGiven.FindStringSubmatch(text)
	if lv == nil || q == nil {
		return nil
	}
	level := i64(0)
	for _, g := range lv[1:] {
		if g != "" {
			fmt.Sscan(g, &level)
		}
	}
	quality := map[string]string{"green": "uncommon", "uncommon": "uncommon", "blue": "rare", "rare": "rare", "purple": "epic", "epic": "epic"}[strings.ToLower(q[1])]
	classes := []string{"armor", "weapon"}
	switch w, a := weaponGiven.MatchString(text), armorGiven.MatchString(text); {
	case w && !a:
		classes = []string{"weapon"}
	case a && !w:
		classes = []string{"armor"}
	}
	var lines []string
	for _, class := range classes {
		desc := fmt.Sprintf("%s %s of item level %d", quality, class, level)
		parts, state := bandMaterials(ds, bands, class, quality, level)
		if len(parts) == 0 {
			lines = append(lines, "- "+desc+": the dataset has no rated band for it, so what it gives is not known; say so and name no material")
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s: disenchanting gives %s; the band is %s", desc, strings.Join(parts, "; "), state))
	}
	return lines
}

// requiredLevelGreen is a quality and a plain level in one question ("a level 35 green", "a blue of level 40"), no item level: the level a player sees on the item is its required level, no key of a band.
var requiredLevelGreen = regexp.MustCompile(`(?i)\b(?:level|lvl)\s*(\d{1,2})\b[^.?!]{0,12}\b(?:green|uncommon|blue|rare|purple|epic)s?\b|\b(?:green|uncommon|blue|rare|purple|epic)s?\b[^.?!]{0,12}\b(?:level|lvl)\s*(\d{1,2})\b`)

// bandCoverage says which qualities and item levels the dataset's rated bands cover.
func bandCoverage(bands []store.Row) string {
	type span struct{ lo, hi int64 }
	cover := map[string]span{}
	for _, b := range bands {
		if str(b["state"]) == "none" {
			continue
		}
		k := str(b["quality"]) + " " + str(b["item_class"])
		s, ok := cover[k]
		lo, hi := i64(b["min_item_level"]), i64(b["max_item_level"])
		if !ok || lo < s.lo {
			s.lo = lo
		}
		if !ok || hi > s.hi {
			s.hi = hi
		}
		cover[k] = s
	}
	if len(cover) == 0 {
		return "the dataset holds no disenchant band, so what an item gives is not known"
	}
	var parts []string
	for k, s := range cover {
		parts = append(parts, fmt.Sprintf("%s (item level %d to %d)", k, s.lo, s.hi))
	}
	sort.Strings(parts)
	return "only uncommon or better armor and weapons can be disenchanted; the dataset's bands cover " + strings.Join(parts, ", ") + " and nothing else"
}

func disenchantLine(ds store.DataStore, bands []store.Row, row store.Row) string {
	if row == nil {
		return "the dataset has no row for this item, so whether it can be disenchanted and what it gives are not known"
	}
	class, quality := i64(row["class_id"]), i64(row["quality"])
	if disenchantClass[class] == "" || quality < 2 {
		return "cannot be disenchanted: only armor and weapons of uncommon quality or better can be"
	}
	if quality > 4 {
		return "the dataset has no disenchant band for a legendary item, so what it gives is not known"
	}
	il := i64(row["item_level"])
	parts, state := bandMaterials(ds, bands, disenchantClass[class], disenchantQuality[quality], il)
	if len(parts) == 0 {
		return fmt.Sprintf("can be disenchanted (%s %s, item level %d), but the dataset has no rated band for it, so what it gives is not known; say so and name no material", disenchantQuality[quality], disenchantClass[class], il)
	}
	return fmt.Sprintf("can be disenchanted (%s %s, item level %d), giving %s; the band is %s", disenchantQuality[quality], disenchantClass[class], il, strings.Join(parts, "; "), state)
}

// bandMaterials are the materials of the rated band for an item class, quality and item level, as "Soul Dust 83% of the time (2 to 5)" with the most likely first, and the band's state.
func bandMaterials(ds store.DataStore, bands []store.Row, class, quality string, il int64) (parts []string, state string) {
	type mat struct {
		name           string
		chance, per    float64
		minCnt, maxCnt int64
	}
	var mats []mat
	for _, b := range bands {
		if str(b["item_class"]) != class || str(b["quality"]) != quality || il < i64(b["min_item_level"]) || il > i64(b["max_item_level"]) || str(b["state"]) == "none" {
			continue
		}
		state = str(b["state"])
		name := fmt.Sprintf("item %d", i64(b["material_item_id"]))
		if it, err := ds.Get("items", i64(b["material_item_id"])); err == nil && str(it["name"]) != "" {
			name = str(it["name"])
		}
		mats = append(mats, mat{name, f64(b["chance"]), f64(b["per_disenchant"]), i64(b["min_count"]), i64(b["max_count"])})
	}
	sort.Slice(mats, func(i, j int) bool { return mats[i].chance > mats[j].chance })
	for _, m := range mats {
		parts = append(parts, fmt.Sprintf("%s %.0f%% of the time (%d to %d)", m.name, m.chance*100, m.minCnt, m.maxCnt))
	}
	return parts, state
}
