#!/bin/sh
# Usage: board_gen_up_to_date.sh <board_gen> <boards.txt> <expected.BUILD> <board_gen args>...
# Re-runs board_gen over the core directory (the one holding <boards.txt>) with the
# recorded arguments and diffs the fresh output against the checked-in BUILD file:
# the checked-in output of board_gen is up to date.
set -eu
gen=$1; boards=$2; expected=$3; shift 3
core_dir=$(dirname "$boards")
out=${TEST_TMPDIR:-$(mktemp -d)}/esp32_core.generated.BUILD
"$gen" --core "$core_dir" "$@" --out "$out" > /dev/null
diff -u "$expected" "$out"
echo "ok: $expected is up to date"
