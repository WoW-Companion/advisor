package worldbench

// Cases are the Operator's past world questions. Every case holds its key facts or says why it holds none
// (Unverified): a fact nobody could source is not guessed, and an unverified case is left out of the pass rate.
var Cases = []Case{
	{
		Q:      "Where is The Drowned City?",
		Facts:  []Fact{{"Vile Reef"}, {"Stranglethorn"}},
		Source: "the Drowned City entrance is underwater at the Vile Reef off western Stranglethorn Vale (instances rows; internal/paths dungeon entrance benchmark)",
	},
	{
		Q: "Where is Riverglades and how do I get there?",
		// The zone's borders and its boat are the travel graph's edges (internal/route/travel.go) and the zone's UI map 2548
		// is read from the install (docs/design/questie-interop.md): the borders and the boat are from community guides.
		Facts:  []Fact{{"Redridge Mountains", "Badlands", "Burning Steppes", "Swamp of Sorrows"}, {"Powderfuse Port", "Steamwheedle Port"}},
		Source: "travel graph borders (Riverglades touches Redridge Mountains, Badlands, Burning Steppes, Swamp of Sorrows) and the Tanaris boat Steamwheedle Port to Powderfuse Port (internal/route/travel.go; docs/design/questie-interop.md)",
	},
	{
		Q:      "Which Desolace centaur faction is best for a melee rogue?",
		Facts:  []Fact{{"Gelkis"}},
		Source: "the Operator's expected fact, carried over; Gelkis and Magram are the Desolace rival pair (internal/route/rivals_test.go)",
	},
	{
		Q:          "Where can I buy rogue poisons near me?",
		Unverified: "the dataset names no vendor (npcs holds no vendor name) and no cited guide in the repo lists the poison vendors of the capital cities; only a Booty Bay vendor appears, in a test fixture",
	},
	{
		Q:      "Where do I train Artisan skinning in Orgrimmar?",
		Facts:  []Fact{{"Thuwd"}},
		Source: "the Operator's expected fact, carried over; the dataset snapshots hold no Orgrimmar skinning trainer name",
	},
	{
		Q: "How do I get from Orgrimmar to the Badlands?",
		// Horde: the Orgrimmar zeppelin lands at Undercity (or Grom'gol in Stranglethorn Vale), then it is a flight or a walk
		// on the Eastern Kingdoms; Loch Modan borders the Badlands.
		Facts:  []Fact{{"zeppelin"}, {"Undercity", "Grom'gol"}},
		Source: "transports table (Horde zeppelins Orgrimmar-Undercity and Orgrimmar-Grom'gol), borders (Loch Modan-Badlands) and the Orgrimmar to Badlands route test (internal/route/travel.go, traveltool_test.go)",
	},
	{
		Q: "How do I level skinning past 225?",
		// wow-professions.com Forever skinning guide, recorded in the advice snapshot's profession_routes: Artisan
		// Skinning (needs skill 200 and character level 35), level 43-46 yetis and scars in the Feral Scar area for
		// skill 225-280, then Un'Goro Crater for 280-300.
		Facts:  []Fact{{"Artisan"}, {"Feral Scar"}, {"Un'Goro"}},
		Source: "dataset profession_routes, Skinning steps 6-7, recorded from the wow-professions.com Forever skinning leveling guide",
	},
}
