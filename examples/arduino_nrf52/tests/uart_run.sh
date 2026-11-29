#!/bin/sh
# Usage: uart_run.sh qemu   <qemu-system-arm> <elf> <machine>[:<serial-index>] <line>
#        uart_run.sh renode <renode>          <elf> <repl>:<uart-path>  <line> [<hex loaded first>]
# Boots the firmware in the emulator with the UART written to a file, and passes as soon as the
# file contains <line>; fails after 20 s. The emulator is stopped either way.
set -eu
mode=$1 tool=$2 elf=$3 where=$4 line=$5 first=${6:-}
case $tool in /*) ;; *) tool="$PWD/$tool" ;; esac
case $elf in /*) ;; *) elf="$PWD/$elf" ;; esac
out="${TEST_TMPDIR:-${TMPDIR:-/tmp}}/uart.txt"
: > "$out"
case $mode in
  qemu)
    machine=${where%%:*} index=0
    [ "$machine" = "$where" ] || index=${where#*:}
    serials=""
    i=0
    while [ "$i" -lt "$index" ]; do serials="$serials -serial null"; i=$((i + 1)); done
    # shellcheck disable=SC2086
    "$tool" -M "$machine" -nographic -monitor none $serials -serial "file:$out" -kernel "$elf" &
    ;;
  renode)
    repl=${where%%:*} uart=${where#*:} load_first=""
    if [ -n "$first" ]; then
      case $first in /*) ;; *) first="$PWD/$first" ;; esac
      load_first="sysbus LoadHEX @$first;"
    fi
    # The console exits at end of input: keep its stdin open for the whole wait.
    sleep 30 | "$tool" --disable-gui --console --plain -e "mach create; machine LoadPlatformDescription @$repl; $load_first sysbus LoadELF @$elf; $uart CreateFileBackend @$out true; start" > "${out}.log" 2>&1 &
    ;;
  *) echo "unknown mode: $mode"; exit 2 ;;
esac
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
i=0
while [ "$i" -lt 40 ]; do
  if grep -qF "$line" "$out" 2>/dev/null; then
    echo "ok: $mode printed: $line"
    exit 0
  fi
  kill -0 "$pid" 2>/dev/null || break
  sleep 0.5
  i=$((i + 1))
done
echo "FAIL: $mode did not print '$line' within 20 s. UART output:"
cat "$out"
[ -f "${out}.log" ] && tail -n 20 "${out}.log"
exit 1
