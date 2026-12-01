#!/bin/sh
# Rebuilds testdata/recipelearn_snapshot from a built dataset directory: the rows the offline recipe output, skill, rank and
# learn-from benchmark (make offline-benchmark, internal/learn/offline_recipelearnfrom_benchmark_test.go) compares. Whole tables:
# recipes, recipe_items, recipe_reagents, trainers, trainer_spells, profession_tiers and profession_notes. Filtered: the items
# recipes create and recipe items teach (and every reagent), who sells or drops the recipe items, the creatures those rows name,
# and the matching names rows. Whole rows of the dataset; read-only on it. Needs duckdb.
# Usage: testdata/recipelearn_snapshot/build.sh <dataset dir> [output dir]
set -eu
src="${1:?usage: build.sh <dataset dir> [output dir]}"
out="${2:-$(dirname "$0")}"
mkdir -p "$out"
rm -f "$out"/*.parquet
duckdb -no-agent -c "
create temp table want as
  select creates_item_id as id from '$src/recipes.parquet' where creates_item_id is not null
  union select item_id from '$src/recipe_items.parquet'
  union select reagent_item_id from '$src/recipe_reagents.parquet';
create temp table recitems as select item_id as id from '$src/recipe_items.parquet';
create temp table ls as select * from '$src/loot_sources.parquet' where item_id in (select id from recitems);
create temp table vs as select * from '$src/vendor_sources.parquet' where item_id in (select id from recitems);
create temp table wnpc as select source_id as id from ls where source_kind = 'creature' union select npc_id from vs union select npc_id from '$src/trainers.parquet';
copy (select * from '$src/items.parquet' where id in (select id from want)) to '$out/items.parquet' (format parquet, compression zstd);
copy ls to '$out/loot_sources.parquet' (format parquet, compression zstd);
copy vs to '$out/vendor_sources.parquet' (format parquet, compression zstd);
copy (select * from '$src/npcs.parquet' where id in (select id from wnpc)) to '$out/npcs.parquet' (format parquet, compression zstd);
copy (select * from '$src/recipes.parquet') to '$out/recipes.parquet' (format parquet, compression zstd);
copy (select * from '$src/recipe_items.parquet') to '$out/recipe_items.parquet' (format parquet, compression zstd);
copy (select * from '$src/recipe_reagents.parquet') to '$out/recipe_reagents.parquet' (format parquet, compression zstd);
copy (select * from '$src/trainers.parquet') to '$out/trainers.parquet' (format parquet, compression zstd);
copy (select * from '$src/trainer_spells.parquet') to '$out/trainer_spells.parquet' (format parquet, compression zstd);
copy (select * from '$src/profession_tiers.parquet') to '$out/profession_tiers.parquet' (format parquet, compression zstd);
copy (select * from '$src/profession_notes.parquet') to '$out/profession_notes.parquet' (format parquet, compression zstd);
copy (select * from '$src/names.parquet' where (\"table\" = 'items' and id in (select id from want)) or (\"table\" = 'recipes') or (\"table\" = 'npcs' and id in (select id from wnpc)) order by norm) to '$out/names.parquet' (format parquet, compression zstd);
"
