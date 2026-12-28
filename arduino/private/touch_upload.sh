#!/bin/sh
# Usage: touch_upload.sh <arduino_touch> <esptool> <chip> <offset> <image> [esptool options incl. --port <device>]
#
# The upload of a native-USB board that esptool cannot reset through DTR/RTS: the 1200-bps touch
# reboots it into the ROM bootloader (it may re-enumerate under another name), then esptool runs
# on the port the touch reports with --before no-reset. Later options win, so the port the touch
# found overrides the --port the caller gave.
set -eu
if [ $# -lt 5 ]; then
  echo "usage: touch_upload.sh <arduino_touch> <esptool> <chip> <offset> <image> [esptool options]" >&2
  exit 2
fi
touch_tool=$1
esptool=$2
chip=$3
offset=$4
image=$5
shift 5

port=
want_value=
for arg in "$@"; do
  if [ -n "$want_value" ]; then
    port=$arg
    want_value=
    continue
  fi
  case "$arg" in
    --port | -p) want_value=1 ;;
    --port=*) port=${arg#--port=} ;;
  esac
done
if [ -z "$port" ]; then
  echo "error: this upload target touches the port at 1200 bps first: pass --port <device>" >&2
  exit 2
fi

upload_port=$("$touch_tool" --port "$port")
echo "esptool on $upload_port (--before no-reset)" >&2
"$esptool" --chip "$chip" "$@" --port "$upload_port" --before no-reset write-flash "$offset" "$image"
