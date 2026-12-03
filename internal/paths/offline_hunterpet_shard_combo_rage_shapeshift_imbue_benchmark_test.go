package paths_test

import "testing"

// The offline class resource benchmark: what the advisor puts in front of the model when a player asks how a hunter tames a pet and keeps its loyalty, how a warlock gets and spends soul shards and uses a
// Soulstone, how a rogue's combo points and energy work, how a warrior builds and keeps rage, what a druid's shapeshift costs, or what a shaman's weapon enchant (an imbue) does, beside the dataset (class_spells:
// a spell's name, rank and the level it is learnable at; an item row's binding and bag class) and the guides (the Forever guides the earlier benchmarks cite: no page was read for this run), with no network.
// The dataset holds the level of each of these spells and nothing of how the game uses them: no pet diet, family, loyalty or happiness, no soul shard rule, no resource maximum or regeneration, no combo point rule,
// no spell cost, no shapeshift cost and no imbue effect or duration. A question about one of those gets the line that says so, no figure from memory, and a guide page the model may read (ask.GuideLookup); a
// question for a level gets the level from class_spells. A game value the dataset lacks is marked "(data)". A row marked "before" gave the model no line, a wrong one, or no guide page before the fix.
// make offline-benchmark runs it; WOWC_BENCH_REPORT receives the tables.

const (
	rsbPetSrc    = "dataset class_spells (Tame Beast, Call Pet, Dismiss Pet, Feed Pet, Revive Pet, Mend Pet, Beast Lore: name, rank, level) and npcs (creature type and a numeric family id): no pet diet, family name, tameable flag, loyalty, happiness or stable slot; guides: taming, feeding and loyalty are guide values"
	rsbShardSrc  = "dataset items (Soul Pouch class 1 subclass 1; Healthstone and Soulstone bonding; no Soul Shard row) and class_spells (Drain Soul, Create Soulstone, Create Healthstone, Summon Voidwalker: name, rank, level); no shard rule, no stone size or duration; guides: shard gain, use and the stones are guide values"
	rsbComboSrc  = "dataset class_spells (Eviscerate, Rupture, Slice and Dice, Kidney Shot, Sinister Strike, Expose Armor, Rip, Ferocious Bite: name, rank, level); no combo point rule, no energy maximum, rate or cost; guides: five combo points, 100 energy and the regeneration rate are guide values"
	rsbRageSrc   = "dataset class_spells (Bloodrage, Berserker Rage, Heroic Strike, stances: name, rank, level); no rage generation, decay, maximum or cost; guides: how rage is gained and lost is a guide value"
	rsbFormSrc   = "dataset class_spells (Bear Form, Dire Bear Form, Cat Form, Travel Form, Aquatic Form, Moonkin Form: name, level); no shapeshift mana cost, no rule for casting or leaving a form; guides: the cost and the rules of a form are guide values"
	rsbImbueSrc  = "dataset class_spells (Rockbiter, Flametongue, Frostbrand, Windfury Weapon: name, rank, level); no imbue effect, duration, proc chance, mana cost or weapon rule; guides: what an imbue does and lasts is a guide value"
	rsbQuietSrc  = "no such question: the imbue and class resource lines must not be added"
	rsbPetHead   = "Hunter pets, diet, abilities and taming:"
	rsbResHead   = "Class resources:"
	rsbCostHead  = "Spell cooldowns, costs and cast times:"
	rsbFormHead  = "Stances, auras, blessings and shapeshift forms:"
	rsbShardHead = "Class reagents, soul shards, totems and rituals:"
	rsbImbueHead = "Shaman weapon imbues:"
	rsbLevelHead = "Class spell levels (class_spells:"
)

// rsbRun is swRun for these questions: the same facts the ask path adds, the same table.
func rsbRun(t *testing.T, area, title string, cases []swCase) {
	t.Helper()
	swRunWith(t, area, title, cases, func(q, class string, level int, dir string) string { return swFacts(q, class, level, dir) })
}

// TestOfflineBenchmarkHunterPetTaming: taming, feeding, loyalty and the stable.
func TestOfflineBenchmarkHunterPetTaming(t *testing.T) {
	rsbRun(t, "hunter-pet", "Offline hunter pet taming and loyalty", []swCase{
		{q: "What level does a hunter learn Tame Beast?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Tame Beast (hunter): level 10."}, guide: 1, game: "class_spells Tame Beast level 10; the taming quest is a guide value", src: rsbPetSrc},
		{q: "How do I tame a pet?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no beast family table"}, guide: 1, data: "the dataset holds no tameable beast row", game: "Tame Beast on a tameable beast: a guide value", src: rsbPetSrc},
		{q: "What does pet loyalty do?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no pet loyalty, happiness"}, guide: 1, data: "the dataset holds no loyalty rule", game: "loyalty levels are a guide value", src: rsbPetSrc},
		{q: "How do I raise my pet's loyalty level?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no pet loyalty, happiness"}, guide: 1, data: "the dataset holds no loyalty rule", game: "loyalty grows with the pet's happiness over time: a guide value", src: rsbPetSrc},
		{q: "Will my pet run away if its happiness drops?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no pet loyalty, happiness"}, guide: 1, data: "the dataset holds no happiness rule", game: "an unhappy pet can leave: a guide value", src: rsbPetSrc},
		{q: "What does a wolf eat?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no pet diet or food type"}, guide: 1, data: "the dataset holds no pet diet", game: "a pet's diet is a guide value", src: rsbPetSrc},
		{q: "How do I feed my pet?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no pet diet or food type"}, guide: 1, data: "the dataset holds no pet diet", game: "Feed Pet with a food of the pet's diet: a guide value", src: rsbPetSrc},
		{q: "Can I tame an elite beast?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no tameable or exotic flag"}, guide: 1, data: "the dataset holds no tameable flag", game: "which beasts are tameable is a guide value", src: rsbPetSrc},
		{q: "How many pets can I keep in the stable?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "stable slot"}, guide: 1, data: "the dataset holds no stable slot rule", game: "the number of stable slots is a guide value", src: rsbPetSrc},
		{q: "Can my pet be a higher level than me?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbPetHead, "no pet level range"}, guide: 1, data: "the dataset holds no pet level rule", game: "a pet's level and training points are guide values", src: rsbPetSrc},
		{q: "When does a hunter learn Revive Pet?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Revive Pet (hunter): level 10."}, guide: 0, game: "class_spells Revive Pet level 10", src: rsbPetSrc},
		{q: "At what levels does a hunter get Mend Pet?", class: "HUNTER", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Mend Pet (hunter): Rank 1 level 12; Rank 2 level 20; Rank 3 level 28; Rank 4 level 36; Rank 5 level 44; Rank 6 level 52; Rank 7 level 60"}, guide: 0, game: "class_spells Mend Pet ranks 1 to 7 at levels 12, 20, 28, 36, 44, 52, 60", src: rsbPetSrc},
	})
}

// TestOfflineBenchmarkWarlockShards: soul shards and the stones.
func TestOfflineBenchmarkWarlockShards(t *testing.T) {
	rsbRun(t, "warlock-shards", "Offline warlock soul shards and stones", []swCase{
		{q: "How many soul shards can a warlock carry?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead, "no soul shard rule", "Stack size:"}, guide: 1, data: "the dataset holds no shard limit or stack size", game: "shards stack and take bag room: a guide value", src: rsbShardSrc},
		{q: "How do I get soul shards?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead, "how they are gained"}, guide: 1, data: "the dataset holds no shard rule", game: "Drain Soul on a dying enemy gives a shard: a guide value", src: rsbShardSrc},
		{q: "What does Drain Soul give?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead, "how they are gained"}, guide: 1, data: "the dataset holds no shard rule", game: "a shard from a target that dies under Drain Soul: a guide value", src: rsbShardSrc, before: true},
		{q: "What level does a warlock learn Drain Soul?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Drain Soul (warlock): Rank 1 level 10; Rank 2 level 24; Rank 3 level 38; Rank 4 level 52"}, not: []string{rsbShardHead}, guide: 0, game: "class_spells Drain Soul ranks 1 to 4 at levels 10, 24, 38, 52", src: rsbShardSrc},
		{q: "How long does a Soulstone last?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead, "no Soulstone or Healthstone size, duration or cooldown"}, not: []string{"Buff and debuff durations:"}, guide: 1, data: "the dataset holds no stone duration", game: "a Soulstone's duration is a guide value", src: rsbShardSrc, before: true},
		{q: "How do I use a Soulstone on a party member?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead, "Death and resurrection:"}, guide: 1, data: "the dataset holds no stone rule", game: "the stone is placed on a target before it dies: a guide value", src: rsbShardSrc, before: true},
		{q: "Do I lose my shards when I die?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead}, guide: 1, data: "the dataset holds no shard rule", game: "shards stay in the bags: a guide value", src: rsbShardSrc, before: true},
		{q: "Does summoning a voidwalker use a soul shard?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead, "Warlock minions:", "no soul shard cost for a summon"}, guide: 1, data: "the dataset holds no summon cost", game: "a summon spell's shard cost is a guide value", src: rsbShardSrc},
		{q: "Can I keep soul shards in a Soul Pouch?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbShardHead, "Quivers, ammo pouches and class bags:"}, guide: 1, data: "the dataset holds no bag slot rule", game: "Soul Pouch is a bag of class 1 subclass 1 that holds shards: a guide value", src: rsbShardSrc},
		{q: "What level does a warlock learn Create Healthstone?", class: "WARLOCK", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Create Healthstone (warlock): Rank 1 level 10; Rank 2 level 22; Rank 3 level 34; Rank 4 level 46; Rank 5 level 58"}, guide: 0, game: "class_spells Create Healthstone ranks 1 to 5 at levels 10, 22, 34, 46, 58", src: rsbShardSrc},
	})
}

// TestOfflineBenchmarkRogueComboEnergy: combo points and energy.
func TestOfflineBenchmarkRogueComboEnergy(t *testing.T) {
	rsbRun(t, "rogue-combo-energy", "Offline rogue combo points and energy", []swCase{
		{q: "How many combo points can a rogue have?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbResHead, "combo points"}, guide: 1, data: "the dataset holds no combo point rule", game: "a rogue holds at most five combo points: a guide value", src: rsbComboSrc, before: true},
		{q: "What does a combo point do?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbResHead, "build combo points on a target"}, guide: 1, data: "the dataset holds no combo point rule", game: "finishing moves are stronger with more points: a guide value", src: rsbComboSrc, before: true},
		{q: "Do combo points stay when I change target?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbResHead}, guide: 1, data: "the dataset holds no combo point rule", game: "combo points belong to the target: a guide value", src: rsbComboSrc, before: true},
		{q: "Which rogue moves are finishing moves?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbResHead}, guide: 1, data: "the dataset holds no move type", game: "Eviscerate, Slice and Dice, Rupture, Kidney Shot and Expose Armor spend points: a guide value", src: rsbComboSrc, before: true},
		{q: "How many combo points does Slice and Dice use?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Slice and Dice (rogue): Rank 1 level 10; Rank 2 level 42", rsbResHead}, guide: 1, data: "the dataset holds no combo point rule", game: "class_spells Slice and Dice levels 10 and 42; its duration by points is a guide value", src: rsbComboSrc, before: true},
		{q: "How fast do I regain energy as a rogue?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbResHead, "no maximum, rate"}, guide: 1, data: "the dataset holds no energy regeneration", game: "energy refills at a fixed rate up to 100: a guide value", src: rsbComboSrc, before: true},
		{q: "What is a rogue's maximum energy?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbResHead, "rogues use energy"}, guide: 1, data: "the dataset holds no energy maximum", game: "the maximum is 100: a guide value", src: rsbComboSrc},
		{q: "What does Adrenaline Rush do to my energy?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbResHead}, guide: 1, data: "the dataset holds no spell effect", game: "it speeds energy regeneration for a time: a guide value", src: rsbComboSrc, before: true},
		{q: "How much energy does Sinister Strike cost?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbCostHead, "no cooldown, global cooldown, cast time, range, or mana, rage, energy or focus cost"}, guide: 1, data: "the dataset holds no energy cost", game: "an ability's energy cost is a guide value", src: rsbComboSrc},
		{q: "What level does a rogue learn Eviscerate?", class: "ROGUE", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Eviscerate (rogue): Rank 1 level 1; Rank 2 level 8; Rank 3 level 16; Rank 4 level 24; Rank 5 level 32; Rank 6 level 40; Rank 7 level 48; Rank 8 level 56; Rank 9 level 60"}, not: []string{rsbResHead}, guide: 0, game: "class_spells Eviscerate ranks 1 to 9", src: rsbComboSrc},
		{q: "What uses combo points for a druid in cat form?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbResHead, "druids in cat form also build combo points"}, guide: 1, data: "the dataset holds no combo point rule", game: "Rip and Ferocious Bite spend points: a guide value", src: rsbComboSrc, before: true},
	})
}

// TestOfflineBenchmarkWarriorRage: rage generation, decay and cost.
func TestOfflineBenchmarkWarriorRage(t *testing.T) {
	rsbRun(t, "warrior-rage", "Offline warrior rage", []swCase{
		{q: "How does rage work for a warrior?", want: []string{rsbResHead, "warriors use rage"}, guide: 1, data: "the dataset holds no rage rule", game: "rage is gained by dealing and taking damage: a guide value", src: rsbRageSrc},
		{q: "How does a warrior generate rage?", want: []string{rsbResHead, "generation or decay rule"}, guide: 1, data: "the dataset holds no rage rule", game: "rage comes from damage dealt and taken: a guide value", src: rsbRageSrc},
		{q: "What happens to my rage when combat ends?", want: []string{rsbResHead, "generation or decay rule"}, guide: 1, data: "the dataset holds no rage decay", game: "rage drains out of combat: a guide value", src: rsbRageSrc, before: true},
		{q: "What is rage?", want: []string{rsbResHead, "warriors use rage"}, guide: 1, data: "the dataset holds no rage rule", game: "rage is the warrior's resource: a guide value", src: rsbRageSrc, before: true},
		{q: "How does Bloodrage work?", want: []string{rsbResHead}, guide: 1, data: "the dataset holds no spell effect", game: "Bloodrage gives rage at a health cost over time: a guide value", src: rsbRageSrc, before: true},
		{q: "How much rage does Berserker Rage give?", want: []string{rsbResHead}, guide: 1, data: "the dataset holds no spell effect", game: "Berserker Rage's rage is a guide value", src: rsbRageSrc, before: true},
		{q: "How much rage does Heroic Strike cost?", want: []string{rsbCostHead}, guide: 1, data: "the dataset holds no rage cost", game: "an ability's rage cost is a guide value", src: rsbRageSrc},
		{q: "Do I keep my rage when I change stance?", want: []string{rsbFormHead, "no rage kept or lost on a switch"}, guide: 1, data: "the dataset holds no stance rule", game: "a switch costs rage unless a talent keeps some: a guide value", src: rsbRageSrc},
		{q: "Why is my warrior always out of rage?", want: []string{rsbResHead}, guide: 1, data: "the dataset holds no rage rule", game: "rage comes from combat: a guide value", src: rsbRageSrc, before: true},
		{q: "What level does a warrior learn Bloodrage?", want: []string{rsbLevelHead, "- Bloodrage (warrior): level 10."}, not: []string{rsbResHead}, guide: 0, game: "class_spells Bloodrage level 10", src: rsbRageSrc},
		{q: "What level does a warrior learn Berserker Rage?", want: []string{rsbLevelHead, "- Berserker Rage (warrior): level 30."}, not: []string{rsbResHead}, guide: 0, game: "class_spells Berserker Rage level 30", src: rsbRageSrc},
	})
}

// TestOfflineBenchmarkDruidShapeshift: the cost and the rules of a form.
func TestOfflineBenchmarkDruidShapeshift(t *testing.T) {
	rsbRun(t, "druid-shapeshift", "Offline druid shapeshift cost", []swCase{
		{q: "How much mana does Bear Form cost?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbFormHead, "mana cost"}, guide: 1, data: "the dataset holds no shapeshift cost", game: "a form costs mana to enter: a guide value", src: rsbFormSrc},
		{q: "What is the mana cost to shift into cat form?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbFormHead, "mana cost"}, guide: 1, data: "the dataset holds no shapeshift cost", game: "a form costs mana to enter: a guide value", src: rsbFormSrc},
		{q: "Does it cost mana to shift out of a form?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbFormHead, "mana cost"}, guide: 1, data: "the dataset holds no shapeshift cost", game: "leaving a form is a guide value", src: rsbFormSrc, before: true},
		{q: "Does a druid lose mana when leaving a form?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbFormHead}, guide: 1, data: "the dataset holds no shapeshift rule", game: "mana is kept in a form: a guide value", src: rsbFormSrc, before: true},
		{q: "Can I shapeshift in combat?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbFormHead}, guide: 1, data: "the dataset holds no shapeshift rule", game: "a druid may shift in combat: a guide value", src: rsbFormSrc},
		{q: "Does a druid gain rage in bear form?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbFormHead, rsbResHead, "rage in bear form"}, guide: 1, data: "the dataset holds no rage rule", game: "bear form uses rage: a guide value", src: rsbFormSrc},
		{q: "What level does a druid learn Cat Form?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Cat Form (druid): level 20."}, guide: 1, game: "class_spells Cat Form level 20", src: rsbFormSrc},
		{q: "What level does a druid learn Dire Bear Form?", class: "DRUID", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Dire Bear Form (druid): level 40."}, guide: 1, game: "class_spells Dire Bear Form level 40", src: rsbFormSrc},
		{q: "What are the druid forms?", class: "DRUID", dir: "usability_snapshot", want: []string{"The druid's forms in class_spells"}, guide: 0, game: "class_spells lists Bear, Aquatic, Cat, Travel, Dire Bear and Moonkin Form", src: rsbFormSrc, before: true},
	})
}

// TestOfflineBenchmarkShamanImbue: the weapon enchants a shaman casts on a weapon.
func TestOfflineBenchmarkShamanImbue(t *testing.T) {
	rsbRun(t, "shaman-imbue", "Offline shaman weapon enchants", []swCase{
		{q: "What does Flametongue Weapon do?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead, "no effect, duration, charge, proc chance or mana cost"}, guide: 1, data: "the dataset holds no imbue effect", game: "a fire damage imbue: a guide value", src: rsbImbueSrc, before: true},
		{q: "How long does Rockbiter Weapon last?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead}, guide: 1, data: "the dataset holds no imbue duration", game: "an imbue lasts a set time: a guide value", src: rsbImbueSrc, before: true},
		{q: "Can I put Windfury Weapon on a two-handed weapon?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead, "two-handed"}, guide: 1, data: "the dataset holds no imbue weapon rule", game: "which weapon takes an imbue is a guide value", src: rsbImbueSrc, before: true},
		{q: "What weapons can Windfury Weapon be used on?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead}, guide: 1, data: "the dataset holds no imbue weapon rule", game: "which weapon takes an imbue is a guide value", src: rsbImbueSrc, before: true},
		{q: "What is the proc chance of Windfury Weapon?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead, "proc chance"}, guide: 1, data: "the dataset holds no proc chance", game: "the proc chance is a guide value", src: rsbImbueSrc, before: true},
		{q: "How much does Frostbrand Weapon slow enemies?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead}, guide: 1, data: "the dataset holds no imbue effect", game: "the slow is a guide value", src: rsbImbueSrc, before: true},
		{q: "Does Flametongue Weapon stack with a poison or an oil?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead, "stacks with a poison, an oil or a sharpening stone"}, guide: 1, data: "the dataset holds no stacking rule", game: "an imbue and a temporary enchant share a weapon: a guide value", src: rsbImbueSrc, before: true},
		{q: "Which weapon enchant should an enhancement shaman use?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead}, guide: 1, data: "the dataset holds no imbue ranking", game: "the best imbue is a guide value", src: rsbImbueSrc, before: true},
		{q: "Do shaman weapon buffs stay after logging out?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead, "log out or death"}, guide: 1, data: "the dataset holds no imbue rule", game: "whether an imbue survives a log out is a guide value", src: rsbImbueSrc, before: true},
		{q: "Should I use Windfury Weapon or Flametongue Weapon?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbImbueHead}, guide: 1, data: "the dataset holds no imbue ranking", game: "the better imbue is a guide value", src: rsbImbueSrc, before: true},
		{q: "What level does a shaman learn Windfury Weapon?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Windfury Weapon (shaman): Rank 1 level 30; Rank 2 level 40; Rank 3 level 50; Rank 4 level 60"}, not: []string{rsbImbueHead}, guide: 0, game: "class_spells Windfury Weapon ranks 1 to 4 at levels 30, 40, 50, 60", src: rsbImbueSrc},
		{q: "When do shamans get Frostbrand Weapon?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Frostbrand Weapon (shaman): Rank 1 level 20; Rank 2 level 28; Rank 3 level 38; Rank 4 level 48; Rank 5 level 58"}, not: []string{rsbImbueHead}, guide: 0, game: "class_spells Frostbrand Weapon ranks 1 to 5 at levels 20, 28, 38, 48, 58", src: rsbImbueSrc},
		{q: "What level does a shaman learn Rockbiter Weapon?", class: "SHAMAN", dir: "usability_snapshot", want: []string{rsbLevelHead, "- Rockbiter Weapon (shaman): Rank 1 level 1; Rank 2 level 8"}, not: []string{rsbImbueHead}, guide: 0, game: "class_spells Rockbiter Weapon ranks 1 to 7 from level 1", src: rsbImbueSrc},
	})
}

// TestOfflineBenchmarkClassResourceQuiet: questions that share a word with these lines do not get them.
func TestOfflineBenchmarkClassResourceQuiet(t *testing.T) {
	rsbRun(t, "class-resource-quiet", "Offline imbue and class resource lines: questions they must not answer", []swCase{
		{q: "How does the Windfury Totem work?", class: "SHAMAN", dir: "usability_snapshot", not: []string{rsbImbueHead}, game: "a totem question", src: rsbQuietSrc},
		{q: "What level does a shaman learn Flametongue Totem?", class: "SHAMAN", dir: "usability_snapshot", not: []string{rsbImbueHead}, game: "a totem level question", src: rsbQuietSrc},
		{q: "Is Windfury Axe worth keeping?", class: "WARRIOR", dir: "usability_snapshot", not: []string{rsbImbueHead}, game: "an item question", src: rsbQuietSrc},
		{q: "What is the best enchant for my warrior's chest?", class: "WARRIOR", dir: "usability_snapshot", not: []string{rsbImbueHead}, game: "an Enchanting question", src: rsbQuietSrc},
		{q: "What level does a rogue learn Sinister Strike?", class: "ROGUE", dir: "usability_snapshot", not: []string{rsbResHead}, game: "a spell level question", src: rsbQuietSrc},
		{q: "What level does a hunter learn Feed Pet?", class: "HUNTER", dir: "usability_snapshot", not: []string{rsbResHead, rsbImbueHead}, game: "a spell level question", src: rsbQuietSrc},
	})
}
