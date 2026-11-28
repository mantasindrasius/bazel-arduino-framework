#!/bin/sh
# Usage: project_targets.sh <elf> <image> <app image> <upload launcher> <ota launcher>
set -eu
for f in "$@"; do [ -f "$f" ] || { echo "missing output: $f"; exit 1; }; done
[ -x "$4" ] || { echo "upload target is not executable: $4"; exit 1; }
[ -x "$5" ] || { echo "OTA target is not executable: $5"; exit 1; }
echo "ok: arduino_project produced elf, image, app image and runnable upload/OTA targets"
