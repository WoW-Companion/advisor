# DungeonJournal interop (optional)

The advisor uses your installed **DungeonJournal** addon (folder `Interface/AddOns/ForeverDungeonJournal`, or any
addon folder whose TOC title is "DungeonJournal"), if present, to answer dungeon questions. It reads the addon's
files on your own PC at runtime. Every feature works without it.

## Licence boundary

DungeonJournal ships no licence (all rights reserved), and its own notes say its data is checked against Wowhead and
built partly on QuestieDB. So:

- No DungeonJournal data or code is committed, vendored, published, put in the dataset, used as a test fixture or sent
  anywhere. Test fixtures are hand-written in the same table shapes with invented names and ids.
- The parsed index lives only in the player's local cache (`os.UserCacheDir()/wowc-advisor/dungeonjournal/<version>`),
  keyed by the addon's version and the sizes and times of the data files read. It is rebuilt when the addon updates.
  If the addon is later removed, the last cache on that PC keeps being used.
- No digest, release, dataset or hosted code names the cache folder (a test checks this). The facts of an answer are
  built in memory from the index and credited "from your DungeonJournal addon".

## What is read

`Data/*.lua` as text, never run: `Dungeons`, `Bosses`, `SharedLoot`, `DungeonEntrances`, `DungeonAliases`,
`QuestChains`, `QuestUpdates`, `QuestMaps` and `Breadcrumbs`. The reader finds each top-level table literal
(`FDJ.Name = {...}`, `FDJ.Name[key] = {...}`, `return {...}`), parses it with the same Lua table reader as the
SavedVariables files, and takes fields by name, ignoring case and any field it does not know:

- dungeon: name, id (`id`, `instanceID`, `mapID` or the table key), aliases, entrance zone, bosses (ids into `Bosses`,
  inline tables or names), quest ids;
- boss: name, id, order, dungeon, loot (item ids, `{id, name, slot, classes, specs}` tables or sets) and shared loot
  lists from `SharedLoot`;
- quest: name, level, giver, prerequisites (`prev`, `prereq`, `requires`...), follow-ups (`next`...), breadcrumbs, dungeon;
  an ordered list of ids in `QuestChains` is a chain.

A file that does not parse is skipped and told once per addon version on stderr; the rest still load. A file that parses
but yields nothing, and any disagreement with the dataset, go to the same log and never into an answer.
`DungeonRoutes`, `QuestRewards` and `QuestUpdates` fields beyond the above are not used.

## Where it is used

`dungeon_plan` (named or ranked), the ask pipeline's dungeon facts, and the digest's dungeon lines. Precedence: the
client tables and the dataset for ids, positions and anything they already answer; the addon for the curated boss order,
the loot lists (filtered to the character's class, and spec where the addon names one), upgrades the dataset's drops
lack, and quest chains. Quests offered before a run have every prerequisite done (per the capture's completed quests),
are not in the log, and are held to the dataset's faction, class and level limits when it knows the quest.
