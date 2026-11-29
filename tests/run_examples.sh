#!/bin/sh
# Runs every example workspace (or the ones named) in each mode listed in its run_examples.modes
# (one line of bazel arguments per mode; the default modes are below).
#
# Usage: tests/run_examples.sh [<example>...]
# Env:   BAZEL (default: bazel), BAZEL_STARTUP_OPTS (e.g. --nohome_rc), placed before the command.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
bazel=${BAZEL:-bazel}
startup=${BAZEL_STARTUP_OPTS:-}
default_modes='test //...
test -c opt //...
build --force_pic //...'

if [ $# -eq 0 ]; then
  set -- $(cd "$root/examples" && for d in */; do [ -f "$d/MODULE.bazel" ] && echo "${d%/}"; done)
fi

failed=""
for example in "$@"; do
  dir="$root/examples/$example"
  [ -f "$dir/MODULE.bazel" ] || { echo "no such example: $example" >&2; exit 2; }
  modes=$default_modes
  [ -f "$dir/run_examples.modes" ] && modes=$(grep -v -e '^#' -e '^[[:space:]]*$' "$dir/run_examples.modes")
  echo "$modes" | while IFS= read -r mode; do
    echo "=== $example: bazel $mode"
    # shellcheck disable=SC2086 # startup options and the mode are word lists on purpose
    (cd "$dir" && $bazel $startup $mode) || { echo "=== FAILED $example: bazel $mode"; exit 1; }
  done || failed="$failed $example"
  (cd "$dir" && $bazel $startup shutdown) >/dev/null 2>&1 || true
done

if [ -n "$failed" ]; then
  echo "examples failed:$failed"
  exit 1
fi
echo "all examples passed: $*"
