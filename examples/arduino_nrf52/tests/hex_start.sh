#!/bin/sh
# Usage: hex_start.sh <image.hex> <expected-start>
# Checks that the Intel HEX image is well formed (every record starts with ':') and that
# its first data record is at <expected-start> (the application start above the
# SoftDevice), counting extended linear (04) and extended segment (02) address records.
set -eu
hex=$1 want=$(($2))
[ -s "$hex" ] || { echo "FAIL: $hex is missing or empty"; exit 1; }
if grep -qv '^:' "$hex"; then echo "FAIL: $hex has a line that is not an Intel HEX record"; exit 1; fi
first=$(awk '
  function hex(s,   i, v, c) {
    v = 0
    for (i = 1; i <= length(s); i++) { c = index("0123456789ABCDEF", toupper(substr(s, i, 1))) - 1; v = v * 16 + c }
    return v
  }
  {
    sub(/\r$/, ""); type = substr($0, 8, 2); data = substr($0, 10, 4)
    if (type == "04") { base = hex(data) * 65536 }
    else if (type == "02") { base = hex(data) * 16 }
    else if (type == "00") { print base + hex(substr($0, 4, 4)); exit }
  }' "$hex")
[ -n "$first" ] || { echo "FAIL: no data record in $hex"; exit 1; }
printf 'first data record at 0x%08x\n' "$first"
[ "$first" -eq "$want" ] || { printf 'FAIL: expected 0x%08x\n' "$want"; exit 1; }
echo "ok: $hex starts at the application start"
