# Changelog

## 0.7.127

- Lockpicking advice names where to pick for your skill and the next step; cap is 5 × your level.
- Lockboxes in your bags are sorted into those your skill opens now and those needing more.
- When no game data is published for your game build yet, plans use the newest older data and say so.
- A failed update never leaves an empty plan over a good one: the last plan stays, with a notice why.
- Game data updates no longer fail on Windows with "Access is denied".

## 0.7.126

- The world-question benchmark now checks the facts in each answer, not only that a web search ran.
- A new make command runs that benchmark live and logs the pass rate, time and tokens per answer.
- Quests show again after the QuestieDB 1.1.10 update; the new data format is now read.
- When quest data can't be read, your last plan stays and a notice says why.

## 0.7.125

- Asking what level a PvP rank piece needs now works when you type its name, and tells you if two versions need different levels.
- Questions about holding Silithus, fighting over towers, open-world fights, PvP armor and killing players now say what the game data lacks.
- Asking which item suffix to look for, such as of the Eagle or of the Tiger, now reads your play style, and a spirit healer or the Valley of Strength is no longer taken for a stat question.
- Asking at what level you can ride, or naming a mount in plain words such as the Gray Kodo, now gets the mount's level and binding or the riding note.
- Asking where a weapon skill is taught in a city that does not teach it now says so and points to the cities that do, and shows the level a skill needs.
- Questions about when talents unlock, the capstone talent, the second tier and how many players a dungeon takes now get the talent and party rules.
- Asking about group quests in Stranglethorn, Hillsbrad or Redridge, or by a short name such as Arikara, now lists the quests players tagged for a group.
- Asking for a spell rank as "Mind Blast IV", or which rank you have at your level, now gets a direct answer.
- Early bags, quivers and ammo pouches named in plain words now show their price and level.
- A talent is no longer said to be available before your first talent point.
- Asking when a class switches to mail or plate, or which classes can use a weapon, now gets the armor and weapon rules even when asked in new words.
- Questions about the purple rested bar, the Zzz icon or how long rest takes to fill now get the rested XP note, and no longer an item stack note.
- Asking whether binding or rebinding at an innkeeper costs anything now gets the hearthstone note.
- Asking about cooking, fishing or first aid skill levels, caps, books and the trainer for a rank now lists what each rank needs.
- Asking when a hunter can tame, call, revive or heal a pet in plain words now gets that spell's level.
- Asking about a flight, its hops or a stop on the way now gets the flight path answer, not a spell list.
- Pickpocket written as one word, a rogue's first poison and a race's first quest now get a direct answer.
- Asking where the banks, auction houses, inns or barbershop are in a capital city now gets the city services note.
- Asking whether a dungeon has a summoning stone, or how a warlock summons the party, now gets the summoning note.
- Asking whether a quest is meant for a party, or can be done alone, now shows the group tag players gave it.
- Asking what a faction standing opens, or where the Ahn'Qiraj gate key comes from, now lets a guide page be read.
- Asking when a druid can become a bear or turn into a cat now gets that form's level.
- Asking which mage spell takes a group to a city now gets the Teleport and Portal levels, not a zone or dungeon note.
- Asking when a warlock can make a Healthstone, Soulstone or Firestone gets that stone spell's level.
- Asking who sells an Expert cookbook, or whether a quest teaches Artisan cooking, now gets the trainer answer.
- Asking which bandage to make at a first aid skill, or who teaches a bandage recipe, now shows the recipe list.
- Asking what happens to quest XP when you are far above a quest now shows how much XP the quest gives.
- Asking what comes before a quest, or which reward a class should pick, now lets a guide page be read.
- Asking whether spell training costs gold, or what trainers charge at a level, now gets the trainer price note.
- Asking when a recipe stops counting, or what colour it is at your skill in a profession, now gets the recipe's colours.
- Asking what you need before you can mine, or which enchanting rod comes next, now gets the tool and rod answer.
- Asking what a dungeon boss drops for your class now gets the boss's dungeon and a guide lookup.
- Asking where to get a robe or boots fixed now gets the repair vendor answer.
- Asking which weapon type your class or spec should carry now gets the weapons your class can learn and a guide lookup.
- Asking which enchants an Enchanting skill can make for bracers, a chest, boots or a weapon now lists them.
- Asking about resurrection sickness or the spirit healer no longer brings up spell levels or creature leashing.
- Asking which classes can tank or heal, or who should tank a dungeon, now shows each class's tank and heal specs.
- Routes from Thunder Bluff, the Barrens or Ashenvale to Undercity now go by the Orgrimmar zeppelin.
- Asking which bag holds arrows, herbs, soul shards or gems now gets what each special bag holds.
- Asking which fishing pole or mining pick to carry now gets the poles with their level and price.
- Asking how long a walk between two zones takes now gets a walking time without boats or flights.
- Asking when a saved raid expires or how long until another dungeon now gets the lockout answer.
- Asking how many minutes pass between hearthstone uses, or about the Artisan Cookbook, now gets the right answer.
- Asking whether a quest is too easy or too hard for you, or when it turns green or grey, now gets the colour for your level.
- Asking when to go back to your class trainer, or which levels teach something new, now gets the levels with new abilities.
- Asking where to be at a level, as a race or a side, now gets the zone levels line and a guide lookup.
- Asking if a quest needs a group or can be done alone now gets the group quest line and a guide lookup.
- Asking what a weapons master charges now lists the masters of your side and what each teaches.
- Asking which healing or mana potion, food, drink or mage water suits your level now lists the tiers by level.
- Asking which bandage to make at a First Aid skill no longer names a bandage you cannot learn yet.
- Asking what level or price a food or drink needs, like Morning Glory Dew, now gets the answer.
- Asking where to buy a bag, or whether resistance is worth wearing, now gets the right answer.
- Asking where you can't use your mount, or what a race rides, now gets the riding and mount lines.
- Asking to fly straight between two cities, or whether to discover a named flight point, now gets the flight point lines.
- Asking for the names of the reputation standings now lists them with their points.
- Asking which quest gives a hunter's first pet now gets the class quest line.
- Asking what it takes to walk into a raid, or to enter one without a quest, now gets the key and attunement line.
- Asking if resetting talents is free, or how often you can change them, now gets the talent reset cost line.
- Asking what a tabard like the Guild Tabard costs, or whether it binds, now gets the answer.
- Asking about heirloom items now says the game data holds none, instead of an unrelated answer.
- Asking if Well Fed stacks, or whether a flask or elixir counts, now gets the right answer.
- Asking about a spell rank written short, like PW:S, or Corruption rank 3, now gets the level.
- Asking how fast you can reach a PvP rank, or whether you can carry over 200 gold, now gets an answer.
- Asking how much experience exploring or discovering a new area gives now says the game data has no figure.
- Asking what the sixth talent reset costs now gets the talent reset cost line.
- Asking what gear drops in the world, or from regular mobs, now gets the world drop line.
- Asking whether weapon skill training is free now lists the weapon masters and what each charges.
- Asking how long it takes to fully rest now gets the rested experience line.
- Asking where to mine Mithril or Silver Vein no longer says the ore is missing from the data.
- Asking about a herb the data has no row for, like Grave Moss, now says so before listing other herbs.
- Asking whether Arcanite can be crafted twice in a row now gets the crafting cooldown line.
- Asking which classes get plate now lists every class's armor.
- Asking whether a warlock can summon you, or where a dungeon's stone is, now gets the summoning stone line.
- Asking what Enchanting skill breaking down green or blue gear needs now points to the guide.
- Asking what a green item of a given level disenchants into now says that level is not its item level.
- Asking who makes armor kits, or which kit to use, now gets the kit list and the kit rules.
- Asking which elixirs or engineering recipes a skill reaches now lists them with their skills.
- Asking what level a gnomish gadget needs now gives its item row, or says the data lists none.
- Asking whether a rogue needs thieves' tools to pick locks no longer brings up the Mining Pick.
- Asking when to start smelting a bar, or until what skill it gives skill points, now names that smelt.
- Asking which herbs make a potion, or what a herb goes into, now lists the potion's herbs and skills.
- Recipe answers now show the guide's crafting range beside a skill the data only estimates.
- Blacksmith skeleton keys now get the lockbox answer, not the dungeon key answer.
- Asking which ore a zone holds, like Tanaris or The Hinterlands, now lists that zone's mining nodes and the guide's steps.
- Asking where to mine at a skill, like 125 or 200, now gets the nodes that skill can gather.
- Asking where Copper is in Durotar or tin in the Barrens no longer says the place is missing from the data.
- Asking where to learn a transmute no longer lists ore veins for its metals.
- Asking who teaches a tailoring bag, how many potions fit in a fight, or how to become Master of Elixirs now gets an answer.
- Asking which herbs grow in a zone now lists the herbs the guide gathers there and the skill band.
- Asking about a leatherworking or engineering specialisation in new words now gets the specialisation note.
- Asking a mage to "port" you to a city now gets the mage teleport and portal levels.
- Asking where to bind, or how to get back to your bind spot, now gets the hearthstone note.
- Asking about herbs "in the Barrens" no longer says the zone is missing from the data.
- Asking which quests a warlock, paladin or hunter has now lists the class quests players have reported, by title and level.
- Asking at what level you get a soulstone or Healthstone, or how to make one, now gives the level of the spell that makes it.
- Asking at what level a hunter gets a first pet now gives the Tame Beast level.
- Asking which quests a shaman, druid or warrior class has now says plainly that none are on record.
- Asking which ring, neck piece or trinket to get now says there is no best-in-slot list, not a list of spells.
- Asking which armor to switch to, or what armor you get at level 40, now answers with the class's armor type.
- Asking how to get First Aid, Cooking or Fishing to a skill number no longer shows a travel route to that number.
- Asking which bandage is best at a First Aid skill, in any wording, now lists the bandages that skill opens.
- Asking what to cook at a Cooking skill now gives the Cooking route for that skill.
- Asking what an Expert fisherman needs now gives the Fishing rank skill, level and book.
- Asking how many points you can spend in talents at a level now gets the talent point rule for that level.
- Asking which item to take from a quest, or at its turn-in, now looks at the quest's rewards you have seen.
- Asking which dungeon to run for gear now says boss loot is not in the data and offers a guide to read.
- The weapon a dungeon boss drops for a warrior, hunter or rogue is now named for the same hand every time.
- Asking what the Elite tag in the quest log means now gets the elite and group quest answer, not one for creatures.
- Asking which stat to stack no longer brings up item stack sizes, and "what should a fury warrior stack" is read as a stat question.
- Asking about 490 defense or how much defense a tank needs now says the game data holds no defense cap and points to a guide.
- Asking which enchant goes on bracers, a two-hand weapon or an offhand now lists the right slot's formulas.
- Asking what a raid takes (food, weapon buffs, buffs before a pull) now says the data has no raid list and points to a guide.
- Asking if an elixir or flask is good or where to get it now shows its level, price and recipe.
- Asking how rich you should be at a level, or how much to save for a mount, now offers a guide to read.
- Asking what item gets you into a raid or dungeon gate now says the data has no key row, not a tier token answer.
- Asking how much room the bank has, or whether to buy the key ring, now gets the bag and bank answer.
- Asking whether the paladin horse is free, or what to learn to use your ram, now gets the riding answer.
- Asking which quest item a paladin needs for a level 12 quest now gets the class quest answer.
- Asking which ore makes a bar, or which herbs make a potion, no longer sends you to a guide for ore and herb zones.
- Asking what a vendor pays or charges for an item, like Linen Cloth or Thorium Bar, now shows its price without a link.
- Asking what a repair costs no longer brings up an unrelated crafting list.
- Asking how much a rare elite drops no longer shows vendor price rules.
- Asking which ore makes a bar or which potions use an herb is answered from the recipes, with no guide page needed.
- Asking at which skills a recipe gives skill-ups, as a skill range or where to stop making it, now gets its orange, yellow, green and grey skills.
- Asking which weapon master to visit in a city now marks the weapon skills your class cannot learn.
- Asking whether a class has to train a weapon it starts with, or how to raise a weapon skill, now gets the weapon skill answer.
- Asking what happens to your bind when you use a new inn, or whether bats can fly you somewhere, now gets the hearthstone and flight path answers.
- Asking which city is a race's or a side's capital now says the game data does not link them, and lets the guides answer.
- Asking whether a race can be a class, or whether the Horde can enter an Alliance city, now lets the guides answer.
- Asking which race can breathe underwater or swim longer now brings up the racial traits.
- Asking how many days a raid stays locked, or which quest comes before another, now gets the lockout and quest order notes.
- Asking where Azuregos, Lethon, Taerar or Ysondre stands, or what the green dragons drop, is answered as a world boss.
- Asking where Forsaken or other plural races start no longer says the race is missing from the data.
- Your quest route reaches the game sooner after a save: it is written before the other advice is built.
- Areas on the route are named after the place they are in, such as Hammerfall or Refuge Pointe.
- After a save, your current character's route is written first, before your other characters'.
- A save on one character no longer rebuilds the routes of characters whose data did not change.
- The app log now shows how long each step of a rebuild took, and each character's route time.
- A dungeon whose entrance the game data only guesses is no longer named as fact; the app searches instead.
- Questions about the game world, such as where, how or what drops, now search the web first.
- Questions about your own character still answer from your save, with no search.
- When a web page and our data disagree on a world fact, the answer follows the web and says so.

## 0.7.124

- Asking if a city has a profession trainer now names the ones the guides place there, or says none.
- Asking which quests in a zone or dungeon need a group now lists the marked ones, with levels.
- Asking about a quest's colour or experience now reads "which colour" and "7 levels above" correctly.
- Asking which specialization makes an armor piece, or about its quest, now checks the guides.
- Class quest questions naming a spell or class item now say there are no quest steps.
- Asking whether a recipe is sold by a vendor now says so when the data lists a vendor it cannot name.
- Asking which bags, quivers or ammo pouches a profession crafts now lists each with its skill level.
- Asking how many slots a silk pack or knapsack holds now says the data holds no slot count.
- Asking where a crafting pattern is sold now names the vendor and town the guides give.
- Asking where to mine or pick herbs at your skill now names the zones the guides use for that skill.
- Asking where an ore or herb grows now lists every zone the guides send you to, not only the first.
- Asking which class can use an item now names the classes it is limited to, even for a bag or a helm.
- Asking whether a pattern is limited to one race or side now says the game data holds no such limit.

## 0.7.123

- Asking where to fish at a skill now gives the guide's fishing zones for each skill range.
- Asking where the Expert, Journeyman or Artisan trainer is no longer says that rank is missing from the data.
- Asking how many professions a character can learn now gives the game's two-slot rule and the free secondary skills.
- Asking how many characters fit on a realm or account now says the data has no such limit.
- Asking when a bandage or dish turns grey now works when its name is written in the plural.
- Asking which quest reward to pick now names the best choice, and the one that sells for most when none helps.
- A quest reward that needs a higher level now says the level, instead of being called no upgrade.
- The bag review now keeps ammo your class can fire, sells ammo it cannot, and keeps gear for the level you can wear it.
- Asking which recipe to make at a skill, or how to go between two skills, now gives guide steps.
- Asking how many materials a skill range takes now adds up every step of the guide route for you.
- Asking which recipe stays orange or yellow the longest now names the recipes and their skill ranges.
- Asking if a crafted item is worth selling to a vendor now gives what a vendor pays against its cost.
- Asking which professions go together now gives the pairing notes, or says there is none for a pair.
- Asking where to farm ore or herbs now names the vein or plant, the skill it needs and the zones it grows in.
- Asking where to farm leather or dust now says skinning and disenchanting drops are not in the game data.
- "Vendor or auction?" questions now say the game data holds no Auction House prices, instead of leaving it out.
- Asking what a spell rank or all your spells up to a level cost now says the game data has no trainer prices.
- Asking who teaches a recipe now shows the trainer's price when the game data has one.
- Asking which of two bags is better now says the game data holds no bag sizes.
- Blood elf, draenei and troll starting areas now count as their own side for vendors and trainers, and a draenei or blood elf trains their class in their own capital.
- Asking where to go after a zone, or whether it is time to leave one, now points you to the guides.
- Asking what to do or get ready before level 60 now says the game data has no checklist and offers the guides.
- "Where is the Dark Portal?" no longer gets the city services answer, and "how do I get to Outland?" names it.
- Asking what flasks you need at level 60 now says the game data holds no flask effects.
- Asking which professions a class should take now gets that class's pair, and gold questions say the data cannot rank them.
- Asking when to stop leveling a profession for gold now says the data holds no stop level, instead of guessing.
- Asking at what level a talent row opens now gets the level, such as level 25 for the fourth row.
- Asking where an ore or herb is found now lists every zone, such as Mulgore for Peacebloom and Silverleaf.
- Asking what a vein or herb gives now lists the stone, gems and seeds players saw it give.
- Asking at what skill to smelt a bar now adds the skill range the guide smelts it at.
- Asking if smelting gives anything extra now says it makes the bar only.
- Asking where to skin or mine at a skill, or what to craft from one skill to another, now gives guide steps.
- Asking where the innkeeper, stable master, battlemaster or a repair vendor is now looks them up near you, not just flight masters.
- Questions about where to learn a flight path, queue for a battleground or set your hearthstone now point to the town's own NPC.
- Asking which items give Soul Dust or another dust now lists the items that disenchant into it.
- Asking if disenchanting raises Enchanting skill now repeats the guide's note that it does until about skill 60.
- Asking where to learn a potion by the recipe's own name, such as Elixir of Giants, now finds the recipe.
- Asking which wing of a dungeon to run first, what order its bosses come in or which boss is last now says the data holds no wings or route and points to a guide.
- Asking how many quests a dungeon has now shows how many the data lists for it, as the least it has, and points to a guide for the full list.
- Asking for the order of the reputation standings, or whether Exalted is a set number of points, now gives the ladder.
- Asking which factions work against each other, or which side can earn one, now checks the guides.
- Asking what to turn in to a faction, or what a standing gets you, now checks the guides.
- Asking which quest in a zone is for a group now says the data holds no group size and checks the guides.

## 0.7.122

- Asking what a Cooking, Fishing or First Aid rank needs now gives its skill, level, where it is learned and its price.
- Asking who trains a profession rank now names the trainer.
- Questions about rogue poisons now give the skill a poison needs and say the game data has no rogue level, damage or duration for them.
- Asking if cooking needs a fire now says the game data has no cooking fire rule.
- Zone order and leveling route questions now say the game data has no route and offer the guides.
- Corpse run, spirit healer and resurrection sickness questions now say the game data has no figures.
- Asking how long you have to release your spirit is no longer treated as a game release question.
- Asking at which level a class learns a spell now also works for "Rank III", "the third rank" and "what does a level 20 mage learn".
- A talent's first rank, such as Pyroblast or Mortal Strike, is now said to come from a talent point, not the class trainer.
- Questions about ammo now give the arrows and bullets the game data lists with the level each needs, and who can fire them.
- Questions about Slow Fall, Enslave Demon, Create Soulstone, Water Breathing and which classes use reagents now say the data has none.
- Asking how to get Water Totem, Travel Form or Defensive Stance now says the game data has no class quest line for it.
- Questions on bag sizes, bank slot prices, dungeon keys, heroic access and mount costs now offer the guides.
- Sacks, pouches and satchels are now treated as bags when you ask how many slots they hold.
- Asking about the warrior ability Heroic Strike is no longer mistaken for a heroic dungeon question.
- Asking a mage which cities it can teleport or portal to, and at what level, now lists each city with its levels.
- Questions about a boat, zeppelin or dock now list the routes the advisor knows and which side may ride each.
- A teleport or portal question no longer says the game data holds no mage teleport destination.
- Honor questions about the Insignia, a rank number or low rank names like Sergeant Major now say the data has no ranks.
- Fishing, lockpicking, poison, bandage and cooking questions the data lacks now offer the guides.
- Asking how far a profession rank runs, or the level it needs, now gives the skill range and level.
- Lure and bait questions, and which poison suits a rogue level, are now understood.
- Asking who trains Journeyman, Apprentice or Master now says when no trainer is named.
- Asking a dish's skill by the food's name, like Mithril Head Trout, now finds its recipe.
- Asking which resistance gear to wear now lists the armor the game data holds for that resistance, by your level and class.
- Questions about class quests, such as the shaman totem or druid form quests, now offer the guides for what the data lacks.
- Asking where to train a weapon skill your class cannot learn, or already has, now names the Weapon Master.
- Asking where to buy arrows or bullets now offers the guides, as the data holds no ammunition vendor.
- Asking how many talent points a level has, or when the first comes, now gives the rule and the count.
- Asking what a talent tier needs, or how deep a tree goes, now gives the points each tier asks.
- Asking which spec a class levels in now names the one the leveling guides open with.
- Asking which classes can tank or heal now lists the specs that can, and says when a class cannot.
- Group makeup questions, like whether a dungeon can run without a tank, now offer the guides.
- Questions about flight paths, taxis and flight masters now offer the guides, as the data holds no flight rows.
- Asking where to bind your hearthstone or how to change your home inn now gets the hearthstone answer and the guides.
- Asking when a raid resets, or how often you can run it, now says the data has no lockouts and offers the guides.
- Asking what you need to get into a raid or dungeon, such as Onyxia or Blackwing Lair, now offers the guides.
- Questions about holiday event dates and rewards now offer the guides, as the data holds no event table.
- Asking how much XP a level needs, how rested XP works, or how repairs, the auction house and mail work now offers the guides.
- Asking whether a side can quest in a zone, such as Alliance or Horde in Redridge, now says the data holds no zone sides.
- Questions about group loot, need and greed, master looter, loot rolls and trading a bound drop now offer the guides.
- Quest XP, quest level and elite quest questions in more wordings now say the data holds none and offer the guides.
- Questions about rare and elite creatures, such as the strongest elite in a zone, now offer the guides.
- Questions about what an item set gives, where it drops or whether it is worth it now offer the guides.
- Asking the skill of an ore or herb, such as Arthas' Tears or Black Lotus, now says when the data has none.
- Questions about depositing gold or a copper ring no longer get ore node lines.
- Asking what reagents, ingredients or mats a recipe needs, or what it is made of, now lists its materials.
- Asking how hard a recipe is at a skill, or which engineering specialization to pick, now gets the right answer.
- Asking for the fastest way to level a profession now brings up the leveling steps.
- Asking how long a crafting cooldown is, or how a profession specialization works, now offers the guides.
- Questions about what a cooked dish gives, such as Tender Wolf Steak, now say the data holds none and offer the guides.
- Asking where a fish lives or whether you can fish in a city now says the data holds no skill and offers the guides.
- A question about a dish named like its fish, such as Smoked Sagefish, no longer gets fishing lines.
- Asking which bandage to use at your level now says the data holds no heal amount and offers the guides.
- Warlock questions that name a Felhunter, Succubus or Voidwalker now give the level of its summon spell and its class quest.
- Questions about what a totem does or how long it lasts, or what a ritual or demon needs, now offer the guides.
- Asking what an item, a green or blue level, or a material like Strange Dust disenchants into now lists the chances.
- Asking about prospecting, gem cutting or jewelcrafting now says the game data holds none, and offers the guides.
- Asking at what skill a transmute is learned, which transmutes exist, or which bags a tailor makes now lists them.
- Asking what Enchanting skill a disenchant takes now offers the guides.
- Questions like "do hunters ever get plate" or "is a druid limited to leather" now give the class's armor rules.
- Questions about what a race gets, such as stun resistance, Hardiness or Every Man for Himself, now offer the guides.
- Questions about what a hunter pet eats, such as "does my crab eat bread", or its skills now offer the guides.
- Smelting, engineering and weapon recipes now say when a skill level is a rough estimate, not a game value.
- Asking for bars by name, such as Bronze Bars or Steel Bars, now finds the smelting recipe.
- Asking what mining smelts, which goggles or bombs an engineer makes, or the ranks of a rogue poison now lists them.
- A recipe with materials the data cannot name now says some are missing instead of listing a few as all.
- Asking what is needed to wear or use engineering goggles and devices now says the data holds no such skill.
- Questions about Goblin or Gnomish engineering items no longer get the specialization answer.
- Asking how a rogue gets Poisons now offers the guides, since the data holds no level for it.
- Asking which totems a shaman gets, which forms a druid learns or which demons a warlock summons now lists them by level.
- Asking for the level of Moonkin Form now says it is a talent, instead of saying the druid has no such spell.
- Asking which slot an enchant is for, or which enchants a slot has, now lists them from the recipes.
- Asking which armor kits leatherworking makes, and at what level a kit, quiver or ammo pouch is used, now answers from the data.
- Asking which profession makes quivers or ammo pouches now lists the recipes and their skills.
- Questions on what an armor kit adds or whether it stacks now say the data holds no such figure and offer the guides.
- Asking how many pieces an item set bonus needs now says the data holds no set bonus and offers the guides.
- Asking for the best in slot or pre-raid gear now says the game data holds no such list, instead of naming picks from memory.
- Asking what level a potion, elixir or scroll needs, or what it costs, now answers from the item's own listing.
- Asking how to get to a dungeon, or where "Gnomeregan's" entrance is, now gives the zone you enter it from.
- Asking what opens a dungeon door, or what a raid needs to get in, now says the data holds no key or attunement.
- Asking a battleground's level by its short name (AV, AB) or a bracket like 50-59 now says the data holds none.
- Asking about a PvP rank by its number or its Horde or Alliance title now says the data holds no rank or reward.
- Asking about a cooked dish such as Hot Wolf Ribs or Tender Wolf Steak no longer gets the riding and mounts answer.
- Asking how to learn First Aid, Cooking or Fishing in a city now lists where each rank is taught.
- Asking about a fishing skill level no longer adds a note about zone levels, and Wyvern Sting no longer reads as a flight path question.
- Asking how to drop a profession specialization, or which professions have one, now says the data holds none.
- Asking what language a race speaks, or whether Horde and Alliance understand each other, now says the data holds none.
- Asking how fast a mount is, by name or by riding skill, now says the data holds no mount speed.
- Asking where a weapon master stands in a city, or who teaches swords, axes or maces, now names the masters.
- Asking a recipe's colours by the item it makes, such as Copper Bar, now gives its skill-up colours.
- Asking where a class trains in a city, or whether a city has an inn or a trainer, now names the cities that have one.
- Asking about a quest's group size, an escort quest, a race's first quest hub or a city's leader now says what the game data lacks.
- Those answers can now read the guides for a city's services, escorts, starting zones and leaders.
- Asking which classes can resurrect, or whether a druid has a battle res, now lists each class's spell and the levels it is learned at.
- Asking how to get back to your body in a dungeon now names the zone its entrance is in, and soulstone, Ankh and releasing inside a dungeon count as death questions.
- Asking where a world boss such as Azuregos or Lord Kazzak is now says which raid it is listed under and its player count.
- Asking about summoning stones, summoning friends to a dungeon, breaking gear or sleeping in an inn now gets the right answer and a guide to read.
- Asking how often a transmute, Mooncloth or the Salt Shaker can be made, in more wordings, now says the game data has no cooldown.
- Asking whether a profession needs its tool, such as "is a pick required for mining", now names the tool and where to get it.
- Asking which quest opens a dungeon or raid, or about the Orb of Command, now says the game data lacks it and can read the guides.
- Level questions for Dire Maul wings, Zul Farrak and Zul Gurub now find the dungeon, and Uldaman no longer gets a zone-level line.
- Asking about starting or leaving a guild, a guild charter or the guild bank now says what the game data holds and offers a guide to read.
- Asking about trading with the other faction, buying back a sold item, mail delays or what the bank holds now gets the right answer and a guide to read.
- Asking how to get a totem, Ghost Wolf, Inferno or a demon now gives the level it is learned at.
- Asking what a race gets, such as an escape from roots or a stealth ability, now says the game data has no racials.
- Pet questions about abandoning, renaming, dismissing or reviving a pet, or a boar using Charge, now get the pet line.
- Asking how many poisons a weapon takes, where to buy poisons or how to pick a chest now says the data lacks it.
- Questions about moving, recalling or replacing a shaman's totems, or what they cost, now say the data lacks it.
- The first totem, the first demon and the Poisons quest now get the class quest line, with no quest named from memory.
- Asking which stances, auras or blessings a class has now lists them by level; what they do points to a guide.
- Asking about a warlock minion's own spell, a priest talent such as Shadowform, or a mage portal no longer gets a wrong or unrelated line.
- Asking which slot an item or a cloak, ring, trinket or shield goes in now gets the slot from the item data.
- Questions about how many players a party or raid takes now list each raid's size, and no longer get a stack size answer.
- Questions about where a mount works, such as indoors, in a dungeon or in a battleground, now say the data lacks it.
- Questions about who gets loot, the roll buttons, bound drops and what bind on equip means now carry the loot rules line.
- Unique and unique-equipped questions can now read a guide page for the answer.
- Asking about hit cap, defense, crit immunity, resilience or stat priority now says the data has no figure.
- Asking which weapon skills a class starts with now lists them; a weapon skill cap no longer gets profession ranks.
- Questions about how long a buff or debuff lasts now say the data lacks it and can read a guide page.
- Dispel questions now list which class learns each removal spell and at what level.
- Crowd control questions now list each class's crowd control spells, and no longer get the race and class line.
- Questions about spell schools, cooldowns and what a spell costs now say the data lacks them.
- Questions about rage, energy, focus and mana now say which resource each class uses.
- Asking where you wake after releasing your spirit, or what dying costs, now gets the death notes.
- Asking where you are bound, how to bind your home, or where an armorer is now gets the right notes.
- Asking whether a shaman has Astral Recall or Reincarnation now gives the level they learn it.
- Questions about the gray level, mob colours and kill experience now get the game's colour rules for your level.
- A quest's experience when you out-level it is now shown by level difference, from full to ten percent.
- Asking how many kills to the next level, or how close you are to levelling, now says the data lacks kill experience.
- Asking how much damage armor stops, or what dodge, parry or block does, now says the data lacks it.
- Asking about glancing blows, crushing blows, crit chance or crit suppression now reads a guide page.
- Asking which classes can block or parry, or whether dodge can be done while stunned, no longer gets a wrong note.
- Questions about spell power, healing power, mana regeneration, attack power or haste now say what the game data holds and lack, and point to a guide.
- Asking a weapon's damage, speed or damage per second now gives the figures from the item's own data.
- Asking what stats an item has now lists them, including spell power, bonus healing and mana per five seconds.
- Asking how much mana Spirit gives back no longer gets a cooking answer.
- Asking about taunts, threat, fall damage, drowning, stealth range, tagged mobs or leashing now says the data lacks it.
- Asking how far a mob chases or notices you, or who may loot a mob another player hit, now reads a guide page.
- Asking how long a corpse can be looted no longer gets the death and resurrection note.
- Asking whether undead can breathe underwater now says the data lacks racial traits.
- Asking about duels, the PvP flag, sanctuaries or world PvP objectives now says the data lacks it and reads a guide page.
- Asking how many dungeons you can enter in an hour, what loot quality starts a roll, or what a tabard gives now reads a guide page.
- Asking whether a warlock can summon someone no longer gets a missing answer.
- Asking how long a flight, gryphon ride or boat takes now says the data lacks flight times.
- Asking whether a respec is free, or what it costs to change talents, now says the data lacks the cost.
- Asking when a vendor restocks limited items now says the data lacks a restock time.
- Asking which classes can use shields, plate or dual wield no longer adds a note on race and class pairings.
- Asking about dual wield now says it takes one-handed weapons and the data lacks its hit penalty.
- Asking about rogue combo points, rage, energy or a druid leaving a form now says the data lacks it and reads a guide page.
- Asking what a shaman's Flametongue, Frostbrand, Rockbiter or Windfury Weapon does or how long it lasts now reads a guide page.
- Asking how long a Soulstone lasts or what Drain Soul gives now gets the soul shard answer, not a buff timer.
- Asking when Onyxia or a dungeon by its short name resets now says the data lacks reset times.
- Asking how many dungeons you can run per hour now says the data lacks the entry limit.
- Asking what reputation a raid like Naxxramas needs now says the data lacks entry requirements.
- Asking which raids take 40 players now lists the raids by size.
- Asking about a trinket, insignia or mana gem cooldown, or what it shares one with, now reads a guide page.
- Asking whether two buffs, seals, curses or poisons stack, or how tracking and speed spells work, now reads a guide page.
- Asking about two bandages in a row, bandaging a friend or a potion cooldown now reads a guide page.
- Asking what the auction house charges or how long you can list now says the data lacks those rules.
- Asking how to send COD or how much gold a mail holds now says the data lacks the mail rules.
- Asking how many items or how much gold a trade holds now says the data lacks the trade limits.
- Asking how many auctions you can hold no longer adds a stack size line.
- Asking about a race's perks, where a new character spawns, a language or why gear is red now reads a guide page.
- Asking what a race speaks, whether the factions understand each other or how high a weapon skill goes now reads a guide page.
- Asking whether a class can equip a totem now says which class holds a totem, libram or idol.
- Asking about a shield in the off hand, or when a shaman gets a shield, now lists who carries one.
- Asking what a held-in-off-hand item is now explains the off hand slot and what a two-hander takes.
- Asking which slot a fishing pole, mining pick or skinning knife takes now answers from the item.
- Asking whether arrows fit in a bullet pouch now says what a quiver and an ammo pouch hold.
- Asking what skill smelts a bar, or what an ore prospects into, now answers from the smelting recipe and not the ore's mining line.
- Asking about Dark Iron Deposit, an obsidian chunk, a skinning level for "a 50 mob" or the Enchanting skill to disenchant now gets the right line.
- Asking about a world buff, such as Rallying Cry of the Dragonslayer, Songflower, Spirit of Zandalar or the Dire Maul buffs, now reads a guide page.
- Asking which dungeon drops a mount no longer brings up the rule on where a mount works.
- Asking about a rare mount by name, a racial mount's reputation, or the Felsteed and Dreadsteed now gets the mount answer.
- Resistance questions (how much a fight needs, the cap, potions, auras and totems) now get the rule and a guide page.
- Asking about a weapon enchant by its short name, such as Crusader or Fiery Weapon, now gets its skill and materials.
- An enchant the game data has no formula for, such as Mongoose, is now said to be missing instead of guessed.
- Questions about weightstones, oils, sharpening stones and engraving runes now get their level and price lines.
- Asking whether a stone or poison works on a weapon no longer brings up Weapon Masters.
- Asking which enchants take a material, or about enchants for the off hand, now gets the matching formula list.
- Asking where to learn or buy a bomb, grenade or gadget no longer brings up ore and herb nodes.
- Asking if a recipe, bag or gadget needs a specialization now says the game data holds none.
- Armor kit price, "trivial skill" and "worth crafting for skill" questions now get the recipe's numbers.
- Where-to-buy thread and powder, and which creatures drop cloth or leather, may read a guide page.
- Thick Leather and other skinned leather are no longer called "not dropped" when a recipe makes them.
- Asking which creature drops the item a quest needs now says the game data holds no quest objectives, instead of naming a quest giver.
- Asking who can take a quest, such as whether a gnome or an Alliance player can, now gets the side the quest was seen under.
- Asking whether a quest reward is a choice or fixed, or about the last quest or length of a chain, now gets the matching line.
- A quest item many creatures carry is no longer called a random drop: the answer names the creatures and their share of kills.
- Questions about a quest's giver, turn-in, prerequisite, reward or race limit may now read a guide page for what the data lacks.
- Gear upgrade answers now say "sold by 3 vendors" once, not the same vendor line three times.
- A gear drop seen on only a few kills now says how many kills the share comes from.
- A quest reward is named as a quest reward, not shown as a drop with an unknown chance.
- Asking where an item drops, when only vendors sell it, now says vendors sell it.
- Who-drops, where-to-buy, drop odds and quest reward gear questions may now read a guide page.
- Asking who can interrupt a spell, or what Pummel, Kick or Counterspell does, now lists each class's interrupts and levels.
- Asking which creatures a crowd control spell works on, such as Shackle Undead or Hibernate, now says the data has no creature types for spells.
- Asking what gear or stats a tank needs, or how Righteous Fury works, now says the data holds no tank gear list or threat value.
- Asking what a class brings to a dungeon or raid, or which class tanks best, now says the data holds no ranking.
- Asking which dungeon drops a set, which class wears it or if it is worth wearing now gets the set's pieces.
- Asking if a class can use a wand, shield, libram, idol, totem or trinket you name now says who can.
- An item's tooltip now says when only some classes can use it, such as a paladin-only relic.
- Asking how many trinkets you can wear now gets the answer, and "what does this item do" may read a guide.
- Asking what a raid boss drops, such as Ragnaros or Nefarian, now says the data holds no raid loot and checks the guides.
- Asking which boss drops a tier set token, or who takes it in, now says the data holds no token list and checks the guides.
- Asking which flasks, potions or food a raid wants now says the data holds no raid consumable list and checks the guides.
- Asking about a battleground's level or queue, a PvP rank piece, a PvP vendor or an arena now lets the advisor read a guide.
- A PvP rank piece or set now says which faction can buy it, so a Horde player is not sent for Alliance gear.
- Asking about arenas, the PvP quartermaster or the Hellfire towers now gets a line saying what the data lacks.
- Questions about raising a reputation, or what a faction sells at a standing, now check the guides.
- Asking for the highest or lowest reputation standing, or what comes after one, now gives the standing points.
- Asking which spec to level in, as a choice between two such as Fury or Arms, now names the guides' spec.
- Asking what a talent tier written as "tier six" needs now gives the points that tier needs.
- Asking when a holiday event runs now gives its usual dates, including Christmas, Halloween and Easter names.
- Asking where a holiday vendor stands no longer treats the event's name as an unknown place.
- Asking about a ship, sailing or an orb between cities now checks the boat and zeppelin list.
- Asking what level a class learns Sap or Rip now finds the ability.
- Questions on how hard a zone is, or who holds a town or whether it is neutral, now check the guides.
- Asking where a capital's trainers or guild master are, or what services a city has, now checks the guides.
- Asking where to get or make a profession tool, or what a profession needs to carry, now names the tool.
- Asking whether a recipe comes from a trainer, a vendor or a drop now checks the guides.
- Asking whether you can give away, equip or sell an item now reads its binding and level from the data.
- Asking what an item level means, or how many items fit in a stack, now points to a guide for what the data lacks.
- Asking which weapon kinds are slow or fast, or what a vendor pays for gray or green items, now gets a clear answer.
- Asking if a linked item is a shoulder item or a chest piece now gives the slot it is worn in.
- Asking how to turn a party into a raid, who can invite, or how many assistants a raid has now checks the guides.
- Loot questions about the lowest quality that gets rolled, the 1 to 100 roll, the roll window and whether greed beats need now check the guides.
- Crowd control questions about how long a spell lasts, trapping mobs and repeated stuns now name which class learns the spell.
- Breath and fall questions worded as diving, jumping or swimming "under water" now check the guides.
- Dual wield questions worded as two weapons or one in each hand now answer, and a question about another class gets that class's level.
- Asking what a quest's Elite or Group tag means, or whether a quest is solo, now gets a clear answer.
- Asking at what level a quest can be taken now answers with the quest level, not an item that starts a quest.
- Asking which quests start or end inside a dungeon now says the data only lists a dungeon's quests.
- Asking for the best quest XP, or which quests only one class can take, now gets a clear answer.
- Walking distances and the order of areas in a zone now follow ground you have walked.
- A zone needs about 300 walked map cells first; until then the old straight-line walks stay.
- NOW and NEXT walk times now follow the ground you have walked, matching the route shown.
- Asking where to train wands or unarmed combat now says no weapon trainer teaches them.
- Asking which city has a weapon trainer no longer says the weapon trainer is missing from the data.
- Asking when a recipe stops giving skill-ups, in more wordings, now gets the recipe's colour ranges.
- A mage's Light Feather and a shaman's Shiny Fish Scales and Fish Oil are now kept as spell reagents.
- A smelting recipe whose data has no yellow or green range now says so instead of giving odd ranges.

## 0.7.121

- Spell rank and level questions get every rank's level for the class asked about.
- Class trainer level questions get the levels a class learns at; a trainer's own level has no data.
- Boss and raid loot questions now say the data holds no boss loot, and name the boss's dungeon.
- Vendor offers, what a material is used for and Dark Iron Ore now answer from the data's own rows.
- Profession rank quests answer from the guide's rows; daily and weekly quests are said to be absent.
- Cooking and First Aid questions on what an item is made of now list its recipe materials.
- PvP rank pieces, honor farming and world boss questions now say the data holds none.
- Quest chain, race and class, faction access and fly-from-to questions say the data holds none.
- Questions on phases, releases, expansions and removed content now say the data holds none.
- Pet, warlock minion, class quest and racial questions now say what the game data does not hold.
- Item questions now give a vendor's buy price; stack and vendor-rule questions get the no-data note.
- Zone level, mount price and trainer location questions in more wordings now get the game data.
- Trainer answers keep trainers the data lacks a name for and list the one in your zone first.
- Skinning, Herbalism and Mining trainers are offered for every rank, not just the first.
- Recipe colour questions now give the recipe's own skill levels and its colour at your skill.
- Talent reset price and rested XP questions now say the game data has no figure.
- Asking if another class can dual wield now gives the level it learns it, or says it can't.
- A whole-number spot in your save (like y = 45) no longer drops where you stand.
- A save with a zone but no exact spot now plans from that zone, not an older place.
- Asking how many points a reputation standing takes, or what the standings are, now gives the ladder.
- Asking if your hearthstone is ready now answers from your own character, not a guess.
- Questions about bank access, who can get mail and what it costs now say the game data has no rule.
- Questions about flying between continents or flight discounts now say the game data has no figure.
- How long an oil, stone, scroll or Zanza lasts, or a flask through death, now says no data.
- What an enchant needs now lists its materials; what a craft costs says there is no price data.
- Gem, Jewelcrafting and two-enchants-on-one-item questions now say the game data has no answer.

## 0.7.120

- Gear advice skips internal test items, and talent advice starts from each class's usual spec.
- Travel answers now end with the full step-by-step route, one line per zone, exactly as computed.
- Overland directions keep every crossing on the zone map, not past its edge.
- Profession trainer answers no longer name a trainer of the other faction when its zone is unknown.
- Gear upgrades no longer offer a stat-less white piece over a worn green with unknown stats.
- Item-source answers keep to the player's faction and say when objects or vendors carry an item.
- Questions on faction unlocks, tokens, gold caps and quest rewards now say the data holds none.
- A quest reward of several of one item now shows its count.
- Questions on choosing a profession specialization now say the data holds none.
- A craft you lack the skill for still lists the materials it needs.
- Questions on which enchant or gem to use now say the data holds none.
- An enchant question that names a weapon no longer reads as a weapon-skill question.
- Questions on where a profession's trainer is now list the trainers the data names for your side.
- Herbs and ores only the guides name (Kingsblood, Mithril Ore) now get the guide's skill, or "none".
- Questions on the skill range a node gives skill-ups for now say the data has none.
- Where-to-gather without a QuestieDB now lists the data's zones instead of "no spot is known".
- Questions on what a flask, potion or food gives, or which to use, now say the data holds none.
- Where-to-learn now says what a recipe makes and finds a recipe by its recipe item's name.
- Cooking and First Aid recipe answers now say what the recipe makes and take a linked recipe item.
- Craft cooldown questions now say the data holds none; Alchemy and Tailoring specialization ones too.
- Which-tool questions name the profession's tool and where to get it; Engineering makes its Spanner.
- Next-zone, too-hard-for-level and where-a-race-starts questions say the data has no zone info.
- Mount trainer, vendor and price questions say the data holds no riding rows.

## 0.7.119

- Overland travel now gives a heading, where to cross and a nearby place for each zone.

## 0.7.118

- Your in-game plan now updates within seconds of a save, with the plan written before the digest
- A save during an update no longer restarts it: it finishes, then one more update runs
- Repeated saves no longer delay the update, and shared game data is reused between updates
- The log shows one line per update: the capture used, how long it took and what was written
- The update notice now names both the app and the addon when both updated, in either order.
- An automatic addon install is remembered, so the notice after an app restart still names it.
- Plan steps are numbered in area route order: all of area A, then B, and so on.
- Areas are named after the subzone nearest their centre, not an NPC or "north".
- Two areas in one subzone are told apart as "(north)" and "(south)".

## 0.7.117

- Flight masters match the flight map by zone position, so labels show real place names
- Quests that kill the same mobs now share one step, with each quest's count listed.
- Quests set aside as too high a level now ride along on a hunt that already covers their mobs.
- Zones you travel to now get areas, so the area view shows on arrival without a /reload.

## 0.7.116

- Profession plans now say when your profession's tool, like the Enchanting rod, is missing
- The route plan now groups stops into a few named areas, ordered so you never backtrack
- "What next" answers by area, and the exit area comes last

## 0.7.115

- Knows WoW Forever's new zones, such as Riverglades, from your QuestieDB and places you on them
- Routes to Riverglades by its land borders and the Tanaris boat (from guides, to confirm in game)
- When a zone, place, dungeon or NPC isn't in the data, the guides are looked up and cited
- The chat can now search the web when your game data has no answer, and cites the pages it used
- WoW Forever sources come first: Wowhead, Icy Veins, wow-professions, Blizzard forums, r/wowforever
- Answers that searched say so ("searched the web: 2 searches"), at most 3 searches per answer
- The setting is now "Look things up on the web when my data has no answer"; off keeps it to your data

## 0.7.114

- Flight directions name places ("Fly from Thunder Bluff to Shadowprey Village"), not flight masters.
- Flight points are labelled from the addon's captured flight map nodes, by map and position.
- A reachable or unreachable captured node marks the flight master at it as a known flight point.
- The assumed `observed.taxi` key is gone; the addon never wrote it.

## 0.7.113

- Questions about item sources, farming, dungeon loot, recipes and class quests can now check guides
- Faction questions that say clan, and reputation vendor questions that name a standing, check guides
- Asking how to get from one place to another now gives a route using only flight points you know.
- Routes name the zeppelins and boats of your side and flag enemy or contested zones on the way.
- Flight points you have not opened are only suggested as ones to learn when you arrive.
- A ready hearthstone is used in the route when its bind makes the trip faster.
- A guide check now reads the article text of Wowhead guides and news, not just the page menus.
- Reward, recipe and vendor questions can be answered from the Wowhead guide itself.
- An answer may fetch 4 pages (one search plus three); long guides are read up to 40,000 characters.
- For a choice between two options, the guide check prefers an article that names both.

## 0.7.112

- Reward and faction answers now use the quest rewards your own game showed
- Quest lines are compared by their final reward, scored for your character
- Turn-in steps note a reward choice that would upgrade your gear

## 0.7.111

- A quest you pick up on the way (a dropped item, an off-route giver) is routed at once.
- The plan now carries guides for up to 80 such quests in your route zones, nearest first.
- These guides are marked as unplanned, so the addon knows to route them live.
- The plan file grows by at most half: the farthest extra guides are dropped first.

## 0.7.110

- Check Icy Veins now lists the pages it read, or says no guide page covers the question.
- A guide page that couldn't be opened is shown instead of silently skipped.
- The guide check can search Wowhead's WoW Forever pages to find the right page.
- Answers about quest-line rewards say the game data has none, instead of guessing.
- A reputation goal like "Friendly with Gelkis" is now a note on the quest, never a route stop.
- That quest's turn-in waits in Later as "needs Friendly" until the standing is reached.
- Rival quests (Gelkis or Magram Alliance) are no longer both routed: the plan asks you to choose.
- Hide the rival you skip and the other quest routes as normal.

## 0.7.109

- The chat reads Wowhead's WoW Forever pages as well as Icy Veins for quest and faction questions.
- New setting to look up guides by itself when your data has no answer; the button is Check guides.
- Answers that used a guide end with a Sources line and say "Tactics: guides".

## 0.7.108

- Training errands skip recipes you already know, even if an old trainer visit offers them.
- Class training a city cannot serve now goes to Later, naming cities with your trainer.

## 0.7.107

- A quest you abandoned is no longer offered again as a pick-up until you unhide it.
- An abandoned quest is parked as hidden, "Abandoned by you"; accepting it again plans it as normal.

## 0.7.106

- A profession rank is sent to a trainer only in a city where the guide says that rank is taught.
- When the guide names the trainer for a rank, the route sends you to that trainer first.
- The recipe the route says to train now is the one your guide's next step uses.
- Restock lines find a vendor in your town even when many other vendors sell the same reagent.
- Gear ranking no longer puts a plain white piece above a green that carries the stats you want.
- Without a saved play style, gear is ranked by your talent spec for every class, not item level.
- Loot rolls say Need for armor you can wear once you reach its level, such as plate at 40.
- Stat advice no longer mentions rage for paladins or shamans, or block for druids.
- Bag review keeps Sweet Nectar and Morning Glory Dew as drinks, not food.
- Bag review no longer keeps drinks for a warrior or rogue; an alt with mana gets them.
- Class potions and poisons go to an alt of their class, or sell if you cannot use them.
- A potion, elixir or food answer says the level it needs and the classes that can use it.
- Reputation answers find a faction by its short name, such as Timbermaw or Gnomeregan.
- Reputation answers also work for "reputations", "reps" and "standings".
- Spell training no longer calls a first-time spell "a new rank" when you know no lower rank.
- The class trainer list leaves out the mage's Arcane Focus and the druid's Feral Charge (Bear).
- Where-to-level questions in more everyday words, like "best zone at 22", now get the zone answer.
- A finished talent build now says it ends at its last level instead of "nothing more to take".
- A role the class has no spec for, like a healer warrior, is now said so; a tank druid gets Feral.
- "What's next", "what now" and "what's my next step" are now read as questions about your own plan.
- "What do I get at 40" and "which spells at 14" now name the level and show that level's spells.
- "Can I afford my spells" now checks your gold against what your class trainer teaches now.
- Level checklists, gold targets and "am I geared for level 40" now say the game data has none.
- Profession rank questions like "when can I train expert" now show the rank table.
- "Should I buy bags" now gets the bag size answer.
- "Can my paladin use a shield" and "which classes can use shields" now get the class shield rules.
- "Can my rogue use an off hand" and "when do I get an offhand" now get the Dual Wield level.
- Spear, throwing knife, relic, libram, idol, ring, trinket and necklace questions get class rules.
- Equip-from-bags no longer offers a ring or trinket you wear in one slot for the other.
- Equip-from-bags weighs a two-hander against both hands, as the gear finder does.
- "When do warriors get plate" and "what armor type should my shaman use" now get the armor rules.
- "What helm can a rogue wear" and "can my mage wear a chain helm" now get the class armor rules.
- A bag piece one or two levels above you is kept with its level, not listed under Equip now.
- Set piece answers now give each piece's slot, armor type, class limit, level and binding.
- Vendor and crafted sources in gear answers no longer read as a drop with an unknown chance.
- A quiver or ammo pouch above your level now says the level you can use it from.
- A quiver beside a gun, or an ammo pouch beside a bow, now says which ammo your weapon fires.
- "Can I wear two of the same ring" now gets the answer that the data flags no unique rings.
- Shirt and tabard questions now say they carry no stats and suit every class.
- Asking for the shirt or tabard slot now says none is an upgrade, not "no upgrades found".
- Quiver, ammo pouch and class bag questions now name which classes each bag is for.
- A quest reward the data lists twice is no longer called a choice of rewards.
- "What can I mine at 100 mining" and "what herbs can I pick at 50" now get the node skills.
- Asked about a skill you state, the advice says which ore and herb nodes you can gather.
- Questions like "what skill do I need to mine gold" now get the nodes the data holds.
- Fishing questions that leave off "the" or "Vale" ("fish in Barrens") find the zone's catches.
- "Where do I catch Longjaw Mud Snapper" now lists the zones that catch it, with the rates.
- Fishing zones of the other faction's home area are now marked as that faction's.

## 0.7.105

- **Fixed** Routes to the Exodar and Azuremyst Isle now name the boat from Auberdine.
- **Fixed** Horde routes to Silvermoon City now use the Undercity orb.
- **Fixed** A route from the Barrens to Stranglethorn Vale now takes the Ratchet boat.
- **Fixed** A flight is no longer offered to a flight master of the other faction or across the sea.
- **Fixed** Boat and zeppelin side questions now say the data has no answer.
- Restock buys reagents only for your next profession skill-ups or class consumables in use.
- A restock is listed only when a whole craft can be made; half a recipe is never bought.
- Each restock line says what it is for, and a reagent is never listed twice.
- Elite quests are spotted from the quest log or QuestieDB and parked unless you include them.
- Parked elite quests stay listed under later, and class quests you must do stay in the plan.
- Elite steps are marked in the plan data, so the addon can tag them in the quest log.
- Next-step and quest lists say "(elite, needs a group)" for these quests.

## 0.7.104

- **Fixed** The next-recipe list now shows green, not yellow, for a recipe the game shows green.
- **Fixed** A route band's colour now reads green where the game shows green.
- **Fixed** Changing a primary profession now says which one you keep and which you drop.
- **Fixed** Dropping a profession now says the game data does not state what it costs.
- **Fixed** Gather lines name up to three nodes per material and skip nodes of unknown skill.
- **Fixed** Ore a smelt needs now gets gather lines, and ore and stone count as miner's materials.
- Asking for a poison vendor now finds Sly Garrett in Booty Bay by the reagents he sells.
- Other profession words (tailoring, alchemy, cooking) find vendors of that craft's reagents.
- "Vendor in Booty Bay" works as one sentence, with no separate place.
- When no vendor is found the answer says so and adds nothing from general knowledge.
- Restock and profession shopping now take materials from your own bank first, before any purchase.
- A character on your realm and faction can mail what it spares, and gets a matching mail errand.
- Items that arrive by bank or mail count in the bag-space forecast.
- The game data now follows the newest character capture, so a new game build gets its data
- The Notes line says when game data is published but not downloaded yet, and why
- Finding a vendor also searches the shops your characters opened, so Sly Garrett is found.
- Those answers say "seen by your characters"; the dataset and QuestieDB win where they differ.

## 0.7.103

- **Added** The route forecasts your bag space and plans a sell, mail or bank stop before they fill.
- **Added** Such a stop says when the bags fill ("bags fill around step 9") and what it frees.

## 0.7.102

- **Fixed** Quest giver, turn-in, prerequisite and breadcrumb questions now say the data has none.
- **Fixed** A minimum level asked for a quest by its title now says the data has none.
- **Fixed** A quest in a quest line now shows its giver, turn-in and level from your Questie.
- **Added** The route trains your professions in a capital, naming the trainer to visit.
- **Added** Materials your next skill-up needs show as a buy line on the stop near the vendor.
- **Added** Herbalism and Mining trips name the node to gather; held craft batches go to a city.

## 0.7.101

- **Fixed** Disenchant questions now answer from the dataset's bands and say when it has none.
- **Fixed** Potion and elixir cooldown or stacking questions now say the data holds no such rule.
- **Fixed** Stacking a guardian elixir with a battle elixir is no longer answered as a stack size.
- **Fixed** Questions on learning to ride or a flight's cost now say the data has no answer.
- **Fixed** Hearthstone cooldown, bind and replacement questions now say the data holds none.
- **Fixed** Flight path and flight master questions now say the data holds no such rows.
- **Fixed** A soulbound mount with no sell price is no longer called sellable to a vendor.
- **Fixed** A class quest reward is no longer told "in Warlock" or offered to other classes.
- **Fixed** Questions on what Rebirth, Vanish or Reincarnation need now say the data has no row.
- **Fixed** Wands no longer send a mage, priest or warlock to a Weapon Master who does not teach them.
- **Fixed** Weapon questions saying "two-hander", "2h" or "1h" now get the weapon master facts.
- **Fixed** Questions on a pet, totem, stance or form quest now say the data has no class quest line.
- **Fixed** "Where should I level at level 25" now says the data holds no zone level range.
- **Fixed** Questions on a contested, hostile or one-side zone now say the data holds no zone control.
- **Fixed** "Nearest capital city" and "neutral auction house" now get the capital services line.
- **Added** The route can hearth to your bind once per plan when it is ready and saves travel time.
- **Fixed** Dungeons now show 5 players, and Blackrock Spire shows 5 in Lower and 10 in Upper.
- **Fixed** "How do I get attuned" and "what do I need for" a raid now bring up that raid's facts.
- **Fixed** Short names such as ZF, WC, SM, Uld, ST, VC and DME now name their dungeon.
- **Fixed** Questions on the gear level a dungeon needs now say the data holds no recommendation.
- **Fixed** Questions on where a rare or elite stands, its level or respawn now say the data has none.
- **Fixed** A creature asked for by name now shows what the data holds for it and what it drops.
- **Fixed** Rare items, rare herbs and elite quests no longer get the rare creature note.

## 0.7.100

- **Fixed** A quest turns grey at the game's level for your level, not a flat eight levels below.
- **Fixed** The "grey" mark on a quest in your log means grey in the game, not six levels below.
- **Added** Questions on quest XP, group size or minimum level now say the data has none.
- **Fixed** An item a few creatures drop often is no longer called a random drop not worth chasing.
- **Added** Questions on an item set's pieces now list them from the game data.
- **Added** Questions on set bonuses, rare spawns or drop odds now say the data has none.
- **Fixed** An item that starts a quest is now kept in your bags until you take the quest.
- **Added** Questions on escort quests, timed quests and race limits now say the data has none.
- **Added** Questions on a class trainer's or summoning stone's place now say what the data holds.
- **Fixed** Questions on which weapons or armor a class can use now answer for the class you name.
- **Fixed** "Locate…" exploration quest steps are now placed from Questie's end-of-quest area.
- **Added** `doctor quests` counts the steps placed from that area.
- **Added** The AI now thinks in routes and errands, per new product principles.
- **Added** Plans attach restock, repair, junk-sale and alt-mail errands to stops the route visits.
- **Added** The doctor says when durability or bag size is missing from the capture.
- **Fixed** Vendors, repairers and trainers are found with your game's own NPC flag bit layout.
- **Fixed** "Is there a poison vendor in Booty Bay?" finds Sly Garrett on Forever and Classic.
- **Changed** `doctor quests` now says which NPC flag layout it read.

## 0.7.99

- **Improved** Chat answers now show bold text, lists and small headings instead of raw asterisks.
- **New** Settings has a Text density choice (Compact or Comfortable), and answers have Copy answer.
- **Fixed** Profession advice names the trainer of the rank you need, not an earlier rank's trainer.
- **Added** The next profession rank shows the skill and level it needs and what training costs.
- **Fixed** Expert and Artisan First Aid, Cooking and Fishing say they come from a book or quest.
- **Fixed** A better item is no longer hidden because the item you wear has a higher item level.
- **Fixed** Gear advice says so when it does not know your worn item, instead of ranking upgrades.
- **Fixed** Profession pairings say your two slots are full and name the pair you hold.
- **Fixed** Rank quests and books for First Aid, Cooking and Fishing are now named with their giver.
- **Fixed** The stat check counts a worn item even when the capture gives it no name.
- **Fixed** A recipe an item teaches is no longer sent to a trainer when the item has no listing.
- **Fixed** A recipe that is a quest reward now names the quest players saw give it.
- **Fixed** A recipe's answer now names the profession rank and character level its skill needs.
- **Fixed** A recipe past your trained rank now says which rank to train and from what level.
- **Fixed** A part of a dungeon name that fits several, like Blackrock, now lists them, no guess.
- **Fixed** Dungeon questions understand short names such as BRD, UBRS, SFK, the Stockade, Onyxia.
- **Fixed** An item's boss no longer comes from a dungeon's alternate-mode encounters.
- **Fixed** A boss drop with no kill count now says its chance is not known.
- **Fixed** The dungeon plan words one level and one dungeon in the singular.
- **Fixed** A material only limited-stock vendors sell is now marked "limited stock" in a plan.
- **Fixed** A spec named in a few letters, like "shadow" or "feral", now finds its talent build.
- **Fixed** Below level 10 the talent plan says the build starts at level 10, not that it is done.
- **Fixed** A weapon that needs a skill a Weapon Master teaches only from level 20 now says so.
- **Fixed** A higher rank of a spell you know is now called a new rank, not a new spell.
- **Fixed** A mage is no longer told to train teleports and portals to the other side's cities.
- **Fixed** Mana Tide Totem, a shaman talent, is no longer listed as a level 1 spell to train.
- **Fixed** The Auction House search for armor now names the armor type your class wears.
- **Fixed** A quiver or ammo pouch your class cannot use is mailed to an alt who can, else sold.
- **Fixed** Ammo your class cannot use goes to an alt that can, and a class-only bag to that class.
- **Fixed** Gear upgrades now count Defense Rating for tanks and Hit and Crit Rating for damage.
- **Fixed** A healer's gear now counts Crit Rating and mana per five seconds.
- **Fixed** A resistance on a piece of gear no longer lowers its value for your build.
- **Fixed** A quest reward line now says when the quest is for a group or a dungeon.
- **Fixed** The quest chain says whether one or all of the earlier quests must be finished first.
- **Fixed** The vendor finder no longer says a vendor is open to both sides when no data says so.
- **Fixed** The class trainer line now names the zeppelin or boat when the city is overseas.
- **Fixed** A character in Dun Morogh or Mulgore is sent to Ironforge or Thunder Bluff to train.
- **Added** A reputation question now gets your standing and the points left to the next standing.
- **Added** A loot roll question for a linked item says Need or Greed and how the item binds.
- **Fixed** A grey quest item is no longer listed as vendor trash in the bag review.
- **Fixed** A dungeon the data gives no level says the level is not known.
- **Added** A linked item gets its item level, required level and trade rule in the answer facts.
- **Added** A bag, bank, stack, mail, auction, trade or macro limit question says the data has none.
- **Fixed** A quest item is no longer mailed to an alt: quest items cannot be mailed or traded.
- **Fixed** A quest item no quest needs is no longer listed as gear to bank in the bag review.
- **Fixed** A grey item is no longer called bound when picked up; grey items can be traded.
- **Added** An ore or herb node question gets the node's skill and zones from the game data.
- **Added** A skinning question gets the data's rule and the skill for each creature level named.
- **Added** A fishing question says the data has no fishing skill or pool; a zone lists its catches.
- **Added** A Cooking or First Aid recipe question gets the skill it needs ("about" if estimated).
- **Fixed** Gear and item advice no longer offers the other faction's PvP rank pieces.
- **Fixed** Test items named "PVP TEST" are no longer treated as real items.
- **Added** A battleground or honor question says the data holds no bracket, rank or honor cost.
- **Fixed** A plan no longer says to fly to another continent; it names the portal or boat.
- **Fixed** A route through the Deeprun Tram keeps the tram's name in capitals.
- **Added** A hearthstone cooldown, boat schedule or flight fare question says the data holds none.
- **Fixed** A riding or mount question says the data holds no riding trainer, cost or reputation.
- **Fixed** A class trainer price question says the data holds no class spell price.
- **Added** A Dual Wield question gives the level the class learns it at, from the class trainer.
- **Fixed** A profession trainer question no longer offers a trainer in the other side's capital.
- **Added** Racial trait, capital city service and faction leader questions say the data holds none.
- **Fixed** An event name no longer matches a zone or creature, such as Winterspring.
- **Added** Event, weather, day-night and zone level questions say the data holds none.
- **Fixed** A vendor price shows in gold, silver and copper; an Auction House sale is no longer 0g.
- **Added** Gold making, Auction House, gold cap, repair and respec questions say the data has none.
- **Added** Boss ability, raid lockout, heroic mode and group role questions say the data has none.
- **Fixed** A Feral Combat druid is offered first to a damage dealer as well as to a tank.
- **Added** Pet, tabard, achievement, title and tool bonus questions now say the data has none.
- **Fixed** The key ring size is no longer guessed; a creature's prop is not taken for your tool.
- **Added** Class quest chain, quiver size and mail rule questions now say the data has none.
- **Fixed** Dungeon keys are kept, not destroyed; ammo is kept only for the weapon you wield.
- **Added** Questions on spell reagents, soul shards, totems and rituals now say the data has none.
- **Fixed** A druid's seeds, a warlock's shards and stones and other class reagents are kept.
- **Fixed** A shaman's totem is kept or worn, not sent to the bank.
- **Added** Questions on a hunter pet's diet, abilities, ranks and taming now say the data has none.
- **Fixed** A hunter's pet food is kept, not sold on the Auction House or left unplaced.
- **Fixed** Pet food in another character's bags goes to a hunter alt by mail.
- **Added** Questions on a bandage's heal, lockpicking and food effects now say the data has none.
- **Fixed** Bandages, anti-venoms and a rogue's lockboxes are kept, not left unplaced.
- **Fixed** First Aid, Fishing and Cooking are found in more ways of asking to level them.
- **Fixed** "Can I make it yet?" now finds the skill a recipe needs.
- **Added** The plan lists step prerequisites, the zone's flight masters and the save position.
- **Fixed** An unplaced objective names its zone once, and "Locate" reads as an action.
- **Fixed** The overlay frame no longer has a blurred shadow cut off at the window edge.
- **Changed** The frame keeps a crisp 1px dark outline and the gold inner highlight.

## 0.7.98

- **Fixed** Picks, hammers, knives and poles for your professions are kept, not banked or sold.
- **Fixed** A bag or quiver in your bags is left alone, not banked or counted as a freed slot.
- **Fixed** A bag or tool you can't make yet says it is crafted, not "no source" or "not worth it".
- **Fixed** Asking about a Mageweave Bag no longer reads as a question about mages.
- **Fixed** Corpse, graveyard and repair questions are answered as game know-how, not your data.
- **Fixed** Engineering now asks for the Arclight Spanner when the character has none.
- **Fixed** The app now fetches the dataset matching your game build instead of an old one.
- **Changed** The overlay says "Updated: data <build> (matches your game)" after a dataset switch.
- **Changed** Notes say "No data for game build N yet: using M" until a matching dataset exists.
- **Fixed** Skill-up steps now say a green recipe gives a skill point, not only orange or yellow.
- **Added** The plan skips quests over 3 levels above you; you can change that reach or turn it off.
- **Added** Quests you hide go to Later as "Hidden by you", and elite quests wait for a group.
- **Added** Steps and later entries carry the quest's level and its difficulty colour.
- **Changed** A ready turn-in or delivery close to you now comes first in the plan.
- **Changed** Delivery steps read "Turn in <quest> to <NPC> (<place>)".
- **Fixed** Bag advice never says to sell, toss or mail an item a quest in your log needs.
- **Fixed** Items for a ready turn-in (Kravel's Parts, Glowing Shard) are kept, with the quest named.
- **Changed** Quest items no quest needs now read "safe to destroy", naming the completed quest.
- **Added** Ask "who sells poison?" or "which vendor is here?": answers name the NPC and the goods.
- **Added** Vendor, trainer and flight master lookups read your Questie subnames, like Shady Goods.
- **Changed** A recipe whose product you carry counts as likely known; open its window to confirm.
- **Added** `wowc-advisor doctor professions` shows which profession recipe lists were captured.

## 0.7.97

- **Changed** What's new always shows the release history, with a "New since you last looked" line.
- **Fixed** What's new no longer says "Nothing new" right after you update.
- **Fixed** Profession advice names a trainer and town for your side when the game data has one.
- **Fixed** A dungeon's boss list no longer repeats a boss the game data lists twice.
- **Changed** Profession advice says so when the game data names no trainer for your side.
- **Changed** What's new opens at the top with the newest release, and reads top to bottom.
- **Changed** The line now reads "You're caught up: everything below you've seen".
- **Fixed** Open quests use the level players reported when the game data has none.
- **Fixed** A recipe taught by a recipe item no longer points to a trainer when no seller is named.
- **Fixed** A vendor price is no longer lower than what you pay with no reputation standing.
- **Fixed** Skill-up advice calls a recipe green, one skill point in four crafts, instead of yellow.
- **Fixed** Routes to Outland name the Dark Portal; Mount Hyjal and Uldaman count as known places.
- **Fixed** "Train at" shows where to fly from when the save names your zone but no position.
- **Fixed** Crafted flasks, elixirs and food are no longer called Bind on Equip.
- **Fixed** A mount with no source in the game data says so, not "not worth chasing".
- **Fixed** Trainer advice reads "an Enchanting trainer" and "an Enchanter", not "a Enchanting".
- **Fixed** Librams, idols and totems are kept by paladins, druids and shamans, not sold as useless.
- **Fixed** Shirts, tabards and cosmetic armor are kept by every class, not called unusable.
- **Fixed** Gear above your level in the bag review reads "you can wear it from level N".
- **Fixed** Plate gear needing level 40 is kept for a warrior or paladin from level 40, not sold.
- **Fixed** Talents such as Frostbite or Combustion are not listed as spells a trainer teaches.
- **Fixed** Bags and quivers get no wear verdict in the bag review.
- **Fixed** A quest reward names its quest from what players saw, with its zone, level and side.
- **Fixed** A quest reward for the other side, or far above your level, is no longer offered.
- **Fixed** A session never ends at an inn or flight point of the other side.
- **Fixed** Tailoring advice trains Artisan at skill 200 and level 35, not at the 225 cap.
- **Fixed** A material a vendor sells is now sent to the vendor, not the Auction House.
- **Fixed** A gathered material names where to find it, and is not offered below the skill it needs.
- **Fixed** A craft now says how many of its materials sit in your bank.
- **Fixed** Bind on Equip gear no character can wear is sent to the Auction House, not a vendor.
- **Fixed** Session walking times now follow a typical zone's size and the speed of a first mount.
- **Fixed** Cooking and Alchemy recipes with "Goblin" in the name are no longer left out of plans.
- **Fixed** A quest can be found by its name when the game data only lists its title.
- **Fixed** A Cooking trainer is a city of your own side, not a zone of no known side.
- **Fixed** A dungeon's boss list no longer holds the bosses of its other game modes.
- **Fixed** A raid asked by name now lists its size, entrance and bosses, and its lockout as unknown.
- **Fixed** Zul'Farrak, Onyxia's Lair and other names with an apostrophe are found in a question.
- **Fixed** A boss drop that is very rare is no longer worded as a zero chance.
- **Fixed** An item the game data lists no source for is no longer called not worth chasing.
- **Fixed** Quest line steps are named from the titles players saw when the game tables have none.
- **Fixed** Quests that players tagged as group or dungeon quests are now marked as group quests.
- **Fixed** A quest that asks you to kill a boss outside a dungeon is flagged as group content.
- **Fixed** A recipe a trainer and a recipe item both teach now names the recipe item too.
- **Fixed** An estimated recipe skill is now worded as "about" instead of an exact number.
- **Fixed** Riverglades, Shen'dralas and the Darkspear Islands now count as zones for travel steps.
- **Fixed** The Feast of Winter Veil now starts on December 16, as in the game.
- **Fixed** A profession plan now shows the exact cost down to the copper, not rounded at 1 gold.
- **Fixed** An item set name now finds its set once, with its real id, without a name index.
- **Fixed** Fishing advice no longer sends you to the other faction's capital or starting zone.
- **Fixed** Asking where to fish an item now answers from catch records when Questie has no school.
- **Fixed** Expert and Artisan Fishing and Cooking now say they come from a book or a quest.
- **Fixed** The "before this step" line for a Fishing step no longer leaves out the step's name.
- **Fixed** A crafted pet nothing drops now says it is crafted instead of "also" crafted.
- **Fixed** A skill-up route now names the trainer for your next rank when the guide names one.
- **Fixed** The rank gate in a skill-up route now points at the step that needs the new rank.
- **Fixed** A skill-up route no longer offers an alternative you have passed, with a negative count.
- **Fixed** The missing-tool line names the Mining Pick, Skinning Knife or Hammer and its price.
- **Fixed** Fishing now says you need a Fishing Pole when you carry none.
- **Fixed** A bar or leather you can make with your own profession says so, not "buy it".
- **Fixed** An item with a sourceless material no longer says you lack a profession you have.
- **Fixed** A route names the zeppelin or boat even when your side is saved in lower case.
- **Fixed** The class-trainer flight point is found when the zone name has stray spaces around it.
- **Added** Your brief now says where your hearthstone is bound.
- **Added** The train-at line says when your hearthstone is bound in the class trainer's city.
- **Fixed** A class's trainer list no longer offers talents, stance passives or effect spells.
- **Fixed** The Warrior's Execute is offered at its real level, not at the start beside its effect.
- **Fixed** Quest XP is cut one level later for a quest you have out-levelled, as the game does.
- **Fixed** Asking where to learn riding no longer answers with the riding enchant recipe.
- **Fixed** Class training now picks a capital on your continent that has your trainer.
- **Fixed** Starting areas such as Deathknell and Valley of Trials are placed on their continent.
- **Fixed** An enemy capital no longer offers train and bank errands.
- **Fixed** A quest typed without its apostrophe, such as "A Rogues Deal", is found.
- **Fixed** A flask, elixir or food you can't make now points to the Auction House to buy it.
- **Fixed** A dungeon you ask about says its key or entry requirement is not known, not nothing.
- **Fixed** A raid that opens at level 60 is worded "level 60", not "levels 60-60".
- **Fixed** An item vendors sell but the data doesn't name says so, not "not worth chasing".
- **Fixed** A quest says when the game data doesn't name who gives it or takes it in.
- **Fixed** A dungeon far below your level says so when you ask about it by name.
- **Fixed** A chest that holds an ore or herb is no longer offered as a place to gather it.
- **Fixed** The dungeons offered for your level are listed lowest level range first.
- **Fixed** A quest you look up now says when players tagged it as a group or dungeon quest.
- **Fixed** A craft's vendor-sold materials say "each" on the price when you need more than one.
- **Fixed** Farming advice says what a vendor pays for the drop, and gives no gold per hour.
- **Fixed** Class questions list only abilities a class learns, each at its first rank's level.
- **Fixed** The level-up spell list no longer offers a talent whose ranks are all at level 1.
- **Fixed** The bag review no longer mails a Bind on Pickup piece to an alt; it can't be mailed.
- **Fixed** Leatherworking plans skip Cured Rugged Hide; its salt comes from a cooldown craft.
- **Fixed** "An hour and a half" or "forty five minutes" now sets the length of the session asked for.
- **Fixed** A top-level character's XP line says there is no XP to earn instead of an empty bar.
- **Fixed** Class trainer advice now picks the city a flight from your zone reaches, like Ironforge.
- **Fixed** A herb or ore too high for your skill now says what skill it needs, not "gather it".
- **Fixed** Herb and ore zones now include every spot the game data lists for it, like The Barrens.
- **Fixed** A fish with no other source now says it is a fishing catch and where to fish it.
- **Fixed** Fishing zones are credited to the game data's fishing reports, not a Questie database.
- **Improved** Trips are ordered as a travel route, so you cross between continents far less often.
- **Improved** Exits and trips name the real way: zeppelins, boats and your known flight paths.
- **Improved** Each trip shows an estimated travel time in minutes.
- **Fixed** The train and bank errands in a city now have a position on the map.
- **Fixed** Dungeon quests set aside now name the dungeon and its zone, not "another area".

## 0.7.96

- A finished quest is never "too high": it gets a trip to turn it in, or a Find line with its hint.
- Quests too high to do say when you can, such as "level 40 · doable around 37".
- A visit to a capital lists errands: train new ranks, open your bank, class quests, turn-ins.

## 0.7.95

- **Fixed** profession routes now list the materials each step needs, counted per craft.
- **Fixed** Herbalism, Mining, Skinning and Fishing routes now name where to gather and what.
- **Fixed** gear counts bonus healing and damage, extra armor, and armor for tanks.
- **Changed** the addon update notice now says a /reload is required to load the new addon.
- **Changed** when an addon update adds files, the notice says to fully exit and restart WoW.
- **Changed** Your plan now has one shared list: the run here, trips by zone, and parked quests.
- **Changed** The run here lists only stops on your map, ending with how to reach the next trip.
- **Changed** Every quest in your log appears once: in the run, in a trip, or parked with a reason.
- **Changed** New pick-ups are limited to 3, near your route or the hub, and fit your level.
- **Fixed** A turn-in that is not ready is a stop on the route, not an action at the spot now.
- **Added** every notice has a What's new button for all app and addon changes since you looked.
- **Fixed** the notice after an automatic addon update now says /reload or a full restart is needed.
- **Added** Settings has a What's new button that lists the same changes.

## 0.7.94

- **Fixed** objectives Questie places on the map but the plan missed now get real spots.
- **Changed** a stop with no known position is sent as x = -1, y = -1, marked unplaced, never 0, 0.
- **Changed** with no spawn data, subzones named in the quest text give approximate spots.
- **Fixed** Questie quest fields are read by the database's own key map.
- **Added** an objective with no known spot is placed from the game's quest map point.
- **Added** `wowc-advisor doctor quests` counts how your logged objectives are placed.
- **Fixed** objectives on enemy-faction NPCs now say "Kill", not "Talk to".
- **Changed** the verb comes from the quest log's own objective text ("slain" is Kill) when present.
- **Changed** without log text, an NPC is friendly only if its faction includes your side.
- **Fixed** a Horde Skyborne is no longer sent to Alliance quest givers; Skyborne has own race bits.
- **Fixed** an unknown race now falls back to the captured faction's races, and says so.
- **Changed** pick-ups skip quest givers who are friendly only to the other side.
- **Fixed** bag gear is compared by its captured stats, so a lower item-level blue is no upgrade.
- **Fixed** without stats, item level decides and quality only breaks ties ("likely better").

## 0.7.93

- **Changed** a quest handed in at another NPC, with nothing to do, now reads as a trip to that NPC.
- **Changed** a trip into a dungeon is marked "(dungeon)" and ranks after quick turn-ins.
- **Changed** a zone you are not in now gets one connected route that starts where you arrive.
- **Changed** the route starts at a flight master you know, such as Tharm at Sun Rock Retreat.
- **Changed** with no known flight point, the step says to walk or ride, never to fly.
- **Changed** across continents, the step names the zeppelin or boat first, then the flight.

## 0.7.92

- **Changed** talent advice now follows the Icy Veins leveling build, one next pick at a time.
- **Fixed** plans no longer say "map 310" or "map 279" for dungeons like Shadowfang Keep.
- **Changed** a travel step to a dungeon now names its entrance zone, e.g. Silverpine Forest.
- **Changed** a place the app cannot name now reads "an unknown place".

## 0.7.91

- After an addon update, the notice says to type /reload in game.
- **Added** a "Copy diagnostics" button in Settings that copies a private, plain-text summary.
- **Added** training lines now carry spell ids, prerequisites and the trainer's map position.

## 0.7.90

- Profession skill-up advice follows the efficient routes from your game data.
- Enchanting at 51 now says: Enchant Chest - Inferior Stamina to 70, then Journeyman.
- Trainers named are your profession's own trainers, never a class trainer.
- Material counts add bags and bank together and say where they are.
- The rod, pick or knife is mentioned only when you are missing it.
- With no route in your game data, the AI says the path is estimated and picks the cheaper recipe.
- Release notes now collect several changes per update.

## 0.7.89

- The app now records why it ended: quit, window close, update restart, go back, shutdown and crashes.
- After an unexpected end, the next start says "closed unexpectedly at <time>" with Open logs.
- The helper's output has its own log, and it restarts itself if it dies.
- Settings > Updates: Open logs folder and Copy diagnostics (a zip in Downloads, secrets left out).
- A missed class or racial spell quest, like Touch of Weakness, now gets a plan step.
- A trainer rank blocked by that quest says so, not listed as trainable.
- The training line in the digest names the quest that teaches the spell.
- The NEXT line names the item in your bags to equip, instead of only saying you have an upgrade.
- Rune abilities (engravings) are no longer listed as spells to train.
- Spell lists show each spell once, at its highest rank.
- With no trainer visit on record, training points you to your trainer's list.

## 0.7.88

- Nearby-quest picks skip holiday quests outside their event, or when holiday quests are off.
- Quests that need a higher level than yours are never picked.

## 0.7.87

- Weapon rules now come from your game data, not the AI's memory.
- Ask where to train Staves: the AI names your faction's Weapon Masters and the price.
- A weapon you can learn but haven't says "Needs the Staves skill" and where to train.
- A weapon your class can never use is not suggested.
- A big upgrade that needs a skill adds a "Train Staves" step, after your ready turn-ins.
- With older game data, the AI says it has no weapon-skill facts.

## 0.7.86

- The plan file lists where each quest in your log is handed in, for live turn-in hints.

## 0.7.85

- In town, a dungeon quest at your level (The Book of Ur) is a pick-up step, first on the route.
- A dungeon far above you, and holiday quests, stay under later.
- With a nearly full quest log, only as many pick-ups as free slots are planned.

## 0.7.84

- Holiday event quests are opt-in, off by default. Turn them on in Settings, or just ask the AI.
- While an event runs, the panel shows one line: "Midsummer Fire Festival is on (until July 5)".
- Opted in, a running event's quests join your plan as optional steps, after your level quests.
- When an event ends, its quests drop out. Your choice stays for the next one.

## 0.7.83

- Ready turn-ins where you stand now come first on the route, nearest first, before pick-ups.
- Ready turn-ins in a town you can fly to get one "Fly to <town>" step.
- Travel steps name the place ("Shadowfang Keep (Silverpine Forest)"), never a map number.

## 0.7.82

- Training lists only what your trainer shows as available.
- A spell that needs an earlier rank is noted, not listed as new.
- Gold needed counts only the spells you can train now.
- Talent picks skip ranks you already took, matched by spell.
- If it can't tell which talents you took, it says so.

## 0.7.81

- Unspent talent points come first: "Spend 1 talent point: Shadow Focus (Shadow)".
- If your picks can't be seen yet, it says to open your talents instead of naming a talent.
- "What next" answers mention unspent points first; the line clears once you spend them.

## 0.7.80

- Gear upgrades now weigh how much of each stat an item has, not only which stats.
- Spell Power counts for casters and healers, and Attack Power for melee, in upgrades.
- The stat check adds up the stat amounts of your worn gear.

## 0.7.79

- A turn-in is planned only for a quest that is done; objectives come first.
- Every step's first line is an action; the level fit goes below it.
- Quests now say "ready to turn in" or how many objectives are done.

## 0.7.78

- The route, the panel's Next quests and the answers now share one order.
- A class quest's objectives come early on the route, after anything at your current spot.
- Every quest in your log gets its open objectives as steps; with no known position, the zone only.
- Places your Questie database marks for objectives are used, and say so.

## 0.7.77

- Recorded recipes count as known; a plan you lack says "Needs the Plans", not "you can make it".
- Without a recipe list, crafting advice says "if you have the recipe".
- Skill-gap lines name the profession: "Your Blacksmithing is 35; it needs 45 (10 more points)."
- The update note names what updated: the app, the addon, or both.
- A class quest that teaches several spells lists them in a fixed order.

## 0.7.76

- Quest steps now name what is left to do and where: "Talk to" a friendly NPC, never "Kill".
- Pick-ups and turn-ins at a place you are already at come first on the route.
- The plan file now says, for each NPC stop, what you can do there and what each quest still needs.

## 0.7.75

- Training advice follows what your class trainer really sells and the spells you know.
- Spells a class quest teaches are named as quest rewards, not as things to buy.
- Without a trainer visit, the list says "usually" and "if you don't have it yet".

## 0.7.74

- The plan file now says what each quest needs once accepted, so the panel can move on live.
- The overlay follows the character you play; pick one by hand to keep it, or turn it off.

## 0.7.73

- Gear you already carry that beats what you wear now comes first, as "Equip these now".
- The panel, the NEXT line and gear answers list those bag items before anything to buy.
- Grouped Auction House lines say "Green mail gear" correctly and note that cloaks are cloth.

## 0.7.72

- Profession plans show vendor prices as a new character pays them.
- Profession plans send Alliance and Horde characters to a trainer of their own side.
- A trainer price the game data lacks is no longer shown as free.

## 0.7.71

- The app now offers, checks and installs new in-game addon versions.
- The addon follows the same delay and automatic-update settings as the app.
- Your Digest and Plan files are never touched during an addon update.
- Settings > Updates can go back to the last three addon versions.
- A pulled addon version goes back by itself.
- If the app needs a newer addon, the update notice says so.

## 0.7.70

- Training advice sends you to the nearest class trainer city, using flight paths.
- Gear advice lists only crafts your skill can make now, and says what skill the others need.

## 0.7.69

- See all changes now opens the release list.
- A link that can't be opened now says so in plain words.
- The update notice fits on one row: Install, What's new and Later.

## 0.7.68

- Update notes are now short bullets, one change each.
- The update notice shows the first few changes, with a See all changes link for the rest.

## 0.7.67

- Alchemy plans from skill 1 no longer open with a gap before the first elixirs.
- Profession plans no longer ask you to buy bolts the plan crafts itself.
- Stat advice now checks both stats of each suffix.

## 0.7.66

- Tailoring plans follow the proven path more closely, with cloth bolts and the right recipes.
- Recipes are no longer planned far too early for your skill.
- Cloth bolts you make for skill-ups now count for the recipes that use them later.
- Tailoring plans name your trainer, in Undercity or Stormwind, and when to visit.

## 0.7.65

- Profession plans need fewer crafts and match the Forever guides more closely.
- Plans now leave a recipe once it turns green, unless nothing else is better.
- Herbalism, Mining and Skinning tell you what to gather and where, not what to buy.
- Fishing shows its catches again.
- Gear advice no longer suggests suffixes with a stat your build ignores.
- A trainer the data has no name for is shown by its number, not "trainer trainer".

## 0.7.64

- Gear advice names the right item suffixes, like "of the Eagle" for survivability.
- The stat text no longer adds a line that contradicts the advice.
- The app knows your professions from your recipes, even if your skill levels were missed.
- "How do I level tailoring?" now gives your real plan.

## 0.7.63

- Stat advice shows what each point of Intellect and Stamina is worth for your character.
- The worth is shown only when it matches your own mana and crit.
- Stats from older addon versions now show the right value.

## 0.7.62

- New "Install updates automatically" switch in Settings > Updates, off by default.
- The update notice has an "Always update automatically" button.
- Updates install when the app starts or after a quiet while, never while an answer is written.
- If your version is pulled, the app goes back by itself and tells you why.
- A failed download is tried again at the next check.

## 0.7.61

- What's new now lists everything since the version you last ran, newest first.
- A See all changes button opens the full list.
- After going back to an older version, the app only says so.

## 0.7.60

- Stat advice now explains itself with your own character's numbers.
- It uses what the game addon records: your stats, health, mana and crit.
- It also shows what a point of Intellect, Agility or Spirit does for you.

## 0.7.59

- New plans start from where you are, with no pick-ups for quests already in your log.
- A quest you abandoned still gets its pick-up.
- The in-game upgrade list shows one line for many slots of the same green gear.

## 0.7.58

- Updates are clearer: newest first, with plain Update and Go back buttons.
- Settings says when an update is ready, with an Update now button.
- You get a note after each update, and What's new shows only that version's changes.

## 0.7.57

- Removed a leftover keyboard test from Settings.

## 0.7.56

- Stat and gear advice agree: your main stat first, survivability adds Stamina, with the right item names (like 'of the Eagle'). The stat check now leads with your main stat (Intellect for a Shadow Priest), says what comes next, and names the two item suffixes to look for. "More survivability" adds Stamina next to your main stat instead of replacing it, and gear advice follows the same list. When the game addon has recorded what a point of a stat does for you, the advice quotes it. In the overlay's What next, the same green gear for many slots is now one line instead of eight.

## 0.7.55

- If an update ever misbehaves, the app offers to go back, even from the tray icon. The tray menu now has Check for updates, Go back to the previous version (when one is saved) and Open logs folder, and they work even if the window, the advisor or your AI connection is broken. If a new version fails to start properly in its first ten minutes, the next start shows a plain screen that says "This update isn't working on your PC" with Go back, Keep trying and Open logs, and it never comes back for a version you chose to keep trying. Going back also restores the settings you had in that version. Your saved settings and profiles now carry a version number so older versions keep reading them. The addon check never offers an addon version that has been pulled, offers to reinstall the previous one if yours was pulled, and tells you whether the addon needs a /reload or a full game restart.

## 0.7.54

- Updates now show in the chat with one-click install; you can skip a version or go back to an earlier one. A new version is offered a day after it comes out (or right away if you turn on "Get updates right away" in Settings), with What's new, Install, Later and Skip this version. Install downloads the installer, checks it against the published checksum, saves a copy of your settings and replaces the app in place. If the version you are running is later found to have a problem, a red banner offers to go back, and Settings lists the last five versions with an Install this version button for each.

## 0.7.53

- Play style changes reach the game on the next /reload, no need to close Settings. Saving a play style, spec, stat check or focus (in Settings or through your AI client) now rewrites the in-game advice a moment later, so the panel's stat chip and advice are current as soon as you reload.

## 0.7.52

- Plans and answers use what your own game recorded: your recipes, your trainer's prices and your vendors. A recipe in your own recipe list is known, so a plan never tells you to learn it again, and its reagents and product come from your window ahead of the game data (a recipe only your list has is still planned, by the name your game showed). When you have opened your trainer, plans and the next-level spells say "your trainer teaches it" with the cost and level your trainer showed, not an estimate, and a spell your trainer shows as not yet available says what it needs. A vendor you opened sets the price and is named with where it stands (the nearest one to you first), and anything older than 30 days says its prices may have changed. Flight masters you opened are listed as flight points you know. Each of these says when it was seen.

## 0.7.51

- Tailoring plans no longer ask for mountains of cloth. When one recipe would take more than 600 of a cloth you don't gather (Mageweave, Silk, Runecloth), the plan now stops it short at 600 and moves to another recipe, and a recipe that needs a few bars still beats hundreds of extra cloth when you don't mine, because the bars are simply bought. Where no recipe avoids the pile, the plan says which material it still asks too much of. The Tailoring plan's Mageweave Cloth drops from 1,350 to 930, and Blacksmithing is unchanged.

## 0.7.50

- Blacksmithing plans now smelt your own bars and use sensible recipes. If you mine, every bar (Bronze, Iron, Steel, Mithril, Truesilver, Thorium and the rest) is smelted from ore, and the plan says which Mining skill each smelt needs; without Mining the bars are bought at the Auction House and no longer counted as rare. Pieces a recipe needs first, like a Shining Silver Breastplate, are crafted on the way and their skill-ups count. A rare material now costs the same for each unit you need, not once per kind, and gathered materials carry a small per-unit cost for the time spent farming. Items the game data has no name for show as "unnamed item N".

## 0.7.49

- Profession plans prefer recipes trainers are known to sell, and say when to double-check with your trainer. Each stretch of a plan now says whether its recipe is confirmed by trainer data, sold by a vendor or a quest reward, or only probably from your trainer ("check when you visit"), and a confirmed recipe wins over an unconfirmed one at a similar cost. Recipes whose pattern only drops inside a dungeon, like the Gordok Ogre Suit, are no longer treated as trainer recipes. Leatherworking no longer counts tens of thousands of materials by turning light leather into heavier grades. First Aid keeps Minor and Lesser Healing Potion, which the game lists under First Aid.

## 0.7.48

- Profession leveling plans now follow cheaper, common recipes all the way to 300, including vendor patterns, quest recipes and enchanting materials, and skip specialist or cooldown recipes. Where no trainer or vendor recipe covers a stretch of skill, the plan says so and names a pattern or quest to look for instead of stopping. Alchemy plans no longer come up empty, and Leatherworking no longer counts hundreds of thousands of materials.

## 0.7.47

- The app now reads the WoW Companion addon directly, so ForeverScribe is no longer needed, and its advice uses the trainers, vendors and gathering spots you've seen yourself. If you still have ForeverScribe, the app reads it too and, for each character, uses whichever capture is newer. The setup checklist and the doctor say where each character came from, and tell you once that you can remove ForeverScribe once WoW Companion 0.6.N+ is installed. What you see in the game now comes first, marked "seen by you": the trainer you visited, with its cost and the skill it asks for, answers "Who trains that?"; the vendors you opened give their stock and prices; the herbs, ore and fish you gathered give the places to gather and fish; and a quest giver you met fills in a giver the game data lacks.
## 0.7.46

- Tell it how long you can play and get a plan that fits; ask whether a quest is worth it, or what to drop when your log is full. "I've got 30 minutes" (or a quick session, an hour) gives a short loop from your quest route: quests ready to hand in first, then the nearby work that pays the most XP for the time, a trainer visit when you have spells to learn, and a finish at the closest flight point or inn on a short session. It says "about 25 minutes", the XP you should get and how much of your level that is, and it leaves out quests that need a group. Under a What next? answer there are 15 min, 30 min and 1 hour buttons. "Is Wolves at the Door worth it?" and "What should I abandon?" rate each quest in your log by XP for the time and mark it grey (little XP, finish only if it is on the way), far (its work is in another zone), group (elite or a dungeon: bring a group or skip it) or a chain starter (worth keeping); a quest that rewards a gear upgrade counts for more, and when the log is full it names the quests to drop first. Where the game data has no quest XP, the XP is estimated from the quest's level and says so.
## 0.7.45

- Ask what your next level brings: spells to train, what they cost, and the class quests coming up; the NEXT bar tells you when it's time to visit your trainer. "What do I get at level 12?" lists the new spells and ranks for your class (the ones you already know are left out), a plain line on what each does, which to train first for your spec and role, the training cost where the game data has one, and a total to bring ("bring about 1g 20s"); if you are short it says so and points you to the Bags review to sell something. Class quests your class can take now or within five levels show with who gives them and where, and the ones open now join What next?. Costs the game data does not have are shown as unknown, never guessed.

## 0.7.44

- Ask where an item is across all your characters, and press Bags for what to sell, keep, toss or mail to an alt. "Where's my Linen Cloth?" names each character holding it, with how many and whether it is in the bags or the bank, and says when a character's bank has not been seen yet. The new Bags button gives a short list: Sell (with the vendor value), Mail to your alts, Keep and Toss, each with its reason. Prices the game data does not have are shown as unknown, never guessed, and nothing is mailed or sold for you.

## 0.7.43

- Ask how to beat a dungeon, play your class or work a profession and get real tactics, built around the bosses, quests and drops in your game, even if you're not there yet; a Check Icy Veins button refines it from the WoW Forever guide. A dungeon you are too low for gets one line ("You're 10; it opens around 13.") and then the full plan, with its level range, entrance, bosses, quests to bring and the drops for your class. Under the answer a small line says what it is built from, and the button appears when your AI client can read web pages. Your game data is also re-checked each time the advisor starts, so a republished level range reaches you without opening the companion, and map rows that are not dungeons (such as Ruins of Lordaeron) are no longer suggested.

## 0.7.42

- Play Style changes save as you make them, with a Saved tick; Not set clears a choice. Set Role and Focus to Not set and the character's play style is cleared, so the next talent or stat question shows the play-style buttons again; set just one to Not set and only that one is asked for. Spec "Not sure yet" clears the spec. A small "Saved ✓" shows after each change, and if a save is refused, the reason appears under the section and the dropdowns go back to what is really saved. Done still just closes the panel. The AI client can now forget a single choice when you ask it to.

## 0.7.41

- Profession leveling plans now follow when each recipe can really be learned, stop at each trainer rank, and show the ore, cloth or leather behind every bar and bolt. No recipe is planned before the skill it is learned at, and a guessed learn skill is shown as "around skill N". A plan stops at 75, 150 and 225 and names the rank and character level you need to train next. By default only recipes from a trainer or vendor are planned; drop, quest and reputation patterns are used only if you already know them, and up to two are offered as "if you have the pattern". Bars, grinding stones, bolts and cured leather are followed back to smelting or crafting, with the skill-ups the crafts give, and ore, herbs, leather and cloth say where to gather or buy them instead of "rare".

## 0.7.40

- Spec buttons appear whenever no spec is chosen; gear advice includes quest rewards and goes by the level you need to wear it. Set Spec to "Not sure yet" in Settings, press Talents, and you get one button per spec instead of a question in text. The chip under an answer follows talents and a spec you just chose ("Following up on: Cruelty"). Gear advice names a quest reward with its quest, even one you have not picked up, ranks and labels by the level needed to wear it, puts anything above your level under "Soon (level N)" and leaves out items your spec can't use, such as a shield for a Fury warrior. A heads-up line closes only a What next? answer, and talent answers talk about your next pick and the one or two after it, not point totals.

## 0.7.39

- Every profession gets a named trainer near you, even when no one has reported one yet, from your Questie install. Ask "who trains that?" about a Blacksmithing recipe, or any other profession's, and you get a trainer of your faction with their rank (Journeyman, Expert, Artisan), the zone and the coordinates; one whose rank reaches your skill and the recipe comes first. Vendors that only sell supplies are never taken for trainers.

## 0.7.38

- With Questie installed, the companion knows where to mine, pick herbs and find fishing schools. Ask "where can I mine copper?" and you get the zones with the most copper veins, your own zone first, with a coordinate or two; ask "where should I fish at my level?" and you get the zones whose schools suit your Fishing skill. Profession plans use the same zones in their "gather here" lines for the ore, herbs and fish you still need. Places read from your Questie database are marked as coming from it.

## 0.7.37

- Crafting answers name the nearest trainer or vendor for your faction, with the place to find them. Ask "who trains that?" and you get the closest trainer for your faction in your zone first, then your continent, with the zone and coordinates; a place your Questie database knows is marked as coming from it. Recipes sold by a vendor or dropped name that source the same way. Recipes the trainer simply teaches no longer claim "needs skill 1": you're told the trainer will show whether you can learn it yet.

## 0.7.36

- For developers: `wowc-advisor profession-plan --profession NAME` prints a whole skill-up path (default 1 to the level's cap) for a fresh character with empty bags, with the recipe and crafts per band, material totals and vendor cost, recipe items to find, trainer costs per tier and an efficiency score; `--json` for tools. It needs only a dataset directory or URL, no game install.

## 0.7.35

- Follow-ups remember what the answer was about; choosing a spec is one tap and shows in Settings; answers no longer flash working notes or talk about their sources. The "Following up on" chip now names the quest, item or person the answer led with, not a side note. Ask about talents with no spec saved and you get one button per spec, with no AI call; a spec you pick, or one your AI client saves while chatting, appears in Settings → Play Style straight away. While an answer is on its way you see a plain line like "Checking your gear…" instead of the AI's working notes. Answers lead with the point and no longer mention data or sources, and gear you can't use until a higher level is listed after the main list under "Soon".

## 0.7.34

- Ask how to level any profession: a step-by-step path from your skill, with what to gather, fish or buy first. Each step says what to make and how many, which materials you already hold, where to get the rest, how to learn the recipe and which trainer to visit; asking "which professions should I pick?" suggests pairings for your class and play style.

## 0.7.33

- With Questie installed, dungeon advice knows each dungeon's entrance, what lives inside, what drops for you and which quests to bring. It reads your own Questie files on your PC and says so; without Questie nothing changes.

## 0.7.32

- Dungeon advice is clearer: when you're ready, where they are, which quests to grab first, and what drops for you. Too low for any dungeon? It names the first one, about which levels it opens at, and where its entrance is. In range, it lists up to three dungeons with their entrance zones, the quests to pick up first (and who gives them), and the boss drops that are upgrades for your class and spec. Dungeons from the other faction are left out.

## 0.7.31

- The quick buttons ask broader questions: Gear now reviews all the upgrades within reach (a short ranked list of at most five, each with where to get it), Talents asks which point to take next and why, and What next? asks what to do next and why. Specific questions stay on the cards.

## 0.7.30

- Follow-up questions stay cheap: the companion remembers what you're talking about (the quest, NPC or item, and your last question) instead of replaying whole earlier answers, and shows it as "Following up on: …" above the ask box. Click the × or Clear to start fresh; it also lapses after 30 minutes or when you switch character. Finished answers now scroll fully into view, including the usage line; if you had scrolled up to read, a "↓ New answer" button appears instead of moving you.

## 0.7.29

- Crafting advice now checks your profession skill and, when you're close, tells you what to craft to get there. It says whether you can make an item now, how many points short you are (with up to three recipes to level on, how many crafts each needs and the materials you're missing), or, if you lack the profession or are far short, points to the Auction House (when the item can be traded) or a crafter. It also says where the recipe comes from: a vendor and price, a drop, a quest or a trainer. Quest pick-ups in your plan now name the giver players have seen when the game data lacks one.

## 0.7.28

- Advice now names vendors who sell what you need, and knows more WoW Forever quest givers, from Everloot's player-reported data. Upgrade and crafting answers say "Buy from <vendor> in <zone> for <price>" (and "limited stock" when it is), and a cheap vendor offer is listed beside the Auction House ahead of farming. Quest answers fill in the level, giver, faction and category players have seen, marked "seen by players on Everloot (CC BY-SA)".

## 0.7.27

- Use your own AI key (Claude, OpenAI, OpenRouter) or a free model on your PC (Ollama) — Settings → AI. Choose how the companion answers: an AI app on this PC, an AI account with a key, or a model on this PC. Paste a key once (it is saved privately and never shown again), pick Fast and cheap, Balanced or Best, and press Test to see that it works. Ollama and LM Studio are found automatically. Under Advanced you can pick a backup to use if the first one fails.

## 0.7.26

- You can now ask through an AI provider with your own API key, not only through a command-line AI client. Anthropic (Claude), OpenAI and OpenRouter work with a key you save; Ollama and LM Studio run on your own PC and need no key, and any other OpenAI-compatible server works with its address. The AI uses the same advisor tools and the same answer settings as before, and the usage line shows tokens including cached ones. If a model can't use tools, the app says so instead of guessing.
- Keys are stored in Windows Credential Manager (a private file in your data folder on macOS and Linux), never in a settings file or a log.
- You can list several AI clients in order; if the first can't start, the next one answers. Setups that only use a command-line client work exactly as before.
- New page: [AI providers and API keys](docs/providers.md).

## 0.7.25

- The AI can now follow WoW Forever's own quest lines using your Questie database. Ask "What does The Skybreaker Bulwark lead to?" and it lists the quests that come before and after it, with who gives and takes in each one and what to do, instead of saying the quest has no data. When no follow-up is listed anywhere, it now says so plainly.

## 0.7.24

- Plan steps no longer double up verbs like "Collect Obtain". If the quest's own objective already starts with a verb (Obtain, Listen, Investigate and many more), the step uses it as written.

## 0.7.23

- You can type and edit in the ask box again: typing, Backspace, Delete, the arrow keys, Home, End, Ctrl+A and Ctrl+V all work. Enter sends and Shift+Enter adds a line.
- The Keyboard test now also tells you when a key was cancelled after it arrived ("cancelled later").

## 0.7.22

- Typing and editing keys work in the ask box again. The overlay no longer makes any native focus call when you click the box, so it takes keys exactly like the Keyboard test field.
- The Keyboard test now also shows the app's focus line after a key in the ask box, and logs `ask: focus` and `ask: blur`.

## 0.7.21

- Backspace, Delete, the arrow keys, Home and End now work in the overlay's ask box. The overlay no longer pulls keyboard focus away from the box when you click it, and if a key still gets lost, the box applies it itself.
- In Settings → Shortcuts, Backspace or Delete clears a shortcut box back to its default. Tab moves on, and Escape leaves the box unchanged.
- The Keyboard test now also watches the ask box: its lines start with `test:` or `ask:`, and say "no change" when an editing key did nothing.

## 0.7.20

- The overlay's ask box now takes the arrow keys, Backspace, Delete, Ctrl+V and the menu's Paste. The overlay now takes keyboard focus as soon as you click the box, turning click-through off puts the window back exactly as it was, and a shortcut you set for show/hide or click-through can no longer be an editing key or a bare Ctrl+V or Ctrl+C.
- Settings → Updates has a new Keyboard test field. Click it and press a key: it lists the last 8 key events the overlay gets and a line from the app on focus and window state, so if a key still does nothing you can see where it stops.

## 0.7.19

- A question copied in game now pastes into the overlay's ask box. The game puts plain text on the clipboard that Notepad understands but the overlay's own paste can miss, so the overlay now reads the clipboard directly whenever Ctrl+V or Shift+Insert pastes nothing. It pastes once, at the cursor, replacing any selected text.
- A small paste button sits inside the right end of the ask box (hover for "Paste from clipboard") and inserts the clipboard text at the cursor.

## 0.7.18

- The advisor now notices when the game data is republished for the same game build, for example when new talent builds are added. It checks when it starts and then once a day. If the data changed, it downloads the new copy, checks it and swaps it in. It leaves your current copy alone if you are offline or the download fails.
- When new data installs, the overlay shows a dim line, "Game data updated (talent builds and more)", and your in-game advice is rewritten from it. The "Game data" row in the setup checklist shows the date of the data you have.

## 0.7.17

- Talent advice now comes from the advisor's own curated builds, with no web lookup. Ask which talent to take next and the answer is "Take <talent> (<rank>): <why>", then at most two short bullets: the next picks in your level band, and why they fit your play style. It uses your chosen spec, or the spec that matches your role (damage, tank or healer) when none is set.
- The guide web address is gone from the play style questions, the settings and the help text, and the advisor never fetches a guide for talents. A guide address saved earlier is quietly ignored.
- For a class or spec with no curated build yet, the answer says so in one line and lists the talents you can take right now as options, not a recommendation.

## 0.7.16

- Each upgrade's first suggested question now follows the way we suggest getting it. A craft asks "How do I make Gemmed Copper Gauntlets?"; a quest asks how to get the item from that quest; an Auction House item or shopping list asks how to find it there; a dungeon drop asks how to get it from the boss; a creature drop asks where to farm it. The earlier follow-up questions come after it, three at most.
- The answer to that first question gives the steps rather than repeating the card: for a craft, where the trainer is if you don't know the recipe, the materials with what you have and still need and where to get the rest, and where to craft it. One answer line, then at most three steps.

## 0.7.15

- Suggested questions now follow what you clicked. Each one names the thing itself (the item, the quest, the NPC, the talent or the ability) and asks the natural next thing: whether a different suffix would do as well, whether a craft is worth making now or the materials should be saved, what a quest leads to, or why a talent suits your play style. They no longer ask what the card already shows, so "What should I search for on the Auction House?" is gone.
- A question pasted into the overlay on its own still makes sense, because it carries its subject in its own words.
- Answers to those questions skip what the card already said and cover only the new part.

## 0.7.14

- Cleaner upgrade cards. Each fact now shows once: the item's name, then its slot, when to wear it, how big the gain is, and the item it replaces (just its name). The same words no longer repeat in the title, the badges and the details, and a shopping entry no longer starts with "Cloak: Cloak:".
- Weapons and off-hands you can really use. You are only offered an off-hand weapon once you have learned Dual Wield (a level 10 warrior is not), a shield is only replaced by a better shield, and a two-hander is only suggested over a one-hand weapon and shield for a damage play style where it beats both together. The slot label always matches the item: One-hand, Main hand, Two-hand, Off hand, Shield or Held in off hand.
- Plainer crafting lines. "Learn it from a Blacksmithing trainer, then make it; have 2/4 Copper Bar", or "You can make this (Blacksmithing)" when you already know the recipe. The "recipe needs skill 1, you have 35" wording is gone and the line is no longer cut off.

## 0.7.13

- A suggestion now always gets a useful answer. Click a suggested question about a class quest and the companion starts from what your Next list already knows (who gives it, where, its level, whether it is a class quest and why it is listed) instead of searching by name and saying it found no match. When little is known it says so plainly and never makes up a reward.
- Spec is now a dropdown of your class's specs, such as Arms, Fury and Protection, plus "Not sure yet". A spec you typed before is kept when it matches one of them. Stat preference starts on Balanced.
- Updates now shows what's new: the last five versions in plain words, newest first, each one collapsible, with a link to the full list on GitHub. It works without a network connection.
- Questions are asked in the overlay only. The companion no longer watches for questions asked in game, the "You asked in game" card is gone, and Answers.lua is no longer written. In game, the question buttons copy the question so you can paste it into the overlay; anything already on disk is left alone.
- Tidier in-game advice. An Auction House upgrade now reads as one short line, such as "Cheap on the Auction House: search 'of Strength', level 7–10", with the full search steps one click away in its details. Nothing in the advice is cut off mid-sentence any more, and the old long-question field is gone.

## 0.7.12

- New stat check. Once you have chosen a play style, the companion reads your stats in plain words: what to raise and why it helps how you play ("Fury wants more Strength: more attack power, so every hit lands harder"), what is wasted ("2 items give Spirit, which a warrior barely uses: swap them first"), and what is already fine. At low levels it reminds you that quest gear matters more than fine-tuning. Ask about your stats, or "what should I look for?", and the new stat_check tool answers; with no play style it offers the choices first.
- Play style gains an optional Stat preference (Balanced, More damage, More survivability) in Settings.
- Upgrades and the Auction House list now follow the same stat priorities, so the advice agrees everywhere: a Fury warrior sees "of the Tiger" ahead of "of the Bear", a Protection warrior the reverse, and an upgrade can say "Adds the Strength you're short on". The in-game digest gains a short stats entry.
- The priorities are ballpark guidance, not a rule: players differ.

## 0.7.11

- Cheap world-drop gear is now an Auction House shopping list. When the best way to upgrade a slot is the Auction House, or no quest or craft helps, the upgrade reads like "Chest: any green mail chest, level 8-10, 'of the Bear' - cheap on the Auction House", with a few example base items and the stat suffixes that fit your class and play style ("of the Bear (Strength + Stamina)"). Ask "What should I search for on the Auction House?" and the companion gives the in-game search in plain steps: what to type, the level range, the armor type or slot filter.
- Any random world drop you can trade, and any Bind on Equip item, now counts as an Auction House way: "Common world drop. Usually cheap on the Auction House." It ranks after a quest in your log and a craft you can make now, and before quests you have not picked up, dungeons, crafts missing materials and named creatures.
- No Auction House prices are shown or used any more; the data behind them was too thin. Stat suffixes are listed only when the game data confirms them.

## 0.7.10

- Upgrades are now only gear you can actually get. Each one comes with its best way, in plain words: finish a quest and choose it, make it with your own profession (with the materials you have and still need), buy it on the Auction House, or kill a dungeon boss or a named creature that drops it often. Random world drops are left out.
- Each upgrade reads like a sentence: the slot ("Cloak", "Chest", "Wrists", "Two-hand weapon"), the item, "Wear now" or "From level 12", "Big upgrade", "Solid upgrade" or "Small upgrade", and what it replaces ("instead of your ..." or "fills an empty slot"). The "ilvl" and doubled slot text are gone, and the list's summary reads "N upgrades you can get".
- A quest that rewards an upgrade says so ("Rewards Traveler's Shawl, a big cloak upgrade"), and a material you need for a craftable upgrade shows "for <item>" in Keep materials.
- Ask "How do I get <item>?" or "Which upgrade first?" and the companion now looks the answer up with the new upgrade_paths tool instead of guessing; an item with no dependable way is called a random drop, not worth chasing, and the best gettable item for that slot is named instead.
- Auction House prices are shown only when the game data holds a real auction price, with the date it was seen; a vendor sell price is never shown as one.

## 0.7.9

- Settings is now a full-height page. Click the gear and every section shows at once with a single scroll bar for the whole page (and only when it is taller than the window), instead of a small box scrolling inside the window. Open a section such as Play style and the page grows; the version line sits at the bottom.
- The gear lights up in gold while settings are open, its tooltip reads "Close settings", and it shows a clear keyboard focus ring. Click the gear again, press Esc, or use the new Done button to close; your chat is exactly where you left it.

## 0.7.8

- The overlay picks up where you left off. It opens on your last chat for the character (the last 50 turns, kept on your PC only), with a dim line marking the gap, such as "Yesterday, 11:58 PM", and sends nothing by itself. Clear empties that character's chat.
- An in-game question that is more than 12 hours old is no longer answered on launch. It shows as one small card, "You asked in game last night: ...", with "Answer now" and "Dismiss". Newer in-game questions are answered as before.
- Calmer by default: the settings stay behind the gear button (and the version line lives there), the Next list shows one entry until opened, and at most one row of up to three suggestions appears when something is worth doing, such as choosing a play style, turning in a ready quest or updating an old plan. Hover a suggestion to see why; its x hides it for today.
- A slim quick bar above the ask box: What next?, Talents, Gear and Refresh. Refresh rebuilds your plan from your latest save, asks no AI, and answers in one sentence. Settings, Shortcuts can hide the bar.
- Each Next entry shows a short reason under its title. The plan list reads as plain steps with the coordinates dim at the end, and says "23 stops". The red "17h" pill is now a small dot that turns amber after 12 hours and red after 3 days; hover it for the last save time.
- Behind this: every entry carries a short "why", plan steps are plain sentences, the advisor ranks at most three suggested actions, a plan refresh endpoint rebuilds the plan from the newest save, and a ledger remembers answered in-game questions so none is answered twice.

## 0.7.7

- Ask without pasting. The overlay's Next section now lists your character's current entries (quests, talents, training, upgrades, notes, dungeons) one line each, in the same order as the in-game panel. Click an entry to see its questions as buttons, such as "Where should my talent point go?"; click one and just that question appears in the chat with a short answer. Nothing needs copying from the game.
- The ask box grows as you type or paste, up to six lines, then scrolls, and shrinks back after you send. Enter sends; Shift+Enter starts a new line.
- A talent question now asks how you like to play first: role and activity buttons (and an optional spec) appear right in the chat. Save stores them, the same as the Play style settings, and your question is answered automatically.
- Questions asked in the game show as your short question with a small "from game" mark. The overlay no longer tells you to `/reload`.
- Behind this: every in-game entry carries 1 to 3 natural questions and a hidden reference (digest schema 1.5), so a typed question that matches one is answered with that entry's facts; answers are shorter, and the advisor says honestly when a quest giver cannot be found.

## 0.7.6

- The prompts and notes on the in-game cards now read as plain sentences: correct plurals ("1 unspent talent point"), your saved play style and talent plan named in the question, a separate question for picking up, working on and turning in a quest, upgrade sources in words (a drop from a creature, a quest reward, crafted by a profession) and never an id. Card notes are short player-facing lines (who and where, what is left, what it unlocks, how the level fits) with no internal labels or cut-off text.

## 0.7.5

- The route plan now knows what turning a quest in unlocks. Follow-up quests (read from your own Questie, the dataset's quest lines, and unlocks you have seen in game) are routed after the turn-in that makes them available, marked locked, at most two links ahead and within a 25-step total. A turn-in's entry says "Unlocks: <quest> (from <NPC>, here)"; the overlay's Plan list shows locked steps dimmed with "after step N". `Plan.lua` schema 1.1 adds `locked`, `unlockedBy`, `depth`, `chain` and `unlocks`; older addons ignore them.
- The advisor reads the addon's bounded log of quests accepted, turned in and abandoned (`WoWCompanionDB.observed`), so a quest you pick up outside the plan is routed on the next refresh without a `/reload`. Unlocks it sees are kept in a small file on your PC only, and never sent anywhere.

## 0.7.4

- The in-game digest gains class-training entries: when your level unlocks trainer-taught abilities or ranks, `next_quests` gets a `training` entry listing them (new, or an upgrade of a rank), with the nearest class trainer only when your capture names one. Every next-quest, upgrade, dungeon, talent and training entry now carries 1 to 4 `details` lines and a ready, context-rich `prompt` (at most 500 characters) built from your character, play style and talent plan. Digest schema 1.4.
- A question you queue in game now appears in the overlay's Ask feed as soon as it is saved, marked as from the game, and its answer streams in there. An optional "Question from game" toast is off by default.

## 0.7.3

- The overlay's Next list now lays out each quest from the digest's structured fields, like the in-game panel: `[level] Title` coloured by difficulty with (Class) and (Elite) tags, objective rows with counts, "Ready to turn in" / "Turn in to NPC" or "Pick up from NPC", and "N unspent talent points". Nothing is cut off with "..."; long lines wrap. An older advisor's plain text still shows.

## 0.7.2

- The in-game digest lines now carry structured, untruncated fields (kind, full quest title, level, class and elite flags, NPC, zone, every objective with its count, unspent talent points, and an upgrade's slot, item level and level needed), so the addon can lay Next out like the quest tracker. The existing `text` is unchanged for older addons. Digest schema 1.3.

## 0.7.1

- Fixed a false "Advice may be out of date" warning in the addon after a /reload: `Digest.lua` and `Plan.lua` are now rewritten with a fresh time whenever ForeverScribe has saved a newer capture, even when the advice is unchanged.

## 0.7.0

- Class quests and unspent talent points now lead the advice: "Next", the digest and answers put class quests to pick up (read from your own Questie) and "You have N unspent talent points" (including profession talent points) ahead of routine quests. The route plan always includes class quests.
- New talent advisor: ask "What talents should I get?" and it asks about your play style, then builds a talent plan for your spec. Talent plans read the guide you choose (Icy Veins by default) at the time you ask, and nothing from it is stored in WoW Companion.
- The advisor remembers each character's talent choices and play style.
- The in-game `Plan.lua` and `Digest.lua` are now written as soon as the overlay starts, and missing data files are stubbed, so the addon no longer shows an "error loading Plan.lua" warning at login.
- Fixed quest route plans: a quest is never routed to its turn-in before its objectives are done, and item and kill-credit objectives are now resolved so they appear in the route.

## 0.6.0

- New quest route plan: pick-ups, objectives and turn-ins in an efficient order with map coordinates, computed by a distance optimiser from your own Questie. It shows as a numbered Plan under Next in the overlay, is available to the AI as `quest_plan`, and is written to `Plan.lua` beside the in-game digest. The map pins for the plan need WoW Companion addon 0.3.0; update the addon from the setup checklist.

## 0.5.1

- Fixed the upgrade check failing with a tool error in a question's answer.
- Quest progress now prints once per objective, and a Next line shows one objective plus "+N more".
- The setup checklist now reads Questie's version from its per-game TOC file ("Found Questie v12.11.1 (QuestieDB v1.1.3)").
- Quests not in your log are marked "Pick up: ..." in answers and the Next list; a failed tool is now named in the answer.

## 0.5.0

- Answers now use your saved quest progress, such as "3/8" on an objective, so the advisor knows what you still have left to do.
- The advisor can point you to nearby quest givers you have already met, with their positions.
- Optional: if you have Questie and QuestieDB installed, the advisor reads them on your own PC to suggest quests you have not picked up (with the giver's position) and to say where a logged quest's objective or turn-in is. Nothing from Questie is copied or shared. The setup checklist has a Questie row.

## 0.4.0

- Antigravity (`agy`) is now supported as an AI client. Gemini CLI still works but is now legacy.
- The Getting Started guide now has setup steps for each AI client.
- The setup checklist has a "Game data" row, and clearer messages appear when there is no game data yet.
- Settings are easier to use: links are readable, checkboxes line up, AI clients show friendly names, related settings are grouped, and the settings page scrolls.
- Each question now sends far fewer tokens: Claude runs with only the advisor's tools (no built-in tools, user settings or skills), and the character's facts are put in the prompt so most questions need no tool call.
- The usage line shows fresh input, output and cached tokens separately, with a tooltip on cached tokens.
- The advisor now suggests quests you have not picked up yet.

## 0.3.0

- The overlay now writes the in-game digest for you, so there is no separate step to run.
- Overlay-first answering: questions are answered in the overlay first.
- A setup checklist shows what is left to connect, and a Getting Started guide walks you through it.
- Fixed the launch of Codex as your AI client.
- The overlay shows its version, checks for updates on start, and upgrades in place.
  This one install may ask you to uninstall 0.2.0 first; later upgrades will not.
