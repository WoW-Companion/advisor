# Profession plans

`profession_plan(character, profession?)` plans leveling for each of the character's professions (or
the one named) from the dataset's `recipes` and `recipe_reagents` tables, the captured skill level,
bags and bank.

**Which recipes.** A recipe is a candidate when its learn skill is at most the character's skill (a
recipe with no learn skill is kept and noted). With the dataset's thresholds, a recipe is **orange**
below `yellow_skill` and **yellow** from there up to `grey_skill`; at or above grey it is dropped.
The client stores no green threshold, so none is shown; for counting crafts, green starts halfway
between `yellow_skill` and `grey_skill`, as in the game. Orange come first, then yellow; within a
difficulty the highest learn skill first, then the lowest spell id. Recipes with no thresholds
follow, ordered by learn skill, marked `unknown`: whether they give skill-ups is not known. At most
5 are listed.

**Materials.** Each reagent shows the count needed, the count in bags and bank, and what is missing.
A recipe with no reagent rows says "reagents unknown". With no bank capture, counts are bags only and
the plan says so.

**Keep list.** `professions.KeepList` returns the bag and bank items that are reagents of recipes
learnable within 50 skill points of the character's skill (learn skill at most skill + 50) and not
yet grey. It feeds the digest's `keep_materials`; with no recipes in the dataset for the character's
professions, the digest falls back to its name guess.

## Skill-up paths

`profession_plan` also computes a path (`professions.ComputePath`) from the character's skill to
`target_skill`, by default the highest tier cap the character's level allows (tiers and level gates come
from the curated `profession_notes`). It leads with the next step, then lists consecutive bands: per
band the cheapest recipe that is orange or yellow there, with an alternative. At most 8 bands show
per part; `part` asks for the next ones.

**Skill-ups per craft.** An orange craft gives a skill point, a yellow craft three times in four, a green
craft one time in four, a grey craft none. A band ends where its recipe turns green when anything else
fits, and the same recipe carries on in one band when nothing does. These chances fit the craft counts of the
wow-professions.com Forever guides (mean error 8% over 106 steps; the old flat one in two was 17%).

**Learn skills.** Where the dataset's learn skill is only an estimate (its `learn_skill_source` says `estimate`),
a recipe is not planned before 10 skill points under its yellow start, whatever the estimate says. Cloth bolts
a band makes for their own skill-ups are kept, priced low and counted as held for the later bands that use
them. Tailoring plans also say when to train Expert (Tailoring 125, level 20) and name the trainer.

**Gathering professions.** Herbalism, Mining and Skinning level by gathering, not crafting. Where no recipe
covers a stretch, the plan names the best herbs or ores the dataset's `gathering_nodes` say the skill opens, and
where they grow, or says that the dataset lists none; Fishing lists its catches by zone.

**Cost.** Materials held in bags or bank are free (and used up as the path goes). A missing material costs
its vendor price, or a little effort when gathered with a gathering profession the character has, fished
with Fishing, or disenchanted from the character's own gear; otherwise the Auction House is assumed cheap.
A recipe taught by a recipe item adds the cost of the item (vendor price, a drop, a quest); a trainer
recipe adds the trainer's cost.

**Prep.** Feeders and special cases from the notes, "fish in <zone> for <item>" from `fishing_catches`,
gathering nodes at a level-appropriate skill, which of the character's items disenchant into a missing
material, and for Enchanting the rod to make first. The trainer is the one in the character's zone, else
the one teaching the most recipes.

**Pairings.** `pairings=true` ranks the curated pairings by what the character already has, their class and
play style. Any pair is fine, and the answer says so.

A question that names a class ("which professions should a mage take?") is answered for that class, whoever asks: the pair that suits its armor first, the notes' reasons, and none of the asking character's own holdings. A question about gold or selling adds a line that the data holds vendor prices only and cannot rank pairs by gold. A question of when to stop leveling a profession for gold, or whether to level it or sell what it yields, gets the `Profession gold and skill:` limit line: the data holds no profit or stop level, so the advisor names no skill or gold figure and the model may read a guide when the player allows it.

`professions.NextSkillUp` gives the one-line "next skill-up: make N × X" for the digest's profession entries.

## Skills with no ranks (Lockpicking)

Lockpicking has no recipes, rank tiers or trainer. Its cap is 5 × the character level, up to 300, and it rises only by picking
locks. The dataset marks such a skill with a `profession_notes` rules row whose text gives the multiple ("five times the
character level, up to 300"); a dataset from before that row still treats Lockpicking this way. The generic rank path never plans
a level-bound skill: `professions.LevelBound` is checked first, so no Journeyman or Artisan step, rank cap or trainer is named for it.

The advice for it (`profession_plan`, a skill-up question, the plan's profession line) reads:

- the cap for the character's level, and when the skill is at the cap, that the cap rises 5 per level and that is the limit;
- the player's faction's step of `lockpicking_routes` (plus the steps for both) covering the skill: place, zone, object, the
  step's alternatives and notes, then the next step, and the character level that unlocks it when its band starts above the cap;
- the lockboxes in the bags against `lock_requirements`: the ones the skill opens now (with the colour at the player's skill:
  orange under 25 over the lock's requirement, yellow under 50, green under 75, grey after) and the ones that need more skill;
- with an older dataset that has no route table: the cap rule, no place named, "no route data is loaded", and the lockboxes in the bags.

In the route, a Lockpicking line reads "Pick <object> here" when a trip enters the step's zone; no train errand exists for it.

The advice benchmark judges a skill-up question with `benchsummary.SkillUpResult`: when the dataset has route data for the skill,
an answer that names no place or item to use is a differ, however plainly it says the data has no answer.

## Benchmark command

`wowc-advisor profession-plan --profession <name> [--from N] [--to N] [--level L] [--faction horde|alliance]
[--gather <profession>] [--known <spell ids>] [--dataset <dir or URL>] [--json]` runs the same planner for a synthetic fresh
character (level 60 by default, skill `--from` 1, empty bags and bank, no gathering profession unless
`--gather` is given). It needs no game install and no capture; `--dataset` is a directory or the base URL of a
published dataset (default `$WOWC_DATASET`).

The output lists every band (skill range, recipe, crafts, orange, yellow and green crafts, expected skill-ups, the
materials), then totals: each material with its count and where it comes from (a vendor with the copper cost,
gathering, fishing, disenchanting with the item class, quality and level range, a drop of 5% or more, or
"rare"), recipe items to buy or find, the tier gates with the trainer's cost for the recipes the path learns,
and an efficiency score. Model: an orange craft is 1 skill point, a yellow one 0.75, a green one 0.25; ties between recipes go
to fewer crafts, then the lower spell id, so the same dataset always gives the same output. Fishing has no
recipes: its bands are catches (one per skill point) with the catch list by zone.

Plans follow the dataset's `learn_skill` and `learn_skill_source` (trainer, recipe_item, client or estimate): no
recipe is planned before its learn skill, and an estimate is shown as "around skill N". A band never crosses a
rank cap (75, 150, 225): it stops there and the next band names the rank and the character level it needs.
By default only trainer and vendor recipes are planned; a recipe from a drop, quest or reputation is used only
when the character knows it (`--known` takes spell ids), and up to two such recipes are listed per band as "if
you have the pattern". A material made by a recipe the character can use (smelting for bars, the profession's
own grinding stones, bolts and cured leather) is expanded to its own reagents, with the skill-ups the crafts
give; ore, herbs, leather and cloth say how to gather them or that the Auction House sells them, and only a
material with no source at all is "rare". The "Check" section lists each band's recipe with its learn skill
and where it comes from.

## Where to learn a recipe

`where_to_learn` answers "who trains that?". For a trainer recipe it lists up to three trainers of the profession (those that teach the recipe when the dataset says so), for the character's faction or neutral, nearest first: the character's zone, then their continent, then the rest. The price beside a trainer is the `trainer_spells` row's training cost for the recipe (the trainer's own, else the lowest any trainer of it showed); none is given when the rows hold none. Coordinates come from the dataset's trainers row, else from the player's QuestieDB spawns (marked "from your Questie database"). A recipe taught by an item lists the vendor, drop or quest that gives the item. The answer's last line says what the recipe makes, from the recipe row's item and the item's name ("It makes Steel Bar."), with no count (the dataset holds none); an enchant lists no item, and a recipe whose item the dataset has no row for gives the item id and says the data does not name it. The recipe can be named by what it makes ("Arcanite Bar" finds Transmute: Arcanite) or by the exact name of the recipe item that teaches it ("Recipe: Transmute Arcanite", "Recipe: Elixir of Giants"), whatever the recipe itself is called. The dataset names no vendor for any recipe item (its npcs table holds no row for the vendors `vendor_sources` lists) and holds no quest row for one, so such a recipe is answered "names no place that sells or drops it".

The skill gate is the trainer's required skill when the dataset has it. Where the only value is the client minimum of 1 for a trainer recipe, no number is stated: the trainer shows whether you can learn it yet. Called with no recipe, the tool counts those recipes per profession.

## Where to gather and fish

A free-text question about an ore or herb node, or about fishing, is answered from the dataset's own rows (`ask`'s gathering facts). A skill the question states ("what can I mine at 100 mining?") is compared with each listed node's skill. A fishing question finds a zone by its name with or without "the", "Vale", "Forest", "Foothills" or "Mountains", and a fish by its name with or without "Raw"; a capital or starting zone of one faction is marked as that faction's.

`where_to_gather` answers "where can I mine copper?" (an `item`, optionally with `kind`: mine, herb or fish) and "where should I fish at my level?" (a `kind` alone). It reads the herb nodes, ore veins and fishing schools from the player's own QuestieDB, so it needs Questie installed; the dataset's gathering tables are empty.

- **Item answer.** Up to three zones with the most nodes or schools that yield the item (ids from either source agree, and one item may come from several object ids), the character's own zone first, with one or two sample coordinates, the nearest to the character first within their own zone.
- **Level answer.** The character's skill comes from their profession. A node suits them when it needs no more than that skill; the best are those within 50 points under it, else the highest they can take. The skill a node needs is the curated `profession_notes` figure for its name (sections `nodes` or `gathering`, `skill_min`), else the dataset's `skill_required`, else the lowest required level of what it yields.
- **Planner.** `profession_plan` uses the same zones in the "Mine/Pick/Fish X: Zone: Node (x, y)" lines for the materials a path still needs.
- Every place read from Questie is marked "from your Questie database". Without Questie, or when its object rows are missing or unreadable, nothing is guessed: the answer says no place is known and the planner keeps its dataset lines.

## How a skill-up plan chooses (cost model)

- **Material cost.** A vendor-sold material costs its price; a gathered one 20 plus twice its node's skill; dust, essence and shard from disenchanting 100 ("disenchant level-N greens or buy"); anything else is weighted by tier (copper < tin < iron < mithril < thorium; linen < wool < silk < mageweave < runecloth; light < medium < heavy < thick < rugged leather). Gems and elemental, rare-drop or cooldown materials weigh 3000. A crafted material costs what its reagents cost; the expansion never follows a recipe inside itself.
- **Choice.** Each band takes the recipe with the lowest cost per expected skill point, counting the skill-ups the intermediate crafts give. A band over 25 raw materials per skill point is rejected when another recipe fits.
- **Recipe sources, in order:** trainer; vendor-sold recipe items; quest-reward recipes whose quest level and faction fit the character, named with the quest; drops and other patterns only as "if you have the pattern".
- **Left out by default:** specialisation recipes (Dragonscale, Elemental and Tribal Leatherworking, Armorsmith and Weaponsmith Blacksmithing, Goblin and Gnomish Engineering; a word counts only in its own profession, so Cooking's Goblin Deviled Clams stays) unless the character knows them, and recipes that make or use a cooldown material (Mooncloth, Salt Shaker, Arcanite, transmutes).
- **Gaps.** When no recipe covers a stretch, the band says "No trainer or vendor recipe covers 285–300", names the patterns or quests that would, and the plan goes on to the target.
- **Guide check.** The benchmark ends its band list with one "Guide check:" line: each band's recipe and how it is learnt (trainer, vendor pattern, quest recipe, known, or GAP).

## Trainer confidence

`recipes.learned_from = trainer` only means no recipe item teaches the spell. A plan therefore checks `trainer_spells` (and the trainers the player opened): a trainer recipe is **confirmed** when an offer lists its spell and **unconfirmed** otherwise, shown as "probably from your trainer; check when you visit". Order of preference at a similar cost: confirmed trainer, vendor, quest the character can take, unconfirmed trainer, drops (an unconfirmed trainer recipe costs a fixed surcharge). A recipe with no trainer offer whose pattern only drops from an instance boss (or is known to, like the Gordok Ogre Suit) is a drop, not a trainer recipe. A made material that would take more than 10 raw materials per unit (light leather ground up to heavier grades) is bought instead. The guide-check line names the confidence per band. First Aid keeps Minor and Lesser Healing Potion: the client lists them there and the trainer data confirms them.

**Seen by you.** What the addon recorded comes before the dataset. A recipe in the character's
own recipe list (`recipes[<profession>]`) is known, is never "learned" again, and keeps its observed
reagents and product; a recipe only that list has is planned by its observed name, with a skill range
estimated from its colour. An offer from a trainer the player opened (matched by name) gives
"your trainer teaches it" with the observed cost and level, replacing the estimate; an offer shown as
unavailable says what it needs. An opened vendor's price replaces `vendor_sources` for the item and
names the vendor, nearest first. Every observed fact says when it was seen, and one older than 30
days says its prices may have changed.

## Advice benchmark

`make advice-benchmark` plans every profession for synthetic characters (skill 1, 75, 150, 225 and 285) and
compares the plans with the dataset (recipe colours, reagent counts, rank caps, learn skills) and with the Forever
guides recorded as facts in `internal/professions/testdata/forever_guides.json`. A second half
(`internal/professions/advice_costs_benchmark_test.go`) checks the money and places: each trainer recipe's price
against `trainer_spells` and never planned before the skill a trainer asks, the trainer gate totals (an unknown price is
never shown as 0c), a trainer of the profession on the character's own side with a name and a zone, each vendor material
and vendor pattern at the item's base price (`items.buy_price`, what a character with no reputation pays; a vendor's
reported price can be lower because of a reputation discount), the vendor totals, and the nodes a gathering plan names. It also checks the stat
priority of every class and spec and its suffixes against the dataset's `random_suffixes`
(`internal/stats/benchmark_test.go`). A difference from the dataset fails the run (one the dataset itself causes, such as a trainer with no name or zone, is listed as "differ (data)" and fails nothing); a difference from a guide is
listed in the table (`BENCH_REPORT=<file>`), since a guide's route is one good route and the planner picks its own by
cost. `BENCH_DATASET=<dir>` names a dataset; without it the latest release is downloaded.
When a guide's own steps craft the profession's tool (Enchanting's Runed Copper Rod, Engineering's Arclight Spanner),
the benchmark also checks that the plan from skill 1 names the tool; a plan never leaves that out.
The benchmark also plans Poisons and Mining's smelting recipes at skill 1, 150 and 285, every profession for an
Alliance character from skill 75, and reads every class and spec the dataset's `talent_builds` names against the stat
profiles (`advice_wider_benchmark_test.go`, `TestStatBenchmarkDatasetSpecs`). Where the dataset holds two recipes of one
name (the Long Silken Cloak is spell 3861 and 439094), a check reads the row of the plan's own spell id, and a guide
step the row with the lower id, so a run never depends on map order.
`advice_trainers_benchmark_test.go` adds the trainer and recipe-source answers: every trainable profession's trainers for
each side (a side comes from the trainer's zone, else from the guide trainer of `profession_tiers` with the same npc id) and
the plan's "Trainer to visit" line, a character standing in a zone, one trainer recipe and one vendor pattern per crafting
profession with the skill each needs, and the skill-up answers of all twelve routes against the full `profession_routes`
table. A trainer of the other side, a place that is not the dataset's or a skill that is not the dataset's fails the run; a
missing name, zone or vendor name in the tables is listed as a difference and fails nothing.

`make offline-benchmark` runs the same kind of comparison with no network, on a fixed sample: real dataset rows in
`testdata/advice_snapshot` (eight professions up to skill 75, the items the stat cases use with their stats and
armor, every profession route and rank trainer, and the talent builds, nodes and priorities; rebuild it from a
built dataset with `scripts/advice-snapshot.sh <dataset dir>`, which needs duckdb). Each profession is planned
from skill 1 and every band is set beside the raw dataset rows (how the recipe is learnt, what learning it costs, the
materials and their counts, the orange crafts, each rank's trainer cost); `internal/professions/offline_benchmark_test.go`
also states ten recipes' thresholds, learn skills and reagents as literals, checks what `Plan` lists to make next,
and sets the planner's craft counts and the Forever guides' reagents side by side. The stat half
(`internal/gear/offline_benchmark_test.go`) checks the item stat amounts the advisor reads, the best chest upgrade
for several classes, the order two items take by their amounts, the totals of worn gear, the armor and older stats
(bonus healing and damage, extra armor) of ten items, and gear comparisons with and without the addon's captured stats.
`internal/professions/offline_routes_benchmark_test.go` sets the skill-up answer for eighteen characters, and every
profession's route as the advisor reads it, beside the raw `profession_routes` rows (steps, crafts left, materials per
craft, alternatives, the zones of a gathering step). `internal/talents/offline_benchmark_test.go` sets every spec's
"do I have a checked build" answer beside the dataset's talent rows, and the next points of a checked build (four
specs' real nodes written one row per point) beside the next rows of the table; the dataset holds no
Forever leveling build yet, so each class is listed as a dataset-side difference. The tests also run
in `make verify`; `BENCH_REPORT=<file>` receives the tables.

`internal/ask/offline_guide_benchmark_test.go` (area `guide-sources`, also `make offline-benchmark`) checks the guide-sourced
side of a profession answer: each recorded Forever leveling guide page may be read by the guide tool, look-alike addresses may not,
a recipe-source or farming question is offered the guide lookup, and a leveling question the planner answers is not sent to a guide.

`internal/professions/offline_wholeroute_benchmark_test.go` (areas `professions-whole-route`, `professions-bracket-materials`,
`professions-route-materials`, `professions-gold-cost-*`, `professions-limited-stock` and `professions-whole-route-no-answer`)
checks what a profession takes from skill 1 to the cap: the route the advisor reads (recipe order, step boundaries, crafts in all)
beside the `profession_routes` rows and the recorded Forever guide, the materials of the three steps a skill-up answer shows and of
the whole route (crafts times the table's per-craft counts), the vendor price of a plan's materials and of learning its recipes
(`items.buy_price`, else the cheapest listing), and the questions the dataset cannot answer (a profession with no route, the
skill cap, a stretch no recipe covers, a material no vendor sells, a trainer recipe with no price). A material only limited-stock
vendors sell is marked "limited stock" in the plan. The dataset route and the recorded guide split some steps differently; those
rows are listed as "differ (data)".

`internal/professions/offline_advice_benchmark_test.go` (also `make offline-benchmark`, areas `advice-quest-*`,
`advice-gear-*` and `advice-recipe-*`) checks three kinds of advice a player acts on directly, on the quest, quest
line and Everloot tables of `testdata/places_snapshot` and the item, recipe and loot tables of `testdata/advice_snapshot`:
the next quest in a line (its position, what a turn-in unlocks, the level window an open quest must sit in, the
faction and level the advisor states), the gear offered for a slot (slot, armor type, class mask, required level,
item level against the worn item, and no item with none of the class's stats ahead of one that has some), and where a
recipe is learned or a material drops (vendors and trainers the dataset names, the skill a recipe needs, drop
counts). Cases the dataset has no answer for check that the advisor says so and names nothing. The dataset names no
recipe vendor, trainer or most dropping creatures, which the run lists as "differ (data)".

`internal/paths/offline_consumables_benchmark_test.go` (also `make offline-benchmark`, areas `advice-enchant-*`,
`advice-consumable-*`, `advice-mount-*` and `advice-consumables-no-answer`) checks enchants, consumables and mounts
on `testdata/consumables_snapshot` (rebuild it from a built dataset with `testdata/consumables_snapshot/build.sh <dataset dir>`,
which needs duckdb): the skill and the way an enchant recipe is learned, the skill, binding and recipe of a flask,
elixir, potion or food, the price a vendor shows against `items.buy_price`, the level each mount item needs against
the level the advisor assumes a mount from (`session.MountLevel`), and the answer for a mount the dataset names no
source for. The dataset holds no gem item, no enchant slot or stat, no flask duration or stat, and no mount
source, faction or riding skill; those cases check that the advisor says so and states none.

`internal/paths/offline_reputation_benchmark_test.go` and `internal/professions/offline_secondary_benchmark_test.go` (also
`make offline-benchmark`, areas `advice-reputation-vendor-*`, `advice-class-quest-*`, `advice-secondary-*`,
`advice-first-aid-ladder` and `advice-specialization-*`) check the price a vendor offer shows against `items.buy_price` (a
reporter's discounted price is never shown; the dataset has no faction or standing on a vendor row), class quests by
title, facts and quest line (the dataset has no class quest line), the Cooking, First Aid and Fishing steps for sixteen
skills against `profession_routes`, the First Aid bandage ladder, the trainer town and next rank of those professions,
where a Cooking or First Aid recipe is learned, and which recipes a plan leaves out as a specialization's. The dataset
holds no specialization table, so the choice of branch is listed as "differ (data)" or checked as unnamed.

`internal/paths/offline_specialization_cooldown_tool_benchmark_test.go` (also `make offline-benchmark`, areas
`advice-spec-more-*`, `advice-craft-cooldown*` and `advice-tool-*`) checks, on `testdata/tradeskills_snapshot` and
`testdata/recipelearn_snapshot`, the choice of a profession specialization asked in more words (an alchemist's, a
tailor's, Master Swordsmith), a crafting cooldown (a transmute, Mooncloth, the Salt Shaker), which tool a profession needs
and where to get it (a vendor's price from `items.buy_price`, else the profession's own recipe: the Arclight Spanner is an
Engineering recipe, not a vendor's item, at the dataset's own estimated skill), what the tool recipes take, and where they
are learned. The dataset holds no specialization or cooldown row, so those questions carry the facts line that says so and
state no length; the tool line (`ask.ProfessionToolFacts`) comes from the advisor's tool table and the dataset's rows.

`internal/paths/offline_instances_benchmark_test.go` (also `make offline-benchmark`, areas `advice-dungeon-bosses-*`,
`advice-boss-*`, `advice-raid-*`, `advice-instance-questions`, `advice-battleground`, `advice-honor-*` and
`advice-quest-chain*`, `advice-class-chain-no-answer`) check a dungeon's and a raid's boss list against `instance_bosses`
and the boss each dungeon ends on, a boss's drop and its rate on a synthetic dungeon (no real boss has a `creature_id`),
raid size, level and entrance, the lockout and attunement the dataset does not hold, battlegrounds and honor rewards
(no row at all), and a quest's step and next quest in `quest_lines`. Encounter rows that are not bosses are listed as
"differ (data)".

`internal/paths/offline_sources_benchmark_test.go` (also `make offline-benchmark`, areas `advice-class-order-*`,
`advice-elite-*`, `advice-creature-location`, `advice-elite-dungeon-bosses`, `advice-rare-no-answer` and `advice-recipe-*`) checks
the order of a class's quests (the dataset's own class quest rows under a synthetic QuestieDB that gives the order:
title, level and class of each quest, what it comes after and leads to), which quests and objectives are flagged as group
content (a quest players tagged "group" or "dungeon" in `quests_observed`; an objective creature that is an elite, a rare
elite or a boss, never a plain rare), where a creature stands (the dataset names no zone, level or rank for any creature
that drops an item, so none is stated), the bosses and entrance zone of six dungeons, and where a recipe is obtained
(a recipe item that drops from a named creature, an unnamed creature, a recipe a trainer and a recipe item both teach).
`testdata/sources_snapshot` holds the recipes whose recipe item drops and the creatures that drop them (rebuild it with
`testdata/sources_snapshot/build.sh <dataset dir>`, which needs duckdb). The dataset holds no class quest line, no rare or
elite creature, no recipe vendor name and no quest that rewards a recipe; those cases check that the advisor says so.

`internal/paths/offline_itemsource_benchmark_test.go` (also `make offline-benchmark`, areas `advice-item-source-*`) checks the
item-source answers ("where do I get it", "who sells it", "where does it drop", "where do I learn it") for both factions and
levels 1 to 60 beside the dataset's loot_sources, vendor_sources, npcs, recipes, recipe_items, trainers and trainer_spells rows:
the vendor named for each side (the snapshots name no vendor, so two real vendor rows of an item are given a name and a zone, one
in Stormwind City and one in Orgrimmar), who a vendor search lists, the vendor of a recipe item, vendors the dataset names none
of, the creatures an item drops from and their rates, the farm spots, items that objects carry, the trainers of a recipe and
the skill a craft needs. A difference caused by the dataset's own rows is marked "differ (data)".

`internal/paths/offline_tradeskills_benchmark_test.go` (also `make offline-benchmark`, areas `advice-trainer-location`,
`advice-profession-tool`, `advice-reagent-source`, `advice-skillup-route`, `advice-skillup-gate`,
`advice-tradeskill-no-answer` and `advice-tradeskill-data-gaps`) checks, on `testdata/tradeskills_snapshot` (rebuild it
from a built dataset with `testdata/tradeskills_snapshot/build.sh <dataset dir>`, which needs duckdb), the trainer and
place a skill-up route names for the rank to train next on both sides (`profession_tiers`), the tool a profession needs
(named as the dataset's tool item, with the vendor price from `items.buy_price`, and nothing said when one is carried or
worn), how a missing crafting material is got (make it with a profession the character has at the recipe's skill, a
vendor, a node, or the Auction House), and the step of the guide's route that covers a skill (recipe, crafts left,
material counts from `recipe_reagents`). The dataset's `trainers` table holds no name or coordinates and the tiers name no
Mining, Skinning or Herbalism trainer, so those cases check that the advisor names nobody; they and the vendors the
dataset names by id only are listed as "differ (data)".

`internal/paths/offline_levelling_benchmark_test.go` (also `make offline-benchmark`, areas `advice-ability-*`,
`advice-levelling-no-answer`, `advice-talent-*`, `advice-pacing-*`, `advice-level-fit` and `advice-xp-*`) checks, on
`testdata/levelling_snapshot` (rebuild it from a built dataset with `testdata/levelling_snapshot/build.sh <dataset dir>`, which
needs duckdb), the level a class ability or rank is offered at (`class_spells`), that talents, stance passives and effect
rows are never offered as trainer spells, which talent builds are checked (every build is still "curated (unverified)", so the
advisor names no pick), the points line, the dungeons offered to a level and each dungeon's range beside the dataset and two
guides, the quest XP share by level difference (Warcraft Wiki), the estimate flag, and the XP and rested XP line. The dataset
holds no XP per level, quest XP, rested XP, zone level or points-by-level table; those cases check the advisor states none.

`internal/paths/offline_groupplay_benchmark_test.go` (also `make offline-benchmark`, areas `advice-group-dungeon-*`,
`advice-travel-*`, `advice-rested-*`, `advice-pacing-quest-share`, `advice-pacing-level-wording` and `advice-unknown-*`)
checks, on `testdata/levelling_snapshot` and `testdata/usability_snapshot`, the levels a dungeon is offered at (from its
minimum to three past its maximum, to the side that can enter it), the group size worded beside the game's, the flight
point named for a class trainer, the walking and riding speeds, the play time a player states ("an hour and a half",
"1.5 hours", "forty five minutes"), the XP line at the top level, quest XP and the rested pool, and what the advisor says
when the dataset holds nothing (a guild bank, a flight time, a rested XP rate, a hearthstone cooldown, a dungeon's roles).
The dataset sizes most five-player dungeons at ten and Sunken Temple at twenty; those are listed as "differ (data)".

The run ends with one summary line, `advice-benchmark: N checks, S same, D differ (professions 90/39, costs 50/8,
tailoring-guide 6/13, stats 99/0)`: every table row counts as same ("match") or differ, by area. Each area prints
`advice-benchmark-count <area> same=N differ=M`, and `internal/benchsummary` adds them up. The share of
same rows is how closely the advice agrees with the game data and the Forever guides, and is read per run. The rows
that stay differ are choices, not errors: the planner picks the cheapest recipe per skill point where a guide picks
the easiest, a stretch whose patterns have no vendor, quest or trainer in the dataset is a gap that names the
patterns and sends you to the Auction House, and the dataset's trainer list lacks some trainer recipes.

## Skill-up routes

When the game data has a `profession_routes` table, skill-up advice follows it: the step that covers your skill and the next two, with crafts scaled to your skill inside the step, materials counted over bags and bank (the table holds what one craft uses, times the crafts left; a gathering step for Herbalism, Mining, Skinning or Fishing names its zones and what to gather), the profession's own trainer for your faction (nearest first), and the tool (rod, pick, knife) mentioned only when missing. Without a route the path is estimated from recipe colours and vendor prices.

## Who sells it, and which recipes you know

`find_vendor` answers "who sells poison?", "which vendor is here?" and "where is the flight master?" from the dataset's vendor offers and your QuestieDB (subnames such as Shady Goods or Trade Supplies, and each NPC's vendor type), neutral vendors included. It also finds an innkeeper, a stable master, a battlemaster and the NPCs that repair gear in a zone, from the service flags in your QuestieDB (the dataset holds none of them), for your side. When it finds nothing, the answer says the NPC is not in the data.

Recipes come from the profession window you opened: the trade skill window, or the craft window for Poisons, Enchanting and Beast Training. When a profession's window was never opened, a recipe whose product is in your bags or bank counts as likely known and is never offered as "learn it"; open the window once to confirm. `wowc-advisor doctor professions` lists, per profession, whether recipes were captured and what the dataset holds (recipes, trainers, recipe vendors, sources).

## On the route

The route carries a few profession lines, taken from the same skill-up path as `profession_plan`, so the two never disagree. Only professions the character has count, and a plan holds at most three profession lines in all.

- **Trainer errand.** In a capital the run is in, a profession that can train now (the next rank is open at your level and skill, or the next band needs a trainer recipe) adds a numbered errand: "Train Tailoring (Expert) with <name>". The trainer is an NPC with the trainer flag (read with the QuestieDB flag layout of your game version) whose subName names the profession. With no such NPC in the capital, nothing is added.
- **Materials on the way.** Missing materials of the next band that a vendor sells near a stop become a "buy N <item> from <vendor>" line on that stop.
- **Gathering.** For Herbalism and Mining, a trip into a zone where the dataset's `gathering_nodes` has a node your skill opens adds "Gather <node> here (skill-ups to N)" on a stop there. At most one a trip.
- **Craft batch.** When bags and bank already hold the materials of the next band, "Craft 12 <recipe> (to 90)" rides on the first stop in a capital, since a city has every crafting station. The dataset holds no table of stations or tools per recipe, so a recipe is never moved to another stop.

## Talent, gear-upgrade and dungeon advice against the dataset

`make offline-benchmark` also sets three more kinds of answer beside the dataset's rows. `internal/paths/offline_dungeonlevels_benchmark_test.go` (areas `advice-dungeon-suggestions-*`) checks the whole dungeon answer for a level and side (low, mid, just below a range, both factions) against the `instances` rows: the dungeons that fit, the range each is worded with, and the "too low" answer. `internal/gear/offline_upgrades_benchmark_test.go` (areas `gear-upgrade-sets-*`) puts a character in a real worn item and checks the upgrades listed for the slot against the item rows: only items the class can wear at that level, no internal or test item, every upgrade better than the worn item, and the best gain first (`testdata/upgrades_snapshot`, rebuilt by its `build.sh`). `internal/talents/offline_curatedspecs_benchmark_test.go` (areas `talents-curated-*`, `talents-default-spec`) checks a mid-build character against the curated builds (every row is unverified, so no talent is named), the spec each class is answered for when none is chosen, and that the curated points are takeable against `talent_nodes`.

A second set of cases of the same kind (`advice-dungeon-suggestions-g` to `-i`, `advice-dungeon-group-size-*`, `gear-upgrade-sets-d` to `-f`, `talents-curated-answers-c` and `-d`, `talents-spec-for-role`, `talents-spec-typed`) plays other classes, levels, slots and both sides. The group-size cases read the plan of every dungeon of the table asked by name: its entrance zone, level range and party (five players, or Blackrock Spire's five in the lower part and ten in the upper), never the client table's cap of 10 or 20. The spec cases check the spec answered for by stored role (a tank warrior is answered in Protection, a bear-form druid in Feral Combat, a healer priest in Holy or Discipline, never Shadow) and for a name typed in a few letters.

`internal/ask/offline_armor_weapon_enchant_gem_benchmark_test.go` (also `make offline-benchmark`, areas `advice-armor-weapon-*`) checks the weapon skills each class learns against `weapon_skills` rows (`testdata/usability_snapshot`), the armor type and shield each class uses, and that a question about which enchant or gem to use carries the line saying the dataset holds no enchant effect and no gem row.

`internal/paths/offline_gathering_trainer_skillup_benchmark_test.go` (also `make offline-benchmark`, areas `advice-gather-guide-nodes`, `advice-gather-skillup-range`, `advice-gather-tool-*`, `advice-profession-trainer-*` and `advice-skillup-*`) checks herbs and ores only the guide route names, the range of skill a node gives skill-ups for, the where-to-gather answer without a QuestieDB, a question about where a profession's trainer is for every profession and both sides, and the skill and rank of crafting recipes, against `gathering_nodes`, `profession_routes`, `profession_tiers`, `trainers` and `recipes` rows (`testdata/tradeskills_snapshot`) and the game's skill tables. The `where_to_gather` tool uses the dataset's node zones, without coordinates, when no QuestieDB node is loaded.

`internal/ask/offline_consumables_benchmark_test.go` (also `make offline-benchmark`, areas `advice-consumable-ask-*`) checks what a question about a flask, elixir, potion, scroll, oil, stone or dish gets: the line that says the dataset holds no effect (`items.stats` is empty for every consumable row) for what-does-it-give and which-to-use questions, no such line for price, source, maker and pet-food questions, who makes a consumable and at what skill against the `recipes` rows, and where it is bought against the `vendor_sources` rows and `buy_price` (`testdata/consumables_snapshot`).

`internal/paths/offline_recipelearnfrom_benchmark_test.go` (also `make offline-benchmark`, areas `advice-recipe-*`) checks what a recipe makes (the recipe row's item and its name, by recipe, by the item made and by the exact name of the recipe item that teaches it), the skill and rank a recipe needs at the boundaries of each rank (75, 150, 225, 300) with the character level the rank is trained from, which trainers, vendors and drops a recipe is learned from for each side, that no quest is named, and the Cooking and First Aid recipe facts, against `recipes`, `trainer_spells`, `trainers`, `recipe_items`, `vendor_sources`, `loot_sources`, `items` and `profession_notes` rows (`testdata/recipelearn_snapshot`, rebuilt by its `build.sh`).
