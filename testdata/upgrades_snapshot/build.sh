#!/bin/sh
# Rebuilds testdata/upgrades_snapshot from a built dataset directory: every armor row of the items table in the head, shoulder, chest,
# waist, legs, feet, wrist, hands and back slots (class_id 4, quality 1 to 4, item level 1 to 66), the rows the offline gear-upgrade benchmark
# (make offline-benchmark, internal/gear/offline_upgrades_benchmark_test.go) plays characters against. Whole rows of the
# dataset; read-only on it. Needs duckdb. Usage: testdata/upgrades_snapshot/build.sh <dataset dir> [output dir]
set -eu
src="${1:?usage: build.sh <dataset dir> [output dir]}"
out="${2:-$(dirname "$0")}"
mkdir -p "$out"
rm -f "$out"/*.parquet
duckdb -no-agent -c "
copy (select * from '$src/items.parquet' where slot in (1, 3, 5, 6, 7, 8, 9, 10, 16, 20) and class_id = 4 and quality between 1 and 4 and item_level between 1 and 66 order by id)
  to '$out/items.parquet' (format parquet, compression zstd);
"
