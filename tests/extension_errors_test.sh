#!/bin/sh
# Each directory under tests/fixtures/ is a workspace whose use of the framework or the `cc`
# extension is wrong. Evaluating its hub repo must fail, and the output must contain the text
# in expected_error.txt.
#
# Usage: tests/extension_errors_test.sh [<fixture>...]
# Env:   BAZEL (default: bazel), BAZEL_STARTUP_OPTS (e.g. --nohome_rc).
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
bazel=${BAZEL:-bazel}
startup=${BAZEL_STARTUP_OPTS:-}
[ $# -gt 0 ] || set -- $(cd "$root/tests/fixtures" && for d in */; do echo "${d%/}"; done)

failed=""
for fixture in "$@"; do
  dir="$root/tests/fixtures/$fixture"
  expected=$(cat "$dir/expected_error.txt")
  # A fixture whose failure happens later than the hub repo's evaluation (a rule macro's
  # loading-time fail, say) names the query that reaches it in query.txt; the default asks
  # the hub itself.
  if [ -f "$dir/query.txt" ]; then
    query=$(cat "$dir/query.txt")
  else
    query="@cc_toolchains//:all"
  fi
  # shellcheck disable=SC2086
  if output=$(cd "$dir" && $bazel $startup query "$query" 2>&1); then
    echo "FAIL $fixture: expected an error, but the query succeeded"; failed="$failed $fixture"
  elif printf '%s' "$output" | grep -q -F -- "$expected"; then
    echo "ok   $fixture: fails with '$expected'"
  else
    echo "FAIL $fixture: error does not contain '$expected':"; printf '%s\n' "$output" | grep -E 'ERROR|Error' | head -5
    failed="$failed $fixture"
  fi
  (cd "$dir" && $bazel $startup shutdown) >/dev/null 2>&1 || true
done

[ -z "$failed" ] || { echo "fixtures failed:$failed"; exit 1; }
echo "all fixtures fail as expected"
