# Guide audit

`make guide-audit` runs the 38 questions of `internal/ask/testdata/guide_audit.yaml` (10 categories) through the
real ask pipeline with guide lookups on, using the saved API client (or `ANTHROPIC_API_KEY`) and the live guide
sites. Per question it records the pages read, how many of the key-fact phrases the answer contains, whether
a Sources line is present, the Tactics label and the seconds taken. It stores phrases and verdicts only, never
page text, so it can be re-run after every guide change. `GUIDE_AUDIT_ARGS=-offline` skips the API call and
records only whether the pipeline offers guide lookups for each question.

## Web search set (38 questions, 10 categories)

The `web-search` category adds five trivial-Google-search questions (a new zone, a new dungeon, how to reach a zone,
a faction choice, an item's source). The run now also fills a Searches column. Offline, 38 of 38 questions are
offered a lookup or a search. The live run needs an API key and the network; it was not possible where this was
built (no key), so the Pages, Searches, Facts, Sources and Tactics columns for it are still empty.

## Live run: not done in this change

No API key was available to the run that built this (no saved key, no `ANTHROPIC_API_KEY`), and Wowhead item
and quest pages and the other guide site's pages answered 403 to command-line requests from that machine. So the
pages, facts, Sources and Tactics columns are not filled. Run `make guide-audit` on a machine with a key
and paste the result below.

## Static result (offline): is a guide lookup offered?

This is the part the first fix changes. Before it, a question reached the guide tool only when it matched the
quest-line, faction or reputation patterns; the other categories were answered without any lookup.

### Before

| Category | Questions | Guide lookup offered | Passed |
|---|---|---|---|
| faction | 4 | 1 | 0 |
| quest-reward | 4 | 4 | 0 |
| rep-vendor | 4 | 1 | 0 |
| item-source | 4 | 0 | 0 |
| farm | 4 | 0 | 0 |
| dungeon-loot | 4 | 0 | 0 |
| recipe | 3 | 0 | 0 |
| class-quest | 3 | 0 | 0 |

### After

| Category | Questions | Guide lookup offered | Passed |
|---|---|---|---|
| faction | 4 | 4 | 0 |
| quest-reward | 4 | 4 | 0 |
| rep-vendor | 4 | 4 | 0 |
| item-source | 4 | 4 | 0 |
| farm | 4 | 4 | 0 |
| dungeon-loot | 4 | 4 | 0 |
| recipe | 3 | 3 | 0 |
| class-quest | 3 | 3 | 0 |
| zone-place | 3 | 3 | 0 |

The Passed column is 0 offline because no answer is produced. Per-question rows are in the `-offline` output. Before: 6 of 30 questions were offered guides; after: 30 of 30 (the zone-place questions, added later, are offered when a named place is not in the data).

## General causes fixed

- The gate was keyword-narrow (`GuideGap`): "clan" was not a faction, a vendor "at Honored" was not a
  reputation question, and item sources, farming, dungeon loot, recipe sources and class quest steps never
  matched. `GuideLookup` adds these kinds. The facts still come first and the dataset-gap note is unchanged.
- The prompt rule named only three gap kinds, so a model offered the tool for other kinds had no instruction
  to use it. It now names all of them.

## Remaining

- The live columns, until `make guide-audit` is run with a key.
- Whether Wowhead item, quest and NPC pages can be fetched by the app from every network (403 seen here).

## Zone or place info

A question that names a zone, subzone, dungeon or NPC that neither the dataset nor the player's QuestieDB holds
is offered the guide lookup whatever its kind ("What zone is Riverglades?"). The answer says the data does not
have it, then what the guides say, with Sources. The `zone-place` category holds 3 such questions.

## World benchmark

`make world-benchmark` asks the world questions of `internal/worldbench/cases.go` live (web search on, the saved or
`ANTHROPIC_API_KEY` client), checks that each answer's text holds every key fact (case-insensitive; a fact may list
aliases), and prints the answer-level pass rate with the latency, searches and tokens of every answer. The log goes
to `WORLD_BENCH_OUT` (default `$TMPDIR/world-benchmark.md`). `WORLD_BENCH_ARGS="-record <file>"` saves the live answers as a
recorded-answers file, and `"-fixture <file>"` checks a recorded file with no network or key. A case whose facts could not
be sourced is marked `Unverified` and left out of the pass rate. `go test ./internal/worldbench` (so `make verify`) checks
the recorded answers in `internal/worldbench/testdata/recorded_answers.json`; those are written from the cited sources
(mode `fixture`) until a live run replaces them.
