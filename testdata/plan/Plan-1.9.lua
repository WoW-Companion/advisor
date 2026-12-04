-- Data only: written by wowc-advisor; overwritten on every update. See docs/plan-format.md in the advisor repo.
WoWCompanionPlan = {
  schema = "1.9",
  generated = 1795363809,
  characters = {
    ["Hero"] = {
      start = { map = 1458, x = 50.0, y = 50.0, at = 0 },
      basis = { captured = 0, inLog = { 100, 101, 102, 601, 999 } },
      zone = "Undercity",
      distance = 0.0,
      steps = {
        { n = 1, kind = "pickup", questID = 11, quest = "Quest 11", label = "Pick up Quest 11 from Elder Test", map = 1458, x = 30.0, y = 30.0, done = false, after = {  }, place = "Ruins", area = "A" },
        { n = 2, kind = "objective", questID = 11, quest = "Quest 11", label = "Kill 4 Boar", map = 1458, x = 33.0, y = 32.0, done = false, after = { 1 }, place = "Ruins", area = "A", shared = { { questID = 11, quest = "Quest 11", text = "Kill Boar", need = 4, have = 0 }, { questID = 12, quest = "Quest 12", text = "Kill Boar", need = 6, have = 1, parked = true, why = "level 12 · doable around 9" } } },
        { n = 3, kind = "turnin", questID = 11, quest = "Quest 11", label = "Turn in Quest 11 to Elder Test", map = 1458, x = 30.0, y = 30.0, done = false, after = { 2 }, place = "Ruins", area = "A" },
        { n = 4, kind = "errand", questID = 0, quest = "", label = "Open your bank once", map = 1458, x = -1.0, y = -1.0, done = false, after = {  }, place = "Undercity", errand = "bank", area = "B" },
        { n = 5, kind = "errand", questID = 0, quest = "", label = "Train now with Rogue Master", map = 1458, x = 82.0, y = 14.0, done = false, after = {  }, place = "Undercity", errand = "train", area = "B" },
      },
      areas = {
        { id = "A", name = "Ruins", map = 1458, x = 31.0, y = 30.7, radius = 2.4, eta = 4, travel = "Walk about 1360 yards", steps = { 1, 2, 3 },
          tasks = {
            { kind = "pickup", label = "Pick up Quest 11 (Elder Test)", questIDs = { 11 }, n = 1 },
            { kind = "hunt", label = "Hunt: Kill 4 Boar", questIDs = { 11 }, n = 1, x = 33.0, y = 32.0, radius = 1.0 },
            { kind = "turnin", label = "Turn in Quest 11 (Elder Test)", questIDs = { 11 }, n = 1 },
          } },
        { id = "B", name = "Undercity east", map = 1458, x = 82.0, y = 14.0, radius = 1.0, eta = 7, travel = "Walk about 2720 yards", steps = { 4, 5 },
          tasks = {
            { kind = "errand", label = "Open your bank once", questIDs = {  }, n = 1 },
            { kind = "errand", label = "Train now with Rogue Master", questIDs = {  }, n = 1 },
            { kind = "errand", label = "Buy 4 Empty Vial from Sly Garrett", questIDs = {  }, n = 1 },
          } },
      },
      exit = { label = "Walk or ride to Silverpine Forest: turn in Quest 102", map = 7102, x = -1.0, y = -1.0, via = "walk" },
      trips = {
        { order = 1, map = 7102, zone = "Silverpine Forest", ready = 1, todo = 0, pickups = 0, questIDs = { 102 }, reason = "1 ready to turn in", travel = "Walk or ride to Silverpine Forest: turn in Quest 102", eta = 10 },
        { order = 2, map = 7100, zone = "Stranglethorn Vale", ready = 1, todo = 0, pickups = 0, questIDs = { 100 }, reason = "1 ready to turn in", travel = "Walk or ride to Undercity, then zeppelin from Undercity to Grom'gol, then ride to Stranglethorn Vale: turn in Quest 100", eta = 20 },
        { order = 3, map = 7101, zone = "The Barrens", ready = 1, todo = 0, pickups = 0, questIDs = { 101 }, reason = "1 ready to turn in", travel = "Boat from Booty Bay to Ratchet, then ride to The Barrens", eta = 8 },
      },
      parked = {
        { questID = 601, quest = "Guano Quest", why = "needs a group: Razorfen Kraul (The Barrens)", kind = "dungeon", level = 30, diff = "yellow" },
      },
      later = {
        { n = 1, kind = "objective", questID = 601, quest = "Guano Quest", label = "Kill Kraul Boar (0/1)", map = 7099, x = 30.0, y = 30.0, done = false, after = {  }, place = "Razorfen Kraul", level = 30, diff = "yellow" },
        { n = 2, kind = "turnin", questID = 100, quest = "Quest 100", label = "Turn in Quest 100 to Clerk Stranglethorn Vale", map = 7100, x = 50.0, y = 50.0, done = false, after = {  }, place = "Stranglethorn Vale", level = 30, diff = "yellow" },
        { n = 3, kind = "turnin", questID = 101, quest = "Quest 101", label = "Turn in Quest 101 to Clerk The Barrens", map = 7101, x = 50.0, y = 50.0, done = false, after = {  }, place = "The Barrens", level = 30, diff = "yellow" },
        { n = 4, kind = "turnin", questID = 102, quest = "Quest 102", label = "Turn in Quest 102 to Clerk Silverpine Forest", map = 7102, x = 50.0, y = 50.0, done = false, after = {  }, place = "Silverpine Forest", level = 30, diff = "yellow" },
      },
      find = {
        { n = 1, questID = 999, quest = "Lost Quest", hint = "Find who takes Lost Quest", done = false },
      },
      errands = {
        { n = 0, kind = "restock", label = "buy 4 Empty Vial from Sly Garrett", map = 1458, x = 83.0, y = 14.0, why = "short of reagents for a batch of 5", attach = 5, npc = "Sly Garrett" },
        { n = 4, kind = "bank", label = "Open your bank once", map = 1458, x = -1.0, y = -1.0, why = "open your bank once so the advisor can see it" },
        { n = 5, kind = "train", label = "Train now with Rogue Master", map = 1458, x = 82.0, y = 14.0, why = "2 new spells or ranks to train at this level" },
      },
      flights = {
      },
      guidance = {
        [100] = {
          questID = 100, quest = "Quest 100", class = false, steps = {  },
          objectives = {},
          turnin = { text = "Turn in Quest 100 to Clerk Stranglethorn Vale", map = 7100, x = 50.0, y = 50.0, zone = "Stranglethorn Vale", place = "Stranglethorn Vale" },
          after = "After this: nothing else is planned here.",
        },
        [101] = {
          questID = 101, quest = "Quest 101", class = false, steps = {  },
          objectives = {},
          turnin = { text = "Turn in Quest 101 to Clerk The Barrens", map = 7101, x = 50.0, y = 50.0, zone = "The Barrens", place = "The Barrens" },
          after = "After this: nothing else is planned here.",
        },
        [102] = {
          questID = 102, quest = "Quest 102", class = false, steps = {  },
          objectives = {},
          turnin = { text = "Turn in Quest 102 to Clerk Silverpine Forest", map = 7102, x = 50.0, y = 50.0, zone = "Silverpine Forest", place = "Silverpine Forest" },
          after = "After this: nothing else is planned here.",
        },
        [601] = {
          questID = 601, quest = "Guano Quest", class = false, steps = {  },
          objectives = {
            { text = "Kill Kraul Boar (0/1)", map = 7099, x = 30.0, y = 30.0, zone = "Razorfen Kraul", place = "Razorfen Kraul" },
          },
          after = "After this: nothing else is planned here.",
        },
      },
      here = {
      },
      finishers = {
        { questID = 100, quest = "Quest 100", npc = "Clerk Stranglethorn Vale", map = 7100, x = 50.0, y = 50.0, place = "Stranglethorn Vale" },
        { questID = 102, quest = "Quest 102", npc = "Clerk Silverpine Forest", map = 7102, x = 50.0, y = 50.0, place = "Silverpine Forest" },
      },
      zones = {
        [7100] = { zone = "Stranglethorn Vale", travel = "Zeppelin to Grom'gol", arrival = { kind = "walk" }, order = { 2 } },
        [7101] = { zone = "The Barrens", travel = "Zeppelin to Orgrimmar, then walk or ride to The Barrens", arrival = { kind = "walk" }, order = { 3 } },
        [7102] = { zone = "Silverpine Forest", travel = "Walk or ride to Silverpine Forest", arrival = { kind = "walk" }, order = { 4 } },
      },
    },
  },
}
