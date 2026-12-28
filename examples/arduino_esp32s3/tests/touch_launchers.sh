#!/bin/sh
# Usage: touch_launchers.sh <upload launcher> <touch upload launcher> <touch upload_monitor launcher>
# The default upload has no touch; the opt-in ones run the touch runner. No serial device is
# opened: the runner refuses to start without --port before it touches anything.
set -eu
plain=$1
touch_upload=$2
touch_monitor=$3

if grep -q "touch_upload.sh\|arduino_touch" "$plain"; then
  echo "the default upload launcher touches the port"; cat "$plain"; exit 1
fi
for f in "$touch_upload" "$touch_monitor"; do
  [ -x "$f" ] || { echo "not executable: $f"; exit 1; }
  grep -q "touch_upload.sh" "$f" || { echo "$f does not use the touch runner"; cat "$f"; exit 1; }
  grep -q '"esp32s3"' "$f" || { echo "$f lost the chip"; cat "$f"; exit 1; }
done
grep -q "^exec sh " "$touch_upload" || { echo "touch upload launcher does not exec the runner"; cat "$touch_upload"; exit 1; }

status=0
"$touch_upload" >/dev/null 2>upload.err || status=$?
[ "$status" = 2 ] || { echo "touch upload without --port exited $status, want 2"; cat upload.err; exit 1; }
grep -q "pass --port" upload.err || { echo "no --port message"; cat upload.err; exit 1; }

status=0
"$touch_monitor" >/dev/null 2>monitor.err || status=$?
[ "$status" = 2 ] || { echo "touch upload_monitor without --port exited $status, want 2"; cat monitor.err; exit 1; }

echo "ok: touch launchers use the runner and need --port"
