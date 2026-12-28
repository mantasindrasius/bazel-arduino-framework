# bazel_arduino_framework

Bazel rules for building Arduino firmware hermetically: a generator that
reads an Arduino core's `boards.txt` and `platform.txt` exactly as
arduino-cli does and writes the core's `BUILD` file and its `cc.target`
flags, plus rules that take a sketch (`.cpp` or `.ino`) from core and
toolchain to a flashable image — with no host compiler, headers or tools
present. Cross targets included, in the same `bazel test //...` as host
targets.

The C/C++ toolchains come from
[bazel_cc_hermetic](https://github.com/mantasindrasius/bazel-cc-hermetic):
declare the compiler archives, compilers and targets in your `MODULE.bazel`
and the module generates rule-based toolchains
([rules_cc](https://github.com/bazelbuild/rules_cc) 0.2.x rule-based API).
This module builds the Arduino layer on top of them — see
[`docs/features/arduino.md`](docs/features/arduino.md) for the full
feature documentation and [`examples/`](examples/) for worked examples
(ESP32 1.x and 2.x, ESP32-S2, ESP32-S3, ESP8266, STM32, nRF52, and a RadioLib library sketch).

## Quick start

```python
# MODULE.bazel
module(name = "my_firmware", version = "0.0.0")

# Both modules are git-only (not on the BCR) for now. The git_override applies
# only in the root module.
bazel_dep(name = "bazel_cc_hermetic", version = "0.0.0")
git_override(
    module_name = "bazel_cc_hermetic",
    remote = "https://github.com/mantasindrasius/bazel-cc-hermetic.git",
    commit = "5960394992d814b7fe33c316507b6e88360bc6b3",
)

bazel_dep(name = "bazel_arduino_framework", version = "0.0.0")
git_override(
    module_name = "bazel_arduino_framework",
    remote = "https://github.com/mantasindrasius/bazel-arduino-framework.git",
    commit = "<commit>",
)
```

In practice, copy a `MODULE.bazel` from an example (say
[`examples/arduino_stm32`](examples/arduino_stm32)) and adjust the
`cc.archive` / `cc.compiler` / `cc.target` tags to your board — the
toolchain declaration belongs to your workspace, and the three tags +
`use_repo` + `register_toolchains` block is the whole of it:

```python
cc = use_extension("@bazel_cc_hermetic//cc:extensions.bzl", "cc")

cc.archive(name = "arm_gcc", host = "linux-x86_64", sha256 = "…", urls = […])
cc.compiler(name = "arm_gcc", archive = "arm_gcc", family = "gcc")
cc.target(
    name = "stm32f411",
    compiler = "arm_gcc",
    tool_prefix = "arm-none-eabi-",
    triple = "arm-none-eabi",
    target_compatible_with = […],
)

use_repo(cc, "cc_toolchains")
register_toolchains("@cc_toolchains//:all")
```

Then generate the core's BUILD file with the checked-in, reviewed
`board_gen` output (never parsed at build time):

```sh
bazel run @bazel_arduino_framework//arduino:board_gen -- \
  --core <core dir> --board Nucleo_64 --menu pnum=NUCLEO_F411RE --out core.BUILD
```

and build the sketch as one target:

```python
# BUILD.bazel
load("@bazel_arduino_framework//arduino:defs.bzl", "arduino_project")

arduino_project(
    name = "blink",
    srcs = ["src/blink.cpp"],
    core = "@stm32duino//:core",
    target = "stm32f411",
    image_format = "bin",        # or "hex", "esp", or "none"
)
```

```sh
bazel build //:blink          # the flashable image
bazel run //:blink_upload -- --port /dev/ttyUSB0          # the serial upload, hermetic esptool
bazel run //:blink_monitor -- --port /dev/ttyUSB0         # the serial monitor
bazel run //:blink_upload_monitor -- --port /dev/ttyUSB0  # upload, then monitor the same port
```

The monitor (`<name>_monitor`, a pure-Go tool) prints what the board sends, forwards the lines you
type, and takes `--baud` (default `monitor_baud`, 115200), `--timestamps` (an `HH:MM:SS.mmm`
prefix per line), `--log <file>` (append the output too) and `--reset`. It opens the port without
asserting DTR/RTS, so attaching does not reset an ESP32 board; `--reset` pulses EN through RTS
the way esptool does. `<name>_upload_monitor` takes `--port`, `--baud` (the upload speed) and
`--monitor-baud`. `arduino_project(monitor_baud = ...)` sets the default monitor speed.

A board whose USB is the chip's own CDC port (ESP32-S2 / S3, e.g. a Lolin S2 Mini) cannot be reset
by esptool through DTR/RTS. `arduino_project(upload_touch_1200bps = True)` (or
`touch_1200bps = True` on `arduino_upload` / `arduino_upload_monitor`) first touches `--port` at
1200 baud, which makes an Arduino sketch reboot into the ROM bootloader, waits up to 10 s for the
upload port (the same device name, or the single new `/dev/cu.usbmodem*` / `/dev/ttyACM*`) and runs
esptool there with `--before no-reset`. The first flash of a board that runs no Arduino sketch
still needs BOOT + RST by hand.
(`image_format = "esp"` only, like `_upload`.)

## Hermeticity

Put this in your `.bazelrc` (the examples do) and nothing but the declared
archives is needed on the machine:

```
common --repo_env=BAZEL_DO_NOT_DETECT_CPP_TOOLCHAIN=1
```

No toolchain falls back to the host compiler: the sketch's compiler, the
objcopy that writes the image and the esptool that merges it all come from
pinned archives (every download carries a `sha256`).

## Documentation

- [`docs/features/arduino.md`](docs/features/arduino.md) — the full feature
  reference: `board_gen`, `arduino_library`, `arduino_sketch`,
  `arduino_firmware`/`arduino_objcopy_image`, `arduino_project`, the
  core layouts and their limits.
- [`docs/architecture.md`](docs/architecture.md) — how the module works
  inside.
- The toolchains themselves: the
  [bazel_cc_hermetic](https://github.com/mantasindrasius/bazel-cc-hermetic)
  README and its `docs/features/toolchains.md`.
- [`examples/`](examples/) — one workspace per core, each with its own
  `MODULE.bazel`, run by `tests/run_examples.sh <example>`.
