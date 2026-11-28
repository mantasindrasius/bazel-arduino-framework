#!/bin/sh
# Usage: prelink_ld.sh <local.eagle.app.v6.common.ld> <local.eagle.flash.ld>
# Both are preprocessed linker scripts: no C preprocessor directive is left, and they hold the
# sections / memory regions the ESP8266 link needs.
set -eu
common=$1 flash=$2
for f in "$common" "$flash"; do
  [ -s "$f" ] || { echo "empty or missing: $f"; exit 1; }
  if grep -q -E '^[[:space:]]*#(if|ifdef|ifndef|include|define)' "$f"; then echo "unpreprocessed directive left in $f"; exit 1; fi
done
grep -q -F '.irom0.text' "$common" || { echo "no .irom0.text section in $common"; exit 1; }
grep -q -F 'MEMORY' "$flash" || { echo "no MEMORY block in $flash"; exit 1; }
grep -q -F 'local.eagle.app.v6.common.ld' "$flash" || { echo "$flash does not include the common script"; exit 1; }
echo "ok: prelinked linker scripts"
