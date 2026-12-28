#!/bin/sh
# Usage: monitor_launchers.sh <monitor launcher> <upload_monitor launcher>
# The monitor launchers refuse to run without --port (usage, exit 2) and never open a serial device
# here. The upload_monitor launcher checks its arguments before it starts esptool.
set -eu
monitor=$1
upload_monitor=$2

for f in "$monitor" "$upload_monitor"; do
  [ -x "$f" ] || { echo "not executable: $f"; exit 1; }
done

status=0
"$monitor" >/dev/null 2>monitor.err || status=$?
[ "$status" = 2 ] || { echo "monitor without --port exited $status, want 2"; cat monitor.err; exit 1; }
grep -q "usage: arduino_monitor" monitor.err || { echo "no monitor usage line"; cat monitor.err; exit 1; }

status=0
"$upload_monitor" >/dev/null 2>upload.err || status=$?
[ "$status" = 2 ] || { echo "upload_monitor without --port exited $status, want 2"; cat upload.err; exit 1; }
grep -q "usage: bazel run .*--port <device>" upload.err || { echo "no upload_monitor usage line"; cat upload.err; exit 1; }

status=0
"$upload_monitor" --bogus >/dev/null 2>upload.err || status=$?
[ "$status" = 2 ] || { echo "upload_monitor with an unknown option exited $status, want 2"; exit 1; }

echo "ok: monitor launchers check their arguments"
