#!/bin/sh
# Usage: core_up_to_date.sh <board_gen> <checked-in core.BUILD> <core>/platform.txt <board_gen args>...
# Re-runs the generator on the core archive with the recorded arguments and compares with core.BUILD.
set -eu
board_gen=$1 checked_in=$2 core_dir=$(dirname "$3"); shift 3
out=${TEST_TMPDIR:-/tmp}/core.BUILD
"$board_gen" --core "$core_dir" --out "$out" "$@"
diff -u "$checked_in" "$out" || { echo "core.BUILD is stale: re-run board_gen with: $*"; exit 1; }
echo "ok: core.BUILD matches board_gen $*"
