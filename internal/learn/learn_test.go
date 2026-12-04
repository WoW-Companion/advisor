package learn

import (
	"bytes"
	"sort"
	"strings"
	"testing"

	"github.com/parquet-go/parquet-go"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/store"
)

type recipeRow struct {
	SpellID     int32  `parquet:"spell_id"`
	Line        string `parquet:"skill_line_name"`
	Name        string `parquet:"name"`
	Creates     int32  `parquet:"creates_item_id"`
	LearnSkill  int16  `parquet:"learn_skill"`
	LearnedFrom string `parquet:"learned_from"`
}

type trainerRow struct {
	Npc       int32    `parquet:"npc_id"`
	Name      string   `parquet:"name"`
	Prof      string   `parquet:"profession"`
	ZoneID    int32    `parquet:"zone_id"`
	Zone      string   `parquet:"zone_name"`
	X         *float64 `parquet:"x,optional"`
	Y         *float64 `parquet:"y,optional"`
	Faction   string   `parquet:"faction"`
	Recipes   int32    `parquet:"recipes"`
	Reporters int32    `parquet:"reporters"`
}

type trainerSpell struct {
	Npc   int32 `parquet:"npc_id"`
	Spell int32 `parquet:"spell_id"`
	Skill int16 `parquet:"required_skill"`
}

type npcRow struct {
	ID   int64  `parquet:"id"`
	Name string `parquet:"name"`
	Zone string `parquet:"zone_name"`
}

type itemRow struct {
	ID   int64  `parquet:"id"`
	Name string `parquet:"name"`
}

type vendorRow struct {
	Npc   int32 `parquet:"npc_id"`
	Item  int32 `parquet:"item_id"`
	Price int64 `parquet:"price_copper"`
}

type recipeItem struct {
	Item  int32 `parquet:"item_id"`
	Spell int32 `parquet:"teaches_spell_id"`
	Skill int16 `parquet:"required_skill"`
}

func table[T any](t *testing.T, rows []T) store.SizedReaderAt {
	t.Helper()
	var buf bytes.Buffer
	if err := parquet.Write(&buf, rows); err != nil {
		t.Fatal(err)
	}
	return store.SizedReaderAt{ReaderAt: bytes.NewReader(buf.Bytes()), Size: int64(buf.Len())}
}

func fp(v float64) *float64 { return &v }

func data(t *testing.T) store.DataStore {
	return store.New(store.ReaderSource{
		"recipes": table(t, []recipeRow{
			{500, "Blacksmithing", "Runed Copper Gauntlets", 90, 1, "trainer"},
			{501, "Blacksmithing", "Bronze Hammer", 91, 90, "trainer"},
			{502, "Blacksmithing", "Plans: Thorium Bar", 92, 1, "item"},
			{700, "Leatherworking", "Embossed Leather Boots", 94, 1, "trainer"},
			{701, "Leatherworking", "Fine Leather Belt", 95, 150, "trainer"},
			{600, "Alchemy", "Minor Healing Potion", 93, 1, "trainer"},
		}),
		"trainers": table(t, []trainerRow{
			{1, "Alliance Smith", "Blacksmithing", 12, "Elwynn Forest", fp(40), fp(60), "Alliance", 20, 3},
			{2, "Horde Smith", "Blacksmithing", 14, "Durotar", fp(50), fp(50), "Horde", 20, 3},
			{3, "Far Alliance Smith", "Blacksmithing", 1537, "Ironforge", fp(50), fp(40), "Alliance", 30, 3},
			{4, "Questie Smith", "Blacksmithing", 0, "", nil, nil, "Horde", 5, 1},
		}),
		"trainer_spells": table(t, []trainerSpell{{1, 501, 90}}),
		"npcs":           table(t, []npcRow{{10, "Recipe Vendor", "Orgrimmar"}, {1, "Alliance Smith", ""}}),
		"items":          table(t, []itemRow{{90, "Runed Copper Gauntlets"}, {70, "Plans: Thorium Bar"}}),
		"vendor_sources": table(t, []vendorRow{{10, 70, 12500}}),
		"recipe_items":   table(t, []recipeItem{{70, 502, 0}}),
	})
}

func char(faction, zone string) character.Character {
	c := character.Character{Faction: faction, Professions: []character.Skill{{Name: "Blacksmithing"}}}
	if zone != "" {
		c.Location = &character.Location{Zone: zone}
	}
	return c
}

func TestTrainerChosenByFactionAndDistance(t *testing.T) {
	ds := data(t)
	for _, tc := range []struct{ faction, zone, want string }{
		{"Alliance", "Ironforge", "Far Alliance Smith in Ironforge (50, 40)"},
		{"Alliance", "Elwynn Forest", "Alliance Smith in Elwynn Forest (40, 60)"},
		{"Horde", "Elwynn Forest", "Horde Smith in Durotar (50, 50)"},
		{"Alliance", "Durotar", "Far Alliance Smith in Ironforge (50, 40)"}, // no same-zone trainer: an Alliance one, never the Horde one
	} {
		res, err := Find(char(tc.faction, tc.zone), ds, nil, "Runed Copper Gauntlets")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.Text, "Learn it from "+tc.want) || strings.Contains(res.Text, "Horde Smith") && tc.faction == "Alliance" {
			t.Errorf("%s in %s: %s", tc.faction, tc.zone, res.Text)
		}
		if len(res.Ways) > MaxWays {
			t.Errorf("%d ways", len(res.Ways))
		}
	}
}

func TestQuestiePlacesATrainerTheDatasetCannot(t *testing.T) {
	ds := data(t)
	qx := &questie.Index{
		Areas: map[int]questie.Area{1637: {UIMap: 85, Zone: "Orgrimmar"}},
		Npcs:  map[int]questie.Entity{4: {Name: "Questie Smith", Faction: "H", Spawns: []questie.Spawn{{Area: 1637, X: 77.3, Y: 21.8}}}},
	}
	res, err := Find(char("Horde", "Orgrimmar"), ds, qx, "Runed Copper Gauntlets")
	if err != nil {
		t.Fatal(err)
	}
	want := "Learn it from Questie Smith in Orgrimmar (77, 22) (from your Questie database)."
	if !strings.Contains(res.Text, want) || !res.Ways[0].Questie {
		t.Errorf("want %q first:\n%s", want, res.Text)
	}
}

func TestVendorSoldRecipe(t *testing.T) {
	res, err := Find(char("Horde", "Orgrimmar"), data(t), nil, "Plans: Thorium Bar")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Ways) != 1 || res.Ways[0].Kind != Vendor || !strings.HasPrefix(res.Text, "Buy the recipe from Recipe Vendor in Orgrimmar for 1g 25s.") {
		t.Errorf("%+v\n%s", res.Ways, res.Text)
	}
	if res.Gate.Unknown || strings.Contains(res.Text, "trainer will show") {
		t.Errorf("an item recipe has no trainer gate: %s", res.Text)
	}
}

func TestClientMinimumOfOneStatesNoNumber(t *testing.T) {
	ds := data(t)
	res, _ := Find(char("Alliance", "Elwynn Forest"), ds, nil, "Runed Copper Gauntlets")
	if !res.Gate.Unknown || res.Gate.Skill != 0 || !strings.Contains(res.Text, "The trainer will show whether you can learn it yet.") {
		t.Errorf("gate %+v\n%s", res.Gate, res.Text)
	}
	if strings.Contains(res.Text, "skill 1") || strings.Contains(res.Text, "Blacksmithing 1") {
		t.Errorf("a number was stated: %s", res.Text)
	}
	real, _ := Find(char("Alliance", "Elwynn Forest"), ds, nil, "Bronze Hammer")
	if real.Gate.Skill != 90 || !strings.Contains(real.Text, "It needs Blacksmithing 90.") {
		t.Errorf("trainer value lost: %+v", real.Gate)
	}
}

func TestGateCounts(t *testing.T) {
	got := GateCounts(data(t))
	if got["Blacksmithing"] != 1 || got["Alchemy"] != 1 || got["Leatherworking"] != 1 || len(got) != 3 {
		t.Errorf("%v", got)
	}
}

func npc(name, sub, faction string, flags, area int, x, y float64) questie.Entity {
	return questie.Entity{Name: name, Sub: sub, Faction: faction, Flags: flags, Spawns: []questie.Spawn{{Area: area, X: x, Y: y}}}
}

func leatherIndex() *questie.Index {
	return &questie.Index{
		Areas: map[int]questie.Area{1: {UIMap: 85, Zone: "Orgrimmar"}, 2: {UIMap: 87, Zone: "Ironforge"}, 3: {UIMap: 88, Zone: "Thunder Bluff"}},
		Npcs: map[int]questie.Entity{
			1: npc("Orc Leatherer", "Leatherworking Trainer", "H", 0, 1, 60, 50),
			2: npc("Dwarf Leatherer", "Leatherworking Trainer", "A", 0, 2, 30, 30),
			3: npc("Far Tauren", "Leatherworking Trainer", "H", 0, 3, 40, 40),
			4: npc("Leather Goods", "Leatherworking Supplies", "H", 0, 1, 61, 51),
			5: npc("Journeyman Orc", "Journeyman Leatherworker", "H", 0, 1, 70, 70),
			6: npc("Expert Orc", "Expert Leatherworker", "H", 0, 1, 80, 80),
		},
	}
}

func TestQuestieTrainerWhenDatasetHasNone(t *testing.T) {
	qx := leatherIndex()
	res, err := Find(char("Horde", "Orgrimmar"), data(t), qx, "Embossed Leather Boots")
	if err != nil {
		t.Fatal(err)
	}
	want := "Learn it from Orc Leatherer, Leatherworking Trainer, in Orgrimmar (60, 50) (from your Questie database)."
	if !strings.HasPrefix(res.Text, want) {
		t.Errorf("want %q first:\n%s", want, res.Text)
	}
	if strings.Contains(res.Text, "Dwarf") || strings.Contains(res.Text, "Leather Goods") {
		t.Errorf("wrong faction or a vendor: %s", res.Text)
	}
	al, _ := Find(char("Alliance", "Ironforge"), data(t), qx, "Embossed Leather Boots")
	if !strings.HasPrefix(al.Text, "Learn it from Dwarf Leatherer, Leatherworking Trainer, in Ironforge (30, 30)") {
		t.Errorf("%s", al.Text)
	}
	// Away from the zone, the same continent beats the other one.
	far, _ := Find(char("Horde", "Durotar"), data(t), qx, "Embossed Leather Boots")
	if !strings.Contains(far.Text, "Orc Leatherer") {
		t.Errorf("%s", far.Text)
	}
}

func TestRankTierSuitsTheSkill(t *testing.T) {
	qx := leatherIndex()
	c := char("Horde", "Orgrimmar")
	c.Professions = []character.Skill{{Name: "Leatherworking", Rank: &[]int{100}[0]}}
	res, _ := Find(c, data(t), qx, "Embossed Leather Boots")
	if !strings.HasPrefix(res.Text, "Learn it from Journeyman Orc, Journeyman Leatherworker, in Orgrimmar") {
		t.Errorf("skill 100 should go to the Journeyman:\n%s", res.Text)
	}
	// A recipe gated at 150 still suits the Journeyman; the apprentice trainer does not reach it.
	res, _ = Find(c, data(t), qx, "Fine Leather Belt")
	if !strings.HasPrefix(res.Text, "Learn it from Journeyman Orc") {
		t.Errorf("gate 150:\n%s", res.Text)
	}
	c.Professions[0].Rank = &[]int{200}[0]
	res, _ = Find(c, data(t), qx, "Embossed Leather Boots")
	if !strings.HasPrefix(res.Text, "Learn it from Expert Orc") {
		t.Errorf("skill 200 should go to the Expert:\n%s", res.Text)
	}
}

func TestTrainerOfRules(t *testing.T) {
	for _, tc := range []struct {
		sub   string
		flags int
		prof  string
		tier  int
	}{
		{"Blacksmithing Trainer", 0, "Blacksmithing", 75},
		{"Junior Blacksmithing Trainer", 0, "Blacksmithing", 75},
		{"Journeyman Blacksmith", 0, "Blacksmithing", 150},
		{"Expert Blacksmith", 0, "Blacksmithing", 225},
		{"Artisan Blacksmith", 0, "Blacksmithing", 300},
		{"First Aid Trainer", 0, "First Aid", 75},
		{"Blacksmith", 0x10, "Blacksmithing", 75},
		{"Blacksmith", 0, "", 0},
		{"Blacksmithing Supplies", 0x10, "", 0},
		{"", 0x10, "", 0},
	} {
		p, tier, ok := questie.TrainerOf(questie.Entity{Sub: tc.sub, Flags: tc.flags})
		if p != tc.prof || tier != tc.tier || ok != (tc.prof != "") {
			t.Errorf("%q flags %d: %q %d %v", tc.sub, tc.flags, p, tier, ok)
		}
	}
}

func seenChar() character.Character {
	c := char("Alliance", "Ironforge")
	c.Seen = &character.Observed{
		Trainers: []character.SeenTrainer{
			{NPC: 77, Name: "Seen Smith", Map: 84, X: 30.5, Y: 70, Faction: "Alliance", T: 9, Offers: []character.SeenOffer{
				{Name: "Runed Copper Gauntlets", Cost: 1250, Skill: "Blacksmithing", SkillLevel: 75, Spell: 500}}},
			{NPC: 78, Name: "Horde Seen Smith", Faction: "Horde", T: 10, Offers: []character.SeenOffer{{Name: "Runed Copper Gauntlets", Spell: 500}}},
		},
		Vendors: []character.SeenVendor{{NPC: 79, Name: "Seen Seller", X: 5, Y: 6, T: 3, Items: []character.SeenStock{{ItemID: 70, Price: 30000}}}},
	}
	return c
}

func TestSeenTrainerLeadsWithCostAndSkillGate(t *testing.T) {
	res, err := Find(seenChar(), data(t), nil, "Runed Copper Gauntlets")
	if err != nil {
		t.Fatal(err)
	}
	w := res.Ways[0]
	if !w.Seen || w.Name != "Seen Smith" || w.Price == "" {
		t.Fatalf("first way %+v", w)
	}
	for _, want := range []string{"Learn it from Seen Smith", "(30, 70)", "for " + w.Price, "(seen by you)"} {
		if !strings.Contains(res.Text, want) {
			t.Errorf("text lacks %q: %s", want, res.Text)
		}
	}
	if res.Gate.Skill != 75 || strings.Contains(res.Text, "Horde Seen Smith") {
		t.Errorf("gate %+v, text %s", res.Gate, res.Text)
	}
	// Without the sighting the dataset's own trainer answers, unmarked.
	plain, _ := Find(char("Alliance", "Ironforge"), data(t), nil, "Runed Copper Gauntlets")
	if strings.Contains(plain.Text, "seen by you") || plain.Ways[0].Seen {
		t.Errorf("unmarked answer: %s", plain.Text)
	}
}

func TestSeenVendorLeadsWithItsPrice(t *testing.T) {
	res, err := Find(seenChar(), data(t), nil, "Plans: Thorium Bar")
	if err != nil {
		t.Fatal(err)
	}
	if w := res.Ways[0]; !w.Seen || w.Kind != Vendor || w.Name != "Seen Seller" || !strings.Contains(res.Text, "(seen by you)") || w.Price == "" {
		t.Errorf("%+v / %s", w, res.Text)
	}
}

// A recipe a recipe item teaches, with no vendor or drop the dataset can name, is not sent to a trainer.
func TestItemRecipeWithNoNamedPlace(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"recipes":      table(t, []recipeRow{{502, "Blacksmithing", "Synthetic Plates", 92, 1, "item"}, {501, "Blacksmithing", "Synthetic Bar", 91, 90, "trainer"}}),
		"items":        table(t, []itemRow{{70, "Plans: Synthetic Plates"}}),
		"recipe_items": table(t, []recipeItem{{70, 502, 0}}),
		"trainers":     table(t, []trainerRow{}),
	})
	res, err := Find(char("Horde", ""), ds, nil, "Synthetic Plates")
	if err != nil {
		t.Fatal(err)
	}
	want := "It is learned from the recipe item Plans: Synthetic Plates, but the game data you have names no place that sells or drops it.\nIt makes item 92, which the game data does not name."
	if len(res.Ways) != 0 || res.Text != want || res.Makes != "" || res.MakesID != 92 {
		t.Errorf("text %q, %d ways", res.Text, len(res.Ways))
	}
	// the recipe item's own name finds the recipe, though the recipe is called otherwise
	if it, err := Find(char("Horde", ""), ds, nil, "plans: synthetic plates"); err != nil || it.Recipe != "Synthetic Plates" {
		t.Errorf("recipe item name: %v %+v", err, it)
	}
	res, err = Find(char("Horde", ""), ds, nil, "Synthetic Bar")
	if err != nil || !strings.HasPrefix(res.Text, "Ask a Blacksmithing trainer") {
		t.Errorf("a trainer recipe still points to the trainers: %v %q", err, res.Text)
	}
}

// A recipe item found by its exact name is the recipe it teaches, even when the recipe is named differently; the answer says what the recipe makes.
func TestFindByRecipeItemName(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"recipes":      table(t, []recipeRow{{502, "Alchemy", "Transmute: Synthetic Plates", 92, 225, "item"}}),
		"items":        table(t, []itemRow{{70, "Recipe: Transmute Synthetic Plates"}, {92, "Synthetic Plates"}}),
		"recipe_items": table(t, []recipeItem{{70, 502, 225}}),
		"trainers":     table(t, []trainerRow{}),
	})
	res, err := Find(char("Horde", ""), ds, nil, "Recipe: Transmute Synthetic Plates")
	if err != nil || res.Recipe != "Transmute: Synthetic Plates" || res.Makes != "Synthetic Plates" || !strings.HasSuffix(res.Text, "\nIt makes Synthetic Plates.") {
		t.Errorf("%v %+v", err, res)
	}
	if res, err = Find(char("Horde", ""), ds, nil, "Synthetic Plates"); err != nil || res.Recipe != "Transmute: Synthetic Plates" {
		t.Errorf("by the item it makes: %v %+v", err, res)
	}
}

// A bare name that is a recipe item's name without its prefix finds the recipe the item teaches, though the dataset names that recipe and its product differently.
func TestFindByRecipeItemNameWithoutPrefix(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"recipes":      table(t, []recipeRow{{503, "Alchemy", "Elixir of Synthetic Strength", 93, 245, "item"}}),
		"items":        table(t, []itemRow{{71, "Recipe: Elixir of Synthetics"}, {93, "Elixir of Synthetic Strength"}}),
		"recipe_items": table(t, []recipeItem{{71, 503, 245}}),
		"trainers":     table(t, []trainerRow{}),
	})
	res, err := Find(char("Horde", ""), ds, nil, "Elixir of Synthetics")
	if err != nil || res.Recipe != "Elixir of Synthetic Strength" || !strings.Contains(res.Text, "Recipe: Elixir of Synthetics") {
		t.Errorf("%v %+v", err, res)
	}
	if _, err = Find(char("Horde", ""), ds, nil, "Elixir of Nothing"); err == nil {
		t.Error("a name no recipe item has finds a recipe")
	}
}

func TestMakesLine(t *testing.T) {
	for _, tc := range []struct {
		r    Result
		want string
	}{
		{Result{Makes: "Steel Bar", MakesID: 3860}, "It makes Steel Bar."},
		{Result{MakesID: 7}, "It makes item 7, which the game data does not name."},
		{Result{}, "The game data lists no item this recipe makes."},
	} {
		if got := MakesLine(tc.r); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.r, got, tc.want)
		}
	}
}

func TestRankLine(t *testing.T) {
	lvl := func(n int) *int { return &n }
	for _, tc := range []struct {
		name         string
		have, need   int
		level        *int
		want, absent string
	}{
		{"below the level", 0, 190, lvl(15), "Skill above 150 needs the Expert rank, trained from character level 20. You are level 15, so not yet.", ""},
		{"at the level", 0, 190, lvl(20), "trained from character level 20.", "not yet"},
		{"skill already reached", 190, 190, lvl(15), "trained from character level 20.", "not yet"},
		{"level unknown", 0, 190, nil, "trained from character level 20.", "not yet"},
	} {
		got := RankLine("Expert", 150, 20, tc.have, tc.need, tc.level)
		if !strings.Contains(got, tc.want) || tc.absent != "" && strings.Contains(got, tc.absent) {
			t.Errorf("%s: %q", tc.name, got)
		}
	}
}

func TestRankForNoDataset(t *testing.T) {
	if _, _, _, ok := RankFor(nil, 190); ok {
		t.Error("a rank was named with no dataset")
	}
}

// TestTrainerWithoutFactionKeepsToOwnSideCapital: the dataset gives no faction for a trainer, so one in the other side's capital or
// starting zone is not offered, and one in a neutral zone is offered to both.
func TestTrainerWithoutFactionKeepsToOwnSideCapital(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"trainers": table(t, []trainerRow{
			{1, "Orgrimmar Cook", "Cooking", 1, "Orgrimmar", nil, nil, "", 1, 3},
			{2, "Stormwind Cook", "Cooking", 2, "Stormwind City", nil, nil, "", 1, 3},
			{3, "Gadgetzan Cook", "Cooking", 3, "Tanaris", nil, nil, "", 1, 3},
		}),
	})
	for _, tc := range []struct {
		faction string
		want    []string
	}{{"Horde", []string{"Orgrimmar Cook", "Gadgetzan Cook"}}, {"Alliance", []string{"Stormwind Cook", "Gadgetzan Cook"}}} {
		var got []string
		for _, w := range ProfessionTrainers(character.Character{Faction: tc.faction}, ds, nil, "Cooking") {
			got = append(got, w.Name)
		}
		sort.Strings(got)
		sort.Strings(tc.want)
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s: trainers %v, want %v", tc.faction, got, tc.want)
		}
	}
}

type tierRow struct {
	Prof    string `parquet:"profession"`
	How     string `parquet:"how"`
	Npc     int32  `parquet:"npc_id"`
	Faction string `parquet:"faction"`
	Place   string `parquet:"place"`
}

// TestTrainerWithNoZoneTakesTheGuidePlaceAndSide: a trainers row with no zone and no faction is placed and sided by the
// guide trainer of profession_tiers with the same npc id, so a trainer of the other side is never offered, one the guide
// calls neutral (or does not list) is offered to both, and a place "Town, Zone" is the zone.
func TestTrainerWithNoZoneTakesTheGuidePlaceAndSide(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"trainers": table(t, []trainerRow{
			{1, "Tepa", "Tailoring", 0, "", nil, nil, "", 9, 3},
			{2, "Melynn", "Tailoring", 0, "", nil, nil, "", 9, 3},
			{3, "Kitta", "Tailoring", 0, "", nil, nil, "", 9, 3},
			{4, "Daryl", "Tailoring", 5, "Hillsbrad Foothills", nil, nil, "", 9, 3},
			{5, "Nobody", "Cooking", 0, "", nil, nil, "", 9, 3},
			{6, "Shurome", "Cooking", 0, "", nil, nil, "", 9, 3},
		}),
		"profession_tiers": table(t, []tierRow{
			{"Tailoring", "trainer", 1, "Horde", "Thunder Bluff"},
			{"Tailoring", "trainer", 2, "Alliance", "Darnassus"},
			{"Tailoring", "trainer", 3, "Alliance", "Tower of Azora, Elwynn Forest"},
			{"Tailoring", "trainer", 4, "Horde", "Tarren Mill, Hillsbrad Foothills"},
			{"Cooking", "trainer", 6, "Both", "Emerald Sanctuary, Felwood"},
		}),
	})
	for _, tc := range []struct{ faction, prof, want string }{
		{"Horde", "Tailoring", "Daryl in Hillsbrad Foothills,Tepa in Thunder Bluff"},
		{"Alliance", "Tailoring", "Kitta in Elwynn Forest,Melynn in Darnassus"},
		{"Horde", "Cooking", "Nobody,Shurome in Felwood"},
		{"Alliance", "Cooking", "Nobody,Shurome in Felwood"},
	} {
		var got []string
		for _, w := range ProfessionTrainers(character.Character{Faction: tc.faction}, ds, nil, tc.prof) {
			got = append(got, strings.TrimSuffix(w.Name+" in "+w.Zone, " in "))
		}
		sort.Strings(got)
		if g := strings.Join(got, ","); g != tc.want {
			t.Errorf("%s %s: trainers %q, want %q", tc.faction, tc.prof, g, tc.want)
		}
	}
}

func TestZoneIn(t *testing.T) {
	for text, want := range map[string]bool{"what level is Duskwood?": true, "is Un'Goro Crater ok at 50": true, "what level is the Valley of Heroes": false, "how do I get to Winter": false, "": false} {
		if got := ZoneIn(text); got != want {
			t.Errorf("ZoneIn(%q) = %v, want %v", text, got, want)
		}
	}
}

func skinData(t *testing.T) store.DataStore {
	return store.New(store.ReaderSource{
		"trainers": table(t, []trainerRow{
			{7088, "", "Skinning", 0, "", nil, nil, "", 1, 1},
			{9001, "Barrens Skinner", "Skinning", 17, "The Barrens", fp(50), fp(50), "Horde", 3, 2},
			{9002, "", "Skinning", 0, "", nil, nil, "", 1, 1},
			{9003, "Cook Teacher", "Cooking", 17, "The Barrens", fp(10), fp(10), "Horde", 3, 2},
		}),
	})
}

func skinIndex() *questie.Index {
	return &questie.Index{
		Areas: map[int]questie.Area{1: {UIMap: 85, Zone: "Orgrimmar"}, 2: {UIMap: 88, Zone: "Thunder Bluff"}},
		Npcs: map[int]questie.Entity{
			7088: npc("Orgrim Skinner", "Skinning Trainer", "H", 0, 1, 63, 21),
			9001: npc("Barrens Skinner", "Skinning Trainer", "H", 0, 2, 1, 1),
			9004: npc("Bluff Skinner", "Skinning Trainer", "H", 0, 2, 40, 40),
		},
	}
}

func wayNames(ws []Way) []string {
	var n []string
	for _, w := range ws {
		n = append(n, w.Name)
	}
	return n
}

func TestNamelessTrainerIsFilledAndMergedWithQuestieOnes(t *testing.T) {
	c := char("Horde", "Orgrimmar")
	ws := ProfessionTrainers(c, skinData(t), skinIndex(), "Skinning")
	got := strings.Join(wayNames(ws), ",")
	// 7088 is named and placed from Questie and listed first; 9002 has no name anywhere and is dropped;
	// 9004 comes from Questie alone; 9001 is in both and appears once.
	if got != "Orgrim Skinner,Bluff Skinner,Barrens Skinner" && got != "Orgrim Skinner,Barrens Skinner,Bluff Skinner" {
		t.Fatalf("got %s", got)
	}
	if ws[0].Zone != "Orgrimmar" || !ws[0].HasXY || ws[0].X != 63 {
		t.Errorf("not placed: %+v", ws[0])
	}
}

func TestGatheringTrainerTeachesEveryRank(t *testing.T) {
	c := char("Horde", "Orgrimmar")
	c.Professions = []character.Skill{{Name: "Skinning", Rank: &[]int{225}[0]}}
	f := &finder{c: c, ds: skinData(t), qx: skinIndex(), skill: 225}
	for _, w := range f.questieTrainers("Skinning", 300) {
		if w.miss != 0 {
			t.Errorf("%s cannot teach Artisan", w.Name)
		}
	}
	lf := &finder{c: c, ds: skinData(t), qx: leatherIndex(), skill: 225}
	for _, w := range lf.questieTrainers("Leatherworking", 300) {
		if w.Name == "Orc Leatherer" && w.miss != 1 {
			t.Errorf("a non-gathering trainer keeps its tier rule: %+v", w)
		}
	}
}

func TestPlayerInCapitalGetsThatCapitalsTrainerFirst(t *testing.T) {
	ws := ProfessionTrainers(char("Horde", "Thunder Bluff"), skinData(t), skinIndex(), "Skinning")
	if len(ws) == 0 || ws[0].Zone != "Thunder Bluff" {
		t.Errorf("%v", wayNames(ws))
	}
	ws = ProfessionTrainers(char("Horde", "Orgrimmar"), skinData(t), skinIndex(), "Skinning")
	if len(ws) == 0 || ws[0].Name != "Orgrim Skinner" {
		t.Errorf("%v", wayNames(ws))
	}
}

type pricedSpell struct {
	Npc   int32 `parquet:"npc_id"`
	Spell int32 `parquet:"spell_id"`
	Skill int16 `parquet:"required_skill"`
	Cost  int64 `parquet:"cost_copper"`
}

// A trainer's price for the recipe is the trainer_spells row's cost, the trainer's own first and the lowest any trainer showed for a trainer with none.
func TestTrainerPriceIsTheRowsCost(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"recipes": table(t, []recipeRow{{501, "Blacksmithing", "Bronze Hammer", 91, 90, "trainer"}}),
		"trainers": table(t, []trainerRow{
			{1, "Alliance Smith", "Blacksmithing", 12, "Elwynn Forest", fp(40), fp(60), "Alliance", 20, 3},
			{3, "Far Alliance Smith", "Blacksmithing", 1537, "Ironforge", fp(50), fp(40), "Alliance", 30, 3},
		}),
		"trainer_spells": table(t, []pricedSpell{{1, 501, 90, 500}, {3, 501, 90, 0}}),
		"npcs":           table(t, []npcRow{{1, "Alliance Smith", ""}}),
		"items":          table(t, []itemRow{{91, "Bronze Hammer"}}),
	})
	res, err := Find(char("Alliance", "Elwynn Forest"), ds, nil, "Bronze Hammer")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Learn it from Alliance Smith in Elwynn Forest (40, 60) for 5s", "Far Alliance Smith in Ironforge (50, 40) for 5s"} {
		if !strings.Contains(res.Text, want) {
			t.Errorf("lacks %q:\n%s", want, res.Text)
		}
	}
}

// A recipe item whose vendor rows name an NPC the npcs table lacks is still sold by a vendor: the answer keeps that and the lowest price, names no place and sends no one to a trainer.
func TestItemRecipeWithUnnamedVendors(t *testing.T) {
	ds := store.New(store.ReaderSource{
		"recipes":        table(t, []recipeRow{{502, "Tailoring", "Red Synthetic Bag", 92, 50, "item"}}),
		"items":          table(t, []itemRow{{70, "Pattern: Red Synthetic Bag"}}),
		"recipe_items":   table(t, []recipeItem{{70, 502, 0}}),
		"vendor_sources": table(t, []vendorRow{{3556, 70, 200}, {777, 70, 450}}),
		"npcs":           table(t, []npcRow{{9, "Someone Else", "Elwynn Forest"}}),
		"trainers":       table(t, []trainerRow{}),
	})
	res, err := Find(char("Horde", ""), ds, nil, "Red Synthetic Bag")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"names no place that sells or drops it.", "Its rows do say 2 vendors sell it (from 2s), without naming a vendor or creature."} {
		if len(res.Ways) != 0 || !strings.Contains(res.Text, want) {
			t.Errorf("want %q in %q (%d ways)", want, res.Text, len(res.Ways))
		}
	}
	if got := unnamedSources(1, 0, 0); got != " Its rows do say a vendor sells it, without naming a vendor or creature." {
		t.Errorf("one vendor, no price: %q", got)
	}
	if got := unnamedSources(0, 0, 2); got != " Its rows do say 2 creatures drop it, without naming a vendor or creature." {
		t.Errorf("two creatures: %q", got)
	}
	if got := unnamedSources(0, 0, 0); got != "" {
		t.Errorf("no rows: %q", got)
	}
}
